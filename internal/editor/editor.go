// Package editor is the DOS EDIT-style user interface.
package editor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"

	"ackyedit/internal/buffer"
	"ackyedit/internal/clipboard"
	"ackyedit/internal/config"
	"ackyedit/internal/syntax"
)

// Editor is the whole application state.
type Editor struct {
	s    tcell.Screen
	cfg  *config.Config
	clip *clipboard.Clipboard

	buf      *buffer.Buffer
	path     string
	cur      buffer.Pos
	anchor   *buffer.Pos // selection anchor; nil means no selection
	wantVCol int         // remembered column for up/down movement
	top      int         // first visible line
	left     int         // first visible screen column

	envSyntax bool
	status    string
	statusErr bool
	lastFind  string

	pasting  bool
	pasteBuf []rune

	quit bool
}

// New creates an editor for path ("" for an untitled file).
func New(s tcell.Screen, cfg *config.Config, warnings []string, path string) (*Editor, error) {
	e := &Editor{s: s, cfg: cfg, clip: clipboard.New()}
	if err := e.load(path); err != nil {
		return nil, err
	}
	if len(warnings) > 0 {
		e.setError(fmt.Sprintf("~/.ackyedit %s", warnings[0]))
	}
	return e, nil
}

func (e *Editor) load(path string) error {
	b := buffer.New()
	if path != "" {
		var err error
		if b, err = buffer.Load(path); err != nil {
			return err
		}
	}
	e.buf, e.path = b, path
	e.cur, e.anchor, e.top, e.left, e.wantVCol = buffer.Pos{}, nil, 0, 0, 0
	e.envSyntax = path != "" && syntax.IsEnvFile(path)
	return nil
}

func (e *Editor) setStatus(msg string) { e.status, e.statusErr = msg, false }
func (e *Editor) setError(msg string)  { e.status, e.statusErr = msg, true }

// Run is the main event loop.
func (e *Editor) Run() {
	for !e.quit {
		e.draw()
		e.handle(e.s.PollEvent())
	}
}

func (e *Editor) handle(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventResize:
		e.s.Sync()
	case *tcell.EventPaste:
		if ev.Start() {
			e.pasting, e.pasteBuf = true, e.pasteBuf[:0]
		} else {
			e.pasting = false
			e.insertText(string(e.pasteBuf), "paste")
		}
	case *tcell.EventKey:
		if e.pasting {
			e.collectPaste(ev)
			return
		}
		e.status = ""
		e.handleKey(ev)
	}
	e.scrollToCursor()
}

// collectPaste gathers bracketed-paste input verbatim (no auto-indent).
func (e *Editor) collectPaste(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyRune:
		e.pasteBuf = append(e.pasteBuf, ev.Rune())
	case tcell.KeyEnter:
		e.pasteBuf = append(e.pasteBuf, '\r')
	case tcell.KeyCtrlJ:
		e.pasteBuf = append(e.pasteBuf, '\n')
	case tcell.KeyTab:
		e.pasteBuf = append(e.pasteBuf, '\t')
	}
}

func (e *Editor) handleKey(ev *tcell.EventKey) {
	mod := ev.Modifiers()
	shift := mod&tcell.ModShift != 0
	ctrl := mod&tcell.ModCtrl != 0
	alt := mod&tcell.ModAlt != 0
	vertical := false

	if e.isMenuKey(ev) {
		e.openMenu(0)
		return
	}

	switch ev.Key() {
	case tcell.KeyRune:
		if alt {
			e.openMenuByHotkey(ev.Rune())
			return
		}
		e.insertText(string(ev.Rune()), "type")
	case tcell.KeyF1:
		e.help()
	case tcell.KeyF3:
		e.findNext()
	case tcell.KeyEsc:
		e.anchor = nil

	case tcell.KeyCtrlN:
		e.newFile()
	case tcell.KeyCtrlO:
		e.open()
	case tcell.KeyCtrlS:
		e.save()
	case tcell.KeyCtrlQ:
		e.exit()
	case tcell.KeyCtrlZ:
		e.undo()
	case tcell.KeyCtrlY:
		e.redo()
	case tcell.KeyCtrlA:
		e.selectAll()
	case tcell.KeyCtrlC:
		e.copy()
	case tcell.KeyCtrlX:
		e.saveAndExit()
	case tcell.KeyCtrlV:
		e.paste()
	case tcell.KeyCtrlF:
		e.find()
	case tcell.KeyCtrlR:
		e.replace()

	case tcell.KeyEnter:
		e.enter()
	case tcell.KeyTab:
		e.tab()
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		e.backspace()
	case tcell.KeyDelete:
		if shift {
			e.cut()
		} else {
			e.deleteForward()
		}

	case tcell.KeyLeft:
		e.move(shift, func() {
			if a, _, ok := e.selection(); ok && !shift {
				e.cur = a
				return
			}
			if ctrl {
				e.wordLeft()
			} else {
				e.charLeft()
			}
		})
	case tcell.KeyRight:
		e.move(shift, func() {
			if _, b, ok := e.selection(); ok && !shift {
				e.cur = b
				return
			}
			if ctrl {
				e.wordRight()
			} else {
				e.charRight()
			}
		})
	case tcell.KeyUp:
		vertical = true
		e.move(shift, func() { e.lineMove(-1) })
	case tcell.KeyDown:
		vertical = true
		e.move(shift, func() { e.lineMove(1) })
	case tcell.KeyPgUp:
		vertical = true
		e.move(shift, func() { e.top -= e.viewHeight(); e.lineMove(-e.viewHeight()) })
	case tcell.KeyPgDn:
		vertical = true
		e.move(shift, func() { e.top += e.viewHeight(); e.lineMove(e.viewHeight()) })
	case tcell.KeyHome:
		e.move(shift, func() {
			if ctrl {
				e.cur = buffer.Pos{}
			} else {
				e.home()
			}
		})
	case tcell.KeyEnd:
		e.move(shift, func() {
			if ctrl {
				e.cur = e.buf.End()
			} else {
				e.cur.Col = len(e.buf.Line(e.cur.Line))
			}
		})
	}
	if !vertical {
		e.wantVCol = e.cursorVCol()
	}
}

