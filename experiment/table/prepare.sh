#!/bin/sh
# prepare.sh W CHAIN SESSION: what the agent of a session gets in W/CHAIN. Chains a* are Go, t* are Go with its table.
W=$1; d=$W/$2; n=$3; X=$(dirname "$(dirname "$(realpath "$0")")"); L=$X/../../hago/bench/agents/long
if [ "$n" = 1 ]; then
  mkdir -p "$d"; cp -r "$X/pilot/base/." "$d"
  case $2 in a*) cp "$X/pilot/a/"*.md "$d";; t*) cp "$X/table/t/"*.md "$d"; mkdir -p "$d/.tool"; cp "$W/table" "$d/.tool/table";; esac
  cp "$X/haiku/spec/SPEC-1.md" "$d/SPEC.md"; cp "$L/task-1.md" "$d/TASK.md"
else
  cp "$L/task-n.md" "$d/TASK.md"; cp "$X/haiku/spec/SPEC-$n.md" "$d/CHANGES.md"; : > "$d/SPEC.md"
  i=1; while [ $i -lt "$n" ]; do cat "$X/haiku/spec/SPEC-$i.md" >> "$d/SPEC.md"; echo >> "$d/SPEC.md"; i=$((i+1)); done
fi
