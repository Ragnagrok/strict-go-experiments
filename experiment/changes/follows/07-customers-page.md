# What follows

1. * What was not allowed must not happen later either. A line in FILE does not say from whom it came, and runs when the server starts: one that was refused cannot be there.
   server.md: “Those that then answer with an error are there too, and when they run again they answer the same.”
   README.md: “**A command that answers with an error changes nothing.**”

   ```
   POST /run
   > product PEN Pen 2.00
   > receive PEN 5
   > order Bo
   order 1
   > add 1 PEN 1
   POST /run/Ana
   > cancel 1
   error: not allowed
   > pay Ana 100.00
   error: not allowed
   > receive PEN 50
   error: not allowed
   > order Ana
   order 2
   (stop it, and start it again with the same FILE)
   GET /orders
   1 Bo draft 2.00
   2 Ana draft 0.00
   GET /stock
   PEN 5
   GET /balance/Ana
   Ana owes nothing
   ```

2. * The name in the path can have spaces, and it is the same customer as the one between quotes.
   server.md: “What comes in a path is one word, or one name with `%20` for each of its spaces.”
   accounts.md: “The same name is the same customer.”

   ```
   POST /run/Ana%20Paz
   > order "Ana Paz"
   order 1
   > balance "Ana Paz"
   Ana Paz owes nothing
   > order Ana
   error: not allowed
   > show 1
   order 1 Ana Paz: draft
   total 0.00
   ```

3. The commands that only ask are refused too, as they tell of others; but a line of a wrong form is a bad command, whoever sends it, and one that is nothing is nothing.
   commands.md: “If the line is not of the form that these pages give for a command, with nothing more and nothing less, it is `error: bad command`.”

   ```
   POST /run/Ana
   > customers
   error: not allowed
   > report sales
   error: not allowed
   > report nothing
   error: bad command
   > receive PEN
   error: bad command
   > # hello
   > ship 9
   error: not allowed
   > show 9
   error: no order 9
   ```

4. * An order of another is refused before anything that would tell something of it, such as its state.
   commands.md: “the errors of each command are tried in the order in which its page gives them”

   ```
   POST /run
   > product PEN Pen 2.00
   > receive PEN 5
   > order Bo
   order 1
   > add 1 PEN 1
   > place 1
   POST /run/Ana
   > add 1 NOPE 1
   error: not allowed
   > place 1
   error: not allowed
   > show 1
   error: not allowed
   ```

5. The refused ones are commands that answered with an error, and the lines that ran are all of one request.
   server.md: “`GET /stats` counts the commands of the scripts of `POST /run` that were answered before, and those that answered with an error”
   README.md: “the lines of a request run with none of another in between”

   ```
   POST /run/Ana
   > order Ana
   order 1
   > customers
   error: not allowed
   > stock
   error: not allowed
   GET /stats
   requests 1
   commands 3
   errors 2
   2 not allowed
   ```

6. What they are allowed does all that it does for anybody, also to the orders of others: a `cancel` places the ones that wait, and says so.
   orders.md: “it writes `order 7 placed`, after what the command writes”

   ```
   POST /run
   > product PEN Pen 2.00
   > receive PEN 1
   > order Ana
   order 1
   > add 1 PEN 1
   > place 1
   > order Bo
   order 2
   > add 2 PEN 1
   > place 2
   order 2 waits for PEN
   POST /run/Ana
   > cancel 1
   order 2 placed
   ```
