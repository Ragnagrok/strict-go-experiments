import re,sys
P=sys.argv[1]; W=sys.argv[2]
src=lambda f:open(f'{P}/skill/project/{f}').read().rstrip('\n')
def skill(b):
    check='strict ./... && go test ./... && go build -o NAME .' if b else 'go vet ./... && go test ./... && go build -o NAME .'
    s=f'''# Writing Go in few turns

Each turn reads again all that came before it, so what a program costs is mostly its number of turns. These steps keep it in three
or four.

1. **Read everything in one command:** the task, the spec, README.md and every file of the program and of its tests.
2. **Write every file in one command:** each new one with `cat > file.go <<'EOF'`, each change to an old one in a single `python3`
   script of replacements, and `gofmt -w . && {check}` at the end. Write the tests in the
   same command.
3. **Mend in one command** all that it says.
4. **Try it once by hand,** with a script of commands through the program, and report.

The tests are the check. A test with random input is how to try many: there is no need for a model of the program in another
language, nor to measure its speed when the task does not ask for it.
'''
    if b:
        rules=open(f'{P}/../../README.md').read(); rules=rules[rules.index('| Rule |'):rules.index('There is no comment')].rstrip()
        s+=f'''
## The rules

This is a strict subset of Go, and `strict` checks it: it is `go vet` and these rules. There is no comment that turns one off, and
files `_test.go` are not checked. Its messages say what to write instead: believe them.

{rules}
'''
    s+='''
## A project to copy from

It reads commands and answers them, with what such a program needs: commands read into a type, a state that each one changes,
errors as values, and tests by example and with random input. It passes as it is.
'''
    for f in ['main.go','loans/command.go','loans/loans.go','loans/loans_test.go']: s+=f'\n### {f}\n\n```go\n{src(f)}\n```\n'
    s+='''
## What costs a turn

- **An import or a variable that is not used does not compile.** Look at the imports of each file when a change takes code out.
- **`slices`, `maps` and `cmp` are in the standard library:** `slices.Sorted(maps.Keys(m))`, `slices.SortFunc(xs, func(a, b T) int {
  return cmp.Compare(a.N, b.N) })`, `slices.IndexFunc`, `slices.Clone`. `for i := range 10` goes from 0 to 9.
- **The order of a map is another each time:** go through its sorted keys, or keep a slice next to it.
- **Money and quantities are whole numbers** of the smallest unit, not `float64`.
- **`//` and `%` of a negative number go towards zero.** To round a half up, `(2*a + b) / (2*b)` with nothing negative.
'''.replace('`//` and','`/` and')
    if b: s+='''- **Read a map of pointers with its `ok`,** also when the key is surely there: `p, ok := m[k]`, and `if !ok { return ... }` or
  `{ continue }` in the next statement.
- **Find or create is a function of its own:** `if v, ok := m[k]; ok { return v }`, and after it make the new one, keep it and
  return it. An `if !ok { v = ... }` that goes on is refused.
- **What may not be there** is a sealed interface with a variant for nothing, a bool next to a value, as `lent` above, or a second
  result. There is no generic `Option`: the zero of a `T` is refused.
- **Every field is written,** also the zeros. If a type is made in several places, give it a function that makes it.
- **Copy before sorting or appending** to a slice that a function was given: `ys := slices.Clone(xs)`, in another variable.
'''
    return s
def readme(b):
    s='''# The stack

Go 1.27, with its standard library. It is installed.
'''
    if b: s+=f'''A strict subset of it, that a checker looks after: `strict ./...` has to pass.

    export PATH={W}/bin:$PATH
    strict ./...              # go vet, and the rules
'''
    else: s+='''
    go vet ./...              # types and more
'''
    return s+'''    go test ./...             # the tests
    go build -o shop.bin .    # an executable

[SKILL.md](SKILL.md) says how to work here in few turns, and has a project to copy from: read it first.

An executable script, `run`, in this directory, starts the program, which reads its standard input: `./run < commands`. Building
is up to you, before: `run` only starts what is built.
'''
for arm,b in (('a',0),('b',1)):
    import os
    os.makedirs(f'{P}/{arm}',exist_ok=True)
    open(f'{P}/{arm}/SKILL.md','w').write(skill(b)); open(f'{P}/{arm}/README.md','w').write(readme(b))
