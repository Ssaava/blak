# blak

A small, easy-to-read programming language. It installs as one command and needs nothing else.

```
let names = ["Asha", "Juma"]
for n in names {
    print "Hello, " + n
}
```

## Install

**Mac or Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/Ssaava/blak/main/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/Ssaava/blak/main/install.ps1 | iex
```

Then open a new terminal and type `blak`. Run the same line again to update.

## Use

```sh
blak                  # open the prompt
blak hello.blak       # run a program
blak -e "2 + 3"       # run one line
```

## The language

```
# Variables: create with let, then change freely
let count = 1
count = count + 1

# Functions
fn add(a, b) {
    return a + b
}
let double = fn(x) { return x * 2 }

# Conditions
if count > 1 and not (count == 5) {
    print "more than one"
} else {
    print "one or five"
}

# Loops (break and continue work too)
while count < 5 { count = count + 1 }
for i in range(3) { print i }

# Lists and maps
let list = [1, 2, 3]
push(list, 4)
print list[0], list[-1]
let person = {"name": "Asha", "age": 30}
person.age = 31
print person.name, person["age"]

# Use code from another file
# import "helpers.blak"
```

Semicolons are optional. Text after `#` is a comment.

**Built-in functions**

| For | Functions |
| --- | --- |
| Input and files | `input` `read_file` `write_file` `args` (a list of command-line values) |
| Text | `len` `str` `upper` `lower` `split` `join` `contains` |
| Lists and maps | `len` `push` `pop` `sort` `range` `keys` `remove` `contains` |
| Numbers | `num` `floor` `round` `sqrt` `random` |
| Other | `type` `clock` |

## Work on blak itself

You need [Go](https://go.dev/dl).

```sh
go run . examples/hello.blak   # run from source
go test ./...                  # run the tests
sh build.sh 0.1.0              # build for every system into dist/
```

| File | What it does |
| --- | --- |
| `lexer.go` | Splits code into tokens. Keywords are at the top. |
| `parser.go` | Turns tokens into a tree |
| `compiler.go` | Turns the tree into something that runs |
| `values.go` | The kinds of data |
| `builtins.go` | Built-in functions |
| `main.go` | The command line and prompt |

To publish a new version:

```sh
git tag v0.1.1
git push origin v0.1.1
```

GitHub then tests blak on Windows, Mac and Linux, and publishes the release if everything passes.

## License

MIT
