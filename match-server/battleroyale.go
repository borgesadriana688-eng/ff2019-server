package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"

	"libmadoka/match-server/message"
	"libmadoka/match-server/packet"
)

// Battle Royale is intentionally a separate gameplay path from Clash Squad.
// It does not use CS teams, rounds, shop/economy, arena rotation, CS bot filling,
// teammate revive, or round transitions. The only shared code is the low-level
// packet/replication transport that the 1.70.1 client itself also shares.
const (
	brCenterX = 180.0
	brCenterZ = 120.0
	// The initial circle covers the whole legal BR play area.
	brOuterRadius  = 1350.0
	brInnerRadius  = 80.0
	brWaitDuration = 25 * time.Second
	// BR zone: four stages. Players get 3 full minutes between stage transitions;
	// each transition itself takes 30 seconds to close.
	brZoneStageWait  = 3 * time.Minute
	brShrinkDuration = 30 * time.Second
	brDamage         = 12
	brDamageEvery    = 2 * time.Second
)

var brRand = rand.New(rand.NewSource(time.Now().UnixNano()))

// These are BR world spawn points, not CS arenas. They are spread over the Bermuda
// play area so a 48-player match does not stack everybody at one CS gate.
var brSpawnPoints = []message.Vec3{
	{X: 366.6, Y: 16.2, Z: -261.5}, {X: 158.8, Y: 0.8, Z: -148.4}, {X: -146.4, Y: 30.5, Z: 320.5},
	{X: 131.0, Y: 2.6, Z: 415.6}, {X: 306.0, Y: 10.2, Z: 769.7}, {X: 565.5, Y: 25.2, Z: -560.1},
	{X: 659.5, Y: 25.6, Z: -227.0}, {X: 909.9, Y: 49.6, Z: 450.5}, {X: 1010, Y: 12, Z: -120},
	{X: 760, Y: 18, Z: -720}, {X: 420, Y: 8, Z: -780}, {X: 50, Y: 4, Z: -650},
	{X: -250, Y: 8, Z: -520}, {X: -420, Y: 15, Z: -250}, {X: -520, Y: 10, Z: 40},
	{X: -460, Y: 12, Z: 330}, {X: -300, Y: 18, Z: 610}, {X: -20, Y: 10, Z: 760},
	{X: 260, Y: 12, Z: 620}, {X: 520, Y: 18, Z: 520}, {X: 800, Y: 30, Z: 650},
	{X: 1020, Y: 18, Z: 300}, {X: 1080, Y: 0, Z: 20}, {X: 980, Y: 20, Z: -350},
	{X: 780, Y: 8, Z: -500}, {X: 500, Y: 15, Z: -300}, {X: 260, Y: 8, Z: -120},
	{X: 20, Y: 5, Z: 40}, {X: -180, Y: 9, Z: 80}, {X: 60, Y: 15, Z: 260},
	{X: 360, Y: 10, Z: 280}, {X: 600, Y: 12, Z: 260}, {X: 760, Y: 10, Z: 180},
	{X: 440, Y: 20, Z: 470}, {X: 180, Y: 12, Z: 560}, {X: -80, Y: 20, Z: 520},
	{X: -260, Y: 14, Z: 400}, {X: -120, Y: 5, Z: -180}, {X: 40, Y: 8, Z: -360},
	{X: 300, Y: 10, Z: -500}, {X: 620, Y: 16, Z: -420}, {X: 880, Y: 12, Z: -620},
	{X: -600, Y: 15, Z: 620}, {X: -700, Y: 10, Z: 200}, {X: -680, Y: 8, Z: -180},
	{X: -500, Y: 6, Z: -500}, {X: 950, Y: 6, Z: 700}, {X: 200, Y: 4, Z: 900},
}

// battleRoyaleLobbySpawn keeps players together in a harmless pre-match area.
func battleRoyaleLobbySpawn(slot byte) (message.Vec3, message.Vec3) {
	i := float64(slot - 1)
	ang := i * 2.3999632297
	r := 8.0 + math.Mod(i, 5)*3.0
	return message.Vec3{
		X: 180 + math.Cos(ang)*r,
		Y: 8,
		Z: 180 + math.Sin(ang)*r,
	}, message.Vec3{X: 0, Y: 0, Z: 1}
}

