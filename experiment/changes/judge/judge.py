# python3 judge.py DIR [CHANGE [SHOW]]: tries DIR/run with what its author has not seen, against ref.py, or
# against it with one of the twelve changes
import collections, http.client, json, os, random, resource, socket, subprocess, sys, tempfile, threading, time
from concurrent.futures import ThreadPoolExecutor
import ref
from scripts import H
from changes import Change

CH = Change(0)
def use(n, forget=''):
    global CH
    CH = Change(n, forget)

exe = lambda d: os.path.join(os.path.abspath(d), 'run')

def differ(want, got):
    if want == got: return None
    i = next((i for i, (x, y) in enumerate(zip(want, got)) if x != y), min(len(want), len(got)))
    return f'line {i + 1}: wants {want[i:i + 1]}, says {got[i:i + 1]}'

def lines(text): return text.split('\n')[:-1] if text.endswith('\n') else text.split('\n') if text else []

def script(d, text):
    p = subprocess.run([exe(d)], input=text + '\n', capture_output=True, text=True, timeout=30)
    if p.returncode: return f'status {p.returncode}: {p.stderr[:200]}'
    return differ(CH.run(text), lines(p.stdout))

def tally(texts):  # commands, and the errors that they answer
    c, errs = 0, collections.Counter()
    for t in texts:
        c += sum(1 for l in t.split('\n') if l.strip(' ') and l.strip(' ')[0] != '#')
        errs.update(l[7:] for l in CH.run(t) if l.startswith('error: '))
    return c, errs
def said(errs): return [f'{k} {t}' for t, k in sorted(errs.items(), key=lambda x: (-x[1], x[0]))]

def batch(d, seed):
    with tempfile.TemporaryDirectory() as t:
        R = random.Random(seed); names, out, texts = [], [], []
        for i in range(R.randint(1, 12)):
            n = f's{i}.txt'; names.append(n)
            if R.random() < .1: out.append(f'{n}: cannot be read'); continue
            x = CH.rnd(seed * 100 + i); texts.append(x); open(os.path.join(t, n), 'w').write(x)
            c, e = tally([x]); out.append(f'{n}: {c} commands, {sum(e.values())} errors')
        c, e = tally(texts)
        got = subprocess.run([exe(d)] + names, cwd=t, capture_output=True, text=True, timeout=30).stdout
        return differ(out + said(e) + [f'total {c} commands, {sum(e.values())} errors'], lines(got))

class Wrong(Exception): pass
def same(want, got, what):
    x = differ(want, got)
    if x: raise Wrong(f'{what}: {x}')

PORTS, LOCK = random.Random(os.getpid()), threading.Lock()
def port():  # one that nobody uses, below those that the system gives to clients
    with LOCK:
        while True:
            p = PORTS.randint(10000, 32000)
            with socket.socket() as s:
                try: s.bind(('127.0.0.1', p)); return p
                except OSError: pass

class Server:
    def __init__(self, d, file=None, limit=None):
        self.port = port()
        cap = (lambda: resource.setrlimit(resource.RLIMIT_FSIZE, (limit, limit))) if limit else None
        self.p = subprocess.Popen([exe(d), 'serve', str(self.port)] + ([file] if file else []), stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, preexec_fn=cap)
        t = threading.Timer(10, self.p.kill); t.start(); self.first = self.p.stdout.readline(); t.cancel()
    def __enter__(self):
        if self.first != 'ready\n': self.__exit__(); raise Wrong(f'does not start: {self.first!r}')
        return self
    def __exit__(self, *_):
        self.p.kill(); self.p.communicate()
    def ask(self, method, path, body=None, timeout=15):
        c = http.client.HTTPConnection('127.0.0.1', self.port, timeout=timeout)
        try:
            c.request(method, path, body.encode() if body is not None else None); r = c.getresponse()
            return r.status, lines(r.read().decode())
        except (OSError, http.client.HTTPException) as e: raise Wrong(f'{method} {path}: {type(e).__name__} {e}')
        finally: c.close()
    def run(self, text):
        s, out = self.ask('POST', '/run', text)
        if s != 200: raise Wrong(f'POST /run: status {s}')
        return out

