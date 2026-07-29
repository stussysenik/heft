#!/bin/sh
# status.sh — the derived board.
#
#   ./status.sh          # the head of the queue: active change, next task, git
#   ./status.sh --queue  # triage every open change
#
# Derived from tasks/state.json — never stored separately. A board written
# twice is a board that drifts.
cd "$(dirname "$0")" || exit 1

F="tasks/state.json"
if [ ! -f "$F" ]; then
  echo "=== heft board ==="
  echo
  echo "NO STATE — run tasks/dispatcher.sh to initialise"
  exit 1
fi

W=$(jq -r '.wave // "?"' "$F")
C=$(jq -r '.change // "none"' "$F")
B=$(jq -r '.blocked // false' "$F")
N=$(jq -r '.next[0] // "none"' "$F")

# --queue — triage the whole queue
if [ "${1:-}" = "--queue" ]; then
  echo "=== heft queue triage ==="
  echo
  printf '%-50s %s\n' "ITEM" "STATUS"
  jq -r '.next[]' "$F" 2>/dev/null | while IFS= read -r item; do
    echo "$item"
  done
  echo
  jq -r '.parked[]' "$F" 2>/dev/null | while IFS= read -r item; do
    echo "  PARKED: $item"
  done
  exit 0
fi

echo "=== heft board ==="
echo
echo "WAVE:     $W"
echo "NOW:      $C"
echo "NEXT:     $N"
echo
BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null)
DIRTY=$(git status --porcelain 2>/dev/null | wc -l | tr -d ' ')
echo "GIT:      $BRANCH — $DIRTY dirty file(s)"
echo
echo "Gates:  ./verify.sh (--quick skips tests)"
echo "State:  tasks/state.json"
echo "Queue:  tasks/dispatcher.sh"
