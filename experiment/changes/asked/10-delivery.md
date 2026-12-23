# What delivery costs

`delivery ORDER AMOUNT`: what we charge for taking a draft to its customer; 0.00 is none, as at the start. Errors: `no order 7`, `order 7 is placed`.

For the net and the taxes it is a line more, at 0%. But with nothing else the order is empty, no code takes from it, and no return gives it back. An order cancelled with a part sent keeps it.

`show` writes it, if there is one, right after the products, and then there is always a `net`:

```
  2 x PEN Blue pen 2.00 = 4.00
delivery 3.00
net 7.00
total 7.00
```

`report sales` writes `delivery 3.00` before its total, which has it too: that of all orders of which something was sent. If it is 0.00, there is no line.
