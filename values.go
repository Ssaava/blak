package main

// The kinds of data your language can hold.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Kind uint8

const (
	Nil Kind = iota
	Bool
	Number
	String
	ListKind
	MapKind
	FuncKind
)

type Value struct {
	kind Kind
	n    float64 // numbers, and 1/0 for true/false
	o    any     // everything else
}

type List struct{ items []Value }

type Map struct {
	keys []string // keeps insertion order
	vals map[string]Value
}

type Func struct {
	name   string
	params int
	size   *int // number of variable slots
	body   Exec
	env    *Env
	native func(args []Value) (Value, error)
}

func num(f float64) Value      { return Value{kind: Number, n: f} }
func str(s string) Value       { return Value{kind: String, o: s} }
func list(items []Value) Value { return Value{kind: ListKind, o: &List{items}} }
func boolean(b bool) Value {
	if b {
		return Value{kind: Bool, n: 1}
	}
	return Value{kind: Bool}
}

func (m *Map) set(k string, v Value) {
	if _, ok := m.vals[k]; !ok {
		m.keys = append(m.keys, k)
	}
	m.vals[k] = v
}

func (m *Map) remove(k string) {
	delete(m.vals, k)
	for i, x := range m.keys {
		if x == k {
			m.keys = append(m.keys[:i:i], m.keys[i+1:]...)
			return
		}
	}
}

func (v Value) truthy() bool {
	switch v.kind {
	case Nil:
		return false
	case Bool, Number:
		return v.n != 0
	case String:
		return v.o.(string) != ""
	case ListKind:
		return len(v.o.(*List).items) > 0
	case MapKind:
		return len(v.o.(*Map).keys) > 0
	}
	return true
}

func (v Value) typeName() string {
	return [...]string{"nil", "bool", "number", "string", "list", "map", "function"}[v.kind]
}

func (v Value) String() string {
	if v.kind == String {
		return v.o.(string)
	}
	return v.show(0)
}

func (v Value) show(depth int) string {
	if depth > 20 {
		return "..."
	}
	switch v.kind {
	case Bool:
		return strconv.FormatBool(v.n != 0)
	case Number:
		if v.n == math.Trunc(v.n) && math.Abs(v.n) < 1e15 {
			return strconv.FormatInt(int64(v.n), 10)
		}
		return strconv.FormatFloat(v.n, 'g', -1, 64)
	case String:
		return strconv.Quote(v.o.(string))
	case ListKind:
		var parts []string
		for _, x := range v.o.(*List).items {
			parts = append(parts, x.show(depth+1))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case MapKind:
		m := v.o.(*Map)
		var parts []string
		for _, k := range m.keys {
			parts = append(parts, strconv.Quote(k)+": "+m.vals[k].show(depth+1))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case FuncKind:
		return fmt.Sprintf("<function %s>", v.o.(*Func).name)
	}
	return "nil"
}

func equal(a, b Value, depth int) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case Nil:
		return true
	case Bool, Number:
		return a.n == b.n
	case ListKind:
		x, y := a.o.(*List), b.o.(*List)
		if x == y {
			return true
		}
		if len(x.items) != len(y.items) || depth > 1000 {
			return false
		}
		for i := range x.items {
			if !equal(x.items[i], y.items[i], depth+1) {
				return false
			}
		}
		return true
	case MapKind:
		x, y := a.o.(*Map), b.o.(*Map)
		if x == y {
			return true
		}
		if len(x.keys) != len(y.keys) || depth > 1000 {
			return false
		}
		for k, v := range x.vals {
			w, ok := y.vals[k]
			if !ok || !equal(v, w, depth+1) {
				return false
			}
		}
		return true
	}
	return a.o == b.o
}
