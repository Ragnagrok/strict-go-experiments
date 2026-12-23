#!/bin/sh
# Builds strict and runs the tests of its rules, and then recomputes from the logs the numbers of
# experiment/shortcuts, comparing them with experiment/shortcuts/expected.txt. The sessions of agents are
# not run again: what is checked is that the numbers follow from what they left.
set -e
cd "$(dirname "$0")"
if ! command -v go >/dev/null 2>&1; then echo "go not found: https://go.dev/dl" >&2; exit 1; fi
go build -o bin/strict .
go test $(go list ./... | grep -v /experiment/)
out=$(mktemp)
python3 experiment/shortcuts/article.py > "$out"
if diff -u experiment/shortcuts/expected.txt "$out"; then
  echo "ok: the numbers of experiment/shortcuts follow from the logs"
else
  echo "the numbers changed" >&2; exit 1
fi
