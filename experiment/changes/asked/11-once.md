# A code once for each customer

Some codes are to welcome people, and there are customers who use them every week. With `once` after the discount, `code HELLO 10% once` or `code HELLO 10% once APPLE PEN`, each customer can use the code in only one order.

An order uses its code from when it is placed, also if it has to wait, and no longer does if it is `cancelled`. `place` answers `error: Ana Paz has used HELLO`, after `order 7 is empty` and before that of the limit. It is only looked at there. What counts is the name of the code, though it was given again since, and whether it is `once` today.
