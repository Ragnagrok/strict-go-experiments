# Orders put aside

Sometimes the customer calls and asks us to keep their order for some days. `hold ORDER` puts aside an order that is placed: its state is then `held`, and it cannot be sent. `resume ORDER` makes it `placed` again.

`held` is one more state, wherever a state is written or asked for. In all the rest, an order put aside is as one that is placed.

Errors of `hold`: `no order 7`, `order 7 is draft` (if it is not placed). Errors of `resume`: `no order 7`, `order 7 is placed` (if it is not held).
