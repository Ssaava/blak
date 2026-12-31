package main

// STEP 2: the parser turns tokens into a tree of nodes.

import "strconv"

type Node struct {
	kind   string
	text   string
	val    Value
	kids   []*Node
	params []string
	line   int
}

// Operators, from loosest to tightest.
var levels = [][]string{{"or"}, {"and"}, {"==", "!="}, {"<", ">", "<=", ">="}, {"+", "-"}, {"*", "/", "%"}}

type Parser struct {
	toks   []Token
	pos    int
	nested int // inside ( or [ an expression may span lines
	fns    int
	loops  int
}

func parse(source string) []*Node {
	p := &Parser{toks: lex(source)}
	var body []*Node
	for p.peek().kind != "eof" {
		body = append(body, p.statement())
	}
	return body
}

func (p *Parser) peek() Token { return p.toks[p.pos] }

func (p *Parser) next() Token {
	t := p.toks[p.pos]
	if t.kind != "eof" {
		p.pos++
	}
	return t
}

func (p *Parser) accept(kind string) bool {
	if p.peek().kind == kind {
		p.next()
		return true
	}
	return false
}

func (p *Parser) unexpected(want string) {
	t := p.peek()
	msg := "line " + strconv.Itoa(t.line) + ": unexpected " + strconv.Quote(t.text)
	if t.kind == "eof" {
		msg = "line " + strconv.Itoa(t.line) + ": the code ends too early"
	}
	if want != "" {
		msg += ", expected " + want
	}
	panic(LangError{msg, t.kind == "eof"})
}

func (p *Parser) expect(kind string) Token {
	if p.peek().kind != kind {
		p.unexpected(kind)
	}
	return p.next()
}

// continues reports whether the next token can extend the current expression.
func (p *Parser) continues() bool { return p.nested > 0 || !p.peek().newline }

func (p *Parser) end() {
	t := p.peek()
	if p.accept(";") || t.newline || t.kind == "}" {
		return
	}
	p.unexpected("a new line or ;")
}

func (p *Parser) block() *Node {
	n := &Node{kind: "block", line: p.expect("{").line}
	saved := p.nested
	p.nested = 0
	for p.peek().kind != "}" {
		if p.peek().kind == "eof" {
			p.unexpected("}")
		}
		n.kids = append(n.kids, p.statement())
	}
	p.next()
	p.nested = saved
	return n
}

func (p *Parser) loopBody() *Node {
	p.loops++
	b := p.block()
	p.loops--
	return b
}

// function parses "(a, b) { ... }"
func (p *Parser) function(name string, line int) *Node {
	n := &Node{kind: "fn", text: name, line: line}
	p.expect("(")
	for p.peek().kind != ")" {
		n.params = append(n.params, p.expect("name").text)
		if !p.accept(",") {
			break
		}
	}
	p.expect(")")
	loops := p.loops
	p.loops = 0
	p.fns++
	n.kids = []*Node{p.block()}
	p.fns--
	p.loops = loops
	return n
}

func (p *Parser) statement() *Node {
	t := p.peek()
	n := &Node{kind: t.kind, line: t.line}
	switch t.kind {
	case ";":
		p.next()
		n.kind = "block"
		return n
	case "{":
		return p.block()
	case "let":
		p.next()
		n.text = p.expect("name").text
		p.expect("=")
		n.kids = []*Node{p.expr(0)}
	case "fn":
		if p.toks[p.pos+1].kind != "name" {
			break // a nameless function used as a value
		}
		p.next()
		name := p.next().text
		return &Node{kind: "let", text: name, line: t.line, kids: []*Node{p.function(name, t.line)}}
	case "if":
		p.next()
		n.kids = []*Node{p.expr(0), p.block()}
		if p.accept("else") {
			if p.peek().kind == "if" {
				n.kids = append(n.kids, p.statement())
			} else {
				n.kids = append(n.kids, p.block())
			}
		}
		return n
	case "while":
		p.next()
		n.kids = []*Node{p.expr(0), p.loopBody()}
		return n
	case "for":
		p.next()
		n.text = p.expect("name").text
		p.expect("in")
		n.kids = []*Node{p.expr(0), p.loopBody()}
		return n
	case "break", "continue":
		if p.loops == 0 {
			fail(t.line, "%s used outside a loop", t.text)
		}
		p.next()
	case "return":
		if p.fns == 0 {
			fail(t.line, "%s used outside a function", t.text)
		}
		p.next()
		if k := p.peek(); !k.newline && k.kind != ";" && k.kind != "}" {
			n.kids = []*Node{p.expr(0)}
		}
	case "print":
		p.next()
		if k := p.peek(); !k.newline && k.kind != ";" && k.kind != "}" {
			n.kids = append(n.kids, p.expr(0))
			for p.accept(",") {
				n.kids = append(n.kids, p.expr(0))
			}
		}
	case "import":
		p.next()
		n.text = p.expect("string").text
	}
	if n.kind == t.kind && p.peek() == t { // not a keyword statement
		left := p.expr(0)
		if p.peek().kind == "=" {
			line := p.next().line
			if left.kind != "var" && left.kind != "index" {
				fail(line, "can't assign to this")
			}
			n = &Node{kind: "assign", line: line, kids: []*Node{left, p.expr(0)}}
		} else {
			n = &Node{kind: "expr", line: left.line, kids: []*Node{left}}
		}
	}
	p.end()
	return n
}

