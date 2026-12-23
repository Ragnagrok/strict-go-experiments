# The customers' own page

Customers will write their orders themselves. `POST /run/Ana` takes a script as `POST /run` does, and counts in `/stats` as one, but it comes from Ana. Its lines can be only `order Ana`, `balance Ana`, and `show`, `add`, `remove`, `use`, `place` and `cancel` of an order of Ana.

A line of the right form that is anything else does not run, and answers `error: not allowed`, before any other error. For those six, an order that there is not is `error: no order 7`, as always.
