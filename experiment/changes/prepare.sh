#!/bin/sh
# prepare.sh DIR ARM CHANGE BIN: what the agent of a session gets. It stops if DIR is there already.
set -e
here=$(cd "$(dirname "$0")" && pwd); d=$1; arm=$2; n=$3; bin=$4
mkdir "$d"; cp -r "$here/base/$arm/." "$d/"; cp -r "$here/docs" "$here/tests" "$d/"; cp "$here/skills/$arm/"* "$d/"; cp "$here/task.md" "$d/TASK.md"; cp "$here/asked/$n"-*.md "$d/CHANGE.md"
sed -i "s#$WORK/BIN/bin#$bin#" "$d/README.md"
export PATH="$bin:$PATH"; cd "$d"
case $arm in c) hago verify -o shop.bin > /dev/null;; *) go build -o shop.bin .;; esac
