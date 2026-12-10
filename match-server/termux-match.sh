#!/data/data/com.termux/files/usr/bin/bash
# Roda o servidor de partida no Termux + expõe com playit.gg
set -e
pkg install -y golang playit 2>/dev/null || pkg install -y golang
cd "$(dirname "$0")"
echo "[1/3] compilando..."
go build -o ff-match .
echo "[2/3] subindo partida na 10100/UDP"
MATCH_JWT_SECRET="${MATCH_JWT_SECRET:-montroy}" ./ff-match -addr :10100 &
sleep 2
echo "[3/3] abrindo túnel playit (UDP 10100)"
playit --udp 10100 2>/dev/null || echo "abra o playit e crie um túnel UDP -> 127.0.0.1:10100"
wait
