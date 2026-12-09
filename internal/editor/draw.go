package editor

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"

	"ackyedit/internal/buffer"
	"ackyedit/internal/syntax"
)

// Screen layout:
//   row 0        menu bar
//   row 1        top frame with title
//   rows 2..h-3  text (col 0 = frame, col w-1 = vertical scrollbar)
//   row h-2      bottom frame with horizontal scrollbar
//   row h-1      status line

const (
	minW = 24
	minH = 7
)

func (e *Editor) viewHeight() int {
	_, h := e.s.Size()
	return max(1, h-4)
}

func (e *Editor) viewWidth() int {
	w, _ := e.s.Size()
	return max(1, w-2)
}

// scrollToCursor keeps the cursor inside the visible text area.
func (e *Editor) scrollToCursor() {
	vh, vw := e.viewHeight(), e.viewWidth()
	e.top = max(0, min(e.top, e.buf.LineCount()-1))
	if e.cur.Line < e.top {
		e.top = e.cur.Line
	}
	if e.cur.Line >= e.top+vh {
		e.top = e.cur.Line - vh + 1
	}
	v := e.cursorVCol()
	if v < e.left {
		e.left = max(0, v-vw/4)
	}
	if v >= e.left+vw {
		e.left = v - vw + 1 + vw/4
	}
}

// puts writes a string at (x,y), clipped to maxX; returns the next x.
func (e *Editor) puts(x, y, maxX int, s string, st tcell.Style) int {
	g := uniseg.NewGraphemes(s)
	for g.Next() && x < maxX {
		rs := g.Runes()
		e.s.SetContent(x, y, rs[0], rs[1:], st)
		x += max(1, g.Width())
	}
	return x
}

func (e *Editor) fill(x, y, w, h int, r rune, st tcell.Style) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			e.s.SetContent(i, j, r, nil, st)
		}
	}
}

func (e *Editor) draw() {
	e.render()
	e.s.Show()
}

// render paints the editor (menus and dialogs paint on top of it).
func (e *Editor) render() {
	w, h := e.s.Size()
	e.s.SetStyle(e.cfg.Style("text"))
	e.s.Clear()
	if w < minW || h < minH {
		e.s.HideCursor()
		e.puts(0, 0, w, "Window too small", e.cfg.Style("status"))
		return
	}
	e.drawMenuBar(-1)
	e.drawFrame(w, h)
	e.drawText(w, h)
	e.drawScrollbars(w, h)
	e.drawStatus(w, h)

	vcol := e.cursorVCol()
	e.s.SetCursorStyle(tcell.CursorStyleBlinkingUnderline)
	e.s.ShowCursor(1+vcol-e.left, 2+e.cur.Line-e.top)
}

func (e *Editor) drawFrame(w, h int) {
	st := e.cfg.Style("frame")
	e.s.SetContent(0, 1, '┌', nil, st)
	e.fill(1, 1, w-2, 1, '─', st)
	e.s.SetContent(w-1, 1, '┐', nil, st)
	for y := 2; y < h-2; y++ {
		e.s.SetContent(0, y, '│', nil, st)
	}
	e.s.SetContent(0, h-2, '└', nil, st)
	e.s.SetContent(w-1, h-2, '┘', nil, st)

	title := " " + e.displayName() + " "
	if e.buf.Modified() {
		title = " " + e.displayName() + " • "
	}
	tw := uniseg.StringWidth(title)
	if tw > w-4 {
		title = title[:max(0, w-4)]
		tw = uniseg.StringWidth(title)
	}
	e.puts((w-tw)/2, 1, w-1, title, e.cfg.Style("title"))
}

// kindStyle maps a highlight kind to its colour, e.g. "syntax.keyword".
func (e *Editor) kindStyle(prefix string, k syntax.Kind) tcell.Style {
	if k == syntax.Plain {
		return e.cfg.Style("text")
	}
	return e.cfg.Style(prefix + k.Name())
}

// highlighter picks one from the file name or a shebang on line 1.
func (e *Editor) highlighter() syntax.Highlighter {
	return syntax.For(e.path, string(e.buf.Line(0)))
}

