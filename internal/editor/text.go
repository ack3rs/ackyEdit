package editor

import (
	"unicode"

	"github.com/rivo/uniseg"
)

// cluster is one user-visible character (grapheme cluster) on a line.
type cluster struct {
	start, end int // rune indexes [start,end)
	vcol       int // screen column where it starts
	width      int // screen cells
}

// clusters splits a line into grapheme clusters with screen positions.
// Tabs expand to the next tab stop; control characters take one cell.
func clusters(line []rune, tabWidth int) []cluster {
	out := make([]cluster, 0, len(line))
	v := 0
	ascii := true
	for _, r := range line {
		if r >= 0x7f {
			ascii = false
			break
		}
	}
	add := func(start, end int, first rune, w int) {
		switch {
		case first == '\t':
			w = tabWidth - v%tabWidth
		case w < 1:
			w = 1
		}
		out = append(out, cluster{start, end, v, w})
		v += w
	}
	if ascii {
		for i, r := range line {
			add(i, i+1, r, 1)
		}
		return out
	}
	g := uniseg.NewGraphemes(string(line))
	i := 0
	for g.Next() {
		rs := g.Runes()
		add(i, i+len(rs), rs[0], g.Width())
		i += len(rs)
	}
	return out
}

func lineWidth(cs []cluster) int {
	if len(cs) == 0 {
		return 0
	}
	last := cs[len(cs)-1]
	return last.vcol + last.width
}

// vcolOf returns the screen column of rune index col.
func vcolOf(cs []cluster, col int) int {
	for _, c := range cs {
		if c.start >= col {
			return c.vcol
		}
	}
	return lineWidth(cs)
}

// colAtV returns the rune index of the cluster covering screen column v.
func colAtV(cs []cluster, lineLen, v int) int {
	for _, c := range cs {
		if c.vcol+c.width > v {
			return c.start
		}
	}
	return lineLen
}

func nextBoundary(cs []cluster, lineLen, col int) int {
	for _, c := range cs {
		if c.start > col {
			return c.start
		}
	}
	return lineLen
}

func prevBoundary(cs []cluster, col int) int {
	p := 0
	for _, c := range cs {
		if c.start >= col {
			break
		}
		p = c.start
	}
	return p
}

func isWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// displayRune turns control characters into something printable.
func displayRune(r rune) rune {
	if r < 0x20 || r == 0x7f {
		return '?'
	}
	return r
}
