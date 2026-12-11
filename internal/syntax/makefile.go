package syntax

// Makefile (GNU make) highlighting.
//
// States:
//
//	0       normal
//	1       continuation (trailing '\') of a directive, assignment or rule line
//	2       inside a define ... endef block
//	3+s     continuation of a recipe line; s is the shell state (0-2)
type makeHL struct{}

func (makeHL) Prefix() string { return "syntax." }

const (
	makeCont   = 1
	makeDefine = 2
	makeRecipe = 3
)

var makeDirectives = set("include", "-include", "sinclude", "define", "endef",
	"ifeq", "ifneq", "ifdef", "ifndef", "else", "endif", "export", "unexport",
	"override", "private", "vpath", "undefine")

var makeFunctions = set("subst", "patsubst", "strip", "findstring", "filter",
	"filter-out", "sort", "word", "words", "wordlist", "firstword", "lastword",
	"dir", "notdir", "suffix", "basename", "addsuffix", "addprefix", "join",
	"wildcard", "realpath", "abspath", "error", "warning", "info", "shell",
	"origin", "flavor", "foreach", "if", "or", "and", "call", "eval", "file",
	"value", "let", "intcmp")

// makeSpecialTargets are the built-in targets like .PHONY.
var makeSpecialTargets = set(".PHONY", ".SUFFIXES", ".DEFAULT", ".PRECIOUS",
	".INTERMEDIATE", ".NOTINTERMEDIATE", ".SECONDARY", ".SECONDEXPANSION",
	".DELETE_ON_ERROR", ".IGNORE", ".LOW_RESOLUTION_TIME", ".SILENT",
	".EXPORT_ALL_VARIABLES", ".NOTPARALLEL", ".ONESHELL", ".POSIX", ".WAIT")

// endsContinued reports whether a line ends in an unescaped backslash.
func endsContinued(line []rune) bool {
	c := 0
	for i := len(line) - 1; i >= 0 && line[i] == '\\'; i-- {
		c++
	}
	return c%2 == 1
}

func (makeHL) Line(line []rune, state int) ([]Kind, int) {
	k := make([]Kind, len(line))
	n := len(line)
	cont := endsContinued(line)

	switch {
	case state == makeDefine:
		ind := indentOf(line)
		if w := firstWord(line, ind); w == "endef" {
			fill(k, ind, ind+5, Keyword)
			makeValue(line, k, ind+5, n)
			return k, 0
		}
		makeVars(line, k, 0, n)
		return k, makeDefine
	case state >= makeRecipe || (state == 0 && n > 0 && line[0] == '\t'):
		return k, makeRecipeLine(line, k, state, cont)
	case state == makeCont:
		makeValue(line, k, 0, n)
	default:
		makeTopLevel(line, k)
	}
	if cont {
		return k, makeCont
	}
	if state != makeCont && isDefineLine(line) {
		return k, makeDefine
	}
	return k, 0
}

// makeRecipeLine highlights a tab-indented recipe line as shell, with make
// variable references on top, and returns the next state.
func makeRecipeLine(line []rune, k []Kind, state int, cont bool) int {
	n := len(line)
	sh := 0
	i := 0
	if state >= makeRecipe {
		sh = state - makeRecipe
	}
	if i < n && line[i] == '\t' {
		i++
	}
	if state < makeRecipe { // @ silent, - ignore errors, + always run
		for i < n && (line[i] == '@' || line[i] == '-' || line[i] == '+') {
			k[i] = Keyword
			i++
		}
	}
	sk, next := shellHL{}.Line(line[i:], sh)
	copy(k[i:], sk)
	// overlay make references like $(CC), but leave shell comments cyan
	end := n
	for j := i; j < n; j++ {
		if k[j] == Comment {
			end = j
			break
		}
	}
	makeVars(line, k, i, end)
	if cont {
		return makeRecipe + next
	}
	return 0
}

