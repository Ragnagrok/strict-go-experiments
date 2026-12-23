#!/bin/sh
# prepare.sh plan|one W/NAME [m|f], and prepare.sh parts W/NAME m|f after the plan, and prepare.sh join W/NAME after the parts
X=$(dirname "$(dirname "$(realpath "$0")")"); H=$X/parallel; d=$2
style() { python3 - "$1" "$2" "$3" "$4" <<'P'
import sys
task, how, number, to = sys.argv[1:]
s = open(task).read(); st = open(how).read().strip() if how != '-' else ''
open(to, 'w').write(s.replace('STYLE', st).replace('NUMBER', number))
P
}
case $1 in
one|plan)
  mkdir -p "$d"; cp -r "$X/pilot/base/." "$d"; cp "$X/pilot/a/"*.md "$d"; : > "$d/SPEC.md"
  for i in 1 2 3 4 5; do cat "$X/haiku/spec/SPEC-$i.md" >> "$d/SPEC.md"; echo >> "$d/SPEC.md"; done
  if [ "$1" = one ]; then cp "$H/task-one.md" "$d/TASK.md"; else style "$H/task-plan.md" "$H/style-$3.md" 0 "$d/TASK.md"; fi;;
parts)
  cp -r "$d" "$d-plan"
  for i in 1 2 3 4; do cp -r "$d" "$d-$i"; style "$H/task-part.md" "$H/style-$3.md" $i "$d-$i/TASK.md"; done;;
join)  # what each part changed or added, and nothing else; two that touch the same file are told
  for i in 1 2 3 4; do (cd "$d-$i/shop" && for f in *.go; do
    cmp -s "$f" "$d-plan/shop/$f" && continue
    cmp -s "$d/shop/$f" "$d-plan/shop/$f" || [ ! -e "$d/shop/$f" ] || echo "part $i also changed $f"
    cp "$f" "$d/shop/$f"; echo "$i $f"; done); done
  (cd "$d" && go vet ./... && go test ./... 2>&1 | tail -30);;
esac
