#!/bin/sh
# dispatcher.sh — reads state.json, prints next action.
cd "$(dirname "$0")/.." || exit 1
F="tasks/state.json"
[ ! -f "$F" ] && echo '{"wave":0,"change":null,"task":null,"gates":{},"blocked":false,"blocked_reason":"no state file","archived":[]}' > "$F"

W=$(jq -r '.wave' "$F" 2>/dev/null || echo 0)
B=$(jq -r '.blocked' "$F" 2>/dev/null || echo false)
C=$(jq -r '.change // "none"' "$F")
N=$(jq -r '.next[0] // "none"' "$F")

[ "$B" = "true" ] && echo "BLOCKED — $(jq -r '.blocked_reason' "$F")" && exit 1

echo "WAVE $W — $C"
echo "NEXT: $N"
echo
echo "Gates: ./verify.sh (--quick skips tests). State: tasks/state.json"
