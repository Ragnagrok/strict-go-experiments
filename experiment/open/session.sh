#!/bin/sh
# session.sh DIR OUT TOOLS SOCKET PROMPT: Claude Code with the local model over DIR, in a container with no network.
# DIR is seen as itself and nothing else of this machine; TOOLS (hago, strict) read only. OUT gets the transcript.
set -e
d=$1; out=$2; tools=$3; sock=$4; prompt=$5; n=$(basename "$d")
mkdir "$out"
c='mkdir -p ~/.claude; echo "{\"hasCompletedOnboarding\":true}" > ~/.claude.json
socat TCP-LISTEN:8080,bind=127.0.0.1,fork,reuseaddr UNIX-CONNECT:/run/model/'$(basename "$sock")' &
sleep 1; cd "$DIR"; claude -p "$PROMPT" --model qwen4 --effort high --max-turns 150 --dangerously-skip-permissions --strict-mcp-config --output-format stream-json --verbose > /out/transcript.jsonl 2> /out/stderr.txt; echo $? > /out/exit'
start=$(date +%s)
timeout -k 30 7200 podman run --rm --init --name "s-$n" --network none --userns keep-id:uid=1000,gid=1000 --security-opt label=disable --cap-drop all --pids-limit 1000 --memory 8g \
  -v "$d:$d" -v "$out:/out" -v "$tools:/opt/bin:ro" -v "$(go env GOROOT):/opt/go:ro" -v "$(readlink -f "$HOME/.local/bin/claude"):/usr/local/bin/claude:ro" -v "$(dirname "$sock"):/run/model" \
  -e LANG=C.UTF-8 -e DIR="$d" -e PROMPT="$prompt" -e ANTHROPIC_BASE_URL=http://127.0.0.1:8080 -e ANTHROPIC_AUTH_TOKEN=local -e ANTHROPIC_MODEL=qwen4 -e ANTHROPIC_SMALL_FAST_MODEL=qwen4 \
  -e ANTHROPIC_DEFAULT_HAIKU_MODEL=qwen4 -e ANTHROPIC_DEFAULT_SONNET_MODEL=qwen4 -e ANTHROPIC_DEFAULT_OPUS_MODEL=qwen4 -e CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1 -e DISABLE_AUTOUPDATER=1 \
  -e API_TIMEOUT_MS=3600000 -e CLAUDE_CODE_ATTRIBUTION_HEADER=0 \
  localhost/agent-box:1 sh -c "$c" > "$out/podman.txt" 2>&1 || echo "container ended with $?" >> "$out/podman.txt"
echo $(( $(date +%s) - start )) > "$out/seconds"
