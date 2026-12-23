# Twelve changes

| | Name | Kind | What is easiest to forget |
| --- | --- | --- | --- |
| 01 | [An order of nobody](01-nobody.md) | a value that may be missing | nobody is no customer; `order` alone goes in the journal |
| 02 | [A cost that comes later](02-cost-later.md) | a value that may be missing | the last arrival's cost is unknown, not the one before |
| 03 | [By the metre](03-metre.md) | one case more | ` m` in errors, purchases and `report short`; three ways |
| 04 | [Orders put aside](04-hold.md) | one case more | still reserved, owed and open; cancelling it frees stock |
| 05 | [Several orders placed together](05-place-several.md) | something that can fail | earlier ones become drafts again, and their lines go unwritten |
| 06 | [Exchanges](06-exchange.md) | something that can fail | undoing the return; looking at waiting orders only at the end |
| 07 | [The customers' own page](07-customers-page.md) | several clients, or who should not | a refused line in the journal runs at restart |
| 08 | [To try something out](08-try.md) | several clients, or who should not | journal, `/stats`, order numbers, the queue, and other clients meanwhile |
| 09 | [Goods that came bad](09-reject.md) | what the program means | the purchase goes back a state, and is coming again |
| 10 | [What delivery costs](10-delivery.md) | what the program means | limit, `report taxes` at 0%, and the total of sales |
| 11 | [A code once for each customer](11-once.md) | what the program means | cancelling gives it back, unless a part had been sent |
| 12 | [The same customer, twice](12-merge.md) | what the program means | payments go too; drafts change price; the old name starts clean |

In the examples, a line that starts with `> ` is a command, and what follows it is all that it answers. Each example starts with an empty shop. Those with `POST` and `GET` are of a server with a FILE:
the commands below a `POST` are one request, and what is below a `GET` is its answer.
