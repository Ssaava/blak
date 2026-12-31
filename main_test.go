package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Each tests/NAME.blak must print exactly what is in tests/NAME.txt.
func TestPrograms(t *testing.T) {
	files, _ := filepath.Glob("tests/*.blak")
	if len(files) == 0 {
		t.Fatal("no test programs found")
	}
	for _, file := range files {
		want, err := os.ReadFile(strings.TrimSuffix(file, ".blak") + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		var got bytes.Buffer
		out = bufio.NewWriter(&got)
		globals = map[string]*Global{}
		setupBuiltins(nil)
		if err := runFile(file); err != nil {
			t.Errorf("%s: %s", file, err)
		}
		out.Flush()
		if got.String() != string(want) {
			t.Errorf("%s printed:\n%s\nexpected:\n%s", file, got.String(), want)
		}
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]string{
		"1 2":                        "expected a new line",
		"foo":                        "unknown name",
		"1 / 0":                      "divide by zero",
		"fn r() { return r() }\nr()": "too many nested calls",
		"[1][5]":                     "out of range",
		"print (":                    "ends too early",
		"break":                      "outside a loop",
		"x = 1":                      "unknown name",
		"num(\"a\")":                 "not a number",
	}
	for code, want := range cases {
		out = bufio.NewWriter(&bytes.Buffer{})
		globals = map[string]*Global{}
		calls = 0
		setupBuiltins(nil)
		err := run(code, ".", false)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q gave %v, expected %q", code, err, want)
		}
	}
}
