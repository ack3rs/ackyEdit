package editor

import (
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"

	"ackyedit/internal/buffer"
)

// box draws a single-line framed box filled with st, with an optional title.
func (e *Editor) box(x, y, w, h int, title string, st tcell.Style) {
	e.fill(x, y, w, h, ' ', st)
	e.s.SetContent(x, y, '┌', nil, st)
	e.s.SetContent(x+w-1, y, '┐', nil, st)
	e.s.SetContent(x, y+h-1, '└', nil, st)
	e.s.SetContent(x+w-1, y+h-1, '┘', nil, st)
	e.fill(x+1, y, w-2, 1, '─', st)
	e.fill(x+1, y+h-1, w-2, 1, '─', st)
	for j := y + 1; j < y+h-1; j++ {
		e.s.SetContent(x, j, '│', nil, st)
		e.s.SetContent(x+w-1, j, '│', nil, st)
	}
	if title != "" {
		t := " " + title + " "
		e.puts(x+(w-uniseg.StringWidth(t))/2, y, x+w-1, t, st)
	}
}

// shadow darkens the cells below and to the right of a box, DOS style.
func (e *Editor) shadow(x, y, w, h int) {
	sw, sh := e.s.Size()
	dark := func(cx, cy int) {
		if cx < 0 || cy < 0 || cx >= sw || cy >= sh {
			return
		}
		r, comb, _, _ := e.s.GetContent(cx, cy)
		e.s.SetContent(cx, cy, r, comb, e.cfg.Style("shadow"))
	}
	for i := x + 2; i < x+w+2; i++ {
		dark(i, y+h)
	}
	for j := y + 1; j < y+h; j++ {
		dark(x+w, j)
		dark(x+w+1, j)
	}
}

func buttonsWidth(buttons []string) int {
	n := 0
	for _, b := range buttons {
		n += len(b) + 4 + 2 // "< b >" plus gap
	}
	return n - 2
}

func (e *Editor) drawButtons(cx, y int, buttons []string, focus int) {
	x := cx - buttonsWidth(buttons)/2
	for i, b := range buttons {
		st := e.cfg.Style("dialog.button")
		if i == focus {
			st = e.cfg.Style("dialog.button.selected")
		}
		x = e.puts(x, y, x+len(b)+4, "< "+b+" >", st) + 2
	}
}

// dialogBox positions and draws an empty dialog; returns its origin and width.
func (e *Editor) dialogBox(title string, wantW, bh int, nearBottom bool) (int, int, int) {
	w, h := e.s.Size()
	bw := min(wantW, w-4)
	x := (w - bw) / 2
	y := (h - bh) / 2
	if nearBottom {
		y = max(2, h-bh-3)
	}
	e.box(x, y, bw, bh, title, e.cfg.Style("dialog"))
	e.shadow(x, y, bw, bh)
	return x, y, bw
}

// input asks for one line of text. ok is false on Esc / Cancel.
func (e *Editor) input(title, label, initial string) (string, bool) {
	text := []rune(initial)
	pos, off, focus := len(text), 0, 0 // focus: 0 field, 1 OK, 2 Cancel
	buttons := []string{"OK", "Cancel"}
	pasting := false
	insert := func(s string) {
		s = strings.ReplaceAll(buffer.Normalize(s), "\n", " ")
		rs := []rune(s)
		text = append(text[:pos], append(rs, text[pos:]...)...)
		pos += len(rs)
	}
	for {
		e.render()
		x, y, bw := e.dialogBox(title, 64, 7, false)
		dst := e.cfg.Style("dialog")
		e.puts(x+2, y+2, x+bw-2, label, dst)
		fw := bw - 4
		if pos < off {
			off = pos
		}
		if pos >= off+fw {
			off = pos - fw + 1
		}
		e.fill(x+2, y+3, fw, 1, ' ', e.cfg.Style("dialog.input"))
		e.puts(x+2, y+3, x+2+fw, string(text[off:min(len(text), off+fw)]), e.cfg.Style("dialog.input"))
		e.drawButtons(x+bw/2, y+5, buttons, focus-1)
		if focus == 0 {
			e.s.ShowCursor(x+2+uniseg.StringWidth(string(text[off:pos])), y+3)
		} else {
			e.s.HideCursor()
		}
		e.s.Show()

		switch ev := e.s.PollEvent().(type) {
		case *tcell.EventResize:
			e.s.Sync()
		case *tcell.EventPaste:
			pasting = ev.Start()
		case *tcell.EventKey:
			if pasting {
				if ev.Key() == tcell.KeyRune {
					insert(string(ev.Rune()))
				}
				continue
			}
			switch ev.Key() {
			case tcell.KeyEsc:
				return "", false
			case tcell.KeyEnter:
				return string(text), focus != 2
			case tcell.KeyTab:
				focus = (focus + 1) % 3
			case tcell.KeyBacktab:
				focus = (focus + 2) % 3
			case tcell.KeyLeft:
				pos = max(0, pos-1)
			case tcell.KeyRight:
				pos = min(len(text), pos+1)
			case tcell.KeyHome, tcell.KeyCtrlA:
				pos = 0
			case tcell.KeyEnd, tcell.KeyCtrlE:
				pos = len(text)
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				if pos > 0 {
					text = append(text[:pos-1], text[pos:]...)
					pos--
				}
			case tcell.KeyDelete:
				if pos < len(text) {
					text = append(text[:pos], text[pos+1:]...)
				}
			case tcell.KeyCtrlU:
				text, pos = nil, 0
			case tcell.KeyCtrlV:
				insert(e.clip.Paste())
			case tcell.KeyRune:
				focus = 0
				insert(string(ev.Rune()))
			}
		}
	}
}

