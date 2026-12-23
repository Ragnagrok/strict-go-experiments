#!/bin/sh
# after.sh CHAIN SESSION TASK_ID: judge it, count its cost, keep what it left and what failed, prepare the next
H=$WORK/hago-c/bench/agents; d=$WORK/haiku2/$1; K=$WORK/haiku2-kept
T=${TASKS:?the directory where Claude Code keeps the output of background agents}/$3.output
export PATH=$WORK/haiku2/bin:$PATH PYTHONDONTWRITEBYTECODE=1
python3 $H/long/judge.py $d $2 100 > $K/fails/$1-$2.txt; j=$(tail -1 $K/fails/$1-$2.txt); c=$(python3 $H/cost.py $T | sed 's/.*output: //')
case $1 in a*) (cd $d && go vet ./... && go test ./...) >/dev/null 2>&1;; b*) (cd $d && strict ./... && go test ./...) >/dev/null 2>&1;; c*) (cd $d && hago verify -o $K/verify-$1.bin) >/dev/null 2>&1;; esac && s=check-ok || s=CHECK-FAILS
l=$(find $d \( -name "*.go" ! -name "*_test.go" -o -name "*.hgo" ! -name "*Test.hgo" \) | xargs cat | wc -lc | xargs)
m=$(grep -o '"model":"claude[^"]*"' $T | sort | uniq -c | sort -rn | head -1 | sed 's/.*claude-//;s/"//')
echo "$1 $2 | $j | $c | $s | $l | $m" | tee -a $K/log.txt
cp -r $d $K/$1-$2
[ $2 -lt 5 ] && $K/next.sh $1 $(($2+1)) || true
