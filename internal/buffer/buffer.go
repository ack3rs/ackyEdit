// Package buffer holds the text being edited, with undo/redo and search.
//
// Lines are treated as immutable: every edit builds new rune slices and a new
// outer slice, so an undo snapshot is just a copy of the outer slice header.
package buffer

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"unicode"
)

// Pos is a position in the buffer: a line index and a rune index within it.
type Pos struct{ Line, Col int }

// Less reports whether p comes before q.
func (p Pos) Less(q Pos) bool {
	return p.Line < q.Line || (p.Line == q.Line && p.Col < q.Col)
}

// Order returns a and b sorted so the first is not after the second.
func Order(a, b Pos) (Pos, Pos) {
	if b.Less(a) {
		return b, a
	}
	return a, b
}

type snapshot struct {
	lines   [][]rune
	cursor  Pos
	version int
}

// Buffer is an editable list of lines.
type Buffer struct {
	lines [][]rune
	CRLF  bool // file used \r\n line endings; preserved on save

	undo, redo []snapshot
	lastKind   string
	version    int
	nextVer    int
	savedVer   int
}

// coalescing edit kinds: consecutive checkpoints of these kinds share one undo step.
var coalesce = map[string]bool{"type": true, "backspace": true, "delete": true, "replaceall": true}

// New returns an empty buffer (one empty line).
func New() *Buffer { return &Buffer{lines: [][]rune{{}}} }

// FromString builds a buffer from text, detecting CRLF line endings.
func FromString(s string) *Buffer {
	b := New()
	b.CRLF = strings.Contains(s, "\r\n")
	s = Normalize(s)
	parts := strings.Split(s, "\n")
	b.lines = make([][]rune, len(parts))
	for i, p := range parts {
		b.lines[i] = []rune(p)
	}
	return b
}

// Normalize converts \r\n and lone \r to \n.
func Normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// Load reads a file. A missing file yields an empty buffer and no error.
func Load(path string) (*Buffer, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return New(), nil
	}
	if err != nil {
		return nil, err
	}
	return FromString(string(data)), nil
}

// String returns the whole buffer using the buffer's line ending.
func (b *Buffer) String() string {
	sep := "\n"
	if b.CRLF {
		sep = "\r\n"
	}
	parts := make([]string, len(b.lines))
	for i, l := range b.lines {
		parts[i] = string(l)
	}
	return strings.Join(parts, sep)
}

// Save writes the buffer to path, keeping the existing file mode if any.
func (b *Buffer) Save(path string) error {
	mode := fs.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	if err := os.WriteFile(path, []byte(b.String()), mode); err != nil {
		return err
	}
	b.savedVer = b.version
	return nil
}

// Modified reports whether there are unsaved changes.
func (b *Buffer) Modified() bool { return b.version != b.savedVer }

// LineCount returns the number of lines (always at least 1).
func (b *Buffer) LineCount() int { return len(b.lines) }

// Line returns line i. Callers must not modify it.
func (b *Buffer) Line(i int) []rune { return b.lines[i] }

// Clamp keeps p inside the buffer.
func (b *Buffer) Clamp(p Pos) Pos {
	if p.Line < 0 {
		return Pos{}
	}
	if p.Line >= len(b.lines) {
		last := len(b.lines) - 1
		return Pos{last, len(b.lines[last])}
	}
	p.Col = max(0, min(p.Col, len(b.lines[p.Line])))
	return p
}

// End returns the position after the last character.
func (b *Buffer) End() Pos {
	last := len(b.lines) - 1
	return Pos{last, len(b.lines[last])}
}

