# The scripts that the program has not seen: by hand, and at random
import random
from scripts5 import H as OLD, K, rnd as rnd5

P = K + 'supplier Acme\nsupplier "Blue Sea"\n'
H = {n: t for n, (s, t) in OLD.items()}
H.update({
 'lists': K + 'receive APPLE 50\nreceive PEN 50\nlist TRADE PEN 1.50\nlist TRADE NO 1.00\nlist trade PEN 1.00\nlist TRADE PEN 0.00\nlist TRADE PEN\nassign Ana TRADE\norder Ana\nassign Ana GOLD\nassign Bo GOLD\nassign Ana TRADE\nadd 1 PEN 2\nadd 1 APPLE 2\nshow 1\nlist TRADE PEN 1.60\nshow 1\nbulk PEN 5 1.70\nadd 1 PEN 3\nshow 1\nbulk PEN 5 1.20\nshow 1\nassign Ana none\nshow 1\nassign Ana TRADE\nplace 1\nlist TRADE PEN 0.10\nassign Ana none\nshow 1\norder Ana\nadd 2 PEN 1\nshow 2\nassign Ana "none"\nassign Ana',
 'history': K + 'history APPLE\nreceive APPLE 10\nreceive PEN 4 SOUTH\nmove APPLE 2.5 MAIN SOUTH\nmove PEN 1 SOUTH SOUTH\nmove PEN 9 SOUTH MAIN\norder Bo\nadd 1 PEN 3\nadd 1 APPLE 9\nplace 1\nhistory PEN\nship 1 SOUTH\nship 1\nreturn 1 APPLE 1.5 SOUTH\nreturn 1 PEN 1\nhistory APPLE\nhistory PEN\nhistory NO\nhistory\nhistory pen\ncancel 1\nstock',
 'suppliers and purchases': P + 'supplier Acme\nsupplier\nbuy Acme APPLE 10 0.80\nbuy "Blue Sea" PEN 5 1.10 SOUTH\nbuy Nobody NO 1 1.00 WEST\nbuy Acme NO 1 1.00 WEST\nbuy Acme PEN 1.5 1.00 WEST\nbuy Acme PEN 1.5 1.00\nbuy Acme PEN 1 0.00\nbuy Acme PEN 1\npurchases\narrive 1 4\npurchases\narrive 1 6.5\narrive 2 1.5\narrive 2 6\narrive 9 1\narrive 1\narrive 1\narrive 1 0.5\narrive 2 2\ndrop 2\ndrop 2\narrive 2 1.5\npurchases\nbuy Acme PLUM 2 0.30\ndrop 3\narrive 3\npurchases dropped\npurchases arrived\npurchases asked\npurchases foo\nstock\nhistory APPLE\nhistory PEN',
 'arriving for those that wait': P + 'buy Acme PEN 10 1.00\nbuy Acme APPLE 5 0.50 SOUTH\norder Ana\nadd 1 PEN 4\nplace 1\norder Bo\nadd 2 PEN 3\nadd 2 APPLE 1.5\nplace 2\norder Cy\nadd 3 PEN 1\nplace 3\narrive 1 2\narrive 1 3\narrive 2\narrive 1\nstock\norders\nreport short\nhistory PEN',
 'sales and margins': P + 'report sales\nreport margin\nreceive APPLE 10\nreceive PEN 10\nreceive PLUM 1\ncode TEN 10%\norder Ana\nadd 1 APPLE 3.333\nadd 1 PEN 7\nuse 1 TEN\nplace 1\nreport sales\nship 1\nreport sales\nreport margin\nbuy Acme APPLE 5 2.00\nreport margin\narrive 1 1\nreport margin\nreturn 1 APPLE 1.111\nreturn 1 PEN 2\nreport sales\nreport margin\norder Bo\nadd 2 PLUM 1\nadd 2 PEN 3\nplace 2\nship 2\nreturn 2 PLUM 1\nreport sales\nreport margin\nbuy Acme APPLE 5 0.10\narrive 2\nreport margin',
 'sales of a part': K + 'receive PEN 3\nreceive PEN 4 SOUTH\norder Ana\nadd 1 PEN 7\nplace 1\nship 1 SOUTH\nreport sales\nreport margin\nreport customers\ncancel 1\nreport sales\nreport customers\nreport taxes\nreturn 1 PEN 3\nreport sales\nreport taxes',
 'what it is worth': P + 'report value\nreceive APPLE 2.5\nreport value\nbuy Acme PEN 3 1.10\narrive 1\nreport value\nbuy Acme PEN 3 1.15\nreport value\nbuy Acme APPLE 0.333 0.77 SOUTH\narrive 3\narrive 2 1\nreport value\nmove APPLE 2 MAIN SOUTH\nreport value',
 'taxes by rate': K + 'product PLUM Plum 0.99 kg\nreceive APPLE 20\nreceive PEN 20\nreport taxes\norder Ana\nadd 1 APPLE 1\nadd 1 PEN 1\nadd 1 PLUM 1\nreport taxes\nplace 1\nreport taxes\norder Bo\nadd 2 APPLE 0.37\nplace 2\nship 2\nreport taxes\nreturn 2 APPLE 0.37\nreport taxes\ncancel 1\nreport taxes',
 'what is short': P + 'minimum APPLE 5\nminimum PEN 2.5\nminimum NO 2.5\nminimum PEN 2\nminimum PEN 0\nminimum PEN\nreport short\nbuy Acme APPLE 3 1.00\nreport short\nreceive APPLE 2\nreport short\norder Bo\nadd 1 APPLE 1\nplace 1\nreport short\narrive 1 2\nreport short\ndrop 1\nreport short\nminimum PEN none\nminimum PLUM none\nreport short\nreport\nreport short now\nreport "short"\nreport all',
 'customers in a report': K + 'report customers\norder "Ana Paz"\norder Bo\norder "Ana Paz"\nadd 1 PEN 1\nplace 1\nadd 3 PEN 1\nreport customers\npay Bo 2.00\ncancel 1\nreceive PEN 5\nplace 3\nreport customers\nship 3\nreport customers',
})

