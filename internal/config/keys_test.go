package config

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestParseAndMatchKeys(t *testing.T) {
	cases := []struct {
		spec string
		name string
		hit  []*tcell.EventKey
		miss []*tcell.EventKey
	}{
		{"ctrl+space", "Ctrl+Space",
			[]*tcell.EventKey{
				tcell.NewEventKey(tcell.KeyCtrlSpace, 0, tcell.ModCtrl), // legacy NUL byte
				tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModCtrl),    // kitty / CSI-u
			},
			[]*tcell.EventKey{tcell.NewEventKey(tcell.KeyRune, ' ', 0)}},
		{"F10", "F10",
			[]*tcell.EventKey{tcell.NewEventKey(tcell.KeyF10, 0, 0)},
			[]*tcell.EventKey{tcell.NewEventKey(tcell.KeyF10, 0, tcell.ModShift)}},
		{"alt+m", "Alt+M",
			[]*tcell.EventKey{tcell.NewEventKey(tcell.KeyRune, 'm', tcell.ModAlt)},
			[]*tcell.EventKey{tcell.NewEventKey(tcell.KeyRune, 'm', 0)}},
		{"ctrl+b", "Ctrl+B",
			[]*tcell.EventKey{tcell.NewEventKey(tcell.KeyCtrlB, 0, tcell.ModCtrl)},
			[]*tcell.EventKey{tcell.NewEventKey(tcell.KeyRune, 'b', 0)}},
	}
	for _, c := range cases {
		k, err := ParseKey(c.spec)
		if err != nil {
			t.Fatalf("%s: %v", c.spec, err)
		}
		if k.Name != c.name {
			t.Errorf("%s: name %q", c.spec, k.Name)
		}
		for _, ev := range c.hit {
			if !k.Matches(ev) {
				t.Errorf("%s should match %v", c.spec, ev.Name())
			}
		}
		for _, ev := range c.miss {
			if k.Matches(ev) {
				t.Errorf("%s should not match %v", c.spec, ev.Name())
			}
		}
	}
}

func TestBadKeys(t *testing.T) {
	for _, s := range []string{"m", "hyper+x", "f13", "ctrl+banana", ""} {
		if _, err := ParseKeys(s); err == nil {
			t.Errorf("%q should fail", s)
		}
	}
}

func TestMenuKeyConfig(t *testing.T) {
	c, warns := Parse("menu.key = alt+m, f9\n")
	if len(warns) != 0 || len(c.MenuKeys) != 2 || c.MenuKeys[0].Name != "Alt+M" {
		t.Fatalf("%v %v", warns, c.MenuKeys)
	}
	c, warns = Parse("menu.key = nonsense\n")
	if len(warns) != 1 || c.MenuKeys[0].Name != "Ctrl+Space" {
		t.Fatalf("bad value should keep default: %v %v", warns, c.MenuKeys)
	}
}
