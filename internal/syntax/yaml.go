package syntax

import (
	"strconv"
	"strings"
)

// YAML highlighting.
//
// State: 0 normal; n > 0 means "inside a block scalar (| or >) whose parent
// line was indented n-1 columns" — lines indented deeper are string content.
type yamlHL struct{}

func (yamlHL) Prefix() string { return "syntax." }

var yamlConstants = set("true", "false", "yes", "no", "on", "off", "null", "~",
	"y", "n", ".inf", "-.inf", "+.inf", ".nan")

func indentOf(line []rune) int {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	return i
}

// yamlCommentAt: '#' starts a comment at line start or after whitespace.
func yamlCommentAt(line []rune, i int) bool {
	return line[i] == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t')
}

// classify colours a plain (unquoted) scalar.
func classify(word string) Kind {
	lw := strings.ToLower(word)
	if yamlConstants[lw] {
		return Keyword
	}
	clean := strings.ReplaceAll(lw, "_", "")
	if _, err := strconv.ParseFloat(clean, 64); err == nil {
		return Number
	}
	if _, err := strconv.ParseInt(clean, 0, 64); err == nil { // 0x1F, 0o17
		return Number
	}
	return Plain
}

func (yamlHL) Line(line []rune, state int) ([]Kind, int) {
	k := make([]Kind, len(line))
	n := len(line)
	fill := func(from, to int, kind Kind) {
		for j := from; j < to; j++ {
			k[j] = kind
		}
	}
	ind := indentOf(line)

	// inside a block scalar: deeper-indented (or blank) lines are text
	if state > 0 {
		if ind == n {
			return k, state
		}
		if ind > state-1 {
			fill(ind, n, String)
			return k, state
		}
		state = 0
	}

	i := ind
	if i == n {
		return k, 0
	}
	rest := string(line[i:])
	switch {
	case line[i] == '#':
		fill(i, n, Comment)
		return k, 0
	case i == 0 && line[0] == '%': // %YAML / %TAG directives
		fill(0, n, Keyword)
		return k, 0
	case i == 0 && (rest == "---" || rest == "..." ||
		strings.HasPrefix(rest, "--- ") || strings.HasPrefix(rest, "... ")):
		fill(0, 3, Keyword)
		i = 3
	}

	// sequence dashes: "- - item"
	for i < n && line[i] == '-' && (i+1 == n || line[i+1] == ' ') {
		i++
		for i < n && line[i] == ' ' {
			i++
		}
	}

	// key: find ':' followed by space/EOL outside quotes, before any comment
	keyStart := i
	if i < n && line[i] != '[' && line[i] != '{' {
		var quote rune
		for j := i; j < n; j++ {
			c := line[j]
			if quote != 0 {
				if c == quote {
					quote = 0
				}
				continue
			}
			if (c == '"' || c == '\'') && j == keyStart {
				quote = c
				continue
			}
			if yamlCommentAt(line, j) {
				break
			}
			if c == ':' && (j+1 == n || line[j+1] == ' ' || line[j+1] == '\t') {
				fill(keyStart, j, Key)
				i = j + 1
				break
			}
		}
	}

	return k, yamlValue(line, k, i, ind)
}

// yamlValue colours the value part of a line from i and returns the next state.
func yamlValue(line []rune, k []Kind, i, ind int) int {
	n := len(line)
	fill := func(from, to int, kind Kind) {
		for j := from; j < to; j++ {
			k[j] = kind
		}
	}
	depth := 0 // [ ] { } nesting
	for i < n {
		c := line[i]
		switch {
		case c == ' ' || c == '\t':
			i++
		case yamlCommentAt(line, i):
			fill(i, n, Comment)
			return 0
		case c == '"' || c == '\'':
			j := i + 1
			for j < n {
				if c == '"' && line[j] == '\\' {
					j += 2
					continue
				}
				if line[j] == c {
					if c == '\'' && j+1 < n && line[j+1] == '\'' { // '' escape
						j += 2
						continue
					}
					break
				}
				j++
			}
			end := min(j+1, n)
			fill(i, end, String)
			i = end
		case c == '&' || c == '*' || c == '!': // anchor, alias, tag
			j := i + 1
			for j < n && line[j] != ' ' && line[j] != ',' && line[j] != ']' && line[j] != '}' {
				j++
			}
			fill(i, j, Var)
			i = j
		case (c == '|' || c == '>') && depth == 0:
			j := i + 1
			for j < n && (line[j] == '-' || line[j] == '+' || isDigit(line[j])) {
				j++
			}
			fill(i, j, Keyword)
			// only a block scalar if nothing but a comment follows
			rest := strings.TrimSpace(string(line[j:]))
			if rest == "" || strings.HasPrefix(rest, "#") {
				if rest != "" {
					fill(j+strings.Index(string(line[j:]), "#"), n, Comment)
				}
				return ind + 1
			}
			i = j
		case c == '[' || c == '{':
			depth++
			i++
		case c == ']' || c == '}':
			depth = max(0, depth-1)
			i++
		case c == ',' && depth > 0:
			i++
		default:
			// plain scalar: up to a comment, or a flow delimiter inside [ ] / { }
			j := i
			for j < n && !yamlCommentAt(line, j) {
				if depth > 0 && (line[j] == ',' || line[j] == ']' || line[j] == '}') {
					break
				}
				if depth > 0 && line[j] == ':' && (j+1 == n || line[j+1] == ' ') {
					break
				}
				j++
			}
			end := j
			for end > i && (line[end-1] == ' ' || line[end-1] == '\t') {
				end--
			}
			if depth > 0 && j < n && line[j] == ':' {
				fill(i, end, Key) // flow mapping key {a: 1}
				i = j + 1
				continue
			}
			fill(i, end, classify(string(line[i:end])))
			i = j
		}
	}
	return 0
}
