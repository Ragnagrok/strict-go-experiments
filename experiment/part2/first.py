# the first turn of each run: what it read from the cache and what it wrote to it
import json,glob,re,os
T=os.environ['TASKS'] + '/'  # the directory where Claude Code keeps the output of background agents
rows=[]
for p in filter(os.path.exists, glob.glob(T+"a*.output")):
    first=None; chain=None; t0=None
    for l in open(p):
        try: e=json.loads(l)
        except ValueError: continue
        m=e.get('message') or {}
        if chain is None and e.get('type')=='user':
            s=json.dumps(m.get('content')); r=re.search(r'pilot/([abc]\d)\b',s); chain=r and r[1]; t0=e.get('timestamp')
        if e.get('type')=='assistant' and m.get('usage'): first=m['usage']; break
    if chain and first: rows.append((t0,chain,first.get('input_tokens'),first.get('cache_creation_input_tokens'),first.get('cache_read_input_tokens')))
for r in sorted(rows): print(*r)
