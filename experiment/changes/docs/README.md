# The shop

A program for a shop: its products, where they are, the orders of its customers, what they owe, and what it buys.

| | |
| --- | --- |
| [commands.md](commands.md) | how a line is read, the forms of its words, the errors, and a list of all the commands |
| [products.md](products.md) | products, their prices, price lists, codes, and how what an order costs is counted |
| [stock.md](stock.md) | warehouses, what there is, what is reserved, and the history of each product |
| [orders.md](orders.md) | orders, from the draft to the last parcel, those that wait, and returns |
| [accounts.md](accounts.md) | what customers owe and pay |
| [purchases.md](purchases.md) | what the shop buys |
| [reports.md](reports.md) | sales, margins, taxes, and what is short |
| [batch.md](batch.md) | several scripts at the same time |
| [server.md](server.md) | the shop for many clients at once, and its journal |

There are three ways to start it:

- `./run` reads commands from its standard input, a line each, and writes what they answer on its standard output;
- `./run a.txt b.txt` runs several scripts ([batch.md](batch.md));
- `./run serve PORT` and `./run serve PORT FILE` answer clients ([server.md](server.md)).

## What holds everywhere

Whatever is added to the shop keeps to these:

1. **What is in a warehouse only changes with a line in the history** of the product: the sum of its lines is what there is.
2. **Whenever there may be more of something free, the orders that wait are looked at,** in the same command, after what it writes.
3. **A command that answers with an error changes nothing.**
4. **A command that changes something is kept in the journal.** One that only asks is not.
5. **What an order costs is that of today while it is a draft,** and that of the moment it left the draft from then on.
6. **What clients ask at the same time does not mix:** the lines of a request run with none of another in between.
7. **What the shop does not know, it says so.** It does not count it as nothing.
