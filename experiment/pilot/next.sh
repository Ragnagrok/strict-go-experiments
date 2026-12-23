#!/bin/sh
# next.sh CHAIN SESSION: what the agent of a session gets
W=$(dirname "$(realpath "$0")"); H=$WORK/hago-c/bench/agents/long; d=$W/$1; n=$2
if [ $n = 1 ]; then cp $H/SPEC-1.md $d/SPEC.md; cp $H/task-1.md $d/TASK.md
else cp $H/task-n.md $d/TASK.md; cp $H/SPEC-$n.md $d/CHANGES.md; : > $d/SPEC.md
 i=1; while [ $i -lt $n ]; do cat $H/SPEC-$i.md >> $d/SPEC.md; echo >> $d/SPEC.md; i=$((i+1)); done; fi
