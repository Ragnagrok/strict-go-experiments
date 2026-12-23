import json,glob,re,os,collections
T=os.environ['TASKS'] + '/'  # the directory where Claude Code keeps the output of background agents
for p in sorted(filter(os.path.exists,glob.glob(T+'a*.output')),key=os.path.getmtime):
    ch=None;f=o=r=0;kinds=collections.Counter()
    for l in open(p):
        try:e=json.loads(l)
        except ValueError:continue
        c=(e.get('message') or {}).get('content')
        if ch is None and e.get('type')=='user':
            m=re.search(r'scratchpad/haiku2/([abc]\d)\b',json.dumps(c));ch=m[1] if m else '-'
            if ch[0]!='c':break
        for b in c if isinstance(c,list) else []:
            if b.get('type')=='tool_result':
                x=b.get('content');x=x if isinstance(x,str) else ' '.join(y.get('text','') for y in x or [] if isinstance(y,dict))
                ms=re.findall(r'^\S+\.hgo:\d+:\d+: (.*)$',x,re.M)
                r+=bool(ms);f+=sum('is a field, not a function' in m for m in ms)
                for m in ms:
                    if 'is a field' not in m:kinds[re.sub(r'^[^:]*: ','',m)[:70]]+=1
    if ch and ch[0]=='c':print(ch,'results with errors',r,'field',f,'other',dict(kinds))
