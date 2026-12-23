# what each turn of a run did: tokens written, and the start of its commands and the errors that came back
import json,sys,re
for path in sys.argv[1:]:
    seen={}; 
    for l in open(path):
        try: e=json.loads(l)
        except ValueError: continue
        m=e.get('message') or {}; c=m.get('content')
        if e.get('type')=='assistant':
            out=(m.get('usage') or {}).get('output_tokens')
            for b in c if isinstance(c,list) else []:
                if b.get('type')=='tool_use': print(f"T {out} {b['name']}: {str(b['input'].get('description') or b['input'].get('file_path') or '')[:90]}")
        elif isinstance(c,list):
            for b in c:
                if b.get('type')=='tool_result':
                    t=b.get('content'); t=t if isinstance(t,str) else ' '.join(x.get('text','') for x in t or [] if isinstance(x,dict))
                    r=re.findall(r'\S+\.go:\d+:\d+: .{0,110}|--- FAIL.{0,60}|panic: .{0,60}',t)
                    if r and len(t)<6000: print('   <-',*r[:5],sep='\n      ')
