package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"ackyedit/internal/config"
)

func newTestEditor(t *testing.T, path string) (*Editor, tcell.SimulationScreen) {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(80, 25)
	t.Cleanup(s.Fini)
	e, err := New(s, config.Default(), nil, path)
	if err != nil {
		t.Fatal(err)
	}
	e.clip.Remote = true // never touch the real clipboard in tests
	return e, s
}

func key(k tcell.Key, mod tcell.ModMask) *tcell.EventKey { return tcell.NewEventKey(k, 0, mod) }

func typeText(e *Editor, s string) {
	for _, r := range s {
		if r == '\n' {
			e.handle(key(tcell.KeyEnter, 0))
		} else {
			e.handle(tcell.NewEventKey(tcell.KeyRune, r, 0))
		}
	}
}

// screenRow returns row y as text.
func screenRow(s tcell.SimulationScreen, y int) string {
	cells, w, _ := s.GetContents()
	var sb strings.Builder
	for x := 0; x < w; x++ {
		c := cells[y*w+x]
		if len(c.Runes) > 0 {
			sb.WriteString(string(c.Runes))
		}
	}
	return sb.String()
}

func cellStyle(s tcell.SimulationScreen, x, y int) tcell.Style {
	cells, w, _ := s.GetContents()
	return cells[y*w+x].Style
}

func TestTypingAutoIndentAndUndo(t *testing.T) {
	e, _ := newTestEditor(t, "")
	typeText(e, "func x() {\n    body\nend")
	if got := e.buf.String(); got != "func x() {\n    body\n    end" {
		t.Fatalf("got %q", got)
	}
	e.handle(key(tcell.KeyCtrlZ, tcell.ModCtrl)) // undo "end"
	e.handle(key(tcell.KeyCtrlZ, tcell.ModCtrl)) // undo newline+indent
	if got := e.buf.String(); got != "func x() {\n    body" {
		t.Fatalf("after undo %q", got)
	}
}

func TestSelectCopyPaste(t *testing.T) {
	e, s := newTestEditor(t, "")
	typeText(e, "hello world")
	e.handle(key(tcell.KeyHome, 0))
	for i := 0; i < 5; i++ {
		e.handle(key(tcell.KeyRight, tcell.ModShift))
	}
	e.handle(key(tcell.KeyCtrlC, tcell.ModCtrl))
	if got := string(s.GetClipboardData()); got != "hello" {
		t.Fatalf("OSC 52 clipboard got %q", got)
	}
	e.handle(key(tcell.KeyEnd, 0))
	e.handle(key(tcell.KeyCtrlV, tcell.ModCtrl))
	if got := e.buf.String(); got != "hello worldhello" {
		t.Fatalf("got %q", got)
	}
	// typing over a selection replaces it
	e.handle(key(tcell.KeyCtrlA, tcell.ModCtrl))
	typeText(e, "x")
	if got := e.buf.String(); got != "x" {
		t.Fatalf("got %q", got)
	}
}

func TestCutMultiLine(t *testing.T) {
	e, s := newTestEditor(t, "")
	typeText(e, "one\ntwo\nthree")
	e.handle(key(tcell.KeyHome, tcell.ModCtrl))
	e.handle(key(tcell.KeyRight, 0))
	e.handle(key(tcell.KeyDown, tcell.ModShift))
	e.handle(key(tcell.KeyDelete, tcell.ModShift))
	if got := string(s.GetClipboardData()); got != "ne\nt" {
		t.Fatalf("clipboard %q", got)
	}
	if got := e.buf.String(); got != "owo\nthree" {
		t.Fatalf("buffer %q", got)
	}
}

func TestBracketedPasteIsVerbatimAndOneUndo(t *testing.T) {
	e, _ := newTestEditor(t, "")
	typeText(e, "    ")
	e.handle(tcell.NewEventPaste(true))
	for _, r := range "a\r  b\rc" {
		if r == '\r' {
			e.handle(key(tcell.KeyEnter, 0))
		} else {
			e.handle(tcell.NewEventKey(tcell.KeyRune, r, 0))
		}
	}
	e.handle(tcell.NewEventPaste(false))
	if got := e.buf.String(); got != "    a\n  b\nc" {
		t.Fatalf("paste should not auto-indent: %q", got)
	}
	e.handle(key(tcell.KeyCtrlZ, tcell.ModCtrl))
	if got := e.buf.String(); got != "    " {
		t.Fatalf("one undo should remove the paste: %q", got)
	}
}

