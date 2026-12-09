package buffer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInsertSingleAndMultiLine(t *testing.T) {
	b := FromString("hello world")
	end := b.Insert(Pos{0, 5}, ",")
	if got := b.String(); got != "hello, world" || end != (Pos{0, 6}) {
		t.Fatalf("got %q end %v", got, end)
	}
	end = b.Insert(Pos{0, 6}, "\nfoo\nbar")
	if got := b.String(); got != "hello,\nfoo\nbar world" || end != (Pos{2, 3}) {
		t.Fatalf("got %q end %v", got, end)
	}
}

func TestInsertNormalizesCRLF(t *testing.T) {
	b := New()
	b.Insert(Pos{}, "a\r\nb\rc")
	if b.LineCount() != 3 || b.String() != "a\nb\nc" {
		t.Fatalf("got %q", b.String())
	}
}

func TestDeleteAndText(t *testing.T) {
	b := FromString("one\ntwo\nthree")
	if got := b.Text(Pos{0, 1}, Pos{2, 2}); got != "ne\ntwo\nth" {
		t.Fatalf("text %q", got)
	}
	b.Delete(Pos{2, 2}, Pos{0, 1}) // reversed order is fine
	if got := b.String(); got != "oree" {
		t.Fatalf("got %q", got)
	}
}

func TestUndoRedoAndCoalescing(t *testing.T) {
	b := New()
	cur := Pos{}
	for _, r := range "abc" {
		b.Checkpoint("type", cur)
		cur = b.Insert(cur, string(r))
	}
	b.BreakGroup()
	b.Checkpoint("type", cur)
	cur = b.Insert(cur, "d")
	if !b.Modified() {
		t.Fatal("should be modified")
	}
	cur, _ = b.Undo(cur)
	if b.String() != "abc" || cur != (Pos{0, 3}) {
		t.Fatalf("after undo 1: %q %v", b.String(), cur)
	}
	cur, _ = b.Undo(cur)
	if b.String() != "" || b.Modified() {
		t.Fatalf("after undo 2: %q modified=%v", b.String(), b.Modified())
	}
	cur, _ = b.Redo(cur)
	cur, _ = b.Redo(cur)
	if b.String() != "abcd" || cur != (Pos{0, 4}) {
		t.Fatalf("after redo: %q %v", b.String(), cur)
	}
}

func TestPasteIsNotCoalesced(t *testing.T) {
	b := New()
	b.Checkpoint("paste", Pos{})
	c := b.Insert(Pos{}, "x")
	b.Checkpoint("paste", c)
	c = b.Insert(c, "y")
	b.Undo(c)
	if b.String() != "x" {
		t.Fatalf("got %q", b.String())
	}
}

func TestFindWrapsAndIgnoresCase(t *testing.T) {
	b := FromString("Foo bar\nbaz FOO")
	p, ok := b.Find("foo", Pos{0, 1}, true)
	if !ok || p != (Pos{1, 4}) {
		t.Fatalf("got %v %v", p, ok)
	}
	p, ok = b.Find("foo", Pos{1, 5}, true)
	if !ok || p != (Pos{0, 0}) {
		t.Fatalf("wrap got %v %v", p, ok)
	}
	if _, ok = b.Find("foo", Pos{1, 5}, false); ok {
		t.Fatal("no-wrap should fail")
	}
}

func TestSaveLoadPreservesCRLFAndMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	os.WriteFile(path, []byte("a\r\nb\r\n"), 0o600)
	b, err := Load(path)
	if err != nil || !b.CRLF || b.LineCount() != 3 {
		t.Fatalf("load: %v crlf=%v lines=%d", err, b.CRLF, b.LineCount())
	}
	b.Checkpoint("type", Pos{})
	b.Insert(Pos{1, 1}, "!")
	if err := b.Save(path); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	st, _ := os.Stat(path)
	if string(data) != "a\r\nb!\r\n" || st.Mode().Perm() != 0o600 || b.Modified() {
		t.Fatalf("saved %q mode %v", data, st.Mode())
	}
}

func TestLoadMissingFileIsEmpty(t *testing.T) {
	b, err := Load(filepath.Join(t.TempDir(), "nope"))
	if err != nil || b.String() != "" {
		t.Fatalf("%v %q", err, b.String())
	}
}
