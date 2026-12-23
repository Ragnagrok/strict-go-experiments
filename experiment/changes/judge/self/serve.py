# The three ways to start the shop, over ref.py and changes.py: it is here to try the judge.
# CHANGE=4 is the right program with that change, and CHANGE=4:open one that forgets something of it.
import os, sys, threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '..'))
import judge
c = os.environ.get('CHANGE', '0').split(':'); judge.use(int(c[0]), *c[1:])
from judge import tally, said, lines
CH = judge.CH

def serve(port, file):
    w, lock = CH.world(), threading.Condition()
    if file:
        try: text = open(file).read() if os.path.exists(file) else ''; j = os.open(file, os.O_APPEND | os.O_CREAT | os.O_WRONLY)
        except OSError: sys.stderr.write(f'cannot open {file}\n'); sys.exit(1)
        if text and not text.endswith('\n'): text = text[:text.rfind('\n') + 1]; os.truncate(file, len(text))
        for i, l in enumerate(lines(text)):
            if not w.keeps(l): sys.stderr.write(f'{file} line {i + 1} is wrong\n'); sys.exit(1)
        w.journal = lines(text); w.start()
        class Disk(list):  # what is not saved does not run
            def append(self, l):
                size = os.path.getsize(file); b = (l + '\n').encode()
                try:
                    if os.write(j, b) != len(b): raise OSError
                except OSError: os.truncate(file, size); w.lost = True
                else: super().append(l)
        w.lost = False; w.journal = Disk(w.journal); one = w.one
        def saved(l):
            if w.lost: w.lost = False; return ['error: not saved']
            return one(l)
        w.one = saved
    class Do(BaseHTTPRequestHandler):
        protocol_version = 'HTTP/1.1'
        def log_message(self, *_): pass
        def say(self, code, out):
            b = ''.join(l + '\n' for l in out).encode(); self.send_response(code); self.send_header('Content-Length', str(len(b))); self.end_headers(); self.wfile.write(b)
        def do(self):
            body = self.rfile.read(int(self.headers.get('Content-Length') or 0)).decode(); p = self.path
            with lock:
                if self.command == 'GET' and p.endswith('/wait') and p.count('/') == 3: lock.wait_for(lambda: not w.ask('GET', p)[1][0].endswith(': waiting'), 2)
                r = w.ask(self.command, p, body); lock.notify_all()
            self.say(*r)
        do_GET = do_POST = do_PUT = do
    class S(ThreadingHTTPServer): request_queue_size = 128
    s = S(('127.0.0.1', int(port)), Do); print('ready', flush=True); s.serve_forever()

a = sys.argv[1:]
if a[:1] == ['serve']: serve(a[1], a[2] if len(a) > 2 else None)
elif a:
    out, texts = [], []
    for n in a:
        try: x = open(n).read()
        except OSError: out.append(f'{n}: cannot be read'); continue
        texts.append(x); c, e = tally([x]); out.append(f'{n}: {c} commands, {sum(e.values())} errors')
    c, e = tally(texts); print('\n'.join(out + said(e) + [f'total {c} commands, {sum(e.values())} errors']))
else: print('\n'.join(CH.run(sys.stdin.read())))