func concat(parts ...[]rune) []rune {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	out := make([]rune, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// Insert inserts text at p and returns the position just after it.
func (b *Buffer) Insert(p Pos, text string) Pos {
	p = b.Clamp(p)
	parts := strings.Split(Normalize(text), "\n")
	line := b.lines[p.Line]
	head, tail := line[:p.Col], line[p.Col:]

	repl := make([][]rune, len(parts))
	for i, s := range parts {
		repl[i] = []rune(s)
	}
	end := Pos{p.Line + len(parts) - 1, len(repl[len(repl)-1])}
	if len(parts) == 1 {
		end.Col += len(head)
	}
	repl[0] = concat(head, repl[0])
	repl[len(repl)-1] = concat(repl[len(repl)-1], tail)

	b.splice(p.Line, p.Line+1, repl)
	return end
}

// Delete removes the text between a and b (in either order).
func (b *Buffer) Delete(a, c Pos) {
	a, c = Order(b.Clamp(a), b.Clamp(c))
	if a == c {
		return
	}
	joined := concat(b.lines[a.Line][:a.Col], b.lines[c.Line][c.Col:])
	b.splice(a.Line, c.Line+1, [][]rune{joined})
}

// Text returns the text between a and b, joined with \n.
func (b *Buffer) Text(a, c Pos) string {
	a, c = Order(b.Clamp(a), b.Clamp(c))
	if a.Line == c.Line {
		return string(b.lines[a.Line][a.Col:c.Col])
	}
	var sb strings.Builder
	sb.WriteString(string(b.lines[a.Line][a.Col:]))
	for i := a.Line + 1; i < c.Line; i++ {
		sb.WriteByte('\n')
		sb.WriteString(string(b.lines[i]))
	}
	sb.WriteByte('\n')
	sb.WriteString(string(b.lines[c.Line][:c.Col]))
	return sb.String()
}

func (b *Buffer) splice(from, to int, repl [][]rune) {
	out := make([][]rune, 0, len(b.lines)-(to-from)+len(repl))
	out = append(out, b.lines[:from]...)
	out = append(out, repl...)
	out = append(out, b.lines[to:]...)
	b.lines = out
}

// Checkpoint records an undo step before an edit of the given kind.
// Consecutive edits of a coalescing kind share one step until BreakGroup.
func (b *Buffer) Checkpoint(kind string, cursor Pos) {
	b.nextVer++
	if !(coalesce[kind] && kind == b.lastKind) {
		b.undo = append(b.undo, snapshot{b.lines, cursor, b.version})
	}
	b.version = b.nextVer
	b.redo = nil
	b.lastKind = kind
}

// BreakGroup ends any coalescing undo group (call on cursor movement).
func (b *Buffer) BreakGroup() { b.lastKind = "" }

// Undo restores the previous state; it returns the cursor to use.
func (b *Buffer) Undo(cursor Pos) (Pos, bool) {
	if len(b.undo) == 0 {
		return cursor, false
	}
	s := b.undo[len(b.undo)-1]
	b.undo = b.undo[:len(b.undo)-1]
	b.redo = append(b.redo, snapshot{b.lines, cursor, b.version})
	b.lines, b.version, b.lastKind = s.lines, s.version, ""
	return s.cursor, true
}

// Redo re-applies an undone step.
func (b *Buffer) Redo(cursor Pos) (Pos, bool) {
	if len(b.redo) == 0 {
		return cursor, false
	}
	s := b.redo[len(b.redo)-1]
	b.redo = b.redo[:len(b.redo)-1]
	b.undo = append(b.undo, snapshot{b.lines, cursor, b.version})
	b.lines, b.version, b.lastKind = s.lines, s.version, ""
	return s.cursor, true
}

func lower(rs []rune) []rune {
	out := make([]rune, len(rs))
	for i, r := range rs {
		out[i] = unicode.ToLower(r)
	}
	return out
}

func index(hay, needle []rune, from int) int {
	for i := from; i+len(needle) <= len(hay); i++ {
		match := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// Find searches case-insensitively for query (single line) starting at from.
// With wrap it continues from the top. It returns the match start.
func (b *Buffer) Find(query string, from Pos, wrap bool) (Pos, bool) {
	q := lower([]rune(query))
	if len(q) == 0 || strings.Contains(query, "\n") {
		return Pos{}, false
	}
	from = b.Clamp(from)
	n := len(b.lines)
	limit := n
	if wrap {
		limit = n + 1
	}
	for k := 0; k < limit; k++ {
		li := (from.Line + k) % n
		if !wrap && from.Line+k >= n {
			break
		}
		start := 0
		if k == 0 {
			start = from.Col
		}
		if i := index(lower(b.lines[li]), q, start); i >= 0 {
			return Pos{li, i}, true
		}
	}
	return Pos{}, false
}
