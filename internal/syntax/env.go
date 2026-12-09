// Package syntax provides the .env (KEY=VALUE) highlighter.
package syntax

import (
	"path/filepath"
	"strings"
)

// Kind classifies one rune of a line.
type Kind uint8

const (
	Plain Kind = iota
	Export
	Key
	Value
	String
	Var
	Comment
	Error
)

// IsEnvFile reports whether a path should get .env highlighting.
func IsEnvFile(path string) bool {
	base := filepath.Base(path)
	return base == ".env" || base == ".ackyedit" ||
		strings.HasPrefix(base, ".env.") || strings.HasSuffix(base, ".env")
}

func isSpace(r rune) bool { return r == ' ' || r == '\t' }

func isKeyStart(r rune) bool {
	return r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
}

func isKeyRune(r rune) bool {
	return isKeyStart(r) || (r >= '0' && r <= '9') || r == '.' || r == '-'
}

// isCommentAt: an inline comment is whitespace, '#', then whitespace or end of line.
// That keeps colour values like "#AAAAAA on #0000AA" from turning into comments.
func isCommentAt(line []rune, i int) bool {
	return line[i] == '#' && i > 0 && isSpace(line[i-1]) &&
		(i+1 == len(line) || isSpace(line[i+1]))
}

// Env returns a Kind for every rune in line.
func Env(line []rune) []Kind {
	k := make([]Kind, len(line))
	fill := func(from, to int, kind Kind) {
		for i := from; i < to; i++ {
			k[i] = kind
		}
	}
	i := 0
	for i < len(line) && isSpace(line[i]) {
		i++
	}
	if i == len(line) {
		return k
	}
	if line[i] == '#' {
		fill(i, len(line), Comment)
		return k
	}
	if strings.HasPrefix(string(line[i:]), "export ") {
		fill(i, i+6, Export)
		i += 7
		for i < len(line) && isSpace(line[i]) {
			i++
		}
	}

	// Key
	keyStart := i
	for i < len(line) && line[i] != '=' {
		i++
	}
	if i == len(line) {
		fill(keyStart, len(line), Error) // no '='
		return k
	}
	keyEnd := i
	for keyEnd > keyStart && isSpace(line[keyEnd-1]) {
		keyEnd--
	}
	if keyEnd == keyStart || !isKeyStart(line[keyStart]) {
		fill(keyStart, len(line), Error)
		return k
	}
	for j := keyStart; j < keyEnd; j++ {
		if !isKeyRune(line[j]) {
			fill(keyStart, len(line), Error)
			return k
		}
	}
	fill(keyStart, keyEnd, Key)
	i++ // skip '='

	for i < len(line) && isSpace(line[i]) {
		i++
	}
	if i == len(line) {
		return k
	}

	// Quoted value
	if q := line[i]; q == '"' || q == '\'' {
		start := i
		i++
		for i < len(line) {
			if q == '"' && line[i] == '\\' && i+1 < len(line) {
				k[i], k[i+1] = String, String
				i += 2
				continue
			}
			if line[i] == q {
				break
			}
			if q == '"' && line[i] == '$' {
				if n := varLen(line, i); n > 0 {
					fill(i, i+n, Var)
					i += n
					continue
				}
			}
			k[i] = String
			i++
		}
		if i == len(line) {
			fill(start, len(line), Error) // unterminated
			return k
		}
		k[start], k[i] = String, String
		i++
		for i < len(line) {
			if isCommentAt(line, i) {
				fill(i, len(line), Comment)
				return k
			}
			if !isSpace(line[i]) {
				fill(i, len(line), Error) // junk after closing quote
				return k
			}
			i++
		}
		return k
	}

	// Unquoted value
	for i < len(line) {
		if isCommentAt(line, i) {
			fill(i, len(line), Comment)
			return k
		}
		if line[i] == '$' {
			if n := varLen(line, i); n > 0 {
				fill(i, i+n, Var)
				i += n
				continue
			}
		}
		k[i] = Value
		i++
	}
	return k
}

// varLen returns the length of a ${NAME} or $NAME reference at i, or 0.
func varLen(line []rune, i int) int {
	if i+1 >= len(line) {
		return 0
	}
	if line[i+1] == '{' {
		for j := i + 2; j < len(line); j++ {
			if line[j] == '}' {
				return j - i + 1
			}
		}
		return 0
	}
	if !isKeyStart(line[i+1]) {
		return 0
	}
	j := i + 2
	for j < len(line) && (isKeyStart(line[j]) || (line[j] >= '0' && line[j] <= '9')) {
		j++
	}
	return j - i
}
