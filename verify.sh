#!/bin/bash
# verify.sh — cumulative binary-truth gate.
#
#   ./verify.sh          # everything, including tests
#   ./verify.sh --quick  # skips tests — pre-commit edit loop
#
# Every gate prints what it did not prove; the footer collects the rest.
set -u
cd "$(dirname "$0")" || exit 1

QUICK=0
[ "${1:-}" = "--quick" ] && QUICK=1

echo "========================================"
echo " heft verify.sh — cumulative"
echo "========================================"
echo

PASS=1

# Vet — static analysis.
echo "=== Vet Gate ==="
go vet ./... && echo "  ok    go vet" || { echo "  FAIL  go vet"; PASS=0; }
echo

# Build — compiles.
echo "=== Build Gate ==="
go build -o /dev/null . && echo "  ok    go build" || { echo "  FAIL  go build"; PASS=0; }
echo

# Tests — the slow gate.
if [ "$QUICK" -eq 0 ]; then
  echo "=== Test Gate ==="
  go test ./... && echo "  ok    go test" || { echo "  FAIL  go test"; PASS=0; }
  echo
else
  echo "=== Test Gate — SKIPPED (--quick) ==="
  echo
fi

# Per-subsystem gates (when they exist).
for gate in internal/*/verify_*.sh; do
  [ -f "$gate" ] || continue
  name=$(basename "$gate" .sh)
  echo "=== $name ==="
  bash "$gate" && echo "  ok    $name" || { echo "  FAIL  $name"; PASS=0; }
  echo
done

echo "========================================"
echo "NOT PROVEN by this run: TUI rendering at terminal boundaries, the lens"
echo "  profiles on codebases with unusual AST shapes, and that a ticked box"
echo "  matches shipped code semantically."
if [ "$PASS" -eq 1 ]; then
  [ "$QUICK" -eq 1 ] && echo "ALL GATES PASSED (quick — tests not run)" || echo "ALL GATES PASSED"
else
  echo "SOME GATES FAILED"
  exit 1
fi
