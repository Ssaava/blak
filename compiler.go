package main

// STEP 3: the compiler turns each node into a ready-to-run Go function.
// Variables get numbered slots up front, so no names are looked up at run time.

import (
	"bufio"
	"math"
	"os"
	"path/filepath"
)

type Signal uint8

const (
	normal Signal = iota
	breaking
	continuing
	returning
)

type Eval func(*Env) Value
type Exec func(*Env) Signal

type Env struct {
	vals   []Value
	parent *Env
}

type Scope struct {
	names  map[string]int
	size   int
	parent *Scope
}

type Global struct {
	val Value
	set bool
}

var (
	globals  = map[string]*Global{}
	imported = map[string]bool{}
	out      = bufio.NewWriter(os.Stdout)
	result   Value // carries the value of "return"
	calls    int
)

const maxCalls = 10000

func global(name string) *Global {
	g := globals[name]
	if g == nil {
		g = &Global{}
		globals[name] = g
	}
	return g
}

type Compiler struct {
	scope *Scope
	dir   string // imports are found relative to this folder
}

func (c *Compiler) push() *Scope {
	c.scope = &Scope{names: map[string]int{}, parent: c.scope}
	return c.scope
}

func (c *Compiler) pop() { c.scope = c.scope.parent }

func (s *Scope) declare(name string) int {
	if slot, ok := s.names[name]; ok {
		return slot
	}
	s.names[name] = s.size
	s.size++
	return s.size - 1
}

func (c *Compiler) find(name string) (depth, slot int, ok bool) {
	for s := c.scope; s != nil; s = s.parent {
		if slot, ok := s.names[name]; ok {
			return depth, slot, true
		}
		depth++
	}
	return 0, 0, false
}

func (c *Compiler) block(n *Node) Exec {
	needsScope := false
	for _, k := range n.kids {
		needsScope = needsScope || k.kind == "let"
	}
	if !needsScope {
		return c.sequence(n.kids)
	}
	scope := c.push()
	body := c.sequence(n.kids)
	c.pop()
	return func(e *Env) Signal { return body(&Env{make([]Value, scope.size), e}) }
}

func (c *Compiler) sequence(nodes []*Node) Exec {
	var steps []Exec
	for _, k := range nodes {
		steps = append(steps, c.stmt(k))
	}
	if len(steps) == 1 {
		return steps[0]
	}
	return func(e *Env) Signal {
		for _, step := range steps {
			if s := step(e); s != normal {
				return s
			}
		}
		return normal
	}
}

func (c *Compiler) stmt(n *Node) Exec {
	line := n.line
	switch n.kind {
	case "block":
		return c.block(n)
	case "expr":
		x := c.expr(n.kids[0])
		return func(e *Env) Signal { x(e); return normal }
	case "let":
		if c.scope == nil {
			g, x := global(n.text), c.expr(n.kids[0])
			return func(e *Env) Signal { g.val = x(e); g.set = true; return normal }
		}
		var slot int
		var x Eval
		if n.kids[0].kind == "fn" { // a function can see its own name
			slot = c.scope.declare(n.text)
			x = c.expr(n.kids[0])
		} else {
			x = c.expr(n.kids[0])
			slot = c.scope.declare(n.text)
		}
		return func(e *Env) Signal { e.vals[slot] = x(e); return normal }
	case "assign":
		return c.assign(n)
	case "print":
		var xs []Eval
		for _, k := range n.kids {
			xs = append(xs, c.expr(k))
		}
		return func(e *Env) Signal {
			for i, x := range xs {
				v := x(e)
				if i > 0 {
					out.WriteByte(' ')
				}
				out.WriteString(v.String())
			}
			out.WriteByte('\n')
			return normal
		}
	case "if":
		cond, then := c.expr(n.kids[0]), c.stmt(n.kids[1])
		other := Exec(func(*Env) Signal { return normal })
		if len(n.kids) > 2 {
			other = c.stmt(n.kids[2])
		}
		return func(e *Env) Signal {
			if cond(e).truthy() {
				return then(e)
			}
			return other(e)
		}
	case "while":
		cond, body := c.expr(n.kids[0]), c.stmt(n.kids[1])
		return func(e *Env) Signal {
			for cond(e).truthy() {
				if s := body(e); s == breaking {
					break
				} else if s == returning {
					return s
				}
			}
			return normal
		}
	case "for":
		seq := c.expr(n.kids[0])
		c.push().declare(n.text)
		body := c.stmt(n.kids[1])
		c.pop()
		return func(e *Env) Signal {
			items := iterate(seq(e), line)
			for _, item := range items {
				if s := body(&Env{[]Value{item}, e}); s == breaking {
					break
				} else if s == returning {
					return s
				}
			}
			return normal
		}
	case "break":
		return func(*Env) Signal { return breaking }
	case "continue":
		return func(*Env) Signal { return continuing }
	case "return":
		if len(n.kids) == 0 {
			return func(*Env) Signal { result = Value{}; return returning }
		}
		x := c.expr(n.kids[0])
		return func(e *Env) Signal { result = x(e); return returning }
	case "import":
		path := n.text
		if !filepath.IsAbs(path) {
			path = filepath.Join(c.dir, path)
		}
		return func(*Env) Signal {
			if !imported[path] {
				imported[path] = true
				if err := runFile(path); err != nil {
					fail(line, "in %s: %s", n.text, err)
				}
			}
			return normal
		}
	}
	panic("unknown statement " + n.kind)
}

