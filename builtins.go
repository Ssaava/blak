package main

// Functions that are always available. Add your own with define().

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

var stdin = bufio.NewReader(os.Stdin)

// define adds a function. types has one letter per value it takes:
// n number, s string, l list, m map, f any. Letters after ? are optional.
func define(name, types string, f func(a []Value) (Value, error)) {
	need := strings.Index(types, "?")
	types = strings.Replace(types, "?", "", 1)
	if need < 0 {
		need = len(types)
	}
	letters := map[byte]Kind{'n': Number, 's': String, 'l': ListKind, 'm': MapKind}
	g := global(name)
	g.set = true
	g.val = Value{kind: FuncKind, o: &Func{name: name, native: func(a []Value) (Value, error) {
		if len(a) < need || len(a) > len(types) {
			return Value{}, fmt.Errorf("wrong number of values (got %d)", len(a))
		}
		for i := range a {
			if k, ok := letters[types[i]]; ok && a[i].kind != k {
				return Value{}, fmt.Errorf("value %d should be a %s, got a %s", i+1, Value{kind: k}.typeName(), a[i].typeName())
			}
		}
		return f(a)
	}}}
}

func setupBuiltins(args []string) {
	var argv []Value
	for _, a := range args {
		argv = append(argv, str(a))
	}
	*global("args") = Global{list(argv), true}

	define("input", "?f", func(a []Value) (Value, error) {
		if len(a) > 0 {
			out.WriteString(a[0].String())
		}
		out.Flush()
		s, err := stdin.ReadString('\n')
		if err != nil && s == "" {
			return Value{}, nil // nil at the end of input
		}
		return str(strings.TrimRight(s, "\r\n")), nil
	})
	define("len", "f", func(a []Value) (Value, error) {
		switch a[0].kind {
		case String:
			return num(float64(len([]rune(a[0].o.(string))))), nil
		case ListKind:
			return num(float64(len(a[0].o.(*List).items))), nil
		case MapKind:
			return num(float64(len(a[0].o.(*Map).keys))), nil
		}
		return Value{}, fmt.Errorf("a %s has no length", a[0].typeName())
	})
	define("str", "f", func(a []Value) (Value, error) { return str(a[0].String()), nil })
	define("num", "f", func(a []Value) (Value, error) {
		f, err := strconv.ParseFloat(strings.TrimSpace(a[0].String()), 64)
		if err != nil {
			return Value{}, fmt.Errorf("%s is not a number", a[0].show(0))
		}
		return num(f), nil
	})
	define("type", "f", func(a []Value) (Value, error) { return str(a[0].typeName()), nil })
	define("range", "n?n", func(a []Value) (Value, error) {
		from, to := 0.0, a[0].n
		if len(a) > 1 {
			from, to = a[0].n, a[1].n
		}
		if to-from > 1e8 {
			return Value{}, errors.New("that range is too big, use while instead")
		}
		var items []Value
		for ; from < to; from++ {
			items = append(items, num(from))
		}
		return list(items), nil
	})
	define("push", "lf", func(a []Value) (Value, error) {
		l := a[0].o.(*List)
		l.items = append(l.items, a[1])
		return a[0], nil
	})
	define("pop", "l", func(a []Value) (Value, error) {
		l := a[0].o.(*List)
		if len(l.items) == 0 {
			return Value{}, errors.New("the list is empty")
		}
		v := l.items[len(l.items)-1]
		l.items = l.items[:len(l.items)-1]
		return v, nil
	})
	define("sort", "l", func(a []Value) (Value, error) {
		items := append([]Value{}, a[0].o.(*List).items...)
		for _, x := range items {
			if x.kind != items[0].kind || (x.kind != Number && x.kind != String) {
				return Value{}, errors.New("the list must be all numbers or all strings")
			}
		}
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].kind == Number {
				return items[i].n < items[j].n
			}
			return items[i].o.(string) < items[j].o.(string)
		})
		return list(items), nil
	})
	define("keys", "m", func(a []Value) (Value, error) { return list(keysOf(a[0].o.(*Map))), nil })
	define("remove", "ms", func(a []Value) (Value, error) {
		m, k := a[0].o.(*Map), a[1].o.(string)
		v := m.vals[k]
		m.remove(k)
		return v, nil
	})
	define("contains", "ff", func(a []Value) (Value, error) {
		switch a[0].kind {
		case String:
			return boolean(strings.Contains(a[0].o.(string), a[1].String())), nil
		case MapKind:
			_, ok := a[0].o.(*Map).vals[a[1].String()]
			return boolean(ok), nil
		case ListKind:
			for _, x := range a[0].o.(*List).items {
				if equal(x, a[1], 0) {
					return boolean(true), nil
				}
			}
			return boolean(false), nil
		}
		return Value{}, fmt.Errorf("can't search a %s", a[0].typeName())
	})
	define("split", "ss", func(a []Value) (Value, error) {
		var items []Value
		for _, s := range strings.Split(a[0].o.(string), a[1].o.(string)) {
			items = append(items, str(s))
		}
		return list(items), nil
	})
	define("join", "ls", func(a []Value) (Value, error) {
		var parts []string
		for _, x := range a[0].o.(*List).items {
			parts = append(parts, x.String())
		}
		return str(strings.Join(parts, a[1].o.(string))), nil
	})
	define("upper", "s", func(a []Value) (Value, error) { return str(strings.ToUpper(a[0].o.(string))), nil })
	define("lower", "s", func(a []Value) (Value, error) { return str(strings.ToLower(a[0].o.(string))), nil })
	define("floor", "n", func(a []Value) (Value, error) { return num(math.Floor(a[0].n)), nil })
	define("round", "n", func(a []Value) (Value, error) { return num(math.Round(a[0].n)), nil })
	define("sqrt", "n", func(a []Value) (Value, error) {
		if a[0].n < 0 {
			return Value{}, errors.New("the number is negative")
		}
		return num(math.Sqrt(a[0].n)), nil
	})
	define("random", "", func(a []Value) (Value, error) { return num(rand.Float64()), nil })
	define("clock", "", func(a []Value) (Value, error) {
		return num(float64(time.Now().UnixMicro()) / 1e6), nil
	})
	define("read_file", "s", func(a []Value) (Value, error) {
		b, err := os.ReadFile(a[0].o.(string))
		return str(string(b)), err
	})
	define("write_file", "sf", func(a []Value) (Value, error) {
		return Value{}, os.WriteFile(a[0].o.(string), []byte(a[1].String()), 0o644)
	})
}
