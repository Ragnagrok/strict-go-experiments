#!/bin/sh
# next.sh CHAIN SESSION: what the agent of a session gets
S=$(cd "$(dirname "$0")" && pwd)/spec
H=$WORK/hago-c/bench/agents/long; d=$WORK/haiku2/$1; n=$2
if [ $n = 1 ]; then cp $S/SPEC-1.md $d/SPEC.md; cp $H/task-1.md $d/TASK.md
else cp $H/task-n.md $d/TASK.md; cp $S/SPEC-$n.md $d/CHANGES.md; : > $d/SPEC.md
 i=1; while [ $i -lt $n ]; do cat $S/SPEC-$i.md >> $d/SPEC.md; echo >> $d/SPEC.md; i=$((i+1)); done; fi
