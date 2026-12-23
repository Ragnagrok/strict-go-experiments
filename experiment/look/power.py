# python3 power.py: how often each row of EXPERIMENT-5.md comes out, if the time of a session varies by itself with this deviation (of its logarithm)
import random, math
def once(tv, tn, sd):
    a, n, v = ([math.log(m) + random.gauss(0, sd) for _ in range(12)] for m in (1, tn, tv))
    def pays(x, y, most): d = [i - j for i, j in zip(x, y)]; return math.exp(sum(d) / 12) <= most and sum(e < 0 for e in d) >= 9
    va = pays(v, a, .85)
    return 'alive' if va and pays(v, n, .9) else 'look' if va or pays(n, a, .85) else 'no'
random.seed(5)
for sd in (.15, .2, .3):
    for tv, tn in ((1, 1), (.85, .85), (.75, .75), (.75, 1), (.65, .8), (.6, .6)):
        c = [once(tv, tn, sd) for _ in range(4000)]; print(f'deviation {sd}: V {tv} N {tn} ->', {k: round(c.count(k) / 4000, 2) for k in ('alive', 'look', 'no')})
