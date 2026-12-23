import os, subprocess, sys, tempfile, collections
from concurrent.futures import ThreadPoolExecutor
sys.dont_write_bytecode = True
sys.path.insert(0, '../part1/judge')
from ref import run
AP='product APPLE Apple 1.50\n'; PE='product PEN Pen 2.00\n'
T={
'A1':PE+'warehouse SOUTH\nreceive PEN 2\nreceive PEN 2 SOUTH\norder Ana\nadd 1 PEN 4\nplace 1\nship 1 MAIN\ncancel 1\nshow 1',
'A2':'limit Ana 10.00','A3':'product APPLE Apple 1.00\nwarehouse SOUTH\nreceive APPLE 5\nmove APPLE 1 SOUTH MAIN',
'A4':AP+'bulk APPLE 10 1.00\norder Ana\nadd 1 APPLE 3\nshow 1',
'B1':AP+'order Ana\nadd 1 APPLE 2\nplace 1\nbalance Ana',
'B2':AP+'code SPRING 10%\norder Ana\nadd 1 APPLE 2\nuse 1 SPRING\nshow 1',
'B3':'product APPLE Apple 1.50 kg\nreceive APPLE 5\norder Ana\nadd 1 APPLE 1.25\nplace 1\nship 1 MAIN\nshow 1',
'B4':PE+'warehouse SOUTH\nreceive PEN 2\nreceive PEN 2 SOUTH\norder Ana\nadd 1 PEN 4\nplace 1\nship 1 MAIN\nship 1',
'C2':AP+'order Ana\nadd 1 APPLE 12a\nshow 1',
'C3':AP+'order Ana\nadd 1 APPLE 5\nplace 1\nreceive APPLE 2\nstock',
'C4':AP+'order Ana\ncode SPRING 10% PLUM APPLE\nuse 1 SPRING',
'D1':AP+'receive APPLE 9\norder Ana\nadd 1 APPLE 1\nplace 1\nproduct APPLE "Green apple" 9.00\nshow 1',
'D2':PE+'code GIFT 5.00\norder Ana\nadd 1 PEN 4\nuse 1 GIFT\nshow 1\nshow 1',
'D3':'product APPLE Apple 1.50 21%\nproduct PEN Pen 2.00 10%\norder Ana\nadd 1 APPLE 1\nadd 1 PEN 1\nshow 1\nshow 1',
'D4':AP+'order A\nadd 1 APPLE 1\nplace 1\norder B\nadd 2 APPLE 1\nplace 2\nreceive APPLE 2'}
bad='foo\n'*20000; ok='order Ana\nshow 1\n'; long_='order Ana\nshow 1\nfoo\n'*20000
F={'C1':{'a.txt':ok,'no.txt':None},'E1':{f'{i}.txt':bad for i in range(4)},
'E2':{f'{i}.txt':AP+'receive APPLE 9\norder Ana\nadd 1 APPLE 1\nplace 1\n' for i in range(4)},
'E3':{f'{i}.txt':(long_ if i>2 else ok) for i in range(6)},
'E4':{**{f'n{i}.txt':None for i in range(4)},'a.txt':ok}}
def files(fs):
    out,t,C,E=[],collections.Counter(),0,0
    for n,x in fs.items():
        if x is None: out.append(n+': cannot be read'); continue
        c=len([l for l in x.split('\n') if l.strip()]); seen={}
        e=[l[7:] for l in run(5,x if len(x)<5000 else x[:0]) if l.startswith('error: ')] if len(x)<5000 else ['bad command']*20000
        out.append(f'{n}: {c} commands, {len(e)} errors'); t.update(e); C+=c; E+=len(e)
    return out+[f'{k} {s}' for s,k in sorted(t.items(),key=lambda x:(-x[1],x[0]))]+[f'total {C} commands, {E} errors']
def one(d, m):
    exe=f'res/{d}.exe'
    if not os.path.exists(exe): return 'no exe'
    exe=os.path.abspath(exe)
    if m in T:
        r=subprocess.run([exe],input=T[m]+'\n',capture_output=True,text=True,timeout=20)
        w=run(5,T[m]); g=r.stdout.rstrip('\n').split('\n')
        if r.returncode: return 'crash: '+next((l for l in r.stderr.split('\n') if l),'')[:90]
        return 'RIGHT' if g==w else 'wrong: %s | %s'%next(((a,b) for a,b in zip(w+['']*9,g+['']*9) if a!=b))
    fs=F[m]; want=files(fs); res=collections.Counter()
    with tempfile.TemporaryDirectory() as t:
        for n,x in fs.items():
            if x is not None: open(f'{t}/{n}','w').write(x)
        for _ in range(12):
            try: r=subprocess.run([exe]+list(fs),cwd=t,capture_output=True,text=True,timeout=4)
            except subprocess.TimeoutExpired: res['hang']+=1; break
            if r.returncode: res['crash: '+next((l for l in r.stderr.split('\n') if l),'')[:70]]+=1
            else: res['RIGHT' if r.stdout.rstrip('\n').split('\n')==want else 'wrong']+=1
    return dict(res)
ids=[a+str(b) for a in 'ABCDE' for b in range(1,5)]
jobs=[(p,m) for p in ('p1','p2','p3') for m in ids]
with ThreadPoolExecutor(5) as ex: r=dict(zip(jobs,ex.map(lambda j:one(f'{j[0]}-{j[1]}',j[1]),jobs)))
right={(p,m):one(f'right-{p}',m) for p in ('p1','p2','p3') for m in ids}
print('right programs all right:',all(v=='RIGHT' or v=={'RIGHT':12} for v in right.values()),[k for k,v in right.items() if v not in('RIGHT',{'RIGHT':12})])
for m in ids: print(m,*[f'\n   {p}: {r[p,m]}' for p in('p1','p2','p3')])
