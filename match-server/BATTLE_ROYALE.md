# Battle Royale isolation (game_mode=1, map_id=1)

Battle Royale is a separate match path from Clash Squad.

- Matchmaking forms BR queues separately and caps a BR match at 48 players (`MM_BR_MATCH_SIZE`).
- The match manager only admits a player when map/game mode match the existing match.
- BR has no CS shop, CS economy, CS rounds, team wipe, teammate rescue, round respawn, or CS bot fill.
- Players use BR spawn points, enter with fists + medkits, and collect ground loot.
- BR uses single-life elimination; kills are counted player-vs-player even though the wire team byte remains 1 for 1.70.1 compatibility.
- Eliminated players drop their carried loot and spectate remaining survivors.
- A shrinking safe zone is authoritative on the BR match loop.
- BR does not emit Clash Squad GRI phase/round/draw/shop state. Only the low-level UDP/PRI transport is shared because the 1.70.1 client uses the same transport for multiple game modes.
- A one-player/private BR test is allowed to remain active; the server does not auto-finish it just because one player is alive.

The BR path is selected by `map_id=1` + `game_mode=1`. CS remains `game_mode=15`.

- Safe zone has 4 stages: 1350m → 900m → 550m → 250m. Each stage lasts 3 minutes before the next shrink; each shrink transition takes 30 seconds.
- Map loot is seeded at 144 randomized pickup locations (weapons, ammo, medkits, armor/helmets, and gloo walls), based on the known BR world spawn locations.