func TestEmojiMovesAsOneCharacter(t *testing.T) {
	e, _ := newTestEditor(t, "")
	typeText(e, "a👍🏽b")
	e.handle(key(tcell.KeyLeft, 0))
	e.handle(key(tcell.KeyLeft, 0))
	if e.cur.Col != 1 {
		t.Fatalf("cursor col %d", e.cur.Col)
	}
	e.handle(key(tcell.KeyDelete, 0))
	if got := e.buf.String(); got != "ab" {
		t.Fatalf("got %q", got)
	}
}

func TestFindDialog(t *testing.T) {
	e, s := newTestEditor(t, "")
	typeText(e, "foo\nbar baz\nbar")
	e.handle(key(tcell.KeyHome, tcell.ModCtrl))
	for _, r := range "bar" {
		s.InjectKey(tcell.KeyRune, r, 0)
	}
	s.InjectKey(tcell.KeyEnter, 0, 0)
	e.handle(key(tcell.KeyCtrlF, tcell.ModCtrl))
	a, b, ok := e.selection()
	if !ok || a.Line != 1 || a.Col != 0 || b.Col != 3 {
		t.Fatalf("selection %v %v %v", a, b, ok)
	}
	e.handle(key(tcell.KeyF3, 0))
	if a, _, _ := e.selection(); a.Line != 2 {
		t.Fatalf("find next went to %v", a)
	}
}

func TestReplaceAll(t *testing.T) {
	e, s := newTestEditor(t, "")
	typeText(e, "cat cat\ncat")
	for _, r := range "cat" {
		s.InjectKey(tcell.KeyRune, r, 0)
	}
	s.InjectKey(tcell.KeyEnter, 0, 0)
	for _, r := range "dog" {
		s.InjectKey(tcell.KeyRune, r, 0)
	}
	s.InjectKey(tcell.KeyEnter, 0, 0)
	s.InjectKey(tcell.KeyRune, 'a', 0) // "All"
	e.handle(key(tcell.KeyCtrlR, tcell.ModCtrl))
	if got := e.buf.String(); got != "dog dog\ndog" {
		t.Fatalf("got %q", got)
	}
	e.handle(key(tcell.KeyCtrlZ, tcell.ModCtrl))
	if got := e.buf.String(); got != "cat cat\ncat" {
		t.Fatalf("replace all should undo in one step: %q", got)
	}
}

func TestMenuRunsAction(t *testing.T) {
	e, s := newTestEditor(t, "")
	typeText(e, "abc")
	// F10 opens File; Right moves to Edit; 'a' = Select All
	s.InjectKey(tcell.KeyRight, 0, 0)
	s.InjectKey(tcell.KeyRune, 'a', 0)
	e.handle(key(tcell.KeyF10, 0))
	if _, _, ok := e.selection(); !ok {
		t.Fatal("Select All via menu did not select")
	}
}

func TestSaveAndQuitPrompt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	e, s := newTestEditor(t, path)
	typeText(e, "hi")
	s.InjectKey(tcell.KeyRune, 'y', 0) // "Save changes?" -> Yes
	e.handle(key(tcell.KeyCtrlQ, tcell.ModCtrl))
	data, _ := os.ReadFile(path)
	if !e.quit || string(data) != "hi" {
		t.Fatalf("quit=%v data=%q", e.quit, data)
	}
}

func TestRenderLooksLikeEdit(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(path, []byte("# db\nDB_HOST=localhost\n"), 0o644)
	e, s := newTestEditor(t, path)
	e.render()
	s.Show()

	if row := screenRow(s, 0); !strings.Contains(row, "File") || !strings.Contains(row, "Help") {
		t.Fatalf("menu bar: %q", row)
	}
	if row := screenRow(s, 1); !strings.Contains(row, " .env ") {
		t.Fatalf("title: %q", row)
	}
	if row := screenRow(s, 3); !strings.HasPrefix(row, "│DB_HOST=localhost") {
		t.Fatalf("text row: %q", row)
	}
	_, bg, _ := cellStyle(s, 5, 5).Decompose()
	if bg != tcell.NewHexColor(0x0000AA) {
		t.Fatalf("background should be DOS blue, got %v", bg)
	}
	fg, _, _ := cellStyle(s, 1, 3).Decompose()
	if fg != tcell.NewHexColor(0xFFFF55) {
		t.Fatalf(".env key should be yellow, got %v", fg)
	}
	_, mbg, _ := cellStyle(s, 0, 0).Decompose()
	if mbg != tcell.NewHexColor(0xAAAAAA) {
		t.Fatalf("menu bar should be grey, got %v", mbg)
	}
}