// battleRoyaleSpawn is the actual ground drop position.
func battleRoyaleSpawn(slot byte) (message.Vec3, message.Vec3) {
	base := brSpawnPoints[int(slot-1)%len(brSpawnPoints)]
	if int(slot-1) >= len(brSpawnPoints) {
		ang := brRand.Float64() * 2 * math.Pi
		r := 350.0 + brRand.Float64()*700.0
		base.X = brCenterX + math.Cos(ang)*r
		base.Z = brCenterZ + math.Sin(ang)*r
	}
	ang := brRand.Float64() * 2 * math.Pi
	r := 4.0 + brRand.Float64()*10.0
	pos := message.Vec3{X: base.X + math.Cos(ang)*r, Y: base.Y + 1.5, Z: base.Z + math.Sin(ang)*r}
	face := message.Vec3{X: 0, Y: 0, Z: 1}
	return pos, face
}

func (m *Match) battleRoyaleZoneGeometry() (message.Vec3, float64) {
	return message.Vec3{X: brCenterX, Y: 0, Z: brCenterZ}, brOuterRadius
}

// startBattleRoyaleLifecycle is the BR-only match state machine bootstrap.
// The match remains admit-able during the gathering countdown; once it flips to
// Fight, the manager locks it and no CS waiting/buy/round code is entered.
func (m *Match) startBattleRoyaleLifecycle(now time.Time) {
	m.brPhase = brWaiting
	m.started = false
	m.enter(now, phSetupWait, brWaitDuration)
	m.brLootSeeded = false
	log.Printf("[mm-udp] BR lifecycle started: gathering up to %d players for %v", maxBRPlayers, brWaitDuration)
}

func (m *Match) startBattleRoyaleFight(now time.Time) {
	m.started = true
	m.brPhase = brFight
	m.enter(now, phFight, holdDur)

	// Leave the BR waiting area and perform the authoritative drop.  The client
	// has no server-side aircraft entity in this codebase yet, so we deliberately
	// use the already verified teleport packet instead of inventing an unknown
	// flight packet payload that could crash the client.
	for _, p := range m.players {
		pos, face := battleRoyaleSpawn(p.slot)
		p.player.SpawnPos, p.player.SpawnFace = pos, face
		p.playerPos = pos
		m.tpSeq++
		p.sendData(packet.CmdTeleport, message.ForceTeleport(p.entityID, m.tpSeq, pos, face, 0))
	}

	if !m.brLootSeeded {
		m.broadcastBattleRoyaleLoot()
		m.brLootSeeded = true
	}
	m.startBattleRoyaleZone()
	log.Printf("[mm-udp] BR started: players=%d (waiting area -> random drop)", len(m.players))
}

func (m *Match) advanceBattleRoyale(now time.Time) {
	switch m.brPhase {
	case brWaiting:
		if now.Before(m.deadline) {
			return
		}
		// BR never falls back to the CS bot. One player is allowed for private testing,
		// but the participant is still a BR player and all BR rules remain active.
		m.startBattleRoyaleFight(now)
	case brFight:
		m.stepBattleRoyaleZone(now)
		m.checkBattleRoyaleEnd()
	case brMatchEnd:
		if !m.brResultsSent {
			if m.deadline.IsZero() || now.Before(m.deadline) {
				return
			}
			m.matchEnd()
			m.ended = true
			m.brResultsSent = true
			m.enter(now, phMatchEnd, matchStatsHold)
			m.deadline = now.Add(matchStatsHold)
			return
		}
		if now.Before(m.deadline) {
			return
		}
		if !m.tearingDown {
			m.tearingDown = true
			close(m.done)
		}
	}
}

func (m *Match) startBattleRoyaleZone() {
	center, outer := m.battleRoyaleZoneGeometry()
	m.zoneCenter = center
	m.zoneOuterR = outer
	m.zoneInnerR = outer
	m.zoneStage = 1
	m.zoneWaitEnd = time.Now().Add(brZoneStageWait)
	m.zoneShrink = false
	m.zoneShrinkStart = time.Time{}
	m.zoneLastDmg = time.Now()
	m.zoneOn = true
	m.broadcastBattleRoyaleZone()
}

