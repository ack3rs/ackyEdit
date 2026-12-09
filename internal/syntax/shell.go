package syntax

// Shell (sh/bash/zsh) highlighting.
// States: 0 normal, 1 inside "double quotes", 2 inside 'single quotes'.
type shellHL struct{}

func (shellHL) Prefix() string { return "syntax." }

var shKeywords = set("if", "then", "else", "elif", "fi", "for", "while", "until", "do",
	"done", "case", "esac", "in", "function", "select", "time", "coproc")

var shBuiltins = set("echo", "printf", "cd", "pwd", "read", "test", "source", "alias",
	"unalias", "exit", "return", "export", "local", "readonly", "declare", "typeset",
	"set", "unset", "shift", "trap", "eval", "exec", "true", "false", "break",
	"continue", "wait", "kill", "let", "getopts", "command", "builtin", "type", "ulimit", "umask")

// wordBreak: characters that end an unquoted shell word.
func wordBreak(r rune) bool {
	switch r {
	case ' ', '\t', ';', '|', '&', '(', ')', '<', '>', '"', '\'', '$', '`':
		return true
	}
	return false
}

// shVarLen returns the length of $NAME, ${...}, $(, $1, $? ... at i, or 0.
func shVarLen(line []rune, i int) int {
	if i+1 >= len(line) {
		return 0
	}
	switch c := line[i+1]; {
	case c == '{':
		for j := i + 2; j < len(line); j++ {
			if line[j] == '}' {
				return j - i + 1
			}
		}
		return len(line) - i
	case c == '(':
		return 2
	case isDigit(c) || c == '?' || c == '@' || c == '*' || c == '#' || c == '$' || c == '!' || c == '-':
		return 2
	case isKeyStart(c):
		j := i + 2
		for j < len(line) && (isKeyStart(line[j]) || isDigit(line[j])) {
			j++
		}
		return j - i
	}
	return 0
}

func (shellHL) Line(line []rune, state int) ([]Kind, int) {
	k := make([]Kind, len(line))
	n := len(line)
	fill := func(from, to int, kind Kind) {
		for j := from; j < to; j++ {
			k[j] = kind
		}
	}
	// dquote scans a double-quoted string body from i; returns end and whether it closed.
	dquote := func(i int) (int, bool) {
		for i < n {
			switch line[i] {
			case '\\':
				fill(i, min(i+2, n), String)
				i += 2
				continue
			case '"':
				k[i] = String
				return i + 1, true
			case '$':
				if l := shVarLen(line, i); l > 0 {
					fill(i, i+l, Var)
					i += l
					continue
				}
			}
			k[i] = String
			i++
		}
		return n, false
	}
	squote := func(i int) (int, bool) {
		for i < n {
			k[i] = String
			if line[i] == '\'' {
				return i + 1, true
			}
			i++
		}
		return n, false
	}

	i := 0
	switch state {
	case 1:
		end, ok := dquote(0)
		if !ok {
			return k, 1
		}
		i = end
	case 2:
		end, ok := squote(0)
		if !ok {
			return k, 2
		}
		i = end
	}

	cmdPos := true // at a position where a command word can start
	for i < n {
		r := line[i]
		switch {
		case r == ' ' || r == '\t':
			i++
		case r == '#' && (i == 0 || wordBreak(line[i-1])):
			fill(i, n, Comment)
			return k, 0
		case r == '\\':
			i += 2
		case r == '"':
			k[i] = String
			end, ok := dquote(i + 1)
			if !ok {
				return k, 1
			}
			i = end
			cmdPos = false
		case r == '\'':
			k[i] = String
			end, ok := squote(i + 1)
			if !ok {
				return k, 2
			}
			i = end
			cmdPos = false
		case r == '$':
			if l := shVarLen(line, i); l > 0 {
				fill(i, i+l, Var)
				i += l
			} else {
				i++
			}
			cmdPos = false
		case r == ';' || r == '|' || r == '&' || r == '(' || r == ')' || r == '`':
			i++
			cmdPos = true
		case r == '<' || r == '>':
			i++
		default:
			j := i
			for j < n && !wordBreak(line[j]) {
				j++
			}
			word := string(line[i:j])
			allDigits := true
			for _, c := range word {
				if !isDigit(c) {
					allDigits = false
					break
				}
			}
			switch {
			case shKeywords[word]:
				fill(i, j, Keyword)
				cmdPos = true // "then echo", "do rm" ...
				i = j
				continue
			case cmdPos && shBuiltins[word]:
				fill(i, j, Type)
			case allDigits:
				fill(i, j, Number)
			}
			if eq := indexRune(line[i:j], '='); eq > 0 && cmdPos && isKeyStart(line[i]) {
				fill(i, i+eq, Key) // NAME=value assignment
				i += eq + 1
				continue
			}
			i = j
			cmdPos = false
		}
	}
	return k, 0
}

func indexRune(rs []rune, r rune) int {
	for i, c := range rs {
		if c == r {
			return i
		}
	}
	return -1
}