func TestCtrlSpaceOpensFileMenu(t *testing.T) {
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyCtrlSpace, 0, tcell.ModCtrl),
		tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModCtrl),
	} {
		e, s := newTestEditor(t, "")
		s.InjectKey(tcell.KeyRune, 'x', 0) // File > Exit
		e.handle(ev)
		if !e.quit {
			t.Fatalf("%s did not open the File menu", ev.Name())
		}
		if e.buf.String() != "" {
			t.Fatalf("%s inserted text", ev.Name())
		}
	}
}

func TestMenuKeyIsConfigurable(t *testing.T) {
	e, s := newTestEditor(t, "")
	cfg, _ := config.Parse("menu.key = alt+m\n")
	e.cfg = cfg
	e.handle(tcell.NewEventKey(tcell.KeyCtrlSpace, 0, tcell.ModCtrl)) // no longer bound
	s.InjectKey(tcell.KeyRune, 'x', 0)
	e.handle(tcell.NewEventKey(tcell.KeyRune, 'm', tcell.ModAlt))
	if !e.quit {
		t.Fatal("alt+m should open the File menu")
	}
	e.render()
	s.Show()
	if row := screenRow(s, 24); !strings.Contains(row, "Alt+M=Menu") {
		t.Fatalf("status bar should show the configured key: %q", row)
	}
}

func TestMenuKeyClosesMenu(t *testing.T) {
	e, s := newTestEditor(t, "")
	s.InjectKey(tcell.KeyCtrlSpace, 0, tcell.ModCtrl) // close again
	e.handle(tcell.NewEventKey(tcell.KeyCtrlSpace, 0, tcell.ModCtrl))
	if e.quit || e.buf.String() != "" {
		t.Fatal("menu should just close")
	}
}

func TestCtrlXSavesAndExits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	e, _ := newTestEditor(t, path)
	typeText(e, "hi")
	e.handle(key(tcell.KeyCtrlX, tcell.ModCtrl))
	data, _ := os.ReadFile(path)
	if !e.quit || string(data) != "hi" {
		t.Fatalf("quit=%v data=%q", e.quit, data)
	}
}

func TestCtrlXUnmodifiedJustExits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "untouched.txt")
	e, _ := newTestEditor(t, path)
	e.handle(key(tcell.KeyCtrlX, tcell.ModCtrl))
	if _, err := os.Stat(path); !e.quit || err == nil {
		t.Fatalf("quit=%v, file should not be created", e.quit)
	}
}

func TestCtrlXUntitledCancelStaysOpen(t *testing.T) {
	e, s := newTestEditor(t, "")
	typeText(e, "draft")
	s.InjectKey(tcell.KeyEsc, 0, 0) // cancel the Save As dialog
	e.handle(key(tcell.KeyCtrlX, tcell.ModCtrl))
	if e.quit || e.buf.String() != "draft" {
		t.Fatal("cancelling Save As must not exit or lose text")
	}
}

func TestGoHighlightingCarriesBlockCommentAcrossScroll(t *testing.T) {
	path := filepath.Join(t.TempDir(), "main.go")
	lines := []string{"package main", "/* a long"}
	for i := 0; i < 40; i++ {
		lines = append(lines, "comment line")
	}
	lines = append(lines, "*/", "func main() {}")
	os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
	e, s := newTestEditor(t, path)
	e.cur.Line = 30 // scroll so the comment's opening line is off screen
	e.scrollToCursor()
	e.render()
	s.Show()
	y := 2 + (20 - e.top) // line 20 is inside the comment
	fg, _, _ := cellStyle(s, 1, y).Decompose()
	if fg != tcell.NewHexColor(0x55FFFF) {
		t.Fatalf("line inside block comment should be comment-coloured, got %v", fg)
	}
}

func TestShebangEnablesShellHighlighting(t *testing.T) {
	e, s := newTestEditor(t, "")
	typeText(e, "#!/bin/bash\nif true; then echo hi; fi")
	e.render()
	s.Show()
	fg, _, _ := cellStyle(s, 1, 3).Decompose() // "if"
	if fg != tcell.NewHexColor(0xFFFF55) {
		t.Fatalf("'if' should be a keyword colour, got %v", fg)
	}
}