func (m *Match) broadcastBattleRoyaleZone() {
	for _, p := range m.players {
		m.broadcastBattleRoyaleZoneTo(p)
	}
}

func (m *Match) broadcastBattleRoyaleZoneTo(p *session) {
	if p == nil || p.out == nil {
		return
	}
	nowMs := uint32(time.Since(m.matchStart).Milliseconds())
	if m.zoneShrink {
		endMs := nowMs + uint32(brShrinkDuration.Milliseconds())
		body := message.SafeZoneChange(byte(m.zoneStage), m.zoneCenter, m.zoneOuterR, m.zoneCenter, m.zoneInnerR, message.ZoneShrinking, nowMs, endMs)
		p.sendData(packet.CmdSafeZoneChange, body)
		return
	}
	endMs := nowMs + uint32(time.Until(m.zoneWaitEnd).Milliseconds())
	if int32(endMs-nowMs) < 0 {
		endMs = nowMs
	}
	body := message.SafeZoneChange(byte(m.zoneStage), m.zoneCenter, m.zoneOuterR, m.zoneCenter, m.zoneOuterR, message.ZoneWaiting, nowMs, endMs)
	p.sendData(packet.CmdSafeZoneChange, body)
}

func (m *Match) stepBattleRoyaleZone(now time.Time) {
	if !m.zoneOn || m.brPhase != brFight {
		return
	}

	// Four BR stages: 1=1350m, 2=900m, 3=550m, 4=250m, then the final
	// radius is held. The 3-minute timer is the time spent at each stage.
	stageRadii := [...]float64{1350, 900, 550, 250}

	if !m.zoneShrink && !now.Before(m.zoneWaitEnd) && m.zoneStage < 4 {
		nextRadius := stageRadii[m.zoneStage] // zoneStage is 1-based here
		nowMs := uint32(time.Since(m.matchStart).Milliseconds())
		endMs := nowMs + uint32(brShrinkDuration.Milliseconds())
		body := message.SafeZoneChange(byte(m.zoneStage+1), m.zoneCenter, m.zoneOuterR, m.zoneCenter, nextRadius, message.ZoneShrinking, nowMs, endMs)
		m.broadcastData(packet.CmdSafeZoneChange, body, fmt.Sprintf("BR SafeZone stage %d->%d r=%.0f->%.0f", m.zoneStage, m.zoneStage+1, m.zoneOuterR, nextRadius))
		m.zoneShrink = true
		m.zoneShrinkStart = now
		m.zoneInnerR = nextRadius
	}

	if m.zoneShrink {
		elapsed := now.Sub(m.zoneShrinkStart)
		t := elapsed.Seconds() / brShrinkDuration.Seconds()
		if t >= 1 {
			if m.zoneStage < 4 {
				m.zoneStage++
			}
			m.zoneOuterR = m.zoneInnerR
			m.zoneShrink = false
			m.zoneShrinkStart = time.Time{}
			m.zoneWaitEnd = now.Add(brZoneStageWait)
			m.broadcastBattleRoyaleZone()
		} else {
			radius := m.zoneOuterR + (m.zoneInnerR-m.zoneOuterR)*t
			m.zoneCurrentR = radius
		}
	} else {
		m.zoneCurrentR = m.zoneOuterR
	}

	if now.Sub(m.zoneLastDmg) < brDamageEvery {
		return
	}
	m.zoneLastDmg = now
	radius := m.zoneCurrentR
	if radius <= 0 {
		radius = m.zoneOuterR
	}
	for _, p := range m.players {
		if m.lifeOf(p.entityID) != lifeAlive {
			continue
		}
		if dist2D(p.playerPos, m.zoneCenter) > radius {
			m.applyDamage(p.entityID, 0, brDamage, 0)
		}
	}
}