func (e *Editor) isMenuKey(ev *tcell.EventKey) bool {
	for _, k := range e.cfg.MenuKeys {
		if k.Matches(ev) {
			return true
		}
	}
	return false
}

// menuKeyNames is e.g. "Ctrl+Space / F10".
func (e *Editor) menuKeyNames() string {
	names := make([]string, len(e.cfg.MenuKeys))
	for i, k := range e.cfg.MenuKeys {
		names[i] = k.Name
	}
	return strings.Join(names, " / ")
}

// ---- cursor movement ----

func (e *Editor) cs(line int) []cluster { return clusters(e.buf.Line(line), e.cfg.TabWidth) }

func (e *Editor) cursorVCol() int { return vcolOf(e.cs(e.cur.Line), e.cur.Col) }

// move runs f as a cursor movement, extending the selection when shift is held.
func (e *Editor) move(shift bool, f func()) {
	if shift && e.anchor == nil {
		a := e.cur
		e.anchor = &a
	}
	f()
	e.cur = e.buf.Clamp(e.cur)
	if !shift {
		e.anchor = nil
	}
	e.buf.BreakGroup()
}

func (e *Editor) charLeft() {
	if e.cur.Col > 0 {
		e.cur.Col = prevBoundary(e.cs(e.cur.Line), e.cur.Col)
	} else if e.cur.Line > 0 {
		e.cur.Line--
		e.cur.Col = len(e.buf.Line(e.cur.Line))
	}
}

func (e *Editor) charRight() {
	line := e.buf.Line(e.cur.Line)
	if e.cur.Col < len(line) {
		e.cur.Col = nextBoundary(e.cs(e.cur.Line), len(line), e.cur.Col)
	} else if e.cur.Line < e.buf.LineCount()-1 {
		e.cur = buffer.Pos{Line: e.cur.Line + 1}
	}
}

func (e *Editor) wordLeft() {
	if e.cur.Col == 0 {
		e.charLeft()
		return
	}
	line := e.buf.Line(e.cur.Line)
	c := e.cur.Col
	for c > 0 && !isWord(line[c-1]) {
		c--
	}
	for c > 0 && isWord(line[c-1]) {
		c--
	}
	e.cur.Col = c
}

func (e *Editor) wordRight() {
	line := e.buf.Line(e.cur.Line)
	if e.cur.Col >= len(line) {
		e.charRight()
		return
	}
	c := e.cur.Col
	for c < len(line) && isWord(line[c]) {
		c++
	}
	for c < len(line) && !isWord(line[c]) {
		c++
	}
	e.cur.Col = c
}

func (e *Editor) lineMove(delta int) {
	e.cur.Line = max(0, min(e.buf.LineCount()-1, e.cur.Line+delta))
	e.cur.Col = colAtV(e.cs(e.cur.Line), len(e.buf.Line(e.cur.Line)), e.wantVCol)
}

// home toggles between the first non-blank character and column 0.
func (e *Editor) home() {
	line := e.buf.Line(e.cur.Line)
	indent := 0
	for indent < len(line) && (line[indent] == ' ' || line[indent] == '\t') {
		indent++
	}
	if e.cur.Col == indent {
		e.cur.Col = 0
	} else {
		e.cur.Col = indent
	}
}

