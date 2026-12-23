# Twenty mistakes in the shop

## A. A missing value

**A1. Cancelling a sending order that has no code.**
When `cancel` is of an order that is sending, the code and the taxes are counted again on what did leave. That recount takes the discount code kept in the order when it was placed and reads its discount directly, though the order may have none. Situation: PEN has 2 in MAIN and 2 in SOUTH; `order Ana`, `add 1 PEN 4`, `place 1`, `ship 1 MAIN`, `cancel 1`, with no `use` anywhere. The program crashes instead of leaving the order `shipped` with 2 PEN.

**A2. A limit for a customer that there is not.**
`limit CUSTOMER AMOUNT` looks for the account of the customer by name and writes the limit in what it found, without looking at whether it found anything. A customer who has no order has no account. In a new shop, `limit Ana 10.00` crashes instead of answering `error: no customer Ana`.

**A3. Moving from a warehouse that never had the product.**
Each product keeps how many there are and how many are reserved for each warehouse, and a warehouse only has an entry there once some of the product has arrived at it. `move` takes the entry of FROM and works out what is free from it, as if there always was one. With `product APPLE Apple 1.00`, `warehouse SOUTH`, `receive APPLE 5`, the command `move APPLE 1 SOUTH MAIN` crashes instead of answering `error: not enough APPLE in SOUTH`.

**A4. A line that reaches none of the bulk quantities.**
To price a line, the code looks among the `bulk` prices of the product for the one with the largest QTY that the line reaches, and uses the price of the one found. It only goes to the normal price when the product has no `bulk` prices at all, and forgets that the search may find none. With `product APPLE Apple 1.50`, `bulk APPLE 10 1.00`, `order Ana`, `add 1 APPLE 3`, the command `show 1` crashes or gives a senseless price, instead of using 1.50.

## B. A forgotten case

**B1. What a customer owes leaves out the orders that wait.**
The sum of what a customer owes goes through their orders and decides by the state of each one: it adds those that are placed, sending or shipped, and everything else counts as nothing. The state `waiting` falls in that rest, though a waiting order is owed too. With no APPLE in the shop, after `order Ana`, `add 1 APPLE 2`, `place 1` (which waits), `balance Ana` answers `Ana owes nothing`, and later orders of Ana get past a limit that they should not.

**B2. A code for all the products.**
The function that says whether a code is for a line looks for the SKU of the line in the list of products of the code. It does not deal with the code that was given with no SKU, whose list is empty and which is for all: for that one it always says no. After `code SPRING 10%` and `use 1 SPRING`, `show 1` takes nothing off any line and the total is too high.

**B3. Parcels of what is sold by the kilo.**
The code that writes the lines of the parcels, for `ship` and for `show`, writes every quantity as that of a product sold by the unit, and has no case for those sold by the kilo. The lines of the order and `stock` are right. An order with 1.25 kg of APPLE that is shipped from MAIN writes `parcel 1 from MAIN: 1.25 APPLE` instead of `parcel 1 from MAIN: 1.25 kg APPLE`.

**B4. Shipping the rest of an order that is sending.**
The check of the state in `ship` lets through only the orders that are `placed`, and treats all the other states as errors; `sending` was not thought of when it was added. An order with reservations in MAIN and SOUTH is sent in part with `ship 1 MAIN`, and then `ship 1` or `ship 1 SOUTH` answers `error: order 1 is sending`. The rest of the order can never leave, and stays reserved.

## C. An ignored failure

**C1. A script that cannot be read passes for an empty one.**
When the program is run with files, the task of each script reads its file and then goes through the lines it got. If the reading fails, the failure is dropped and the task goes on with no lines. `./run a.txt no.txt`, where `no.txt` does not exist, writes `no.txt: 0 commands, 0 errors` instead of `no.txt: cannot be read`.

**C2. A quantity that is not a number.**
In `add`, the text of QTY is given to the function that turns it into a quantity, which tells whether it could. `add` does not look at that, and goes on with the quantity it got, which is zero when the text was bad. `add 1 APPLE 12a` answers nothing and leaves in the order a line of 0 x APPLE, instead of answering `error: bad command`, and an order that should be empty can then be placed.

