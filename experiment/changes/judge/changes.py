# The twelve changes over ref.py: what the right program does with each, a few ways to forget something of it, and scripts that use it.
import copy, glob, os, random, re
import ref
from ref import Bad, Err, Shop, money, rhu
from scripts import rnd as base

HERE = os.path.dirname(os.path.abspath(__file__))

def command(name, changes=True):
    ref.COMMANDS[name] = 9
    if changes: ref.CHANGES.append(name)

class World:  # the shop as its clients see it: the same as the server, one request after another
    def __init__(self, make, page=False, tries=False, forget=''):
        self.make, self.page, self.tries, self.forget = make, page, tries, forget
        self.journal = []; self.start()
    def start(self):
        self.shop, self.n, self.said, self.errs = self.make(), 0, 0, {}
        for l in self.journal: self.shop.line(l)
    def one(self, l): self.shop.out = []; self.shop.line(l); return self.shop.out
    def form(self, l):  # the words of a line whose form is right, or None
        try: ws = ref.words(l)
        except Bad: return None
        if not ws or l.strip(' ').startswith('#'): return None
        s = self.make(); s.line(l)
        return ws if s.out != ['error: bad command'] else None
    def keeps(self, l):
        ws = self.form(l); return bool(ws) and ws[0][1] in ref.CHANGES
    def allowed(self, l, who):
        ws = self.form(l)
        if not ws: return True
        c, a = ws[0][1], ws[1:]
        if c in ('order', 'balance'): return len(a) == 1 and a[0][1] == who
        if c not in ('show', 'add', 'remove', 'use', 'place', 'cancel'): return False
        o = self.shop.orders.get(int(a[0][1])); return o is None or o['who'] == who
    def script(self, text, who=None, trying=False):
        out = []
        for l in text.split('\n'):
            if who is not None and not self.allowed(l, who):
                r = ['error: not allowed']
                if self.forget == 'journal' and self.keeps(l): self.journal.append(l)
            else:
                if self.keeps(l) and not trying: self.journal.append(l)
                r = self.one(l)
            if not trying:
                self.said += bool(l.strip(' ')) and l.strip(' ')[0] != '#'
                for x in r:
                    if x.startswith('error: '): self.errs[x[7:]] = self.errs.get(x[7:], 0) + 1
            out += r
        return out
    def ask(self, method, path, body=''):
        from urllib.parse import unquote
        p = [unquote(x) for x in path.split('/')[1:]]; q = lambda s: f'"{s}"' if ' ' in s else s
        if method == 'POST' and (p == ['run'] or self.page and len(p) == 2 and p[0] == 'run'):
            self.n += 1; return 200, self.script(body, p[1] if len(p) == 2 else None)
        if method == 'POST' and self.tries and p == ['try']:
            was = copy.deepcopy(self.shop); out = self.script(body, trying=self.forget != 'journal')
            if self.forget == 'number': was.orders.update({n: o for n, o in self.shop.orders.items() if n not in was.orders})
            self.shop = was; return 200, out
        if method != 'GET': return 404, ['not found']
        if p == ['stats']: return 200, [f'requests {self.n}', f'commands {self.said}', f'errors {sum(self.errs.values())}'] + [f'{k} {t}' for t, k in sorted(self.errs.items(), key=lambda x: (-x[1], x[0]))]
        if len(p) == 1 and p[0] in ('stock', 'orders', 'customers', 'purchases'): l = p[0]
        elif len(p) == 2 and p[0] in ('orders', 'history', 'balance', 'report'): l = f'{p[0]} {q(p[1])}'
        elif p[0] == 'order' and (len(p) == 2 or len(p) == 3 and p[2] == 'wait'): l = f'show {p[1]}'
        else: return 404, ['not found']
        out = self.one(l); return 400 if out[:1] and out[0].startswith('error: ') else 200, out

def undo(s, was): s.__dict__.clear(); s.__dict__.update(was.__dict__)

