# python3 sum2.py LOG: the numbers of EXPERIMENT-6.md and the row that holds. The sessions are a01x, v01x, a01y, v01y...: way, change and half.
import json, sys, math, collections
r = collections.defaultdict(dict); E = collections.defaultdict(list)
for l in open(sys.argv[1]):
    f = [x.strip() for x in l.split('|')]; r[f[0][0]][f[0][1:]] = (json.loads(f[2]), json.loads(f[3]), f[4])
def wrong(a): return sum(v[0].get('ok') != v[0].get('of') for v in r[a].values())
for k in ('seconds', 'think', 'write', 'tools', 'turns', 'before', 'until', 'out', 'cost', 'read', 'look'):
    print(f'{k:8}', *(f"{a} {sum(v[1][k] for v in r[a].values()) / len(r[a]):9.1f}" for a in 'av'))
def ratio(k):
    D = []
    for n in sorted({s[:2] for s in r['a']}):
        m = [[math.log(v[1][k]) for s, v in r[a].items() if s[:2] == n] for a in 'va']; D.append(sum(m[0]) / len(m[0]) - sum(m[1]) / len(m[1]))
    return math.exp(sum(D) / len(D)), sum(d < 0 for d in D), len(D)
print('time', ratio('seconds'), 'cost', ratio('cost'), 'wrong', {a: wrong(a) for a in 'av'}, 'without look', [s for s, v in r['v'].items() if not v[1]['look']])
n = len(r['a']); m, w, _ = ratio('seconds')
if n == 12 == len(r['v']): print('HALF:', 'it ends' if m > .95 or wrong('v') >= wrong('a') + 3 else 'it goes on')
if n == 24 == len(r['v']): print('ROW:', 'it harms' if wrong('v') >= wrong('a') + 3 else 'to ask the program pays' if m <= .85 and w >= 9 else 'it does not pay')