def rnd(seed, base=90):  # one of the fifth stage, with what came later put between its lines
    R = random.Random(seed * 7 + 1)
    P, W, C = ['APPLE', 'PEN', 'MUG', 'A-1'], ['MAIN', 'SOUTH', 'NORTH'], ['Ana', '"Bo Li"', 'Cy']
    out, n = ['supplier Acme'], 0
    amt = lambda top: f'{R.randint(0, top)}.{R.randint(1, 99):02d}'
    qty = lambda top: str(R.randint(1, top)) if R.random() < .7 else f'{R.randint(0, top)}.{R.randint(1, 999)}'
    for l in rnd5(5, seed).split('\n'):
        out.append(l)
        if R.random() > .45: continue
        a, p = R.choice(['buy'] * 4 + ['arrive'] * 4 + ['drop', 'list', 'list', 'assign', 'assign', 'minimum', 'history', 'report', 'report', 'purchases', 'supplier']), R.choice(P)
        if a == 'buy': out.append(f"buy {R.choice(['Acme'] * 6 + ['Zed'])} {p} {qty(20)} {amt(6)}" + (' ' + R.choice(W) if R.random() < .5 else '')); n += 1
        elif a == 'arrive': out.append(f'arrive {R.randint(1, n + 1)}' + (' ' + qty(8) if R.random() < .6 else ''))
        elif a == 'drop': out.append(f'drop {R.randint(1, n + 1)}')
        elif a == 'list': out.append(f"list {R.choice(['L1', 'L2'])} {p} {amt(9)}")
        elif a == 'assign': out.append(f"assign {R.choice(C)} {R.choice(['L1', 'L2', 'none'])}")
        elif a == 'minimum': out.append(f"minimum {p} {R.choice(['none', qty(30), qty(30), qty(30)])}")
        elif a == 'history': out.append(f'history {p}')
        elif a == 'report': out.append('report ' + R.choice(['sales', 'margin', 'value', 'taxes', 'short', 'customers']))
        elif a == 'purchases': out.append('purchases' + R.choice(['', ' asked', ' arriving', ' arrived', ' dropped']))
        else: out.append(f"supplier {R.choice(['Zed', 'Acme'])}")
    return '\n'.join(out + ['purchases'] + [f'history {p}' for p in P] + [f'report {r}' for r in ('sales', 'margin', 'value', 'taxes', 'short', 'customers')])