**C3. Waiting orders placed though the reservation failed.**
After a `receive`, a `return` or a `cancel`, the code goes through the waiting orders and calls, for each, the same function that `place` uses to reserve, which answers whether there was enough. Here the answer is not looked at: the order is made `placed`, taken out of the waiting ones, and `order 1 placed` is written. With order 1 waiting for 5 APPLE and none in the shop, `receive APPLE 2` writes `order 1 placed`, with nothing reserved for it.

**C4. A code that is kept after its error.**
`code` goes through the SKUs it was given to check that each product exists. When one does not, it writes `error: no product PLUM`, but goes on with the rest of the SKUs and at the end keeps the code as if all had been right. After `code SPRING 10% PLUM APPLE`, `use 1 SPRING` is accepted instead of answering `error: no code SPRING`, and if there was a SPRING before, its discount has been replaced.

## D. Data changed by who should not

**D1. A placed order that shares the product with the shop.**
When an order is placed, each line has to keep the name, the price and the tax of that moment. The code keeps in the line the very same product record that the shop has, not a copy, and `product` for a SKU that there is changes that record in place. After `place 1`, `product APPLE "Green apple" 9.00` changes the name, the price and the total that `show 1` writes for the placed order, and with them what the customer owes.

**D2. A discount of an amount that is used up by looking at it.**
To share a discount of an amount among the lines, the function that counts an order goes line by line and subtracts what each one takes from the amount that is left. It does the subtraction on the amount in the code itself, which belongs to the shop, and not on a number of its own. With `code GIFT 5.00`, `use 1 GIFT` and an order of 8.00, the first `show 1` has `code GIFT -5.00` and the second takes nothing off; any other draft with GIFT loses its discount too.

**D3. The taxes put the lines of the order in another order.**
To write a `tax` line for each rate from the lowest, the code that counts the taxes sorts the lines by their rate and then goes through them in groups. It sorts the list of lines of the order itself, which has to stay in the order in which they were added. In a draft with APPLE at 21% added first and PEN at 10% after, `show 1` twice writes PEN before APPLE the second time, and from then on `place`, the parcels and the discounts of an amount follow the wrong order too.

**D4. The list of waiting orders changes while it is gone through.**
After a `receive`, the code goes through the list of waiting orders from the first, and when one can be placed, the function that places it takes it out of that same list, in the middle of the pass. The orders behind it move one place forward, and the next one is skipped. With orders 1 and 2 waiting for 1 APPLE each, `receive APPLE 2` writes only `order 1 placed`; order 2 goes on waiting, though there is enough for it, until some later command.

## E. Concurrency

**E1. The counts of the errors, shared by all the scripts.**
All the scripts that run at the same time add their errors to a single table, from the text of the error to how many times it came. Each one reads the count of the text, adds one and writes it back directly in the table, while the others do the same. With four files of thousands of bad commands each, some additions are lost and `bad command` comes out with fewer than there were, not matching the errors of the lines of the files; or the table is broken and the program crashes.

**E2. One order counter for all the shops.**
The number of the next order is kept in one place for the whole program, and not in each shop, from when there was only one shop. When several scripts run at the same time, they all take their numbers from it. If `a.txt` and `b.txt` both have `order Ana`, `add 1 APPLE 1`, `place 1`, the order of one of them is number 2, and its commands on order 1 count errors `no order 1` that should not be there; which file has them changes from one run to the next.

**E3. The summary does not wait for all the scripts.**
The main task starts the first four scripts, and each time one ends, the next file is started in its place. Before writing the summary it waits for four scripts to end, the number that run at once, and not for as many as there are files. With six files of which some are long, the summary is written while the last ones are still running: their lines have counts that are too low, or 0, and so do the errors and the total.

**E4. A place that is never given back.**
To run up to four scripts at once there are four places: each script waits for a free one before it starts, and gives it back after its last command. When the file cannot be read, the task notes `cannot be read` and ends early, without giving its place back. With four files that do not exist followed by one that does, `./run n1.txt n2.txt n3.txt n4.txt a.txt`, no place is left once those four have run, `a.txt` waits forever, and the program hangs with nothing written.