// makeTopLevel highlights a directive, assignment, rule or other line.
func makeTopLevel(line []rune, k []Kind) {
	n := len(line)
	i := indentOf(line)
	if i == n {
		return
	}
	if line[i] == '#' {
		fill(k, i, n, Comment)
		return
	}
	for {
		w := firstWord(line, i)
		if !makeDirectives[w] {
			break
		}
		fill(k, i, i+len([]rune(w)), Keyword)
		i += len([]rune(w))
		switch w {
		case "export", "unexport", "override", "private":
			for i < n && (line[i] == ' ' || line[i] == '\t') {
				i++
			}
			continue // a modifier: an assignment (or another directive) follows
		case "define", "undefine":
			for i < n && (line[i] == ' ' || line[i] == '\t') {
				i++
			}
			j := i
			for j < n && line[j] != ' ' && line[j] != '\t' && line[j] != '#' {
				j++
			}
			fill(k, i, j, Key)
			makeVars(line, k, i, j)
			i = j
		case "else":
			for i < n && (line[i] == ' ' || line[i] == '\t') {
				i++
			}
			continue // "else ifeq (...)"
		}
		makeValue(line, k, i, n)
		return
	}

	opStart, opEnd, colon := makeSplit(line, i, n)
	switch {
	case opStart >= 0: // NAME = value
		makeName(line, k, i, opStart)
		makeValue(line, k, opEnd, n)
	case colon >= 0: // targets: prerequisites ; recipe
		end := colon
		for end > i && (line[end-1] == ' ' || line[end-1] == '\t') {
			end--
		}
		fill(k, i, end, Key)
		for _, t := range fieldsAt(line, i, end) {
			if makeSpecialTargets[string(line[t[0]:t[1]])] {
				fill(k, t[0], t[1], Keyword)
			}
		}
		makeVars(line, k, i, end)
		j := colon + 1
		for j < n && line[j] == ':' { // "::" double-colon rule
			j++
		}
		// target-specific variable: "target: VAR := value"
		if vs, ve, _ := makeSplit(line, j, n); vs >= 0 {
			for j < n && (line[j] == ' ' || line[j] == '\t') {
				j++
			}
			if w := firstWord(line, j); makeDirectives[w] {
				fill(k, j, j+len([]rune(w)), Keyword)
				j += len([]rune(w))
			}
			makeName(line, k, j, vs)
			makeValue(line, k, ve, n)
			return
		}
		semi := makeIndex(line, j, n, ';')
		if semi < 0 {
			makeValue(line, k, j, n)
			return
		}
		makeValue(line, k, j, semi)
		sk, _ := shellHL{}.Line(line[semi+1:], 0)
		copy(k[semi+1:], sk)
		makeVars(line, k, semi+1, n)
	default:
		makeValue(line, k, i, n)
	}
}

// makeSplit finds the first assignment operator (=, :=, ::=, :::=, ?=, +=,
// !=) or rule colon in line[from:to], outside $(...) and before a comment.
// It returns the operator's span, or the colon's index, or -1s.
func makeSplit(line []rune, from, to int) (opStart, opEnd, colon int) {
	depth := 0
	for j := from; j < to; j++ {
		c := line[j]
		switch {
		case c == '$' && j+1 < to && (line[j+1] == '(' || line[j+1] == '{'):
			depth++
			j++
		case depth > 0 && (c == ')' || c == '}'):
			depth--
		case depth > 0:
		case c == '#' || c == ';':
			return -1, -1, -1
		case c == '=':
			return j, j + 1, -1
		case (c == '?' || c == '+' || c == '!') && j+1 < to && line[j+1] == '=':
			return j, j + 2, -1
		case c == ':':
			e := j
			for e < to && e-j < 3 && line[e] == ':' {
				e++
			}
			if e < to && line[e] == '=' {
				return j, e + 1, -1
			}
			return -1, -1, j
		}
	}
	return -1, -1, -1
}

// makeName colours a variable name (trimmed) in an assignment.
func makeName(line []rune, k []Kind, from, to int) {
	for from < to && (line[from] == ' ' || line[from] == '\t') {
		from++
	}
	for to > from && (line[to-1] == ' ' || line[to-1] == '\t') {
		to--
	}
	fill(k, from, to, Key)
	makeVars(line, k, from, to)
}

