# Exchanges

Who brings something back often wants another thing. `exchange ORDER SKU QTY OTHER`, where OTHER is a SKU, is a `return ORDER SKU QTY`, and then a new order of the same customer, with QTY of
OTHER, that is placed and sent, before any that waits. It writes what `return`, `order`, `place` and `ship` write:

```
refund 1.50
order 8
parcel 1 from MAIN: 1 PEN
```

It is all or nothing. Its errors are all those of `return`, then all those of `add`, then those of `place`, and last, if the new order would have to wait, `not enough PEN`.
