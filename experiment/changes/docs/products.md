# Products and prices

- `product SKU NAME PRICE`, `product SKU NAME PRICE TAX`, and either of them with `kg` at the end: a new product, or another name, price and
  tax for the one there is. With no TAX it is `0%`, also when the product had another. With `kg` it is sold by the kilo, and PRICE is that of a kilo;
  without it, by the unit. Prices are without the tax. Error, for a product that there is: `APPLE is sold by the kilo` or `PEN is sold by the unit`, if it was
  sold in the other way.
- `bulk SKU QTY PRICE`: in an order with this many of it or more, each costs PRICE. A product may have several, each from its
  own QTY, and the one that counts is that of the largest QTY that the line reaches; given again for the same QTY, the new
  price takes the place of the old one. It stays when `product` changes the product. Error: `no product APPLE`.
- `list LIST SKU PRICE`: in that price list, the product costs PRICE. A list starts with its first price; given again for the same
  product, the new price takes the place of the old one. Error: `no product APPLE`.
- `assign CUSTOMER LIST`: the customer buys by that list from now on. `assign CUSTOMER none` is by no list, as at the start. Errors: `no customer Ana`,
  `no list TRADE`.
- `code CODE DISCOUNT SKU...`: a code for a discount, and the products that it is for; with no SKU, it is for all. DISCOUNT is a percent, from `1%` to `100%`
  and written as a TAX, or an AMOUNT. The same code given again is the new one. Error: `no product APPLE`, the first that there is not.

## What an order costs

- **The price of a line** is that of the list of its customer, if they have one and the product is in it, or else that of `product`. If the line
  reaches a `bulk` price, that one counts; but next to the price of a list, only if it is lower. The price that `show` writes is the one used.
- What a line costs is its quantity by the price, rounded.
- A code with a percent takes it from what each line that it is for costs, rounded. One with an amount takes from those lines,
  in order, all that each costs until the amount is used up, and never more than they cost.
- The net of a line is what is left. The tax of a line is that percent of its net, rounded. The tax of a rate is the sum of those of its lines.
- The total is the nets and the taxes.

The names of the products, and the prices, lists, codes and taxes of an order are those of today while it is a draft, and after that, those of the moment it was placed,
began to wait or, if it was cancelled as a draft, cancelled.
