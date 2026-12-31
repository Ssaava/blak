package main

// The command line: run a file, run a line of code, or open the prompt.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// build.sh fills in the version.
var (
	langName = "blak"
	version  = "dev"
)

// run executes source code. At the prompt, echo shows the value of expressions.
func run(source, dir string, echo bool) (err error) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(LangError)
			if !ok {
				panic(r)
			}
			err = e
		}
	}()
	c := &Compiler{dir: dir}
	var steps []Exec
	for _, n := range parse(source) {
		if echo && n.kind == "expr" {
			x := c.expr(n.kids[0])
			steps = append(steps, func(e *Env) Signal {
				if v := x(e); v.kind != Nil {
					fmt.Fprintln(out, v.show(0))
				}
				return normal
			})
		} else {
			steps = append(steps, c.stmt(n))
		}
	}
	for _, step := range steps {
		step(nil)
	}
	return nil
}

func runFile(path string) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return run(string(src), filepath.Dir(path), false)
}

func prompt() {
	fmt.Printf("%s %s. Type exit to leave.\n", langName, version)
	code := ""
	for {
		if code == "" {
			fmt.Print("> ")
		} else {
			fmt.Print(". ")
		}
		line, err := stdin.ReadString('\n')
		if err != nil && line == "" {
			fmt.Println()
			return
		}
		if code == "" && strings.TrimSpace(line) == "exit" {
			return
		}
		blank := strings.TrimSpace(line) == ""
		code += line
		calls = 0
		err = run(code, ".", true)
		out.Flush()
		if e, ok := err.(LangError); ok && e.incomplete && !blank {
			continue // wait for the rest; a blank line gives up
		}
		if err != nil {
			fmt.Println("Error:", err)
		}
		code = ""
	}
}

func main() {
	args := os.Args[1:]
	var err error
	switch {
	case len(args) == 0:
		setupBuiltins(nil)
		prompt()
	case args[0] == "--version" || args[0] == "-v":
		fmt.Println(langName, version)
	case args[0] == "--help" || args[0] == "-h":
		fmt.Printf("%[1]s program.blak    run a program\n%[1]s -e \"code\"     run a line of code\n%[1]s               open the prompt\n%[1]s --version     show the version\n", langName)
	case args[0] == "-e" && len(args) > 1:
		setupBuiltins(args[2:])
		err = run(args[1], ".", true)
	default:
		setupBuiltins(args[1:])
		err = runFile(args[0])
	}
	out.Flush()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