func iterate(v Value, line int) []Value {
	switch v.kind {
	case ListKind:
		return v.o.(*List).items
	case MapKind:
		return keysOf(v.o.(*Map))
	case String:
		var items []Value
		for _, r := range v.o.(string) {
			items = append(items, str(string(r)))
		}
		return items
	}
	fail(line, "can't loop over a %s", v.typeName())
	return nil
}

func keysOf(m *Map) []Value {
	items := make([]Value, len(m.keys))
	for i, k := range m.keys {
		items[i] = str(k)
	}
	return items
}

func (c *Compiler) assign(n *Node) Exec {
	target, x, line := n.kids[0], c.expr(n.kids[1]), n.line
	if target.kind == "index" {
		obj, key := c.expr(target.kids[0]), c.expr(target.kids[1])
		return func(e *Env) Signal {
			o, k := obj(e), key(e)
			v := x(e)
			switch o.kind {
			case ListKind:
				items := o.o.(*List).items
				items[position(k, len(items), line)] = v
			case MapKind:
				if k.kind != String {
					fail(line, "map keys must be strings, got a %s", k.typeName())
				}
				o.o.(*Map).set(k.o.(string), v)
			default:
				fail(line, "can't change an item of a %s", o.typeName())
			}
			return normal
		}
	}
	name := target.text
	if depth, slot, ok := c.find(name); ok {
		return func(e *Env) Signal {
			v := x(e)
			for i := depth; i > 0; i-- {
				e = e.parent
			}
			e.vals[slot] = v
			return normal
		}
	}
	g := global(name)
	return func(e *Env) Signal {
		v := x(e)
		if !g.set {
			fail(line, "unknown name %q (create it first with let)", name)
		}
		g.val = v
		return normal
	}
}

func position(k Value, length, line int) int {
	if k.kind != Number || k.n != math.Trunc(k.n) {
		fail(line, "a position must be a whole number, got %s", k.show(0))
	}
	if k.n >= float64(length) || k.n < float64(-length) {
		fail(line, "position %s is out of range (length %d)", k, length)
	}
	if k.n < 0 {
		return int(k.n) + length // -1 is the last item
	}
	return int(k.n)
}

func (c *Compiler) expr(n *Node) Eval {
	line := n.line
	switch n.kind {
	case "lit":
		v := n.val
		return func(*Env) Value { return v }
	case "var":
		return c.variable(n)
	case "list":
		xs := c.exprs(n.kids)
		return func(e *Env) Value {
			items := make([]Value, len(xs))
			for i, x := range xs {
				items[i] = x(e)
			}
			return list(items)
		}
	case "map":
		xs := c.exprs(n.kids)
		return func(e *Env) Value {
			m := &Map{vals: map[string]Value{}}
			for i := 0; i < len(xs); i += 2 {
				k := xs[i](e)
				if k.kind != String {
					fail(line, "map keys must be strings, got a %s", k.typeName())
				}
				m.set(k.o.(string), xs[i+1](e))
			}
			return Value{kind: MapKind, o: m}
		}
	case "index":
		obj, key := c.expr(n.kids[0]), c.expr(n.kids[1])
		return func(e *Env) Value {
			o, k := obj(e), key(e)
			switch o.kind {
			case ListKind:
				items := o.o.(*List).items
				return items[position(k, len(items), line)]
			case String:
				runes := []rune(o.o.(string))
				return str(string(runes[position(k, len(runes), line)]))
			case MapKind:
				if k.kind != String {
					fail(line, "map keys must be strings, got a %s", k.typeName())
				}
				return o.o.(*Map).vals[k.o.(string)] // nil when missing
			}
			fail(line, "can't get an item from a %s", o.typeName())
			return Value{}
		}
	case "fn":
		scope := c.push()
		for _, p := range n.params {
			if _, taken := scope.names[p]; taken {
				fail(line, "parameter %q is used twice", p)
			}
			scope.declare(p)
		}
		body := c.sequence(n.kids[0].kids)
		c.pop()
		name, params, size := n.text, len(n.params), &scope.size
		return func(e *Env) Value {
			return Value{kind: FuncKind, o: &Func{name: name, params: params, size: size, body: body, env: e}}
		}
	case "call":
		return c.call(n)
	case "not":
		x := c.expr(n.kids[0])
		return func(e *Env) Value { return boolean(!x(e).truthy()) }
	case "neg":
		x := c.expr(n.kids[0])
		return func(e *Env) Value {
			v := x(e)
			if v.kind != Number {
				fail(line, "can't use - on a %s", v.typeName())
			}
			return num(-v.n)
		}
	case "binary":
		return c.binary(n)
	}
	panic("unknown expression " + n.kind)
}

