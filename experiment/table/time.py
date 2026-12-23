# python3 time.py RUN.jsonl...: how long an agent took and what it cost, from its transcript. The time is from what it was asked to
# its last word; what passes between an answer and the next thing that it is asked does not count. `think`, `write` and `tools`
# are parts of it: until a thinking block ends, until the rest of a message ends, and until the tools answer. Cost as in cost.py of Hago.
import json, sys
from datetime import datetime
K = ('input_tokens', 'cache_creation_input_tokens', 'cache_read_input_tokens', 'output_tokens')
def measure(path):
    r = dict(seconds=0, think=0, write=0, tools=0, turns=0, out=0, cost=0); use = {}; last = None; ended = set(); idle = False; final = 0
    for line in open(path):
        try: d = json.loads(line)
        except ValueError: continue
        if d.get('type') not in ('user', 'assistant') or 'timestamp' not in d: continue
        t = datetime.fromisoformat(d['timestamp'].replace('Z', '+00:00')).timestamp(); c = d['message']['content']
        blocks = [{'type': 'text'}] if isinstance(c, str) else c
        if last is None: last = t
        gap = max(0, t - last); last = max(t, last)
        if d['type'] == 'assistant':
            if d['message'].get('usage'): use[d['message']['id']] = [d['message']['usage'].get(k) or 0 for k in K]
            r['think' if blocks[0]['type'] == 'thinking' else 'write'] += gap; r['seconds'] += gap
            ended |= {b['id'] for b in blocks if b['type'] == 'tool_use' and b['name'] == 'SubagentHandback'}
            idle = d['message'].get('stop_reason') == 'end_turn'
        else:
            res = [b for b in blocks if b['type'] == 'tool_result']
            if res: r['tools'] += gap; r['seconds'] += gap; idle = any(b['tool_use_id'] in ended for b in res)
            elif not idle: r['tools'] += gap; r['seconds'] += gap
    for n, w, rd, o in use.values(): r['turns'] += 1; r['out'] += o; r['cost'] += 1.25 * (n + w) + .1 * rd + 5 * o
    return {k: round(v) for k, v in r.items()}
if __name__ == '__main__':
    for p in sys.argv[1:]: print(json.dumps(measure(p)))
