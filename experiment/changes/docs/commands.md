# Lines and commands

- A line with nothing but spaces, or whose first character that is not a space is `#`, is nothing.
- The words of a line are separated by spaces, one or more. A NAME can also go between double quotes, `"Blue pen"`, and then
  it may have spaces; it has at least one character, and no quotes inside. A quote anywhere else is a bad command. What is
  written of a name never has the quotes.
- Commands are in small letters. Only a NAME, a CUSTOMER or a SUPPLIER can go between quotes.

| | |
| --- | --- |
| SKU, W, CODE, LIST | a capital letter, and then capital letters, digits and `-`: `APPLE`, `T-SHIRT2` |
| ORDER, PURCHASE | a whole number of one to six digits that does not start with 0 |
| QTY | above 0: one to six digits, which do not start with 0 unless they are just a 0, and then, or not, a point and one to three digits: `3`, `2.5`, `0.125`, `1.50` |
| AMOUNT, PRICE, COST | money: one to seven digits, which do not start with 0 unless they are just a 0, a point, and two digits: `1.50`, `0.05`, `1200.00`. It is above 0.00, but where it says that it may be 0.00 |
| TAX | a percent, a whole number from `0%` to `100%`, with no 0 at the start but for `0%` |
| NAME, CUSTOMER, SUPPLIER | a word, or a text between quotes |

## Errors

When something is wrong, the command writes one line, `error: ` and why, and changes nothing. If the line is not of the form
that these pages give for a command, with nothing more and nothing less, it is `error: bad command`. If it is, the errors of
each command are tried in the order in which its page gives them.

**What is sold by the unit has whole quantities.** In any command, a QTY that is not whole, of a product that is sold by the
unit, is the error `PEN is sold by the unit`. It comes after those of what there is not (the order, the product, the supplier, the purchase, the
warehouse) and before the others. Only in `return` it also comes after that of the state and after `order 7 has no PEN`.

## What is written

- Money has two digits after the point: `0.05`, `1200.00`; below zero, `-2.00`.
- A quantity of what is sold by the kilo has ` kg` after it, and no decimals that say nothing: `2.5 kg`, `3 kg`, `0.125 kg`, `0 kg`. That of the rest is a
  whole number: `3`.
- All that is rounded is rounded to the cent, a half up.
- "In the order of their names" is by the code of each character.

## All the commands

Those that change something are kept in the [journal](server.md), and the others only ask.

| Change something | | Only ask | |
| --- | --- | --- | --- |
| `product` `bulk` `code` `list` `assign` | [products](products.md) | `stock` `history` | [stock](stock.md) |
| `warehouse` `receive` `move` `minimum` | [stock](stock.md) | `show` `orders` | [orders](orders.md) |
| `order` `add` `remove` `use` `place` `ship` `cancel` `return` | [orders](orders.md) | `balance` `customers` | [accounts](accounts.md) |
| `pay` `limit` | [accounts](accounts.md) | `purchases` | [purchases](purchases.md) |
| `supplier` `buy` `arrive` `drop` | [purchases](purchases.md) | `report` | [reports](reports.md) |
