package main

// STEP 1: the lexer turns source text into tokens.

import (
	"fmt"
	"strings"
	"unicode"
)

// Change a word on the left to change how your language looks.
var keywords = map[string]string{
	"let": "let", "fn": "fn", "return": "return", "if": "if", "else": "else",
	"while": "while", "for": "for", "in": "in", "break": "break",
	"continue": "continue", "print": "print", "import": "import",
	"true": "true", "false": "false", "nil": "nil",
	"and": "and", "or": "or", "not": "not",
}

type Token struct {
	kind, text string
	line       int
	newline    bool // first token on its line
}

type LangError struct {
	msg        string
	incomplete bool // the code ended too early (the prompt then asks for more)
}

func (e LangError) Error() string { return e.msg }

func fail(line int, format string, args ...any) {
	panic(LangError{msg: fmt.Sprintf("line %d: ", line) + fmt.Sprintf(format, args...)})
}

func lex(source string) []Token {
	src := []rune(strings.TrimPrefix(source, "\ufeff"))
	var out []Token
	line, newline := 1, true
	add := func(kind, text string) {
		out = append(out, Token{kind, text, line, newline})
		newline = false
	}
	for i := 0; i < len(src); {
		c := src[i]
		start := i
		switch {
		case c == '\n':
			line++
			newline = true
			i++
		case unicode.IsSpace(c):
			i++
		case c == '#':
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c >= '0' && c <= '9':
			for i < len(src) && src[i] >= '0' && src[i] <= '9' {
				i++
			}
			if i+1 < len(src) && src[i] == '.' && src[i+1] >= '0' && src[i+1] <= '9' {
				i++
				for i < len(src) && src[i] >= '0' && src[i] <= '9' {
					i++
				}
			}
			add("number", string(src[start:i]))
		case unicode.IsLetter(c) || c == '_':
			for i < len(src) && (unicode.IsLetter(src[i]) || unicode.IsDigit(src[i]) || src[i] == '_') {
				i++
			}
			word := string(src[start:i])
			if k, ok := keywords[word]; ok {
				add(k, word)
			} else {
				add("name", word)
			}
		case c == '"':
			var b strings.Builder
			i++
			for {
				if i >= len(src) || src[i] == '\n' {
					fail(line, "text is missing its closing \"")
				}
				if src[i] == '"' {
					i++
					break
				}
				if src[i] == '\\' && i+1 < len(src) {
					i++
					switch src[i] {
					case 'n':
						b.WriteRune('\n')
					case 't':
						b.WriteRune('\t')
					case '"', '\\':
						b.WriteRune(src[i])
					default:
						fail(line, "unknown escape \\%c", src[i])
					}
				} else {
					b.WriteRune(src[i])
				}
				i++
			}
			add("string", b.String())
		default:
			if i+1 < len(src) {
				two := string(src[i : i+2])
				if two == "==" || two == "!=" || two == "<=" || two == ">=" {
					add(two, two)
					i += 2
					continue
				}
			}
			if !strings.ContainsRune("+-*/%<>=(){}[],;:.", c) {
				fail(line, "unexpected character %q", string(c))
			}
			add(string(c), string(c))
			i++
		}
	}
	newline = true
	add("eof", "end of code")
	return out
}
