#!/bin/sh
# after.sh W NAME AGENT...: judge the whole program, and the time and the cost of each agent that made it (the one of the plan first)
W=$1; n=$2; shift 2; X=$(dirname "$(dirname "$(realpath "$0")")"); export PYTHONDONTWRITEBYTECODE=1; mkdir -p "$W/fails"
python3 "$X/../../hago/bench/agents/long/judge.py" "$W/$n" 5 100 > "$W/fails/$n.txt"
(cd "$W/$n" && go vet ./... && go test ./...) > /dev/null 2>&1 && s=check-ok || s=CHECK-FAILS
l=$(cd "$W/$n" && cat $(ls shop/*.go | grep -v _test.go) | wc -lc | xargs)
{ echo "$n | $(tail -1 "$W/fails/$n.txt") | $s | $l"; for a in "$@"; do echo "  $a $(python3 "$X/table/time.py" "$(find "$HOME/.claude/projects" -name "agent-$a.jsonl" | head -1)")"; done; } | tee -a "$W/log-parallel.txt"