func (c *Compiler) exprs(nodes []*Node) []Eval {
	xs := make([]Eval, len(nodes))
	for i, k := range nodes {
		xs[i] = c.expr(k)
	}
	return xs
}

func (c *Compiler) variable(n *Node) Eval {
	name, line := n.text, n.line
	if depth, slot, ok := c.find(name); ok {
		switch depth {
		case 0:
			return func(e *Env) Value { return e.vals[slot] }
		case 1:
			return func(e *Env) Value { return e.parent.vals[slot] }
		}
		return func(e *Env) Value {
			for i := depth; i > 0; i-- {
				e = e.parent
			}
			return e.vals[slot]
		}
	}
	g := global(name)
	return func(*Env) Value {
		if !g.set {
			fail(line, "unknown name %q", name)
		}
		return g.val
	}
}

func (c *Compiler) call(n *Node) Eval {
	callee, args, line := c.expr(n.kids[0]), c.exprs(n.kids[1:]), n.line
	return func(e *Env) Value {
		fv := callee(e)
		if fv.kind != FuncKind {
			fail(line, "a %s is not a function", fv.typeName())
		}
		f := fv.o.(*Func)
		if f.native != nil {
			vals := make([]Value, len(args))
			for i, a := range args {
				vals[i] = a(e)
			}
			v, err := f.native(vals)
			if err != nil {
				fail(line, "%s: %s", f.name, err)
			}
			return v
		}
		if len(args) != f.params {
			fail(line, "%s needs %d value(s), got %d", f.name, f.params, len(args))
		}
		vals := make([]Value, *f.size)
		for i, a := range args {
			vals[i] = a(e)
		}
		if calls++; calls > maxCalls {
			fail(line, "too many nested calls (does %s ever stop calling itself?)", f.name)
		}
		s := f.body(&Env{vals, f.env})
		calls--
		if s == returning {
			return result
		}
		return Value{}
	}
}

func (c *Compiler) binary(n *Node) Eval {
	a, b, op, line := c.expr(n.kids[0]), c.expr(n.kids[1]), n.text, n.line
	bad := func(x, y Value) Value {
		fail(line, "can't use %s on a %s and a %s", op, x.typeName(), y.typeName())
		return Value{}
	}
	switch op {
	case "and":
		return func(e *Env) Value {
			if x := a(e); !x.truthy() {
				return x
			}
			return b(e)
		}
	case "or":
		return func(e *Env) Value {
			if x := a(e); x.truthy() {
				return x
			}
			return b(e)
		}
	case "==":
		return func(e *Env) Value { x := a(e); return boolean(equal(x, b(e), 0)) }
	case "!=":
		return func(e *Env) Value { x := a(e); return boolean(!equal(x, b(e), 0)) }
	case "+":
		return func(e *Env) Value {
			x := a(e)
			y := b(e)
			if x.kind == Number && y.kind == Number {
				return num(x.n + y.n)
			}
			if x.kind == String || y.kind == String {
				return str(x.String() + y.String())
			}
			if x.kind == ListKind && y.kind == ListKind {
				joined := append([]Value{}, x.o.(*List).items...)
				return list(append(joined, y.o.(*List).items...))
			}
			return bad(x, y)
		}
	case "-", "*":
		minus := op == "-"
		return func(e *Env) Value {
			x := a(e)
			y := b(e)
			if x.kind != Number || y.kind != Number {
				return bad(x, y)
			}
			if minus {
				return num(x.n - y.n)
			}
			return num(x.n * y.n)
		}
	case "/", "%":
		return func(e *Env) Value {
			x := a(e)
			y := b(e)
			if x.kind != Number || y.kind != Number {
				return bad(x, y)
			}
			if y.n == 0 {
				fail(line, "can't divide by zero")
			}
			if op == "/" {
				return num(x.n / y.n)
			}
			m := math.Mod(x.n, y.n)
			if m != 0 && (m < 0) != (y.n < 0) {
				m += y.n // same sign rule as Python
			}
			return num(m)
		}
	}
	return func(e *Env) Value { // < > <= >=
		x := a(e)
		y := b(e)
		var less, same bool
		if x.kind == Number && y.kind == Number {
			less, same = x.n < y.n, x.n == y.n
		} else if x.kind == String && y.kind == String {
			less, same = x.o.(string) < y.o.(string), x.o.(string) == y.o.(string)
		} else {
			return bad(x, y)
		}
		switch op {
		case "<":
			return boolean(less)
		case "<=":
			return boolean(less || same)
		case ">":
			return boolean(!less && !same)
		}
		return boolean(!less)
	}
}