func (m *Match) checkBattleRoyaleEnd() {
	if !m.battleRoyale || m.brPhase != brFight || m.brWinner != 0 {
		return
	}
	// A one-player BR is a valid private/test session. Do not immediately declare
	// that player the winner and return them to the lobby; this was the main cause
	// of the apparent "automatic elimination" when testing BR alone.
	if len(m.players) < 2 {
		return
	}
	alive := 0
	var winner uint32
	for _, p := range m.players {
		if m.lifeOf(p.entityID) == lifeAlive {
			alive++
			winner = p.entityID
		}
	}
	if alive == 1 {
		m.brWinner = winner
		m.winnerTeam = 1
		m.stopZone()
		m.brPhase = brMatchEnd
		m.enter(time.Now(), phMatchEndPause, matchEndPause)
		log.Printf("[mm-udp] BR winner ent=%#x roster=%d", winner, len(m.players))
	} else if alive == 0 {
		m.brWinner = ^uint32(0)
		m.winnerTeam = 0
		m.stopZone()
		m.brPhase = brMatchEnd
		m.enter(time.Now(), phMatchEndPause, matchEndPause)
	}
}

// BR uses the same ground-loot wire protocol as the existing world-loot system,
// but the table is owned only by this BR match and is never reset by CS rounds.
func (m *Match) broadcastBattleRoyaleLoot() {
	// Build a dense, deterministic set of map locations from the real BR spawn
	// locations, then randomise the locations and the item assigned to each one.
	// This gives every match a different loot layout without placing loot outside
	// the known playable area.
	points := make([]message.Vec3, 0, len(brSpawnPoints)*3)
	for _, base := range brSpawnPoints {
		for n := 0; n < 3; n++ {
			p := base
			if n != 0 {
				ang := brRand.Float64() * 2 * math.Pi
				r := 8.0 + brRand.Float64()*22.0
				p.X += math.Cos(ang) * r
				p.Z += math.Sin(ang) * r
			}
			points = append(points, p)
		}
	}
	brRand.Shuffle(len(points), func(i, j int) { points[i], points[j] = points[j], points[i] })

	// Guaranteed categories: many weapons + ammo, medkits, armor/helmets and gloo walls.
	// The IDs are verified against protocol/ItemTable.csv in this project.
	guns := []uint32{2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 18, 19, 20, 21, 23, 24, 25, 32, 33, 41, 43}
	ammo := []uint32{201, 202, 203, 204, 205}
	gear := []uint32{102, 102, 102, 102, 301, 302, 303, 304, 305, 306, 1201, 1201, 1201, 1201}

	items := make([]uint32, 0, len(points))
	items = append(items, guns...)
	items = append(items, ammo...)
	items = append(items, gear...)
	for len(items) < len(points) {
		switch brRand.Intn(10) {
		case 0, 1:
			items = append(items, guns[brRand.Intn(len(guns))])
		case 2:
			items = append(items, 102)
		case 3:
			items = append(items, 1201)
		case 4, 5:
			items = append(items, ammo[brRand.Intn(len(ammo))])
		case 6:
			items = append(items, 301+uint32(brRand.Intn(6)))
		default:
			items = append(items, 201+uint32(brRand.Intn(5)))
		}
	}
	brRand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })

	if m.containers == nil {
		m.containers = map[uint16]*container{}
	}
	for i, pos := range points {
		data := items[i]
		count := uint32(1)
		runtime := uint32(0)
		switch {
		case data == 102:
			count, runtime = 2, 2
		case isAmmoData(data):
			count, runtime = 30, 30
		case data == 1201:
			count, runtime = 2, 0
		case data >= 301 && data <= 306:
			count, runtime = 1, 0
		}
		uid := uint32(50000 + i + 1)
		id := uint16(uint32(runtimeContainerBase) + uint32(i))
		if id > runtimeContainerMax {
			break
		}
		item := lootItem{unique: uid, data: data, count: count, runtime: runtime}
		box := &container{id: id, pos: pos, ctype: message.ContainerDynamic, items: []lootItem{item}}
		m.containers[id] = box
		m.broadcastData(packet.CmdAddPickup, message.AddPickup(item.pickupItem(box.id), pos, box.ctype),
			fmt.Sprintf("BR map loot data=%d uid=%d count=%d pos=(%.1f,%.1f,%.1f)", data, uid, count, pos.X, pos.Y, pos.Z))
	}
	log.Printf("[mm-udp] BR map loot seeded: %d pickup locations", len(m.containers))
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (m *Match) sendBattleRoyaleLootTo(s *session) {
	if s == nil || s.out == nil {
		return
	}
	for _, box := range m.containers {
		for _, item := range box.items {
			s.sendData(packet.CmdAddPickup, message.AddPickup(item.pickupItem(box.id), box.pos, box.ctype))
		}
	}
}