class C01(Shop):  # an order of nobody
    def c_order(self, a):
        if a: return super().c_order(a)
        n = len(self.orders) + 1; self.out.append(f'order {n}')
        self.orders[n] = dict(who=None, state='draft', lines={}, code=None, frozen=None, held={}, parcels=[], back={}, refund={})
        if self.forget == 'customer' and None not in self.known: self.known.append('')
    def c_show(self, a):
        i = len(self.out); super().c_show(a)
        if self.orders[self.num(a[0])]['who'] is None: self.out[i] = self.out[i].replace(' None: ', ': ', 1)
    def c_orders(self, a):
        i = len(self.out); super().c_orders(a)
        ns = [n for n, o in self.orders.items() if not a or o['state'] == a[0][1]]
        for j, n in enumerate(ns):
            if self.orders[n]['who'] is None: self.out[i + j] = self.out[i + j].replace(' None ', ' ', 1)
    def r_taxes(self):
        if self.forget != 'reports': return super().r_taxes()
        all = self.orders; self.orders = {n: o for n, o in all.items() if o['who'] is not None}; super().r_taxes(); self.orders = all

class C02(Shop):  # a cost that comes later
    def __init__(self, s): super().__init__(s); self.last = {}
    def c_buy(self, a):
        if len(a) in (4, 5) and a[3] == (False, 'unknown'):
            i = len(self.buys); super().c_buy(a[:3] + [(False, '1.00')] + a[4:]); self.buys[i + 1]['cost'] = None
        else: super().c_buy(a)
    def costly(self):
        self.costs = {k: self.buys[n]['cost'] for k, n in self.last.items() if self.buys[n]['cost'] is not None}
    def c_arrive(self, a):
        old = dict(self.costs); super().c_arrive(a); n = self.num(a[0]); b = self.buys[n]
        if self.forget == 'before' and b['cost'] is None: self.costs = old; return
        self.last[b['sku']] = n; self.costly()
    def c_cost(self, a):
        if len(a) != 2: raise Bad
        n, c = self.num(a[0]), self.amt(a[1])
        if n not in self.buys: raise Err(f'no purchase {n}')
        self.buys[n]['cost'] = c
        if self.forget == 'last': self.last[self.buys[n]['sku']] = n
        self.costly()
    def c_purchases(self, a):
        i = len(self.out); was = [b for b in self.buys.values() if b['cost'] is None]
        for b in was: b['cost'] = 10 ** 9 + 7
        super().c_purchases(a)
        for b in was: b['cost'] = None
        self.out[i:] = [l.replace(money(10 ** 9 + 7), 'unknown') for l in self.out[i:]]

class C03(Shop):  # by the metre
    way = {'kg': 'kilo', 'm': 'metre', 'unit': 'unit'}
    def c_product(self, a):
        if not a or a[-1] != (False, 'm'):
            k = a[0][1] if a else None
            if k in self.products and self.products[k]['unit'] == 'm':
                s = Shop(9); s.c_product(a); raise Err(f'{k} is sold by the metre')
            return super().c_product(a)
        s = Shop(9); s.c_product(a[:-1] + [(False, 'kg')]); k = a[0][1]; old = self.products.get(k)
        if old and old['unit'] != 'm': raise Err(f"{k} is sold by the {self.way[old['unit']]}")
        self.products[k] = dict(s.products[k], unit='m')
    def unit(self, k, q):
        if self.products[k]['unit'] != 'm': super().unit(k, q)
    def q(self, k, q, unit=None):
        if (unit or self.products[k]['unit']) != 'm': return super().q(k, q, unit)
        return super().q(k, q, 'kg')[:-2] + 'm'
    def r_short(self):
        i = len(self.out); super().r_short()
        if self.forget == 'short': self.out[i:] = [l.replace(' m ', ' ') for l in self.out[i:]]
    def purchase(self, n, q=0): return super().purchase(n, q)

