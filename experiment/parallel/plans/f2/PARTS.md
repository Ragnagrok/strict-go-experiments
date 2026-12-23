# The four parts

`shop/types.go` and `shop/commands.go` are the types that all share: nobody changes them, nor a signature. Each part fills in the
`panic("part N")` of its own files, writes their tests, and touches no other file. The comment of each function is its contract;
SPEC.md has the rest, and where two of its sections differ, the later one counts.

| | Files in `shop/` | Tests | What of SPEC.md |
| --- | --- | --- | --- |
| 1 | `shop.go`, `text.go`, `read.go` (new) | `shop_test.go`, `read_test.go` | The form of every command, in all five sections, and what is a bad command; `Run`; how money and quantities are written |
| 2 | `catalog.go`, `stock.go`, `accounts.go` | `catalog_test.go`, `stock_test.go`, `accounts_test.go` | `product`, `bulk`, `code`, `warehouse`, `receive`, `move`, `stock`; how a line is reserved in the warehouses; `pay`, `balance`, `customers`, `limit` |
| 3 | `orders.go`, `bill.go` | `orders_test.go`, `bill_test.go` | `order`, `add`, `remove`, `use`, `show`, `orders`; prices, discounts, taxes, and what a return gives back |
| 4 | `delivery.go` | `delivery_test.go` | `place`, `ship`, `cancel`, `return`; parcels, and the orders that wait |

## For all

- **Pure.** Only `Run` reads and writes. Before changing a map or a slice that came in, `maps.Clone` or `slices.Clone` it; `append` to one
  that came in can write in its array, so use `slices.Concat` or clone first. An `Order` copied still shares its slices.
- **Names.** All is one package: any other top-level name that you add, also in tests, starts with `read` (part 1), `stock` (2), `bill` (3) or
  `delivery` (4), and tests with `TestRead`, `TestStock`, `TestBill`, `TestDelivery`. So nothing collides when the parts are put together.
- **The other parts panic until then.** Do not write them, nor stand-ins. Write your tests all the same; run now those that need only
  your part (build the `Shop` or the `Order` as a literal), and leave the others, which will run when all is together. Say which those are.
- At the end: `gofmt -l .` says nothing and `go vet ./...` passes.

## For part 1

- `read.go` turns a line into a `Command`. Only the space separates words. Quotes are only for a NAME or CUSTOMER: `orders "placed"`,
  `"stock"`, `a"b"`, `""` and a quote that does not close are bad commands. So a word has to remember if it was quoted.
- `product P kg 1.00` is a product called `kg`: what a word is comes from its place. PRICE, DISCOUNT and the AMOUNT of `pay` are above 0; that of
  `limit` may be 0.00. A QTY of `0.000` is a bad command.

## For part 3

- Quantity by price, and what is paid by quantity, can pass 64 bits: multiply with `math/bits` or `math/big`.
- `show` with a code writes its line also if it takes nothing: `code SPRING -0.00`.