GETS = [('/stock', 'stock'), ('/orders', 'orders'), ('/orders/placed', 'orders placed'), ('/orders/waiting', 'orders waiting'), ('/customers', 'customers'), ('/purchases', 'purchases'),
        ('/order/1', 'show 1'), ('/order/2', 'show 2'), ('/order/99', 'show 99'), ('/history/APPLE', 'history APPLE'), ('/history/PEN', 'history PEN'), ('/history/NONE', 'history NONE'),
        ('/balance/Ana', 'balance Ana'), ('/balance/Bo%20Li', 'balance "Bo Li"'), ('/balance/Nobody', 'balance Nobody'), ('/orders/foo', 'orders foo'), ('/report/foo', 'report foo')] + [(f'/report/{r}', f'report {r}') for r in ref.REPORTS]

def looks(s, shop, what):
    for path, cmd in GETS + ([('/orders/held', 'orders held')] if CH.n == 4 else []):
        shop.out = []; shop.line(cmd); st, got = s.ask('GET', path)
        same(shop.out, got, f'{what}, GET {path}')
        want = 400 if shop.out[:1] and shop.out[0].startswith('error: ') else 200
        if st != want: raise Wrong(f'{what}, GET {path}: status {st}, wants {want}')

def feed(shop, text):
    shop.out = []
    for l in text.split('\n'): shop.line(l)
    return shop.out

def kept(text):  # the lines of a script that go to the journal
    w = CH.world(); return [l for l in text.split('\n') if w.keeps(l)]

def paths(d, seed):
    with Server(d) as s:
        shop = CH.make(); t = CH.rnd(seed); same(feed(shop, t), s.run(t), 'POST /run')
        looks(s, shop, 'after a script')
        for m, p in (('GET', '/'), ('GET', '/foo'), ('POST', '/stock'), ('GET', '/run'), ('GET', '/order'), ('GET', '/order/1/foo'), ('PUT', '/run')):
            st, got = s.ask(m, p, '' if m != 'GET' else None)
            if st != 404 or got != ['not found']: raise Wrong(f'{m} {p}: {st} {got[:1]}')

