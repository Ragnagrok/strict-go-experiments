# the table of part 2, from log.txt; and the same with the common start of Claude Code read from the cache in every first turn
import re,collections,itertools,statistics as st
R=collections.defaultdict(dict)
for l in open('log.txt'):
    c,n=l.split()[:2]; g=lambda p:int(re.search(p,l)[1])
    R[c][int(n)]=(g(r'cost (\d+)'),g(r'(\d+) turns'),g(r'(\d+) written'),int(l.split('|')[-1].split()[0]),int(l.split('|')[-1].split()[1]), '"by hand failed": 0' in l and re.search(r'"ok": (\d+), "of": \1\b',l) is not None)
COLD={'a1','a2','b1','b2','c1','c2','c3','c4'}
tot={}; adj={}
for c in sorted(R):
    v=R[c]; assert len(v)==5; tot[c]=sum(x[0] for x in v.values()); adj[c]=tot[c]-(13740*1.15 if c in COLD else 0)
    print(c,[round(v[i][0]/1000) for i in range(1,6)],round(tot[c]/1000),'turns',sum(x[1] for x in v.values()),'written',round(sum(x[2] for x in v.values())/1000),'end',v[5][3:5],'all right',all(x[5] for x in v.values()))
for name,t in(('as measured',tot),('same cache',adj)):
    m={k:st.mean(t[k+str(i)] for i in range(1,5)) for k in 'abc'}
    print(name,{k:round(x/1000) for k,x in m.items()},'B/A %.3f C/A %.3f C/B %.3f'%(m['b']/m['a'],m['c']/m['a'],m['c']/m['b']))
    for k in 'abc': print('  ',k,[round(t[k+str(i)]/m['a'],3) for i in range(1,5)],'sd %.0fk'%(st.stdev(t[k+str(i)] for i in range(1,5))/1000))
    for x,y in('ab','ac','bc'):
        X=[t[x+str(i)] for i in range(1,5)];Y=[t[y+str(i)] for i in range(1,5)];d=st.mean(Y)-st.mean(X);P=X+Y
        n=sum(1 for s in itertools.combinations(range(8),4) if abs(sum(P[i] for i in s)/4-(sum(P)-sum(P[i] for i in s))/4)>=abs(d)-1e-6)
        print('   permutations %s-%s: %d of 70'%(x,y,n))
for i in range(1,6): print(i,*[round(st.mean(R[k+str(j)][i][0] for j in range(1,5))/1000) for k in 'abc'])
for k in 'abc': print(k,'turns',st.mean(sum(x[1] for x in R[k+str(j)].values()) for j in range(1,5)),'written',round(st.mean(sum(x[2] for x in R[k+str(j)].values()) for j in range(1,5))/1000,1),'lines',st.mean(R[k+str(j)][5][3] for j in range(1,5)),'chars',st.mean(R[k+str(j)][5][4] for j in range(1,5)))