func (e *Editor) selectAll() {
	a := buffer.Pos{}
	e.anchor = &a
	e.cur = e.buf.End()
}

// selection returns the ordered selection, if any non-empty one exists.
func (e *Editor) selection() (buffer.Pos, buffer.Pos, bool) {
	if e.anchor == nil || *e.anchor == e.cur {
		return buffer.Pos{}, buffer.Pos{}, false
	}
	a, b := buffer.Order(*e.anchor, e.cur)
	return a, b, true
}

// ---- editing ----

// deleteSelection removes the selection without making an undo checkpoint.
func (e *Editor) deleteSelection() bool {
	a, b, ok := e.selection()
	if ok {
		e.buf.Delete(a, b)
		e.cur = a
	}
	e.anchor = nil
	return ok
}

// insertText replaces the selection (if any) with text as one undo step.
func (e *Editor) insertText(text, kind string) {
	if _, _, ok := e.selection(); ok {
		kind = "replace-selection"
	}
	if text == "" && kind != "replace-selection" {
		return
	}
	e.buf.Checkpoint(kind, e.cur)
	e.deleteSelection()
	e.cur = e.buf.Insert(e.cur, text)
}

func (e *Editor) enter() {
	text := "\n"
	if e.cfg.AutoIndent {
		line := e.buf.Line(e.cur.Line)
		i := 0
		for i < len(line) && i < e.cur.Col && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		text += string(line[:i])
	}
	e.insertText(text, "enter")
}

func (e *Editor) tab() {
	n := e.cfg.TabWidth - e.cursorVCol()%e.cfg.TabWidth
	if _, _, ok := e.selection(); ok {
		n = e.cfg.TabWidth
	}
	e.insertText(strings.Repeat(" ", n), "type")
}

func (e *Editor) backspace() {
	if _, _, ok := e.selection(); ok {
		e.buf.Checkpoint("delete-selection", e.cur)
		e.deleteSelection()
		return
	}
	if e.cur == (buffer.Pos{}) {
		return
	}
	from := e.cur
	if e.cur.Col > 0 {
		from.Col = prevBoundary(e.cs(e.cur.Line), e.cur.Col)
	} else {
		from = buffer.Pos{Line: e.cur.Line - 1, Col: len(e.buf.Line(e.cur.Line - 1))}
	}
	e.buf.Checkpoint("backspace", e.cur)
	e.buf.Delete(from, e.cur)
	e.cur = from
}

func (e *Editor) deleteForward() {
	if _, _, ok := e.selection(); ok {
		e.buf.Checkpoint("delete-selection", e.cur)
		e.deleteSelection()
		return
	}
	if e.cur == e.buf.End() {
		return
	}
	to := e.cur
	line := e.buf.Line(e.cur.Line)
	if e.cur.Col < len(line) {
		to.Col = nextBoundary(e.cs(e.cur.Line), len(line), e.cur.Col)
	} else {
		to = buffer.Pos{Line: e.cur.Line + 1}
	}
	e.buf.Checkpoint("delete", e.cur)
	e.buf.Delete(e.cur, to)
}

func (e *Editor) undo() {
	if c, ok := e.buf.Undo(e.cur); ok {
		e.cur, e.anchor = e.buf.Clamp(c), nil
	} else {
		e.setStatus("Nothing to undo")
	}
}

func (e *Editor) redo() {
	if c, ok := e.buf.Redo(e.cur); ok {
		e.cur, e.anchor = e.buf.Clamp(c), nil
	} else {
		e.setStatus("Nothing to redo")
	}
}

// ---- clipboard ----

func (e *Editor) copy() bool {
	a, b, ok := e.selection()
	if !ok {
		e.setStatus("Nothing selected")
		return false
	}
	text := e.buf.Text(a, b)
	if err := e.clip.Copy(e.s, text); err != nil {
		// OSC 52 was still sent; only the local tool failed.
		e.setError("Copied via terminal only (" + err.Error() + ")")
		return true
	}
	e.setStatus(fmt.Sprintf("Copied %d characters", len([]rune(text))))
	return true
}

func (e *Editor) cut() {
	if e.copy() {
		e.buf.Checkpoint("cut", e.cur)
		e.deleteSelection()
	}
}

func (e *Editor) paste() {
	text := e.clip.Paste()
	if text == "" {
		e.setStatus("Clipboard is empty")
		return
	}
	e.insertText(text, "paste")
}

// ---- files ----

func (e *Editor) displayName() string {
	if e.path == "" {
		return "Untitled"
	}
	return filepath.Base(e.path)
}