class C04(Shop):  # orders put aside
    def c_hold(self, a, was='placed', now='held'):
        if len(a) != 1: raise Bad
        n = self.num(a[0]); o = self.order(n); self.state(n, was); o['state'] = now
    def c_resume(self, a): self.c_hold(a, 'held', 'placed')
    def c_cancel(self, a):
        o = self.orders.get(self.num(a[0])) if len(a) == 1 else None
        if o and o['state'] == 'held' and self.forget != 'cancel': o['state'] = 'placed'
        super().c_cancel(a)
    def c_orders(self, a):
        if a == [(False, 'held')]:
            for n, o in self.orders.items():
                if o['state'] == 'held': self.out.append(f"{n} {o['who']} held {money(self.total(o))}")
        else: super().c_orders(a)
    def r_customers(self):
        if self.forget == 'open': return super().r_customers()
        held = [o for o in self.orders.values() if o['state'] == 'held']
        for o in held: o['state'] = 'placed'
        super().r_customers()
        for o in held: o['state'] = 'held'

class C05(Shop):  # several orders placed together
    def c_place(self, a):
        if len(a) < 2: return super().c_place(a)
        for w in a: self.num(w)
        was = copy.deepcopy(self)
        try:
            for w in a: super().c_place([w])
        except Err:
            if self.forget == 'undo': raise
            if self.forget == 'queue': was.queue = [n for n in self.queue]
            out = was.out; undo(self, was); self.out = out; raise

class C06(Shop):  # exchanges
    def serve(self):
        if not getattr(self, 'still', False): super().serve()
    def c_exchange(self, a):
        if len(a) != 4: raise Bad
        n, k, q, other = self.num(a[0]), self.sku(a[1]), self.qty(a[2]), self.sku(a[3])
        was = copy.deepcopy(self); self.still = self.forget != 'serve'
        try:
            self.c_return(a[:3]); m = len(self.orders) + 1
            self.c_order([(True, self.orders[n]['who'])]); w = [(False, str(m))]
            self.c_add(w + [a[3], a[2]]); self.c_place(w)
            if self.orders[m]['state'] == 'waiting': raise Err(f'not enough {other}')
            self.c_ship(w)
        except Err:
            if self.forget != 'undo': undo(self, was)
            raise
        self.still = False; self.serve()

class C10(Shop):  # what delivery costs
    def c_delivery(self, a):
        if len(a) != 2: raise Bad
        n, m = self.num(a[0]), self.amt(a[1], True)
        o = self.order(n); self.state(n, 'draft'); o['delivery'] = m
    def sums(self, o):
        ls, code, off, net, taxes, total = super().sums(o); d = o.get('delivery', 0)
        return ls, code, off, net + d, taxes, total + d
    def owes(self, c):
        if self.forget != 'owes': return super().owes(c)
        return super().owes(c) - sum(o.get('delivery', 0) for o in self.orders.values() if o['who'] == c and o['state'] in ref.OWED)
    def c_show(self, a):
        i = len(self.out); super().c_show(a); o = self.orders[self.num(a[0])]; d = o.get('delivery', 0)
        if not d: return
        j = i + 1
        while self.out[j].startswith('  '): j += 1
        self.out.insert(j, f'delivery {money(d)}')
        j += 1
        if self.out[j].startswith('code '): j += 1
        if not self.out[j].startswith('net '): self.out.insert(j, f'net {money(self.sums(o)[3])}')
    def r_taxes(self):
        d = [o['delivery'] for o in self.orders.values() if o['state'] in ref.OWED and o.get('delivery')]
        i = len(self.out); super().r_taxes()
        if not d or self.forget == 'taxes': return
        if self.out[i:] and self.out[i].startswith('0% '): n = int(self.out[i].split(' ')[1].replace('.', '')); self.out[i] = f'0% {money(n + sum(d))} 0.00'
        else: self.out.insert(i, f'0% {money(sum(d))} 0.00')
    def r_sales(self):
        super().r_sales(); d = sum(o.get('delivery', 0) for o in self.orders.values() if o['parcels'])
        if not d: return
        t = int(self.out.pop().split(' ')[1].replace('.', '')); self.out += [f'delivery {money(d)}', f"total {money(t + (d if self.forget != 'sum' else 0))}"]

class C09(Shop):  # goods that came bad
    def c_reject(self, a):
        if len(a) != 2: raise Bad
        n, q = self.num(a[0]), self.qty(a[1])
        if n not in self.buys: raise Err(f'no purchase {n}')
        b = self.buys[n]; k = b['sku']; self.unit(k, q)
        if b['state'] not in ('arriving', 'arrived'): raise Err(f"purchase {n} is {b['state']}")
        if q > b['came']: raise Err(f"only {self.q(k, b['came'])} of purchase {n} arrived")
        if q > self.free(k, b['w']) and self.forget != 'reserved': raise Err(f"not enough {k} in {b['w']}")
        b['came'] -= q
        if self.forget != 'state': b['state'] = 'arriving' if b['came'] else 'asked'
        self.into(k, b['w'], -q, f'reject {n}')

class C11(Shop):  # a code once for each customer
    def c_code(self, a):
        once = len(a) > 2 and a[2] == (False, 'once')
        super().c_code(a[:2] + a[3:] if once else a); self.codes[a[0][1]]['once'] = once
    def c_place(self, a):
        if len(a) == 1:
            n = self.num(a[0]); o = self.orders.get(n)
            if o and o['state'] == 'draft' and o['lines'] and o['code'] and self.codes[o['code']]['once']:
                used = {'cancelled': ref.OWED + ('cancelled',), 'waits': ('placed', 'sending', 'shipped')}.get(self.forget, ref.OWED)
                if any(x['who'] == o['who'] and x['state'] in used and x['code'] == o['code'] for x in self.orders.values()): raise Err(f"{o['who']} has used {o['code']}")
        super().c_place(a)

class C12(Shop):  # the same customer, twice
    def c_merge(self, a):
        if len(a) != 2: raise Bad
        x, y = a[0][1], a[1][1]; self.customer(x); self.customer(y)
        if x == y: raise Err('same customer')
        for o in self.orders.values():
            if o['who'] == x: o['who'] = y
        if self.forget != 'paid': self.paid[y] = self.paid.get(y, 0) + self.paid.get(x, 0)
        self.paid.pop(x, None); self.known.remove(x)
        if self.forget != 'left': self.limits.pop(x, None); self.by.pop(x, None)

def sub(p, make):  # each line, or another in its place
    return lambda R, l: make(R, l) if R.random() < p else l
def put(p, *make):  # a line more after some
    return lambda R, l: l + '\n' + R.choice(make)(R) if R.random() < p else l
O = lambda R: str(R.randint(1, 14)); P = lambda R: R.choice(['APPLE', 'PEN', 'MUG', 'A-1']); C = lambda R: R.choice(['Ana', '"Bo Li"', 'Cy'])
Q = lambda R, top: str(R.randint(1, top)) if R.random() < .7 else f'{R.randint(0, top)}.{R.randint(1, 999)}'
M = lambda R, top: f'{R.randint(0, top)}.{R.randint(1, 99):02d}'
def metres(R, l):
    w = l.split(' ')
    return re.sub(r' kg$', ' m', l) if w[0] == 'product' and w[1] in ('APPLE', 'MUG') and R.random() < .97 or w[0] == 'product' and R.random() < .04 else l

# for each: the class, the commands that are new, what it does to the lines of a random script, the ways to forget
ALL = {
 1: (C01, [], sub(1, lambda R, l: 'order' if l.startswith('order ') and R.random() < .35 else l), ['customer', 'reports']),
 2: (C02, ['cost'], lambda R, l: re.sub(r'^(buy \S+ \S+ \S+) \S+', r'\1 unknown', l) if l.startswith('buy') and R.random() < .5 else l + f'\ncost {R.randint(1, 9)} {M(R, 6)}' if R.random() < .06 else l, ['before', 'last']),
 3: (C03, [], metres, ['short']),
 4: (C04, ['hold', 'resume'], put(.12, *[lambda R: f'hold {O(R)}'] * 5, *[lambda R: f'resume {O(R)}'] * 2, lambda R: 'orders held'), ['cancel', 'open', 'owed']),
 5: (C05, [], sub(1, lambda R, l: l + ''.join(f' {O(R)}' for _ in range(R.randint(1, 3))) if l.startswith('place ') and R.random() < .6 else l), ['undo', 'queue']),
 6: (C06, ['exchange'], put(.15, lambda R: f'exchange {O(R)} {P(R)} {Q(R, 3)} {P(R)}', lambda R: f'ship {O(R)}\nexchange {O(R)} {P(R)} {R.randint(1, 2)} {P(R)}'), ['undo', 'serve']),
 7: (Shop, [], lambda R, l: l, ['journal']),
 8: (Shop, [], lambda R, l: l, ['journal', 'number']),
 9: (C09, ['reject'], put(.12, lambda R: f'reject {R.randint(1, 8)} {Q(R, 5)}'), ['state', 'reserved']),
 10: (C10, ['delivery'], put(.1, lambda R: f'delivery {O(R)} {R.choice([M(R, 9), M(R, 9), "0.00"])}'), ['owes', 'taxes', 'sum']),
 11: (C11, [], lambda R, l: re.sub(r'^(code \S+ \S+)', r'\1 once', l) if R.random() < .7 else l + '\n' + '\n'.join(f'use {n} X\nplace {n}' for n in (O(R), O(R))) if R.random() < .15 else l, ['cancelled', 'waits']),
 12: (C12, ['merge'], put(.04, lambda R: f'merge {C(R)} {C(R)}'), ['paid', 'left']),
}

T = 'product PEN Pen 2.00 10%\nproduct CUP Cup 5.00\nproduct TEA Tea 8.00 5% kg\nwarehouse SOUTH\n'
A = T + 'supplier Acme\n'
HAND = {
 1: [T + 'receive PEN 9\nreceive TEA 2.5 SOUTH\ncode TEN 10%\nlist L PEN 1.00\norder\nadd 1 PEN 2\nadd 1 TEA 0.5\nuse 1 TEN\nshow 1\nplace 1\nshow 1\norders\norders placed\nship 1 MAIN\norders sending\ncancel 1\nshow 1\nreturn 1 PEN 1\nreport sales\nreport margin\nreport taxes\nreport customers\ncustomers\norder\nadd 2 PEN 90\nplace 2\norders waiting\norder Ana\ncancel 2\norders\nreport customers\norder "" \norder Ana Bo',
     T + 'order\norder Bo\nassign Bo L\nbalance none\nlimit Bo 0.00\nadd 1 PEN 1\nadd 2 PEN 1\nplace 1\nplace 2\nreceive PEN 5\nhistory PEN\norders\nplace 1\nship 2\nremove 1 PEN'],
 2: [A + 'buy Acme TEA 4 unknown SOUTH\nbuy Acme TEA 4 2.00\nbuy Acme PEN 4 "unknown"\nbuy Acme PEN 4 Unknown\nbuy Bolt PEN 4 unknown\nbuy Acme NO 4 unknown\nbuy Acme PEN 1.5 unknown\narrive 1 1.5\nreport value\narrive 2 1\nreport value\narrive 1 0.5\nreport value\npurchases\ncost 1 3.00\nreport value\ncost 1 0.00\ncost 1 unknown\ncost 9 1.00\ncost 1\ncost 2 4.00\nreport value\ndrop 1\ncost 1 5.00\npurchases\nreport value\nbuy Acme CUP 1 unknown\ndrop 3\ncost 3 1.00\npurchases dropped\nreport value\norder Ana\nadd 1 TEA 0.333\nplace 1\nship 1\nreport margin\nbuy Acme TEA 1 unknown\narrive 4\nreport margin\nreport value\ncost 4 0.05\nreport margin'],
 3: [A + 'product ROPE Rope 1.20 21% m\nproduct WIRE Wire 0.35 m\nproduct WIRE Wire 0.35 kg\nproduct TEA Tea 1.00 m\nproduct TEA Tea 1.00 5% m\nproduct PEN Pen 1.00 5% m\nproduct ROPE Rope 1.20 5%\nproduct ROPE Rope 1.20 m 5%\nproduct ROPE Rope 1.20 M\nproduct ROPE Rope 1.20 "m"\nproduct ROPE Rope 1.20 kg m\nstock\nbuy Acme ROPE 10.5 0.80 SOUTH\narrive 1 4.25\narrive 1 7\npurchases\nminimum ROPE 20.5\nminimum WIRE 1\nreport short\nbulk ROPE 2.5 1.00\norder Ana\nadd 1 ROPE 2.5\nadd 1 TEA 0.5\nadd 1 PEN 1.5\nadd 1 WIRE 0.001\nshow 1\nplace 1\nreceive WIRE 0.001\nreceive TEA 0.5\nstock\nship 1\nreturn 1 ROPE 0.75 SOUTH\nshow 1\nmove ROPE 1.5 SOUTH MAIN\nmove ROPE 9 SOUTH MAIN\nhistory ROPE\nstock\nreport sales\nreport margin\nreport value\nreport short\ndrop 1\npurchases'],
 4: [T + 'receive PEN 6\nreceive PEN 4 SOUTH\norder Ana\nadd 1 PEN 8\nhold 1\nresume 1\nplace 1\nresume 1\nhold 1\nhold 1\nship 1\nship 1 SOUTH\nuse 1 none\nremove 1 PEN\nplace 1\nreturn 1 PEN 1\nshow 1\nstock\nmove PEN 5 MAIN SOUTH\norders held\norders placed\norders\nreport customers\nreport taxes\nreport sales\nreport short\nlimit Ana 20.00\norder Ana\nadd 2 PEN 2\nplace 2\nlimit Ana none\nplace 2\norder Bo\nadd 3 PEN 3\nplace 3\nhold 3\nresume 1\nship 1 SOUTH\nhold 1\ncancel 1\norders\nhold 2\ncancel 2\norders\nhold 9\nhold\nresume 9\nresume x',
     T + 'receive TEA 3\norder Ana\nadd 1 TEA 2\nplace 1\nhold 1\norder Bo\nadd 2 TEA 1.5\nplace 2\norder Cy\nadd 3 TEA 2.5\nplace 3\ncancel 1\norders\nhistory TEA\nhold 2\nreceive TEA 1\nreport customers\norders'],
 5: [T + 'receive PEN 5\norder Ana\nadd 1 PEN 2\norder Bo\nadd 2 PEN 2\norder Ana\nadd 3 PEN 2\norder Ana\nplace 3 1 2\norders\nreceive PEN 1\norders\nplace 4 4\nadd 4 CUP 1\nplace 4 x\nplace 4 01\nplace 4 2\norders\nlimit Ana 10.00\norder Ana\nadd 5 PEN 1\nplace 5 4\nplace 5\nstock\nbalance Ana\nplace',
     T + 'order Ana\nadd 1 PEN 1\norder Ana\nadd 2 PEN 1\norder Ana\nplace 1\nplace 2 3\nreceive PEN 9\norders\nstock\nproduct PEN Pen 3.00\norders\nplace 2 9\nproduct PEN Pen 4.00\nshow 2\ncancel 2\norders'],
 6: [T + 'receive PEN 3\nreceive CUP 1\nreceive CUP 2 SOUTH\nreceive TEA 1.5\norder Ana\nadd 1 PEN 3\nadd 1 TEA 1.5\nplace 1\nship 1\norder Bo\nadd 2 PEN 1\nplace 2\norder Cy\nadd 3 TEA 0.5\nplace 3\nexchange 1 PEN 3 CUP\nexchange 1 PEN 1 CUP\nstock\nexchange 1 TEA 0.5 PEN\nexchange 1 TEA 0.5 CUP\nexchange 1 TEA 0.5 NO\nexchange 1 TEA 0.5 TEA\nexchange 1 TEA 1 TEA\nexchange 1 PEN 1 TEA\nexchange 1 NO 1 TEA\nexchange 9 PEN 1 TEA\nexchange 2 PEN 1 CUP\nexchange 3 PEN 1 CUP\nexchange 1 PEN 1\nexchange 1 PEN 1 CUP SOUTH\norders\nhistory PEN\nhistory TEA\nreport sales\nreport customers\ncustomers',
     T + 'receive PEN 2\nreceive CUP 5\norder Ana\nadd 1 PEN 2\nplace 1\nship 1\norder Bo\nadd 2 PEN 1\nplace 2\norder Cy\nadd 3 PEN 1\nplace 3\nexchange 1 PEN 1 PEN\nexchange 1 PEN 1 CUP\norders\nlimit Ana 1.00\nexchange 1 PEN 1 CUP\nlimit Ana none\nexchange 1 PEN 1 CUP\nexchange 1 PEN 1 CUP\norders\nstock\nhistory PEN'],
 9: [A + 'buy Acme TEA 5 2.00 SOUTH\nbuy Acme TEA 2 3.00\nreject 1 1\narrive 1 3\narrive 2\nreject 1 3.5\nreject 1 0.5\npurchases\norder Ana\nadd 1 TEA 4\nplace 1\nstock\nreject 1 1\nreject 1 0.5\nreject 2 1\nreject 2 0.75\npurchases\nminimum TEA 9\nreport short\nreport value\nhistory TEA\norder Bo\nadd 2 TEA 1\nplace 2\narrive 2\ndrop 1\nreject 1 0.25\npurchases\narrive 1\nreject 9 1\nreject 1\nreject 1 0\nbuy Acme PEN 2 1.00\nreject 3 0.5\ndrop 3\nreject 3 1\ncancel 1\nreject 1 2.5\npurchases\ndrop 1\nstock\nhistory TEA\nreport value'],
 10: [T + 'receive PEN 3\nreceive PEN 3 SOUTH\ncode TEN 10%\ncode OFF 100%\norder Ana\ndelivery 1 4.00\nshow 1\nplace 1\nadd 1 PEN 5\nuse 1 TEN\nshow 1\norders\ndelivery 1 0.00\nshow 1\ndelivery 1 3.33\ndelivery 9 1.00\ndelivery 1 1\ndelivery 1\nuse 1 OFF\nshow 1\nlimit Ana 3.32\nplace 1\nlimit Ana 3.33\nplace 1\ndelivery 1 1.00\nreport sales\nreport taxes\nship 1 SOUTH\nreport sales\nreport margin\ncancel 1\nshow 1\nreturn 1 PEN 3\nshow 1\nreport sales\nreport taxes\nbalance Ana\norder Bo\nadd 2 CUP 1\ndelivery 2 2.00\nplace 2\nreport taxes\norders\ncancel 2\norders\nreport taxes\nreport sales\nreport customers\norder Bo\nadd 3 PEN 1\ndelivery 3 2.00\ncancel 3\nshow 3'],
 11: [T + 'code HI 10% once\norder Ana\nadd 1 PEN 1\nuse 1 HI\norder Ana\nuse 2 HI\nplace 1\nplace 2\nadd 2 CUP 1\nplace 2\nlimit Ana 1.00\nplace 2\ncancel 1\nplace 2\nlimit Ana none\nplace 2\norders\norder Bo\nadd 3 PEN 1\nuse 3 HI\nplace 3\nreceive PEN 5\nreceive CUP 5\nship 2\norder Ana\nadd 4 PEN 1\nuse 4 HI\nplace 4\ncancel 4\norder Ana\nadd 5 PEN 1\nuse 5 HI\nplace 5\ncode HI 1.00\nplace 5\norder Bo\nadd 6 PEN 1\nuse 6 HI\ncode HI 1.00 once CUP\nplace 6\nship 3\nreturn 3 PEN 1\nplace 6\ncode HI 5% once once\ncode HI once 5%\ncode HI 5% "once"\ncode HI 5% NO once\ncode HI 5% once NO\nshow 6\nplace 6',
      T + 'code HI 1.00 once PEN\nreceive PEN 9\norder Ana\nadd 1 PEN 20\nuse 1 HI\nplace 1\norder Ana\nadd 2 PEN 1\nuse 2 HI\nplace 2\ncancel 2\norder Ana\nadd 3 PEN 1\nuse 3 HI\ncancel 1\nplace 3\norders\nuse 3 none'],
 12: [T + 'receive PEN 4\nreceive CUP 1\ncode TEN 10%\nlist L PEN 1.00\nlist M PEN 1.50\norder "Ana P"\nadd 1 PEN 3\nplace 1\nship 1\nreturn 1 PEN 1\norder "Ana P"\nadd 2 PEN 5\nplace 2\norder Ana\nadd 3 PEN 2\norder "Ana P"\nadd 4 PEN 1\nassign Ana L\nassign "Ana P" M\nlimit "Ana P" 1.00\npay "Ana P" 1.00\npay Ana 2.00\nmerge "Ana P" "Ana P"\nmerge Ana No\nmerge No Ana\nmerge Zo No\nmerge No No\nmerge Ana\nmerge "Ana P" Ana\ncustomers\nreport customers\norders\nshow 4\nplace 4\nreceive PEN 9\norders\nmerge "Ana P" Ana\norder "Ana P"\nadd 5 PEN 1\nshow 5\nplace 5\ncustomers\nmerge Ana "Ana P"\ncustomers\norders\nbalance Ana\nassign Ana L\nlimit Ana 1.00'],
}