func (e *Editor) drawText(w, h int) {
	textSt, selSt := e.cfg.Style("text"), e.cfg.Style("selection")
	selA, selB, hasSel := e.selection()
	inSel := func(p buffer.Pos) bool {
		return hasSel && !p.Less(selA) && p.Less(selB)
	}
	right := w - 1
	hl := e.highlighter()
	state := 0
	if hl != nil {
		// carry multi-line state (block comments, raw strings) down to the first visible line
		for i := 0; i < e.top && i < e.buf.LineCount(); i++ {
			_, state = hl.Line(e.buf.Line(i), state)
		}
	}
	for row := 0; row < h-4; row++ {
		li := e.top + row
		y := 2 + row
		if li >= e.buf.LineCount() {
			break
		}
		line := e.buf.Line(li)
		var kinds []syntax.Kind
		if hl != nil {
			kinds, state = hl.Line(line, state)
		}
		cs := clusters(line, e.cfg.TabWidth)
		for _, c := range cs {
			x := 1 + c.vcol - e.left
			if x+c.width <= 1 {
				continue
			}
			if x >= right {
				break
			}
			st := textSt
			if kinds != nil {
				st = e.kindStyle(hl.Prefix(), kinds[c.start])
			}
			if inSel(buffer.Pos{Line: li, Col: c.start}) {
				st = selSt
			}
			r := line[c.start]
			if r == '\t' || x < 1 || x+c.width > right {
				// tabs, and wide characters cut off by the edges, become spaces
				for i := 0; i < c.width; i++ {
					if x+i >= 1 && x+i < right {
						e.s.SetContent(x+i, y, ' ', nil, st)
					}
				}
				continue
			}
			e.s.SetContent(x, y, displayRune(r), line[c.start+1:c.end], st)
		}
		// show a selected line break as one highlighted cell
		if inSel(buffer.Pos{Line: li, Col: len(line)}) {
			if x := 1 + lineWidth(cs) - e.left; x >= 1 && x < right {
				e.s.SetContent(x, y, ' ', nil, selSt)
			}
		}
	}
}

func (e *Editor) drawScrollbars(w, h int) {
	st := e.cfg.Style("scrollbar")
	// vertical: rows 2..h-3 at column w-1
	top, bottom := 2, h-3
	e.s.SetContent(w-1, top, '▲', nil, st)
	e.s.SetContent(w-1, bottom, '▼', nil, st)
	track := bottom - top - 1
	for y := top + 1; y < bottom; y++ {
		e.s.SetContent(w-1, y, '░', nil, st)
	}
	if track > 0 {
		pos := 0
		if n := e.buf.LineCount(); n > 1 {
			pos = e.cur.Line * (track - 1) / (n - 1)
		}
		e.s.SetContent(w-1, top+1+pos, '█', nil, st)
	}

	// horizontal: columns 1..w-2 on row h-2
	left, right := 1, w-2
	e.s.SetContent(left, h-2, '◄', nil, st)
	e.s.SetContent(right, h-2, '►', nil, st)
	htrack := right - left - 1
	for x := left + 1; x < right; x++ {
		e.s.SetContent(x, h-2, '░', nil, st)
	}
	if htrack > 0 {
		widest := 1
		for i := 0; i < e.buf.LineCount(); i++ {
			widest = max(widest, lineWidth(e.cs(i)))
		}
		pos := min(htrack-1, e.cursorVCol()*(htrack-1)/widest)
		e.s.SetContent(left+1+pos, h-2, '█', nil, st)
	}
}

func (e *Editor) drawStatus(w, h int) {
	st := e.cfg.Style("status")
	e.fill(0, h-1, w, 1, ' ', st)
	pos := fmt.Sprintf(" Line:%d  Col:%d ", e.cur.Line+1, e.cursorVCol()+1)
	pos = fmt.Sprintf("%20s", pos)
	msg := " <F1=Help>  " + e.cfg.MenuKeys[0].Name + "=Menu  Ctrl+S=Save  Ctrl+Q=Quit"
	msgSt := st
	if e.status != "" {
		msg = " " + e.status
		if e.statusErr {
			msgSt = e.cfg.Style("status.error")
		}
	}
	posX := w - len(pos)
	e.s.SetContent(posX-1, h-1, '│', nil, st)
	e.puts(0, h-1, posX-1, msg+" ", msgSt)
	e.puts(posX, h-1, w, pos, st)
}
