#!/bin/sh
# timeline.sh — reads session.log + git log, prints unified timeline.
cd "$(dirname "$0")/.." || exit 1

echo "# timeline"
echo

if [ -f tasks/session.log ]; then
  while IFS= read -r line; do
    echo "$line"
  done < tasks/session.log
fi

git log --reverse --format="%ci %s" -- . 2>/dev/null | while IFS= read -r line; do
  echo "• $line"
done