func (p *Parser) expr(level int) *Node {
	if level == len(levels) {
		return p.unary()
	}
	left := p.expr(level + 1)
	for p.continues() && contains(levels[level], p.peek().kind) {
		t := p.next()
		left = &Node{kind: "binary", text: t.kind, line: t.line, kids: []*Node{left, p.expr(level + 1)}}
	}
	return left
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func (p *Parser) unary() *Node {
	t := p.peek()
	if t.kind == "not" {
		p.next()
		return &Node{kind: "not", line: t.line, kids: []*Node{p.expr(2)}} // not a == b  means  not (a == b)
	}
	if t.kind == "-" {
		p.next()
		return &Node{kind: "neg", line: t.line, kids: []*Node{p.unary()}}
	}
	n := p.primary()
	for p.continues() {
		t := p.peek()
		if t.kind == "(" {
			p.next()
			n = &Node{kind: "call", line: t.line, kids: append([]*Node{n}, p.items(")")...)}
		} else if t.kind == "[" {
			p.next()
			p.nested++
			key := p.expr(0)
			p.nested--
			p.expect("]")
			n = &Node{kind: "index", line: t.line, kids: []*Node{n, key}}
		} else if t.kind == "." {
			p.next()
			n = &Node{kind: "index", line: t.line, kids: []*Node{n, {kind: "lit", val: str(p.expect("name").text)}}}
		} else {
			break
		}
	}
	return n
}

// items parses comma-separated expressions up to a closing bracket.
func (p *Parser) items(closer string) []*Node {
	var out []*Node
	p.nested++
	for p.peek().kind != closer {
		out = append(out, p.expr(0))
		if !p.accept(",") {
			break
		}
	}
	p.nested--
	p.expect(closer)
	return out
}

func (p *Parser) primary() *Node {
	t := p.peek()
	lit := func(v Value) *Node { return &Node{kind: "lit", val: v, line: t.line} }
	switch t.kind {
	case "number":
		p.next()
		f, _ := strconv.ParseFloat(t.text, 64)
		return lit(num(f))
	case "string":
		p.next()
		return lit(str(t.text))
	case "true", "false":
		p.next()
		return lit(boolean(t.kind == "true"))
	case "nil":
		p.next()
		return lit(Value{})
	case "name":
		p.next()
		return &Node{kind: "var", text: t.text, line: t.line}
	case "fn":
		p.next()
		return p.function("fn", t.line)
	case "(":
		p.next()
		p.nested++
		n := p.expr(0)
		p.nested--
		p.expect(")")
		return n
	case "[":
		p.next()
		return &Node{kind: "list", line: t.line, kids: p.items("]")}
	case "{":
		p.next()
		n := &Node{kind: "map", line: t.line}
		p.nested++
		for p.peek().kind != "}" {
			key := p.expr(0)
			p.expect(":")
			n.kids = append(n.kids, key, p.expr(0))
			if !p.accept(",") {
				break
			}
		}
		p.nested--
		p.expect("}")
		return n
	}
	p.unexpected("")
	return nil
}
