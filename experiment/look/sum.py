# python3 sum.py LOG: the numbers of RESULTS.md and the row of EXPERIMENT-5.md that holds, from the log of after.sh
import json, sys, math, collections
from itertools import product
r = collections.defaultdict(dict)
for l in open(sys.argv[1]):
    f = [x.strip() for x in l.split('|')]; r[f[0][0]][f[1]] = (json.loads(f[2]), json.loads(f[3]), f[4])
def wrong(a): return sum(v[0].get('ok') != v[0].get('of') for v in r[a].values())
def ratio(x, y, k='seconds'):
    d = [math.log(r[x][n][1][k] / r[y][n][1][k]) for n in sorted(r[y]) if n in r[x]]; m = sum(d) / len(d)
    p = sum(sum(s * abs(e) for s, e in zip(q, d)) <= sum(d) + 1e-12 for q in product((1, -1), repeat=len(d))) / 2 ** len(d)
    return math.exp(m), sum(e < 0 for e in d), len(d), p
for k in ('seconds', 'think', 'write', 'tools', 'turns', 'before', 'until', 'out', 'cost', 'read', 'look'):
    print(f'{k:8}', *(f"{a} {sum(v[1][k] for v in r[a].values()) / len(r[a]):9.1f}" for a in 'anv'))
for n in sorted(r['a']): print(n, *(f"{a} {r[a][n][1]['seconds']:4} s, {r[a][n][0].get('ok')}/{r[a][n][0].get('of')}, look {r[a][n][1]['look']}" for a in 'anv' if n in r[a]))
print('wrong', {a: wrong(a) for a in 'anv'}, '| checks', collections.Counter(v[2] for a in r.values() for v in a.values()), '| models', {v[1]['model'] for a in r.values() for v in a.values()})
R = {p: ratio(*p) for p in ('va', 'na', 'vn')}
for p, (m, w, n, q) in R.items(): print(f'{p[0]}/{p[1]} time {m:.2f}, faster in {w} of {n}, p {q:.3f} | cost {ratio(*p, "cost")[0]:.2f}')
if all(len(r[a]) == 12 for a in 'anv'):
    pays = lambda p, x: R[p][0] <= x and R[p][1] >= 9
    if max(wrong('n'), wrong('v')) >= wrong('a') + 3: print('ROW: it harms')
    elif pays('va', .85) and pays('vn', .9): print('ROW: what is alive pays')
    elif pays('va', .85) or pays('na', .85): print('ROW: to look pays, and what is alive is not told apart')
    else: print('ROW: it does not pay')
