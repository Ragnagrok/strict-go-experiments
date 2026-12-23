# python3 power2.py: how often each end of EXPERIMENT-6.md comes, with the deviation seen in log.txt
import random, math
random.seed(6)
for sd in (.2, .245, .3):
    for t in (1, .9, .85, .75, .65):
        c = dict(half=0, pays=0, no=0)
        for _ in range(4000):
            x, y = ([math.log(t) + random.gauss(0, sd) - random.gauss(0, sd) for _ in range(12)] for _ in 'xy')
            if math.exp(sum(x) / 12) > .95: c['half'] += 1; continue
            d = [(i + j) / 2 for i, j in zip(x, y)]; c['pays' if math.exp(sum(d) / 12) <= .85 and sum(e < 0 for e in d) >= 9 else 'no'] += 1
        print(sd, t, {k: round(v / 4000, 2) for k, v in c.items()})
