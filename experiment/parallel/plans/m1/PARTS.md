# The four parts

What is shared is written, and nobody changes it: `shop/types.go`, `shop/command.go`, `main.go`, and the signatures and comments of the
functions whose body is `panic("part N")`. The comment of each says what it gives and its errors, in order, with all five parts of SPEC.md
together. Write the bodies of yours, in your files, with what helpers you want in them (private, and with names that say your
subject, since the four go in one package).

In all of them:

- A command's method gives what it writes, whole lines with their `\n`, or an error without the `error: `. It checks everything before it
  changes anything.
- Quantities are in thousandths and money in cents, never `float64`. Multiply and divide with `share`: the products do not fit in an `int64`.
- A reservation is in two places that go together: `Line.Reserved[w]`, and `Reserved` of the shelf of `w`.
- The orders that wait are looked at by `Do` alone, after the method.
- **Tests:** in files of your own, `x_test.go` for your `x.go`, calling your functions with a `Shop` made by hand. To try them, write in your copy
  quick bodies for what you call of other parts: only your files are taken. Tests of whole scripts are written when the four are together.
  The names of the tests and of their helpers say your subject too.

## Part 1: reading and running

Files: `shop.go`, `read.go`, `shop_test.go`, `read_test.go`.

- "Lines" of SPEC.md, with the form of every command in its five parts, into the types of `command.go`; `New`, `Run`, and `Do` with its
  switch over them.
- Only the space separates words. A quoted word is good only where a NAME or a CUSTOMER goes, and touches no other word: `"a"b` is bad.
  `"none"` is no `none`, and `"stock"` is no command.
- QTY is that of the last part (`0.5`, `1.50`; not `0`, `0.0`, `01`, `1.`, `1.2345`), and ORDER is still whole.
- Bad commands too: 0.00 in `product`, `bulk`, `code` and `pay` (not in `limit`), `0%` in `code`, a state that there is not in `orders`.
- `product` ends in any of: nothing, `TAX`, `kg`, `TAX kg`.

## Part 2: products, drafts and what they cost

Files: `values.go`, `products.go`, `drafts.go`, `bill.go`, and their tests.

- How money and quantities are written; `product`, `bulk`, `code`; `order`, `add`, `remove`, `use`; and "How it is counted", with the tax of
  "The tax changes": that of each line, rounded, and then added.
- The cost of a line is `share(price, qty, 1000)`.

## Part 3: stock, placing and accounts

Files: `stock.go`, `place.go`, `accounts.go`, and their tests.

- `warehouse`, `receive`, `move`, `stock`; `place`, with how it reserves in the warehouses, and the orders that wait; `pay`, `balance`,
  `customers`, `limit`.
- A customer owes the `bill` total of their orders that are Waiting, Placed, Sending or Shipped, less the `Refunded` of their lines, less
  `Paid`. The limit compares that, plus the total of the draft.
- `stock` has the lines of the warehouses only if there is more than one, and only for those that have any.

## Part 4: after placing, and showing

Files: `find.go`, `ship.go`, `returns.go`, `show.go`, and their tests.

- `ship`, `cancel`, `return`, `show`, `orders`, and the functions that find things.
- A refund is `share(C, Returned, Qty)` with what is returned by now, less `Refunded`; C is `Net + Tax` of the line in `bill`, and Qty that of
  the line, also if not all of it was sent.
- `ship ORDER` with no W has a parcel from each warehouse with some. What leaves goes from `There`, from `Reserved` of the shelf and from that of
  the line, and to `Sent`.
- `show`: the price and the name of a line are those of `BillLine.Terms`; `code SPRING -0.00` is written too; `net` if there is a code or a
  tax.
