#!/bin/sh
# after.sh W CHAIN SESSION AGENT: judge it, time it, keep what it left, prepare the next
W=$1; d=$W/$2; X=$(dirname "$(dirname "$(realpath "$0")")"); export PYTHONDONTWRITEBYTECODE=1
T=$(find "$HOME/.claude/projects" -name "agent-$4.jsonl" | head -1); mkdir -p "$W/kept" "$W/fails"
python3 "$X/../../hago/bench/agents/long/judge.py" "$d" "$3" 100 > "$W/fails/$2-$3.txt"; j=$(tail -1 "$W/fails/$2-$3.txt")
(cd "$d" && go vet ./... && go test ./...) > /dev/null 2>&1 && s=check-ok || s=CHECK-FAILS
l=$(cd "$d" && cat shop/*.table $(ls shop/*.go | grep -v -e _test.go -e _table.go) 2>/dev/null | wc -lc | xargs)
echo "$2 $3 | $j | $(python3 "$X/table/time.py" "$T") | $s | $l | $4" | tee -a "$W/log.txt"
cp -r "$d" "$W/kept/$2-$3"
[ "$3" -ge 5 ] || "$X/table/prepare.sh" "$W" "$2" $(($3+1))
