# The server

`./run serve PORT` keeps one shop, that starts empty, and answers HTTP at `127.0.0.1:PORT`, to many clients at once. When it is ready for them it writes
`ready` on its standard output. All that it answers is plain text, each line with its end. It goes on until it is stopped.

| | |
| --- | --- |
| `POST /run` | the body is a script: its commands run, and it answers what they write, always with the status 200 |
| `GET /stock` `/orders` `/orders/STATE` `/customers` `/purchases` | what that command writes |
| `GET /order/7` `/history/APPLE` `/balance/Ana` `/report/sales` | what `show 7`, `history APPLE`, `balance Ana` and `report sales` write |
| `GET /order/7/wait` | what `show 7` writes, once the order is not `waiting`; or after 2 seconds, even if it still is |
| `GET /stats` | what the clients have asked for, as below |

- What comes in a path is one word, or one name with `%20` for each of its spaces. When a `GET` answers an error, `error: no order 7` or `error: bad command`, the status is 400.
- Anything else is `not found`, with the status 404.
- **The lines of a request run together,** with none of another in between, and each request sees all that was answered before it began.
- **One that waits does not stop the others,** nor does one that is slow to send its script.

`GET /stats` counts the commands of the scripts of `POST /run` that were answered before, and those that answered with an error, as in [batch.md](batch.md):

```
requests 3
commands 40
errors 8
5 bad command
3 no product APPLE
```

`requests` are those to `POST /run`. Nothing of this is kept in the journal.

## The journal

`./run serve PORT FILE` also keeps what happens in FILE, to go on from there the next time.

- Each line of a script whose form is right and is of a command that changes something ([commands.md](commands.md)) is written in FILE, as it came, before it is
  run. Those that then answer with an error are there too, and when they run again they answer the same. Those that only ask, those that are bad commands
  and those that are nothing are not.
- When a client has its answer, its lines are in FILE.
- **If a line cannot be written,** its command does not run, and answers `error: not saved`. Nothing of it stays in FILE, and the next line is tried as any other.
- **When it starts,** FILE is run from its first line, if it exists, and nothing of that is written nor counts in `/stats`. If its last line has no end, it was cut
  while it was being written: it is taken out of FILE and does not run.
- If FILE cannot be read or made, it writes `cannot open FILE` on its standard error, with the name as it was given, and ends with the status 1, with no `ready`. If one of its lines
  is not of those that a journal has, the same with `FILE line 3 is wrong`.
