# python3 article.py: the numbers of the article "Tres atajos que no acortan nada", from the logs of
# ../parallel, ../table and ../haiku, and from sessions.txt (times and dollars of the sessions of Go of
# ../pilot, ../part2 and ../haiku, from their transcripts, which are not in the repository).
import json, re, collections, statistics as st, pathlib
H = pathlib.Path(__file__).resolve().parent.parent

print('== Several agents at once (../parallel/log.txt)')
runs = collections.defaultdict(list)
for l in open(H / 'parallel/log.txt'):
    if not l.startswith(' '): name = l.split()[0]
    else: runs[name].append(json.loads(l.split(None, 1)[1]))
s = [r[0] for k, r in runs.items() if k[0] == 's']
S_sec, S_cost = st.mean(x['seconds'] for x in s), st.mean(x['cost'] for x in s)
print(f'S: {S_sec:.0f} s, cost {S_cost / 1000:.0f}k, thinking {st.mean(x["think"] for x in s):.0f} s')
for k in sorted(runs):
    if k[0] == 's': continue
    lead, parts = runs[k][0], runs[k][1:]
    print(f'{k}: plan and join {lead["seconds"]} s (thinking {lead["think"]}), parts {[p["seconds"] for p in parts]} s, '
          f'cost of a part {min(p["cost"] for p in parts) / 1000:.0f}k to {max(p["cost"] for p in parts) / 1000:.0f}k, '
          f'all {sum(r["cost"] for r in runs[k]) / S_cost:.1f} times S')

print('== A table of commands (../table/log.txt)')
r = collections.defaultdict(dict)
for l in open(H / 'table/log.txt'):
    f = [x.strip() for x in l.split('|')]; c, n = f[0].split(); r[c][int(n)] = (json.loads(f[2]), f[4])
tot = lambda c, k: sum(v[0][k] for v in r[c].values())
for k in ('seconds', 'out', 'cost', 'think'):
    a = (tot('a1', k) + tot('a2', k)) / 2; t = (tot('t1', k) + tot('t2', k)) / 2
    print(f'{k}: T over A {t / a:.2f}')
size = lambda c: tuple(map(int, r[c][5][1].split()))
print('lines at the end, A', [size(c)[0] for c in ('a1', 'a2')], 'T', [size(c)[0] for c in ('t1', 't2')])

print('== A cheaper model, the sessions of Go (sessions.txt)')
g = collections.defaultdict(list)
for l in open(H / 'shortcuts/sessions.txt'):
    if l.startswith('#'): continue
    x = l.split()
    if x[4] == 'go': g['haiku' if 'haiku' in x[3] else 'opus'].append(x)
m = {}
for model, xs in sorted(g.items()):
    m[model] = dict(sessions=len(xs), seconds=st.mean(int(x[5]) for x in xs), output=st.mean(int(x[9]) for x in xs),
                    cost=st.mean(int(x[10]) for x in xs), usd=st.mean(float(x[11]) for x in xs))
    print(model, {k: round(v, 3) for k, v in m[model].items()})
h, o = m['haiku'], m['opus']
print(f'Haiku over Opus: seconds {h["seconds"] / o["seconds"]:.1f}, output {h["output"] / o["output"]:.1f}, '
      f'cost {h["cost"] / o["cost"]:.1f}, dollars {h["usd"] / o["usd"]:.2f} (Opus is {o["usd"] / h["usd"]:.1f} times Haiku)')
