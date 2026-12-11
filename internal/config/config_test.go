package config

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func fgbg(s tcell.Style) (tcell.Color, tcell.Color) {
	fg, bg, _ := s.Decompose()
	return fg, bg
}

func TestDefaults(t *testing.T) {
	c := Default()
	fg, bg := fgbg(c.Style("text"))
	if fg != tcell.NewHexColor(0xAAAAAA) || bg != tcell.NewHexColor(0x0000AA) {
		t.Fatalf("text %v %v", fg, bg)
	}
	if c.TabWidth != 4 || !c.AutoIndent || !c.TrueColor {
		t.Fatal("bad defaults")
	}
}

func TestParse(t *testing.T) {
	c, warns := Parse(`
# comment
color.text = white on #000080   # inline comment
color.env.key = brightred
tab.width = 8
auto.indent = false
bogus = 1
color.nope = red
color.menu = notacolour
NOEQUALS
`)
	if len(warns) != 4 {
		t.Fatalf("warnings: %v", warns)
	}
	if !strings.HasPrefix(warns[0], "line 7") {
		t.Fatalf("first warning should be for line 7: %v", warns)
	}
	fg, bg := fgbg(c.Style("text"))
	if fg != tcell.NewHexColor(0xFFFFFF) || bg != tcell.NewHexColor(0x000080) {
		t.Fatalf("text %v %v", fg, bg)
	}
	fg, bg = fgbg(c.Style("env.key"))
	if fg != tcell.NewHexColor(0xFF5555) || bg != tcell.NewHexColor(0x000080) {
		t.Fatalf("env.key should follow text bg: %v %v", fg, bg)
	}
	if c.TabWidth != 8 || c.AutoIndent {
		t.Fatal("settings not applied")
	}
}

func TestTemplateRoundTrips(t *testing.T) {
	_, warns := Parse(Template())
	if len(warns) != 0 {
		t.Fatalf("template warnings: %v", warns)
	}
}

func TestCursorSetting(t *testing.T) {
	if c := Default(); c.Cursor != "block" {
		t.Fatalf("default cursor %q", c.Cursor)
	}
	for in, want := range map[string]string{"block": "block", "Underscore": "underscore", "underline": "underscore"} {
		c, warns := Parse("cursor = " + in)
		if len(warns) != 0 || c.Cursor != want {
			t.Fatalf("%s: got %q, warnings %v", in, c.Cursor, warns)
		}
	}
	if c, warns := Parse("cursor = bar"); len(warns) != 1 || c.Cursor != "block" {
		t.Fatalf("bad value: got %q, warnings %v", c.Cursor, warns)
	}
}