// choice shows a message with buttons; returns the button index or -1 (Esc).
func (e *Editor) choice(title, msg string, buttons []string) int {
	return e.choiceAt(title, msg, buttons, false)
}

func (e *Editor) choiceAt(title, msg string, buttons []string, nearBottom bool) int {
	_, h := e.s.Size()
	lines := strings.Split(msg, "\n")
	lines = lines[:min(len(lines), max(1, h-9))]
	want := max(30, buttonsWidth(buttons)+6)
	for _, l := range lines {
		want = max(want, uniseg.StringWidth(l)+6)
	}
	focus := 0
	for {
		e.render()
		e.s.HideCursor()
		x, y, bw := e.dialogBox(title, want, len(lines)+5, nearBottom)
		for i, l := range lines {
			e.puts(x+3, y+2+i, x+bw-2, l, e.cfg.Style("dialog"))
		}
		e.drawButtons(x+bw/2, y+3+len(lines), buttons, focus)
		e.s.Show()

		switch ev := e.s.PollEvent().(type) {
		case *tcell.EventResize:
			e.s.Sync()
		case *tcell.EventKey:
			switch ev.Key() {
			case tcell.KeyEsc:
				return -1
			case tcell.KeyEnter:
				return focus
			case tcell.KeyTab, tcell.KeyRight:
				focus = (focus + 1) % len(buttons)
			case tcell.KeyBacktab, tcell.KeyLeft:
				focus = (focus + len(buttons) - 1) % len(buttons)
			case tcell.KeyRune:
				r := unicode.ToLower(ev.Rune())
				for i, b := range buttons {
					if unicode.ToLower(rune(b[0])) == r {
						return i
					}
				}
			}
		}
	}
}

func (e *Editor) message(title, msg string) { e.choice(title, msg, []string{"OK"}) }

func (e *Editor) help() {
	e.message("Keyboard Shortcuts", strings.Join([]string{
		"Open menus: " + e.menuKeyNames() + " / Alt+letter",
		"Ctrl+N  New            Ctrl+O  Open",
		"Ctrl+S  Save           Ctrl+Q  Quit",
		"Ctrl+Z  Undo           Ctrl+Y  Redo",
		"Ctrl+X  Save and exit  Shift+Del  Cut",
		"Ctrl+C  Copy           Ctrl+V  Paste",
		"Ctrl+A  Select all",
		"Ctrl+F  Find           F3      Find next",
		"Ctrl+R  Replace        Esc     Clear selection",
		"",
		"Shift+arrows select, Ctrl+arrows move by word.",
		"Home toggles between indent and column 1.",
		"Copy goes to the system clipboard (OSC 52 + pbcopy).",
		"Settings live in ~/.ackyedit (Options menu);",
		"menu.key there changes the menu key.",
	}, "\n"))
}

func (e *Editor) about() {
	e.message("About", "ackyEdit\n\nA small editor in the style of MS-DOS EDIT.")
}
