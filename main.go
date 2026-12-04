// Command goinit generates a Go REST API boilerplate project.
//
// Usage:
//
//	goinit -module <module path> <name or path>
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stderr))
}

func runCLI(args []string, stderr io.Writer) int {
	flags := flag.NewFlagSet("goinit", flag.ContinueOnError)
	flags.SetOutput(stderr)
	module := flags.String("module", "", "Go module path, e.g. github.com/you/myapp (required)")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: goinit -module <module path> <name>")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *module == "" || flags.NArg() != 1 {
		flags.Usage()
		return 2
	}

	logf := func(format string, a ...any) { fmt.Fprintf(stderr, format+"\n", a...) }
	if err := generate(generateParams{Module: *module, Dir: flags.Arg(0), Log: logf}); err != nil {
		fmt.Fprintf(stderr, "goinit: %v\n", err)
		return 1
	}
	logf("done: cd %s, cp .env.example .env, set JWT_SECRET (openssl rand -base64 48), then make up", flags.Arg(0))
	return 0
}