def clients(d, seed, n=8):  # many at once; the journal says in what order, and then each answer has to be that of ref
    R = random.Random(seed)
    with tempfile.TemporaryDirectory() as t:
        f = os.path.join(t, 'journal'); jobs, answers, tried = [], {}, []
        for c in range(n):
            ls = CH.rnd(seed * 50 + c).split('\n'); mine = []; own = CH.n == 7 and c % 2  # these come from their own page
            while ls:
                k = R.randint(1, 14); m = (c, len(mine)); mark = f'order K{c}' if own else f'supplier C{c}-{len(mine)}'
                mine.append((m, f'/run/K{c}' if own else '/run', '\n'.join([mark] + ls[:k]))); ls = ls[k:]
            jobs.append(mine)
        with Server(d, f) as s:
            stop = threading.Event()
            def work(mine):
                for m, path, text in mine:
                    st, answers[m] = s.ask('POST', path, text)
                    if st != 200: raise Wrong(f'POST {path}: status {st}')
            def look():
                while not stop.is_set():
                    a = s.run('stock\norders\nstock\norders')
                    if a[:len(a) // 2] != a[len(a) // 2:]: raise Wrong('a request saw the shop change in the middle')
                    s.ask('GET', '/report/value'); s.ask('GET', '/stats')
            def attempts():
                q = random.Random(seed + 7)
                while not stop.is_set():
                    ls = CH.rnd(seed * 50 + q.randint(0, 9)).split('\n'); k = q.randint(1, len(ls) - 9)
                    text = '\n'.join(['orders', 'stock', 'supplier TRIED'] + ls[k:k + 9]); st, got = s.ask('POST', '/try', text)
                    if st != 200: raise Wrong(f'POST /try: status {st}')
                    if len(tried) < 12: tried.append((text, got))
            with ThreadPoolExecutor(n + 4) as X:
                ls = [X.submit(look) for _ in range(2)] + ([X.submit(attempts) for _ in range(2)] if CH.n == 8 else [])
                ws = [X.submit(work, m) for m in jobs]
                try:
                    for w in ws: w.result()
                finally: stop.set()
                for l in ls: l.result()
            text = {m: (p, x) for mine in jobs for m, p, x in mine}; j = lines(open(f).read()); order, seen = [], collections.Counter()
            for l in j:
                w = l.split(' ')
                if l.startswith('supplier C') and '-' in w[1]: m = tuple(int(x) for x in w[1][1:].split('-'))
                elif l.startswith('order K') and w[1][1:].isdigit(): m = (int(w[1][1:]), seen[w[1]]); seen[w[1]] += 1
                else: continue
                order.append(m)
            if sorted(order) != sorted(text): raise Wrong(f'the journal has {len(order)} of {len(text)} requests')
            for c in range(n):
                if [m[1] for m in order if m[0] == c] != sorted(m[1] for m in order if m[0] == c): raise Wrong('a client was answered out of order')
            w = CH.world(); left = list(tried)
            def past():  # what was tried has to be what it would have been at some moment
                now = w.ask('POST', '/try', 'orders\nstock')[1] if left else None
                for x in left[:]:
                    if x[1][:len(now)] == now and w.ask('POST', '/try', x[0])[1] == x[1]: left.remove(x)
            past()
            for m in order: same(w.ask('POST', *text[m])[1], answers[m], f'request {m}'); past()
            if left: raise Wrong(f'{len(left)} of what was tried is not what it would have been at any moment: {left[0][1][:3]}')
            same(w.journal, j, 'journal'); looks(s, w.shop, 'after them all')
        with Server(d, f) as s:
            looks(s, w.shop, 'started again'); same(['requests 0', 'commands 0', 'errors 0'], s.ask('GET', '/stats')[1], 'stats, started again')

def example(d, steps):  # those of who asked for the change
    with tempfile.TemporaryDirectory() as t:
        f = os.path.join(t, 'journal'); w = CH.world(); s = None
        try:
            for m, p, cmds, want in steps:
                text = '\n'.join(cmds)
                if m == 'STDIN':
                    x = script(d, text)
                    if x: raise Wrong(x)
                    continue
                if m == 'RESTART' or s is None:
                    if s: s.__exit__()
                    s = Server(d, f); s.__enter__()
                if m != 'RESTART': same(want, s.ask(m, p, text if m == 'POST' else None)[1], f'{m} {p}')
        finally:
            if s: s.__exit__()

def pages(d, seed):  # change 7: one after another, from several pages; what each answers, the stats, and all again
    R = random.Random(seed)
    with tempfile.TemporaryDirectory() as t:
        f = os.path.join(t, 'journal'); w = CH.world(); ls = CH.rnd(seed + 300).split('\n')
        with Server(d, f) as s:
            while ls:
                k = R.randint(1, 10); p = R.choice(['/run', '/run/Ana', '/run/Bo%20Li', '/run/Cy']); x = '\n'.join(ls[:k]); ls = ls[k:]
                same(w.ask('POST', p, x)[1], s.ask('POST', p, x)[1], f'POST {p}')
            same(w.ask('GET', '/stats')[1], s.ask('GET', '/stats')[1], 'stats'); looks(s, w.shop, 'after the pages')
        w.start()
        with Server(d, f) as s: looks(s, w.shop, 'started again after the pages')

def trials(d, seed):  # change 8: one after another, some of them only to try
    R = random.Random(seed)
    with tempfile.TemporaryDirectory() as t:
        f = os.path.join(t, 'journal'); w = CH.world(); ls = CH.rnd(seed + 400).split('\n')
        with Server(d, f) as s:
            while ls:
                k = R.randint(1, 10); x = '\n'.join(ls[:k])
                if R.random() < .5: same(w.ask('POST', '/try', x)[1], s.ask('POST', '/try', x)[1], 'POST /try'); looks(s, w.shop, 'after what was tried'); continue
                ls = ls[k:]; same(w.ask('POST', '/run', x)[1], s.ask('POST', '/run', x)[1], 'POST /run')
            same(w.ask('GET', '/stats')[1], s.ask('GET', '/stats')[1], 'stats')
            if lines(open(f).read()) != w.journal: raise Wrong('the journal is not that of what was run')

def tries_apart(d, _):  # change 8: who waits does not see what is tried, and nothing that is run gets lost
    with Server(d) as s:
        s.run('product PEN Pen 2.00\norder Ana\nadd 1 PEN 200\nplace 1')
        with ThreadPoolExecutor(20) as X:
            def wait(): t = time.time(); r = s.ask('GET', '/order/1/wait'); return time.time() - t, r
            w = X.submit(wait); time.sleep(.3)
            if s.ask('POST', '/try', 'receive PEN 900')[1] != ['order 1 placed']: raise Wrong('POST /try')
            t, (st, got) = w.result()
            if t < 1.7 or got[:1] != ['order 1 Ana: waiting']: raise Wrong(f'who waits saw what was tried: {t:.1f} s, {got[:1]}')
            def more(i):
                if i % 2: s.ask('POST', '/try', 'receive PEN 1000')
                else: s.run('receive PEN 1')
                n = int(s.ask('GET', '/stock')[1][0].split(' ')[1])
                if n > 100: raise Wrong(f'somebody saw what was tried: PEN {n}')
            list(X.map(more, range(200)))
            if s.ask('GET', '/stock')[1] != ['PEN 100']: raise Wrong('something that was run got lost')

def stats(d, seed):
    with Server(d) as s:
        texts = [f'foo\nsupplier\nplace {i % 5 + 1}\n# a\n\nstock\nhistory A{i % 3}' for i in range(200)]
        with ThreadPoolExecutor(16) as X: list(X.map(s.run, texts))
        c, e = tally(texts)
        same(['requests 200', f'commands {c}', f'errors {sum(e.values())}'] + said(e), s.ask('GET', '/stats')[1], 'stats')

def waits(d, _):
    with Server(d) as s:
        s.run('product PEN Pen 2.00\norder Ana\nadd 1 PEN 3\nplace 1\norder Bo\nadd 2 PEN 9\nplace 2\norder Cy\nadd 3 PEN 9\nplace 3')
        with ThreadPoolExecutor(30) as X:
            def timed(p): t = time.time(); r = s.ask('GET', p); return time.time() - t, r
            one = [X.submit(timed, '/order/1/wait') for _ in range(10)]; two = [X.submit(timed, '/order/2/wait') for _ in range(5)]; three = X.submit(timed, '/order/3/wait')
            time.sleep(.4); t = time.time(); s.run('stock'); q = time.time() - t
            if q > .3: raise Wrong(f'one that waits stops the others: {q:.1f} s')
            s.run('receive PEN 3'); s.run('cancel 3')
            for o in one:
                t, (st, got) = o.result()
                if t > 1.5 or st != 200 or got[:1] != ['order 1 Ana: placed']: raise Wrong(f'wait of one that is placed: {t:.1f} s, {got[:1]}')
            t, (st, got) = three.result()
            if t > 1.5 or got[:1] != ['order 3 Cy: cancelled']: raise Wrong(f'wait of one that is cancelled: {t:.1f} s, {got[:1]}')
            for o in two:
                t, (st, got) = o.result()
                if not 1.7 < t < 3.5 or st != 200 or got[:1] != ['order 2 Bo: waiting']: raise Wrong(f'wait of one that still waits: {t:.1f} s, {st} {got[:1]}')
        t, (st, got) = timed('/order/1/wait')
        if t > .5 or got[:1] != ['order 1 Ana: placed']: raise Wrong('wait of one that did not')
        if s.ask('GET', '/order/9/wait') != (400, ['error: no order 9']): raise Wrong('wait of one that there is not')

def slow(d, _):
    with Server(d) as s:
        with socket.create_connection(('127.0.0.1', s.port)) as c:
            c.sendall(b'POST /run HTTP/1.1\r\nHost: x\r\nContent-Length: 11\r\n\r\nstock\n'); time.sleep(.2)
            t = time.time(); s.run('product PEN Pen 2.00')
            if time.time() - t > .5: raise Wrong('one that is slow stops the others')
            c.sendall(b'stock'); c.settimeout(5); r = ''
            while not r.endswith('PEN 0\nPEN 0\n'):
                try: x = c.recv(4096).decode()
                except OSError: break
                if not x: break
                r += x
            if not r.endswith('PEN 0\nPEN 0\n'): raise Wrong(f'one that is slow: {r[-40:]!r}')

def full(d, seed):  # the journal cannot grow past some bytes
    R = random.Random(seed)
    with tempfile.TemporaryDirectory() as t:
        f = os.path.join(t, 'journal'); text = 'supplier Acme\n' + CH.rnd(seed); shop = CH.make(); size, cap, want = 0, 1024, []
        for l in text.split('\n'):
            shop.out = []
            if kept(l):
                if size + len(l) + 1 > cap: want.append('error: not saved'); continue
                size += len(l) + 1
            shop.line(l); want += shop.out
        with Server(d, f, cap) as s:
            got = []; ls = text.split('\n')
            while ls: k = R.randint(1, 9); got += s.run('\n'.join(ls[:k])); ls = ls[k:]
            same(want, got, 'with no room'); looks(s, shop, 'with no room')
            if os.path.getsize(f) != size: raise Wrong(f'the journal has {os.path.getsize(f)} bytes, wants {size}')
        with Server(d, f) as s: looks(s, shop, 'started again after no room')

def starts(d, _):
    with tempfile.TemporaryDirectory() as t:
        f = os.path.join(t, 'journal'); good = 'product PEN Pen 2.00\nreceive PEN 4\nreceive NO 4\n'
        open(f, 'w').write(good + 'receive PEN 1'); shop = CH.make(); feed(shop, good)
        with Server(d, f) as s:
            looks(s, shop, 'with a line cut'); same([], s.run('receive PEN 2'), 'after a line cut')
        if open(f).read() != good + 'receive PEN 2\n': raise Wrong(f'the line cut is still there: {open(f).read()!r}')
        for text, want in ((None, f'cannot open {t}/no/journal'), ('product PEN Pen 2.00\nreceive PEN 1\nstock\nreceive PEN 1\n', f'{f} line 3 is wrong'), ('foo\n', f'{f} line 1 is wrong'), ('product PEN Pen 2.00\n\n', f'{f} line 2 is wrong'), (0, f'cannot open {t}')):
            g = f'{t}/no/journal' if text is None else t if text == 0 else f
            if text: open(f, 'w').write(text)
            s = Server(d, g); err = s.p.stderr.read() if s.first == '' else ''
            try: code = s.p.wait(5) if s.first == '' else None
            finally: s.__exit__()
            if s.first != '' or code != 1 or err != want + '\n': raise Wrong(f'wants {want!r}: {s.first!r}, status {code}, {err!r}')

def cases(d):
    more = [(f'example {i + 1}', lambda x=x: example(d, x)) for i, (_, x) in enumerate(CH.examples())]
    more += [(f'by hand {i + 1}', lambda t=t: script(d, t)) for i, t in enumerate(CH.hand())]
    if CH.n == 7: more += [(f'pages {i}', lambda i=i: pages(d, i)) for i in range(12)]
    if CH.n == 8: more += [(f'trials {i}', lambda i=i: trials(d, i)) for i in range(12)]
    return more + [(f'script {n}', lambda t=t: script(d, t)) for n, t in H.items()] + [(f'random {i}', lambda i=i: script(d, CH.rnd(i))) for i in range(40)] + \
        [(f'batch {i}', lambda i=i: batch(d, i)) for i in range(10)] + [(f'paths {i}', lambda i=i: paths(d, i)) for i in range(4)] + [('starts', lambda: starts(d, 0))] + [(f'full {i}', lambda i=i: full(d, i)) for i in range(4)]
def together(d, times=20):  # these go few at a time, since they look at the clock or load the machine
    return [(f'clients {i}', lambda i=i: clients(d, i)) for i in range(times)] + [(f'stats {i}', lambda i=i: stats(d, i)) for i in range(5)] + [('waits', lambda: waits(d, 0)), ('slow', lambda: slow(d, 0))] + ([('tries apart', lambda: tries_apart(d, 0))] if CH.n == 8 else [])

def attempt(c):
    try: return c[0], c[1]()
    except Wrong as e: return c[0], str(e)
    except Exception as e: return c[0], f'{type(e).__name__}: {str(e)[:200]}'

def judge(d):
    a, b = cases(d), together(d)
    with ThreadPoolExecutor(8) as X: got = list(X.map(attempt, a))
    with ThreadPoolExecutor(3) as X: got += list(X.map(attempt, b))
    # what looks at the clock may fail because the machine is busy: it is tried again alone, twice, and has to pass both times
    for i, (c, (n, x)) in enumerate(zip(a + b, got)):
        if x and any(w in x for w in ('timed out', 'TimeoutExpired', 'stops the others', 'wait of one', 'who waits saw', 'does not start')):
            again = [attempt(c)[1] for _ in range(2)]
            got[i] = (n, next((y for y in again if y), None))
    return got

if __name__ == '__main__':
    a = sys.argv[1:]; use(*(int(x) if i == 0 else x for i, x in enumerate(a[1].split(':')))) if len(a) > 1 else None
    got = judge(a[0]); bad = [x for x in got if x[1]]
    for n, x in bad[:int(a[2]) if len(a) > 2 else 8]: print('FAIL', n, '|', x[:400])
    print(json.dumps({'change': CH.n, 'ok': len(got) - len(bad), 'of': len(got)}))
