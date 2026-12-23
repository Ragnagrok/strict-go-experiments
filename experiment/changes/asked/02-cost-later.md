# A cost that comes later

Some suppliers say what they charge only after we have asked. In `buy`, the COST may be `unknown`: `buy Acme APPLE 10 unknown`, or `buy Acme APPLE 10 unknown SOUTH`. `purchases` writes
it so: `1 Acme asked 10 kg APPLE at unknown`.

`cost PURCHASE COST` says it once we know, or puts right the one that there was, whatever state the purchase is in. From then on, it is as if it had been bought at that cost. Here COST is always money. Error: `no purchase 3`.
