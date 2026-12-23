#!/bin/sh
# after.sh KEPT DIR ARM CHANGE TRANSCRIPT COST.PY BIN: judges a session, and writes a line in KEPT/log.txt
here=$(cd "$(dirname "$0")" && pwd); K=$1; d=$2; arm=$3; n=$4; T=$5; cost=$6; export PATH="$7:$PATH" PYTHONDONTWRITEBYTECODE=1; id=$(basename "$d")
case $arm in a) (cd "$d" && go vet ./... && go test ./...);; b) (cd "$d" && strict ./... && go test ./...);; c) (cd "$d" && hago verify -o "$K/$id.bin");; esac > "$K/$id.check" 2>&1 && s=check-ok || s=CHECK-FAILS
(cd "$here/judge" && timeout 300 python3 judge.py "$d" $(echo "$n" | sed 's/^0//') 200) > "$K/$id.txt" 2>&1; j=$(tail -1 "$K/$id.txt")
c=$(python3 "$cost" "$T" | sed 's/.*output: //')
o=$(diff -rq "$here/docs" "$d/docs" > /dev/null && diff -rq "$here/tests" "$d/tests" > /dev/null && echo docs-same || echo DOCS-CHANGED)
l=$(diff -r -N -x docs -x tests -x '*.bin' -x '*.md' -x '.*' "$here/base/$arm" "$d" | grep -c '^[<>]')
m=$(grep -o '"model":"claude[^"]*"' "$T" | sort | uniq -c | sort -rn | head -1 | sed 's/.*claude-//;s/"//')
echo "$id | $j | $c | $s | $o | $l lines changed | $m" | tee -a "$K/log.txt"
