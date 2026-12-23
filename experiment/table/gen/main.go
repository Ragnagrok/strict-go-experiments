// Command table turns a table of commands into Go: `table shop/shop.table` writes shop/shop_table.go.
// What the table says is in ../t/SKILL.md. Expressions are Go, and are not looked at here: a `//line` before each one makes
// the Go compiler talk of the lines of the table.
package main

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type form struct{ name, typ, pattern, parse string }

type arg struct {
	name, form, missing string
	optional, rest      bool
}

type step struct {
	line                int
	verb, body, message string
}

type command struct {
	line  int
	name  string
	args  []arg
	steps []step
}

type table struct {
	pkg, file, receiver string
	forms               map[string]form
	order               []string
	states              []struct {
		typ   string
		names []string
	}
	commands []command
}

var (
	argForm = regexp.MustCompile(`^(?:([a-z]\w*):)?([A-Z][A-Z0-9_]*)(\.\.\.)?$`)
	inForm  = regexp.MustCompile(`^(.+?) in ([a-z]\w*(?:\s*,\s*[a-z]\w*)*)$`)
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: table FILE.table")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(path string) error {
	text, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	t := &table{pkg: filepath.Base(filepath.Dir(abs)), file: filepath.Base(path), forms: map[string]form{}}
	for i, line := range strings.Split(string(text), "\n") {
		if err := t.read(i+1, line); err != nil {
			return fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
	}
	if t.receiver == "" {
		return fmt.Errorf("%s: there is no `on TYPE`", path)
	}
	source := t.write()
	pretty, err := format.Source(source)
	if err != nil { // an expression that is not Go: let the compiler say it, with the line of the table
		pretty = source
	}
	return os.WriteFile(strings.TrimSuffix(path, ".table")+"_table.go", pretty, 0o644)
}

func (t *table) read(n int, line string) error {
	body := strings.TrimSpace(line)
	if body == "" || strings.HasPrefix(body, "#") {
		return nil
	}
	verb, rest, _ := strings.Cut(body, " ")
	rest = strings.TrimSpace(rest)
	if line[0] == ' ' || line[0] == '\t' {
		if len(t.commands) == 0 {
			return fmt.Errorf("a step outside a command")
		}
		return t.step(n, verb, rest)
	}
	switch verb {
	case "on":
		t.receiver = rest
	case "form":
		return t.form(rest)
	case "states":
		typ, names, ok := strings.Cut(rest, "=")
		if !ok {
			return fmt.Errorf("states TYPE = one two three")
		}
		t.states = append(t.states, struct {
			typ   string
			names []string
		}{strings.TrimSpace(typ), strings.Fields(names)})
		name := strings.ToUpper(strings.TrimSpace(typ))
		t.forms[name] = form{name: name, typ: strings.TrimSpace(typ), pattern: strings.Join(strings.Fields(names), "|")}
		t.order = append(t.order, name)
	case "command":
		return t.command(n, rest)
	default:
		return fmt.Errorf("%q is none of: on, form, states, command", verb)
	}
	return nil
}

// form NAME TYPE /PATTERN/ PARSE, or form NAME TYPE text
func (t *table) form(rest string) error {
	name, more, _ := strings.Cut(rest, " ")
	typ, third, _ := strings.Cut(strings.TrimSpace(more), " ")
	third = strings.TrimSpace(third)
	if third == "" {
		return fmt.Errorf("form NAME TYPE /pattern/ [function], or form NAME TYPE text")
	}
	x := form{name: name, typ: typ}
	if third != "text" {
		end := strings.LastIndex(third, "/")
		if third[0] != '/' || end == 0 {
			return fmt.Errorf("the pattern of %s goes between / and /", x.name)
		}
		x.pattern, x.parse = third[1:end], strings.TrimSpace(third[end+1:])
		if _, err := regexp.Compile(x.pattern); err != nil {
			return err
		}
	}
	t.forms[x.name] = x
	t.order = append(t.order, x.name)
	return nil
}

func (t *table) command(n int, rest string) error {
	name, args, _ := strings.Cut(rest, " ")
	c := command{line: n, name: name}
	for args = strings.TrimSpace(args); args != ""; args = strings.TrimSpace(args) {
		var a arg
		word := ""
		if args[0] == '[' {
			end := strings.Index(args, "]")
			if end < 0 {
				return fmt.Errorf("a [ with no ]")
			}
			word, args, a.optional = args[1:end], args[end+1:], true
			if w, missing, ok := strings.Cut(word, "="); ok {
				word, a.missing = strings.TrimSpace(w), strings.TrimSpace(missing)
			}
		} else {
			word, args, _ = strings.Cut(args, " ")
		}
		m := argForm.FindStringSubmatch(strings.TrimSpace(word))
		if m == nil {
			return fmt.Errorf("%q is not FORM, name:FORM, [FORM], [FORM = go] nor FORM...", word)
		}
		a.name, a.form, a.rest = m[1], m[2], m[3] != ""
		if a.name == "" {
			a.name = strings.ToLower(a.form)
		}
		if _, ok := t.forms[a.form]; !ok {
			return fmt.Errorf("there is no form %s above", a.form)
		}
		c.args = append(c.args, a)
	}
	t.commands = append(t.commands, c)
	return nil
}

func (t *table) step(n int, verb, rest string) error {
	s := step{line: n, verb: verb, body: rest}
	switch verb {
	case "let", "need":
		if i := strings.LastIndex(rest, " : "); i >= 0 {
			s.body, s.message = strings.TrimSpace(rest[:i]), strings.TrimSpace(rest[i+3:])
		}
		if verb == "let" && !strings.Contains(s.body, "=") {
			return fmt.Errorf("let NAME = go : message")
		}
	case "do", "say", "answer":
	default:
		return fmt.Errorf("%q is none of: let, need, do, say, answer", verb)
	}
	c := &t.commands[len(t.commands)-1]
	c.steps = append(c.steps, s)
	return nil
}

func title(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// template makes `order {order} is {o.state}` the arguments of a Sprintf.
func template(s string) string {
	var f strings.Builder
	var values []string
	for s != "" {
		before, after, ok := strings.Cut(s, "{")
		f.WriteString(strings.ReplaceAll(before, "%", "%%"))
		if !ok {
			break
		}
		value, rest, _ := strings.Cut(after, "}")
		f.WriteString("%v")
		values, s = append(values, value), rest
	}
	return strings.Join(append([]string{fmt.Sprintf("%q", f.String())}, values...), ", ")
}

func (t *table) write() []byte {
	var b bytes.Buffer
	p := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	gen := strings.TrimSuffix(t.file, ".table") + "_table.go"
	p("// Code generated by table from %s. DO NOT EDIT.\n\npackage %s\n", t.file, t.pkg)
	p("import (\n\"errors\"\n\"fmt\"\n\"regexp\"\n\"strings\"\n)\n")
	for _, s := range t.states {
		p("type %s string\n\nconst (", s.typ)
		for _, n := range s.names {
			p("%s %s = %q", title(n), s.typ, n)
		}
		p(")\n")
	}
	for _, n := range t.order {
		f := t.forms[n]
		if f.pattern != "" {
			p("var form%s = regexp.MustCompile(`^(?:%s)$`)\n", n, f.pattern)
		}
		p("func read%s(w tableWord) (v %s, ok bool) {", n, f.typ)
		switch {
		case f.pattern == "":
			p("return %s(w.text), true", f.typ)
		case f.parse == "":
			p("return %s(w.text), !w.quoted && form%s.MatchString(w.text)", f.typ, n)
		default:
			p("if w.quoted || !form%s.MatchString(w.text) {\nreturn v, false\n}\nreturn %s(w.text)", n, f.parse)
		}
		p("}\n")
	}
	p("%s", support)
	p("// Do answers a line. An error changes nothing, if no step after a `do` fails.")
	p("func (s %s) Do(line string) (string, error) {", t.receiver)
	p("words, ok := tableWords(line)\nif !ok {\nreturn \"\", errBadCommand\n}\nif len(words) == 0 {\nreturn \"\", nil\n}")
	p("if words[0].quoted {\nreturn \"\", errBadCommand\n}\nswitch args := words[1:]; words[0].text {")
	for _, c := range t.commands {
		p("case %q:\nreturn s.do%s(args)", c.name, title(c.name))
	}
	p("default:\nreturn \"\", errBadCommand\n}\n}\n")
	for _, c := range t.commands {
		p("func (s %s) do%s(args []tableWord) (string, error) {\nvar out strings.Builder", t.receiver, title(c.name))
		for _, a := range c.args {
			f := t.forms[a.form]
			switch {
			case a.rest:
				p("var %s []%s\nfor len(args) > 0 {\nv, ok := read%s(args[0])\nif !ok {\nreturn \"\", errBadCommand\n}", a.name, f.typ, a.form)
				p("%s, args = append(%s, v), args[1:]\n}", a.name, a.name)
			case a.optional:
				p("var %s %s", a.name, f.typ)
				if a.missing != "" {
					p("//line %s:%d\n%s = %s\n//line %s:1", t.file, c.line, a.name, a.missing, gen)
				}
				p("if len(args) > 0 {\nif v, ok := read%s(args[0]); ok {\n%s, args = v, args[1:]\n}\n}", a.form, a.name)
			default:
				p("if len(args) == 0 {\nreturn \"\", errBadCommand\n}\n%s, ok := read%s(args[0])\nif !ok {\nreturn \"\", errBadCommand\n}\nargs = args[1:]", a.name, a.form)
			}
			p("_ = %s", a.name)
		}
		p("if len(args) > 0 {\nreturn \"\", errBadCommand\n}")
		for _, s := range c.steps {
			p("//line %s:%d", t.file, s.line)
			switch s.verb {
			case "let":
				name, value, _ := strings.Cut(s.body, "=")
				name = strings.TrimSpace(name)
				if s.message == "" {
					p("%s, err%d := %s", name, s.line, strings.TrimSpace(value))
					p("if err%d != nil {\nreturn \"\", err%d\n}", s.line, s.line)
				} else {
					p("%s, ok%d := %s", name, s.line, strings.TrimSpace(value))
					p("if !ok%d {\nreturn \"\", fmt.Errorf(%s)\n}", s.line, template(s.message))
				}
				if name != "_" {
					p("_ = %s", name)
				}
			case "need":
				cond := s.body
				if m := inForm.FindStringSubmatch(cond); m != nil {
					var any []string
					for _, n := range strings.Split(m[2], ",") {
						any = append(any, m[1]+" == "+title(strings.TrimSpace(n)))
					}
					cond = strings.Join(any, " || ")
				}
				if s.message == "" {
					p("if err := %s; err != nil {\nreturn \"\", err\n}", cond)
				} else {
					p("if !(%s) {\nreturn \"\", fmt.Errorf(%s)\n}", cond, template(s.message))
				}
			case "do":
				p("%s", s.body)
			case "say":
				p("fmt.Fprintf(&out, %s)\nout.WriteByte('\\n')", template(s.body))
			case "answer":
				p("out.WriteString(%s)", s.body)
			}
		}
		p("//line %s:1\nreturn out.String(), nil\n}\n", gen)
	}
	return b.Bytes()
}

const support = `var errBadCommand = errors.New("bad command")

type tableWord struct {
	text   string // without the quotes
	quoted bool
}

// tableWords has no words for a line that is blank or a comment, and is false if there is a quote where it cannot be.
func tableWords(line string) ([]tableWord, bool) {
	var words []tableWord
	if strings.HasPrefix(strings.TrimLeft(line, " "), "#") {
		return nil, true
	}
	for {
		line = strings.TrimLeft(line, " ")
		if line == "" {
			return words, true
		}
		if quoted, ok := strings.CutPrefix(line, "\""); ok {
			text, rest, closed := strings.Cut(quoted, "\"")
			if !closed || text == "" || rest != "" && rest[0] != ' ' {
				return nil, false
			}
			words, line = append(words, tableWord{text, true}), rest
			continue
		}
		text, rest, _ := strings.Cut(line, " ")
		if strings.Contains(text, "\"") {
			return nil, false
		}
		words, line = append(words, tableWord{text, false}), rest
	}
}
`
