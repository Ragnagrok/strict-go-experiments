import re,collections,statistics as st
R=collections.defaultdict(dict)
for l in open('log.txt'):
    c,n=l.split()[:2]; g=lambda p:int(re.search(p,l)[1]); f=l.split('|')
    R[c][int(n)]=(g(r'cost (\d+)'),g(r'(\d+) turns'),g(r'(\d+) written'),re.search(r'"ok": (\d+), "of": \1\b',l) is not None,f[3].strip(),f[4].split())
tot={c:sum(x[0] for x in v.values()) for c,v in R.items()}
for c in sorted(R): v=R[c]; assert len(v)==5; print(c,[round(v[i][0]/1000) for i in range(1,6)],round(tot[c]/1000),'turns',sum(x[1] for x in v.values()),'written',round(sum(x[2] for x in v.values())/1000),'wrong',sum(not x[3] for x in v.values()),{x[4] for x in v.values()},v[5][5])
m={k:(tot[k+'1']+tot[k+'2'])/2 for k in 'abc'}; print({k:round(x/1000) for k,x in m.items()},{k:round(x/m['a'],3) for k,x in m.items()})
for i in range(1,6): print(i,[round((R[k+'1'][i][0]+R[k+'2'][i][0])/2000) for k in 'abc'])
