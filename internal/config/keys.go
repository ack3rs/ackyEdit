package config

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

// KeySpec is a configurable key such as "ctrl+space", "f10" or "alt+m".
type KeySpec struct {
	Name string        // display form, e.g. "Ctrl+Space"
	key  tcell.Key     // legacy key code (KeyCtrlSpace, KeyF10, ...), or KeyRune
	r    rune          // rune form (as sent by terminals using the kitty/CSI-u protocol)
	mod  tcell.ModMask // required Ctrl/Alt/Shift
}

// ParseKeys parses a comma-separated list like "ctrl+space, f10".
func ParseKeys(s string) ([]KeySpec, error) {
	var out []KeySpec
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, err := ParseKey(part)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no keys given")
	}
	return out, nil
}

// ParseKey parses one key: modifiers (ctrl, alt, shift) joined with '+'
// to a key name (space, f1-f12, esc, tab, enter, or a single character).
func ParseKey(s string) (KeySpec, error) {
	fields := strings.Split(strings.ToLower(strings.TrimSpace(s)), "+")
	var k KeySpec
	var names []string
	for _, m := range fields[:len(fields)-1] {
		switch strings.TrimSpace(m) {
		case "ctrl", "control":
			k.mod |= tcell.ModCtrl
			names = append(names, "Ctrl")
		case "alt", "option", "opt", "meta":
			k.mod |= tcell.ModAlt
			names = append(names, "Alt")
		case "shift":
			k.mod |= tcell.ModShift
			names = append(names, "Shift")
		default:
			return k, fmt.Errorf("unknown modifier %q in key %q", m, s)
		}
	}
	name := strings.TrimSpace(fields[len(fields)-1])
	ctrl := k.mod&tcell.ModCtrl != 0
	switch {
	case name == "space":
		k.key, k.r = tcell.KeyRune, ' '
		if ctrl {
			k.key = tcell.KeyCtrlSpace
		}
		names = append(names, "Space")
	case name == "esc" || name == "escape":
		k.key = tcell.KeyEsc
		names = append(names, "Esc")
	case name == "tab":
		k.key = tcell.KeyTab
		names = append(names, "Tab")
	case name == "enter" || name == "return":
		k.key = tcell.KeyEnter
		names = append(names, "Enter")
	case len(name) >= 2 && name[0] == 'f' && name[1] >= '0' && name[1] <= '9':
		n, err := strconv.Atoi(name[1:])
		if err != nil || n < 1 || n > 12 {
			return k, fmt.Errorf("unknown key %q", s)
		}
		k.key = tcell.KeyF1 + tcell.Key(n-1)
		names = append(names, "F"+name[1:])
	case len([]rune(name)) == 1:
		r := []rune(name)[0]
		if k.mod&(tcell.ModCtrl|tcell.ModAlt) == 0 {
			return k, fmt.Errorf("key %q needs ctrl or alt (a plain letter would stop you typing it)", s)
		}
		k.key, k.r = tcell.KeyRune, r
		if ctrl && r >= 'a' && r <= 'z' {
			k.key = tcell.KeyCtrlA + tcell.Key(r-'a')
		}
		names = append(names, string(unicode.ToUpper(r)))
	default:
		return k, fmt.Errorf("unknown key %q", s)
	}
	k.Name = strings.Join(names, "+")
	return k, nil
}

// Matches reports whether a key event is this key.
func (k KeySpec) Matches(ev *tcell.EventKey) bool {
	mods := ev.Modifiers() & (tcell.ModCtrl | tcell.ModAlt | tcell.ModShift)
	if k.key != tcell.KeyRune && ev.Key() == k.key {
		if k.key >= tcell.KeyCtrlSpace && k.key <= tcell.KeyCtrlZ {
			// legacy control keys always carry ModCtrl; only Alt has to agree
			return mods&tcell.ModAlt == k.mod&tcell.ModAlt
		}
		return mods == k.mod
	}
	if k.r != 0 && ev.Key() == tcell.KeyRune && unicode.ToLower(ev.Rune()) == k.r {
		mask := tcell.ModCtrl | tcell.ModAlt
		return mods&mask == k.mod&mask
	}
	return false
}
