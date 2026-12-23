# python3 sum.py LOG: the numbers of RESULTS.md, from the log of after.sh
import json, sys, collections
r = collections.defaultdict(dict)
for l in open(sys.argv[1]):
    f = [x.strip() for x in l.split('|')]; c, s = f[0].split(); r[c][int(s)] = (json.loads(f[1]), json.loads(f[2]), f[4])
for k in ('seconds', 'think', 'write', 'tools', 'out', 'cost', 'turns'):
    m = {c: sum(v[1][k] for v in r[c].values()) for c in r}; a = (m['a1'] + m['a2']) / 2; t = (m['t1'] + m['t2']) / 2
    print(k, m, f'T/A {t / a:.3f}')
for s in range(1, 6): print(s, *(f"{c} {r[c][s][1]['seconds']}" for c in sorted(r)), f"T/A {sum(r[c][s][1]['seconds'] for c in ('t1','t2')) / sum(r[c][s][1]['seconds'] for c in ('a1','a2')):.2f}")
print('wrong', sum(v[0]['ok'] != v[0]['of'] for c in r.values() for v in c.values()), 'of', sum(map(len, r.values())), '| size at the end', {c: r[c][5][2] for c in sorted(r)})
