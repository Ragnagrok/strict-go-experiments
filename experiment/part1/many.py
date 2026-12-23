# python3 many.py DIR: the scripts at the same time, against ref.py
import collections, os, random, subprocess, sys, tempfile
sys.path.insert(0, os.path.dirname(__file__))
import judge as J
from ref import run
exe = os.path.join(os.path.abspath(sys.argv[1]), 'run')
ok = 0
N = 15
for seed in range(N):
    with tempfile.TemporaryDirectory() as d:
        names, texts = [], {}
        for i in range(random.Random(seed).randint(1, 12)):
            n = f's{i}.txt'; names.append(n)
            if random.Random(seed * 100 + i).random() < .1: continue
            texts[n] = J.rnd(5, seed * 100 + i); open(os.path.join(d, n), 'w').write(texts[n])
        out, tally, C, E = [], collections.Counter(), 0, 0
        for n in names:
            if n not in texts: out.append(f'{n}: cannot be read'); continue
            c = sum(1 for l in texts[n].split('\n') if l.strip(' ') and l.strip(' ')[0] != '#')
            errs = [l[7:] for l in run(5, texts[n]) if l.startswith('error: ')]
            out.append(f'{n}: {c} commands, {len(errs)} errors'); tally.update(errs); C += c; E += len(errs)
        out += [f'{k} {t}' for t, k in sorted(tally.items(), key=lambda x: (-x[1], x[0]))] + [f'total {C} commands, {E} errors']
        got = subprocess.run([exe] + names, cwd=d, capture_output=True, text=True, timeout=30).stdout
        if got == '\n'.join(out) + '\n': ok += 1
        elif '-v' in sys.argv: print(seed, *[(a, b) for a, b in zip(out, got.split('\n')) if a != b][:3])
print({'ok': ok, 'of': N})
