// Command strict checks a strict subset of Go: what it cannot check, it forbids.
//
//	strict ./...            go vet, and then the rules
//	go vet -vettool=$(which strict) ./...   only the rules
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/tools/go/analysis/unitchecker"

	"github.com/Ragnagrok/strict-go-experiments/rules"
)

func main() {
	args := os.Args[1:]
	for _, a := range args {
		if strings.HasPrefix(a, "-V") || a == "-flags" || strings.HasSuffix(a, ".cfg") {
			unitchecker.Main(rules.Analyzer) // go vet is who calls
		}
	}
	if len(args) == 0 {
		args = []string{"./..."}
	}
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "strict:", err)
		os.Exit(2)
	}
	code := run(append([]string{"vet"}, args...))
	if c := run(append([]string{"vet", "-vettool=" + self}, args...)); c > code {
		code = c
	}
	os.Exit(code)
}

func run(args []string) int {
	cmd := exec.Command("go", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exit):
		return exit.ExitCode()
	}
	fmt.Fprintln(os.Stderr, "strict:", err)
	return 2
}
