#!/bin/sh
# after.sh CHAIN SESSION TASK_ID: judge it, count its cost, keep what it left, prepare the next
W=$(dirname "$(realpath "$0")"); H=$WORK/hago-c/bench/agents; d=$W/$1
T=${TASKS:?the directory where Claude Code keeps the output of background agents}/$3.output
export PATH=$W/bin:$PATH PYTHONDONTWRITEBYTECODE=1
j=$(python3 $H/long/judge.py $d $2 | tail -1); c=$(python3 $H/cost.py $T | sed 's/.*output: //')
s=-; case $1 in b*) (cd $d && strict ./... >/dev/null 2>&1) && s=strict-ok || s=STRICT-FAILS;; c*) (cd $d && hago verify -o $WORK/verify-$1.bin >/dev/null 2>&1) && s=verify-ok || s=VERIFY-FAILS;; esac
l=$(find $d \( -name "*.go" ! -name "*_test.go" -o -name "*.hgo" ! -name "*Test.hgo" \) | xargs cat | wc -lc | xargs)
echo "$1 $2 | $j | $c | $s | $l" | tee -a $W/log.txt
mkdir -p $W/kept; cp -r $d $W/kept/$1-$2
[ $2 -lt 5 ] && $W/next.sh $1 $(($2+1)) || true