class Change:
    def __init__(self, n, forget=''):
        self.n = n; cls, new, self.turn, self.ways = ALL[n] if n else (Shop, [], lambda R, l: l, [])
        for c in new: command(c)
        if n == 4 and forget != 'owed': ref.OWED += ('held',)
        self.cls = type('It', (cls,), {'forget': forget}); self.forget = forget
    def make(self): return self.cls(9)
    def world(self): return World(self.make, self.n == 7, self.n == 8, self.forget)
    def run(self, text):
        s = self.make()
        for l in text.split('\n'): s.line(l)
        return s.out
    def rnd(self, seed):
        R = random.Random(seed * 13 + self.n); return '\n'.join(self.turn(R, l) for l in base(seed).split('\n'))
    def hand(self): return HAND.get(self.n, [])
    def examples(self):  # those of the one who asked: a list of steps for each, with the answer that they give
        if not self.n: return []
        text = open(glob.glob(f'{HERE}/../follows/{self.n:02d}-*.md')[0]).read(); out = []
        for i, block in enumerate(re.findall(r'```\n(.*?)```', text, re.S)):
            steps = []
            for l in block.rstrip('\n').split('\n'):
                l = l[3:] if l.startswith('   ') else l
                if re.match(r'(POST|GET) /', l): m, p = l.split(' ', 1); steps.append([m, p, [], []])
                elif l.startswith('(stop it'): steps.append(['RESTART', '', [], []])
                elif l.startswith('> '):
                    if not steps: steps.append(['STDIN', '', [], []])
                    steps[-1][2].append(l[2:])
                elif l: steps[-1][3].append(l)
            out.append((f'example {i + 1}', steps))
        return out
