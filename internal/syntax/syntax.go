// Package syntax provides line-based syntax highlighters (.env, Go, shell, YAML, Makefile).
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
	Keyword
	Type
	Number
)

var kindNames = [...]string{"", "export", "key", "value", "string", "var", "comment", "error", "keyword", "type", "number"}

// Name is the colour-setting suffix for a kind ("" for plain text).
func (k Kind) Name() string { return kindNames[k] }

// Highlighter classifies a line. state carries multi-line constructs
// (block comments, raw strings) from the previous line; start with 0.
type Highlighter interface {
	Line(line []rune, state int) (kinds []Kind, next int)
	// Prefix is the colour-setting group: "env." or "syntax.".
	Prefix() string
}

// For picks a highlighter from the file name, or from a shebang on the
// first line. It returns nil for plain text.
func For(path, firstLine string) Highlighter {
	base := filepath.Base(path)
	switch {
	case path != "" && IsEnvFile(path):
		return envHL{}
	case strings.HasSuffix(base, ".go"):
		return goHL{}
	case strings.HasSuffix(base, ".yaml"), strings.HasSuffix(base, ".yml"):
		return yamlHL{}
	case isMakeName(base):
		return makeHL{}
	case isShellName(base), isShellShebang(firstLine):
		return shellHL{}
	}
	return nil
}

// IsEnvFile reports whether a path should get .env highlighting.
func IsEnvFile(path string) bool {
	base := filepath.Base(path)
	return base == ".env" || base == ".ackyedit" ||
		strings.HasPrefix(base, ".env.") || strings.HasSuffix(base, ".env")
}

func isMakeName(base string) bool {
	switch base {
	case "Makefile", "makefile", "GNUmakefile":
		return true
	}
	switch filepath.Ext(base) {
	case ".mk", ".mak":
		return true
	}
	return false
}

func isShellName(base string) bool {
	switch filepath.Ext(base) {
	case ".sh", ".bash", ".zsh", ".ksh":
		return true
	}
	switch base {
	case ".bashrc", ".bash_profile", ".bash_login", ".bash_logout", ".profile",
		".zshrc", ".zshenv", ".zprofile", ".zlogin", ".zlogout", ".kshrc":
		return true
	}
	return false
}

func isShellShebang(line string) bool {
	if !strings.HasPrefix(line, "#!") {
		return false
	}
	f := strings.Fields(line[2:])
	if len(f) == 0 {
		return false
	}
	prog := filepath.Base(f[0])
	if prog == "env" && len(f) > 1 {
		prog = f[1]
	}
	switch prog {
	case "sh", "bash", "zsh", "ksh", "dash", "ash":
		return true
	}
	return false
}

func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }
