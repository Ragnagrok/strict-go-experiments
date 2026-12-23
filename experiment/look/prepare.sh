#!/bin/sh
# prepare.sh DIR ARM CHANGE BIN PORT: what the agent of a session gets. ARM is a (Go), n (with look) or v (with look and real calls). It stops if DIR is there already.
set -e
here=$(cd "$(dirname "$0")" && pwd); c=$here/../changes; d=$1; arm=$2; n=$3
mkdir "$d"; cp -r "$c/base/a/." "$c/docs" "$c/tests" "$d/"; cp "$c/skills/a/"* "$d/"; cp "$c/task.md" "$d/TASK.md"; cp "$c/asked/$n"-*.md "$d/CHANGE.md"
case $arm in
a) ;;
n) cp "$here/n/"* "$d/"; mkdir "$d/.tool"; (cd "$here/tool" && go build -ldflags '-X main.values=no' -o "$d/.tool/look" .);;
v) cp "$here/v/"* "$d/"; mkdir "$d/.tool"; (cd "$here/tool" && go build -o "$d/.tool/look" .);;
*) echo "no arm $arm" >&2; exit 1;;
esac
sed -i "s#$WORK/BIN/bin#$4#" "$d/README.md"
mkdir "$d/.tmp"; sed "s/PORT/$5/" "$here/task-place.md" >> "$d/TASK.md"; [ $arm = a ] || cat "$here/task-look.md" >> "$d/TASK.md"
cd "$d"; go build -o shop.bin .
