#!/bin/sh
# serve.sh [more flags of llama-server]: Qwen4-35B-A3B at http://127.0.0.1:8080 (web page, OpenAI and Anthropic APIs)
L=$(dirname "$(find $LLM_DIR/llama.cpp-b13637 -name llama-server | head -1)")
export LD_LIBRARY_PATH="$L:$(dirname "$(find $LLM_DIR/llama.cpp-b13637 -name 'libcudart.so*' | head -1)")"
exec "$L/llama-server" -m $LLM_DIR/models/qwen4-35b-a3b/Qwen4-35B-A3B-UD-IQ4_NL-00001-of-00002.gguf --alias qwen4 \
  --host 127.0.0.1 --port 8080 -c "${CTX:-196608}" -np 1 -cms 1024 ${NCMOE:+-ngl 99 -ncmoe $NCMOE} -fa on --jinja --temp 1.0 --top-p 0.95 --top-k 20 --min-p 0 "$@"
