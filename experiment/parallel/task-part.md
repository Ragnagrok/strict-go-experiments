# The task

Four are writing the program of SPEC.md at the same time, each in a copy of this directory. PARTS.md says what each part does. **You are
part NUMBER.** Your files are in `shop/`, with the signatures written and `panic` as the body: write what they say. README.md says the stack.

- Change only the files of your part. Do not change the signatures nor the types, which the others are using. You may add functions
  and types that only your part uses, with names that begin with something of yours, so that they do not clash with those of the others.
- STYLE
- Write tests of your part, in `shop/partNUMBER_test.go`, that do not call what the others are writing, which panics here.
- It has to pass `go vet ./...` and its own tests. When it is put together with the others, someone will compare what the program writes
  with SPEC.md, character by character.
- Be quick: the others are waited for, and so are you.
