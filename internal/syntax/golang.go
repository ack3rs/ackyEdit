package syntax

import "unicode"

// Go highlighting. States: 0 normal, 1 inside /* */, 2 inside a `raw string`.
type goHL struct{}

func (goHL) Prefix() string { return "syntax." }

var goKeywords = set("break", "case", "chan", "const", "continue", "default", "defer",
	"else", "fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
	"map", "package", "range", "return", "select", "struct", "switch", "type", "var")

var goTypes = set("bool", "byte", "complex64", "complex128", "error", "float32", "float64",
	"int", "int8", "int16", "int32", "int64", "rune", "string", "uint", "uint8", "uint16",
	"uint32", "uint64", "uintptr", "any", "comparable",
	"true", "false", "nil", "iota",
	"append", "cap", "clear", "close", "complex", "copy", "delete", "imag", "len", "make",
	"max", "min", "new", "panic", "print", "println", "real", "recover")

func isIdent(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func (goHL) Line(line []rune, state int) ([]Kind, int) {
	k := make([]Kind, len(line))
	n := len(line)
	i := 0
	fill := func(from, to int, kind Kind) {
		for j := from; j < to; j++ {
			k[j] = kind
		}
	}
	// closeAt finds the end of a block comment or raw string from i.
	closeBlock := func(from int) (int, bool) {
		for j := from; j+1 < n; j++ {
			if line[j] == '*' && line[j+1] == '/' {
				return j + 2, true
			}
		}
		return n, false
	}
	closeRaw := func(from int) (int, bool) {
		for j := from; j < n; j++ {
			if line[j] == '`' {
				return j + 1, true
			}
		}
		return n, false
	}

	switch state {
	case 1:
		end, ok := closeBlock(0)
		fill(0, end, Comment)
		if !ok {
			return k, 1
		}
		i = end
	case 2:
		end, ok := closeRaw(0)
		fill(0, end, String)
		if !ok {
			return k, 2
		}
		i = end
	}

	for i < n {
		r := line[i]
		switch {
		case r == '/' && i+1 < n && line[i+1] == '/':
			fill(i, n, Comment)
			return k, 0
		case r == '/' && i+1 < n && line[i+1] == '*':
			end, ok := closeBlock(i + 2)
			fill(i, end, Comment)
			if !ok {
				return k, 1
			}
			i = end
		case r == '`':
			end, ok := closeRaw(i + 1)
			fill(i, end, String)
			if !ok {
				return k, 2
			}
			i = end
		case r == '"' || r == '\'':
			j := i + 1
			for j < n && line[j] != r {
				if line[j] == '\\' {
					j++
				}
				j++
			}
			end := min(j+1, n)
			fill(i, end, String)
			i = end
		case isDigit(r) || (r == '.' && i+1 < n && isDigit(line[i+1])):
			j := i + 1
			for j < n && (isIdent(line[j]) || line[j] == '.' ||
				((line[j] == '+' || line[j] == '-') && (line[j-1] == 'e' || line[j-1] == 'E' || line[j-1] == 'p' || line[j-1] == 'P'))) {
				j++
			}
			fill(i, j, Number)
			i = j
		case isIdent(r):
			j := i + 1
			for j < n && isIdent(line[j]) {
				j++
			}
			word := string(line[i:j])
			if goKeywords[word] {
				fill(i, j, Keyword)
			} else if goTypes[word] {
				fill(i, j, Type)
			}
			i = j
		default:
			i++
		}
	}
	return k, 0
}
