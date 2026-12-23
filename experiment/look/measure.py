# python3 measure.py RUN.jsonl...: what time.py of ../table says of a session, and: `before`, the turns until it first changes a file of the program; `until`, the seconds until
# then; `look`, the times that it ran look; `read`, thousands of characters that the tools answered; `model`.
import json, sys, re, os
from datetime import datetime
import importlib.util as u
s = u.spec_from_file_location('tm', os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'table', 'time.py')); tm = u.module_from_spec(s); s.loader.exec_module(tm)
CHANGE = re.compile(r"\.write\(|write_text|sed -i|cat\s*>+\s*\S+\.go|tee \S+\.go|git apply|gofmt -w")
def measure(path):
    r = tm.measure(path); ids = []; first = None; start = None; look = 0; read = 0; model = ''
    for line in open(path):
        try: d = json.loads(line)
        except ValueError: continue
        if d.get('type') not in ('user', 'assistant') or 'timestamp' not in d: continue
        t = datetime.fromisoformat(d['timestamp'].replace('Z', '+00:00')).timestamp(); start = start or t; c = d['message']['content']
        if isinstance(c, str): continue
        if d['type'] == 'assistant':
            model = d['message'].get('model', model) if 'claude' in d['message'].get('model', '') else model
            if d['message']['id'] not in ids: ids.append(d['message']['id'])
        for b in c:
            if b['type'] == 'tool_use':
                x = b['input'].get('command', ''); look += len(re.findall(r'\.tool/look\b', x))
                if first is None and (b['name'] in ('Edit', 'Write') or CHANGE.search(x)): first = (len(ids) - 1, t - start)
            elif b['type'] == 'tool_result': read += len(b['content']) if isinstance(b['content'], str) else sum(len(y.get('text', '')) for y in b['content'])
    r['before'], r['until'] = (first[0], round(first[1])) if first else (len(ids), r['seconds'])
    r.update(look=look, read=round(read / 1000), model=model.replace('claude-', '')); return r
if __name__ == '__main__':
    for p in sys.argv[1:]: print(json.dumps(measure(p)))
