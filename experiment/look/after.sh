#!/bin/sh
# after.sh KEPT DIR CHANGE AGENT: judges a session, and writes a line in KEPT/log.txt
here=$(cd "$(dirname "$0")" && pwd); c=$here/../changes; K=$1; d=$2; n=$3; id=$(basename "$d"); export PYTHONDONTWRITEBYTECODE=1
T=$(find ~/.claude/projects -name "agent-$4.jsonl" | head -1); [ -n "$T" ] || { echo "no transcript of $4"; exit 1; }
(cd "$d" && go vet ./... && go test ./...) > "$K/$id.check" 2>&1 && s=check-ok || s=CHECK-FAILS
(cd "$c/judge" && timeout 300 python3 judge.py "$d" $(echo "$n" | sed 's/^0//') 200) > "$K/$id.txt" 2>&1; j=$(tail -1 "$K/$id.txt")
o=$(diff -rq "$c/docs" "$d/docs" > /dev/null && diff -rq "$c/tests" "$d/tests" > /dev/null && echo docs-same || echo DOCS-CHANGED)
l=$(diff -r -N -x docs -x tests -x '*.bin' -x '*.md' -x '.*' "$c/base/a" "$d" | grep -c '^[<>]')
echo "$id | $n | $j | $(python3 "$here/measure.py" "$T") | $s | $o | $l | $4" | tee -a "$K/log.txt"