func (e *Editor) save() bool {
	if e.path == "" {
		return e.saveAs()
	}
	if err := e.buf.Save(e.path); err != nil {
		e.message("Error", "Could not save "+e.displayName()+":\n"+err.Error())
		return false
	}
	e.setStatus("Saved " + e.path)
	if e.path == config.Path() {
		e.reloadConfig()
	}
	return true
}

func (e *Editor) saveAs() bool {
	name, ok := e.input("Save As", "File name:", e.path)
	if !ok || strings.TrimSpace(name) == "" {
		return false
	}
	e.path = expandHome(strings.TrimSpace(name))
	e.envSyntax = syntax.IsEnvFile(e.path)
	return e.save()
}

// confirmDiscard asks to save unsaved changes. It returns false to abort.
func (e *Editor) confirmDiscard() bool {
	if !e.buf.Modified() {
		return true
	}
	switch e.choice("ackyEdit", "Save changes to "+e.displayName()+"?", []string{"Yes", "No", "Cancel"}) {
	case 0:
		return e.save()
	case 1:
		return true
	}
	return false
}

func (e *Editor) newFile() {
	if e.confirmDiscard() {
		e.load("")
	}
}

func (e *Editor) open() {
	if !e.confirmDiscard() {
		return
	}
	name, ok := e.input("Open", "File name:", "")
	if !ok || strings.TrimSpace(name) == "" {
		return
	}
	e.openPath(expandHome(strings.TrimSpace(name)), "")
}

func (e *Editor) openPath(path, template string) {
	_, statErr := os.Stat(path)
	if err := e.load(path); err != nil {
		e.message("Error", "Could not open "+path+":\n"+err.Error())
		return
	}
	if os.IsNotExist(statErr) {
		if template != "" {
			e.buf = buffer.FromString(template)
		}
		e.setStatus("New file: " + path)
	}
}

// saveAndExit saves unsaved changes, then quits; it stays open if saving fails or is cancelled.
func (e *Editor) saveAndExit() {
	if e.buf.Modified() && !e.save() {
		return
	}
	e.quit = true
}

func (e *Editor) exit() {
	if e.confirmDiscard() {
		e.quit = true
	}
}

func (e *Editor) editConfig() {
	if e.confirmDiscard() {
		e.openPath(config.Path(), config.Template())
	}
}

func (e *Editor) reloadConfig() {
	cfg, warns := config.Load(config.Path())
	e.cfg = cfg
	if len(warns) > 0 {
		e.message("Configuration", "~/.ackyedit has problems (these settings were skipped):\n"+strings.Join(warns, "\n"))
		return
	}
	e.setStatus("Configuration reloaded")
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

// ---- search ----

func (e *Editor) find() {
	initial := e.lastFind
	if a, b, ok := e.selection(); ok && a.Line == b.Line {
		initial = e.buf.Text(a, b)
	}
	q, ok := e.input("Find", "Find what:", initial)
	if !ok || q == "" {
		return
	}
	e.lastFind = q
	e.findNext()
}

func (e *Editor) findNext() {
	if e.lastFind == "" {
		e.find()
		return
	}
	p, ok := e.buf.Find(e.lastFind, e.cur, true)
	if !ok {
		e.setStatus("Match not found")
		return
	}
	e.selectMatch(p)
	e.buf.BreakGroup()
}

func (e *Editor) selectMatch(p buffer.Pos) {
	a := p
	e.anchor = &a
	e.cur = buffer.Pos{Line: p.Line, Col: p.Col + len([]rune(e.lastFind))}
}

// replace walks the whole document from the top, asking at each match.
func (e *Editor) replace() {
	q, ok := e.input("Replace", "Find what:", e.lastFind)
	if !ok || q == "" {
		return
	}
	e.lastFind = q
	with, ok := e.input("Replace", "Replace with:", "")
	if !ok {
		return
	}
	pos, count, all := buffer.Pos{}, 0, false
	e.buf.BreakGroup()
	for {
		p, found := e.buf.Find(q, pos, false)
		if !found {
			break
		}
		e.selectMatch(p)
		if !all {
			e.scrollToCursor()
			switch e.choiceAt("Replace", "Replace this occurrence?", []string{"Yes", "No", "All", "Cancel"}, true) {
			case 0:
			case 1:
				pos = e.cur
				continue
			case 2:
				all = true
			default:
				e.setStatus(fmt.Sprintf("%d replaced", count))
				return
			}
		}
		kind := "replace"
		if all {
			kind = "replaceall"
		}
		e.buf.Checkpoint(kind, e.cur)
		e.deleteSelection()
		e.cur = e.buf.Insert(e.cur, with)
		pos = e.cur
		count++
	}
	e.anchor = nil
	e.setStatus(fmt.Sprintf("%d replaced", count))
}
