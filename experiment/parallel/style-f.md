**How it is written:** every function is pure. What it gives depends only on what it receives, and it changes nothing: not what it receives,
through a pointer, a map or a slice, nor anything else. The shop is a value, and a command takes one and gives another. Only `Run` reads and writes.