// makeValue colours variable references in line[from:to] and a trailing
// comment ('#' not escaped with a backslash).
func makeValue(line []rune, k []Kind, from, to int) {
	for j := from; j < to; j++ {
		if line[j] == '\\' {
			j++
			continue
		}
		if line[j] == '#' {
			fill(k, j, to, Comment)
			to = j
			break
		}
	}
	makeVars(line, k, from, to)
}

// makeVars colours $(VAR), ${VAR}, $@-style automatic variables, $$name
// (a shell variable) and function calls like $(patsubst ...) in line[from:to].
func makeVars(line []rune, k []Kind, from, to int) {
	for i := from; i < to; i++ {
		if line[i] != '$' || i+1 >= to {
			continue
		}
		switch c := line[i+1]; {
		case c == '$': // $$ escapes a shell $
			j := i + 2
			if j < to && line[j] == '{' {
				for j < to && line[j] != '}' {
					j++
				}
				j = min(j+1, to)
			} else {
				for j < to && (isKeyStart(line[j]) || isDigit(line[j])) {
					j++
				}
			}
			if j > i+2 {
				fill(k, i, j, Var)
			}
			i = j - 1
		case c == '(' || c == '{':
			close := ')'
			if c == '{' {
				close = '}'
			}
			end := makeClose(line, i+2, to, c, close)
			name := i + 2
			for name < end && line[name] != ' ' && line[name] != '\t' &&
				line[name] != ':' && line[name] != c && line[name] != '$' {
				name++
			}
			if name < end && line[name] == ' ' && makeFunctions[string(line[i+2:name])] {
				fill(k, i, i+2, Var)
				fill(k, i+2, name, Keyword)
				fill(k, name, end, Plain)
				makeVars(line, k, name, end)
				if end < to {
					k[end] = Var
				}
			} else {
				fill(k, i, min(end+1, to), Var)
			}
			i = end
		default: // $@ $< $^ $? $* $% $+ $| or $X
			fill(k, i, i+2, Var)
			i++
		}
	}
}

// makeClose finds the bracket closing a reference opened before from.
func makeClose(line []rune, from, to int, open, close rune) int {
	depth := 1
	for j := from; j < to; j++ {
		switch line[j] {
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return to
}

// makeIndex finds r in line[from:to] outside $(...), before a comment.
func makeIndex(line []rune, from, to int, r rune) int {
	depth := 0
	for j := from; j < to; j++ {
		switch c := line[j]; {
		case c == '$' && j+1 < to && (line[j+1] == '(' || line[j+1] == '{'):
			depth++
			j++
		case depth > 0 && (c == ')' || c == '}'):
			depth--
		case depth > 0:
		case c == '#':
			return -1
		case c == r:
			return j
		}
	}
	return -1
}

// isDefineLine reports whether a line opens a define block.
func isDefineLine(line []rune) bool {
	i := indentOf(line)
	for {
		switch w := firstWord(line, i); w {
		case "export", "override", "private":
			i += len(w)
			i += indentOf(line[i:])
		case "define":
			return true
		default:
			return false
		}
	}
}

// firstWord returns the whitespace-delimited word starting at i.
func firstWord(line []rune, i int) string {
	j := i
	for j < len(line) && line[j] != ' ' && line[j] != '\t' {
		j++
	}
	return string(line[i:j])
}

// fieldsAt returns the [start, end) spans of whitespace-separated words.
func fieldsAt(line []rune, from, to int) [][2]int {
	var out [][2]int
	for i := from; i < to; {
		for i < to && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		j := i
		for j < to && line[j] != ' ' && line[j] != '\t' {
			j++
		}
		if j > i {
			out = append(out, [2]int{i, j})
		}
		i = j
	}
	return out
}

func fill(k []Kind, from, to int, kind Kind) {
	for j := from; j < to; j++ {
		k[j] = kind
	}
}
