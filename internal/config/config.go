// Package config loads ~/.ackyedit, a KEY=VALUE file.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// DOS / CGA palette.
var Palette = map[string]string{
	"black": "#000000", "blue": "#0000AA", "green": "#00AA00", "cyan": "#00AAAA",
	"red": "#AA0000", "magenta": "#AA00AA", "brown": "#AA5500", "lightgrey": "#AAAAAA",
	"lightgray": "#AAAAAA", "darkgrey": "#555555", "darkgray": "#555555",
	"brightblue": "#5555FF", "brightgreen": "#55FF55", "brightcyan": "#55FFFF",
	"brightred": "#FF5555", "brightmagenta": "#FF55FF", "yellow": "#FFFF55",
	"brightyellow": "#FFFF55", "white": "#FFFFFF",
}

// defaultColors are the classic EDIT colours. Entries with only a foreground
// take their background from "text".
var defaultColors = []struct{ name, spec string }{
	{"text", "#AAAAAA on #0000AA"},
	{"selection", "#0000AA on #AAAAAA"},
	{"frame", "#AAAAAA on #0000AA"},
	{"title", "#0000AA on #AAAAAA"},
	{"scrollbar", "#000000 on #AAAAAA"},
	{"menu", "#000000 on #AAAAAA"},
	{"menu.hotkey", "#FFFFFF on #AAAAAA"},
	{"menu.selected", "#AAAAAA on #000000"},
	{"menu.disabled", "#555555 on #AAAAAA"},
	{"status", "#000000 on #00AAAA"},
	{"status.error", "#FFFFFF on #AA0000"},
	{"dialog", "#000000 on #AAAAAA"},
	{"dialog.input", "#FFFFFF on #0000AA"},
	{"dialog.button", "#000000 on #AAAAAA"},
	{"dialog.button.selected", "#FFFFFF on #000000"},
	{"shadow", "#555555 on #000000"},
	{"env.export", "#AAAAAA"},
	{"env.key", "#FFFF55"},
	{"env.value", "#FFFFFF"},
	{"env.string", "#55FF55"},
	{"env.var", "#FF55FF"},
	{"env.comment", "#55FFFF"},
	{"env.error", "#FF5555"},
	{"syntax.keyword", "#FFFF55"},
	{"syntax.type", "#FFFFFF"},
	{"syntax.string", "#55FF55"},
	{"syntax.number", "#FF55FF"},
	{"syntax.comment", "#55FFFF"},
	{"syntax.var", "#FF55FF"},
	{"syntax.key", "#FFFFFF"},
}

// Config holds editor settings.
type Config struct {
	Styles     map[string]tcell.Style
	TabWidth   int
	AutoIndent bool
	TrueColor  bool
	MenuKeys   []KeySpec
	Cursor     string // "block" or "underscore"
}

// DefaultMenuKeys opens the menus.
const DefaultMenuKeys = "ctrl+space, f10"

// Path returns the config file location (~/.ackyedit).
func Path() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".ackyedit"
	}
	return filepath.Join(home, ".ackyedit")
}

// Default returns the built-in configuration.
func Default() *Config {
	keys, err := ParseKeys(DefaultMenuKeys)
	if err != nil {
		panic(err)
	}
	c := &Config{Styles: map[string]tcell.Style{}, TabWidth: 4, AutoIndent: true, TrueColor: true, MenuKeys: keys, Cursor: "block"}
	for _, d := range defaultColors {
		if err := c.setColor(d.name, d.spec); err != nil {
			panic(err)
		}
	}
	return c
}

// Style returns the style for an element (falls back to "text").
func (c *Config) Style(name string) tcell.Style {
	if s, ok := c.Styles[name]; ok {
		return s
	}
	return c.Styles["text"]
}

// ParseColor accepts #RRGGBB, RRGGBB or a DOS colour name.
func ParseColor(s string) (tcell.Color, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if hex, ok := Palette[strings.ReplaceAll(s, " ", "")]; ok {
		s = hex
	}
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return 0, fmt.Errorf("bad colour %q", s)
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, fmt.Errorf("bad colour %q", s)
	}
	return tcell.NewHexColor(int32(v)), nil
}

func (c *Config) setColor(name, spec string) error {
	fgS, bgS, hasBG := strings.Cut(spec, " on ")
	base := c.Styles["text"]
	if cur, ok := c.Styles[name]; ok {
		base = cur
	}
	fg, err := ParseColor(fgS)
	if err != nil {
		return err
	}
	base = base.Foreground(fg)
	if hasBG {
		bg, err := ParseColor(bgS)
		if err != nil {
			return err
		}
		base = base.Background(bg)
	} else if followsTextBG(name) {
		_, bg, _ := c.Styles["text"].Decompose()
		base = base.Background(bg)
	}
	c.Styles[name] = base
	return nil
}

// followsTextBG: highlight colours are foreground-only on the text background.
func followsTextBG(name string) bool {
	return strings.HasPrefix(name, "env.") || strings.HasPrefix(name, "syntax.")
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "true", "yes", "on", "1":
		return true, nil
	case "false", "no", "off", "0":
		return false, nil
	}
	return false, fmt.Errorf("expected true or false, got %q", s)
}

// stripComment removes an inline " # ..." comment (hash followed by space or end).
func stripComment(v string) string {
	for i := 1; i < len(v); i++ {
		if v[i] == '#' && (v[i-1] == ' ' || v[i-1] == '\t') && (i+1 == len(v) || v[i+1] == ' ' || v[i+1] == '\t') {
			return strings.TrimSpace(v[:i])
		}
	}
	return v
}

// Parse reads config text on top of the defaults. It never fails: problems
// are returned as warnings ("line N: ...") and the bad setting is skipped.
func Parse(text string) (*Config, []string) {
	c := Default()
	var warns []string
	// When "text" changes, env.* backgrounds should follow; apply text first.
	type kv struct {
		n        int
		key, val string
	}
	var items []kv
	for n, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			warns = append(warns, fmt.Sprintf("line %d: missing '='", n+1))
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
		val = stripComment(strings.TrimSpace(val))
		if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') && val[len(val)-1] == val[0] {
			val = val[1 : len(val)-1]
		}
		items = append(items, kv{n + 1, key, val})
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].key == "color.text" && items[j].key != "color.text"
	})
	for _, it := range items {
		if err := c.apply(it.key, it.val); err != nil {
			warns = append(warns, fmt.Sprintf("line %d: %v", it.n, err))
		}
	}
	sort.SliceStable(warns, func(i, j int) bool { return lineNo(warns[i]) < lineNo(warns[j]) })
	return c, warns
}

func lineNo(w string) int {
	var n int
	fmt.Sscanf(w, "line %d:", &n)
	return n
}

func (c *Config) apply(key, val string) error {
	switch {
	case strings.HasPrefix(key, "color."):
		name := strings.TrimPrefix(key, "color.")
		if _, ok := c.Styles[name]; !ok {
			return fmt.Errorf("unknown colour setting %q", key)
		}
		if name == "text" {
			// keep env.* backgrounds in step with the text background
			if err := c.setColor(name, val); err != nil {
				return err
			}
			_, bg, _ := c.Styles["text"].Decompose()
			for n, s := range c.Styles {
				if followsTextBG(n) {
					c.Styles[n] = s.Background(bg)
				}
			}
			return nil
		}
		return c.setColor(name, val)
	case key == "tab.width":
		n, err := strconv.Atoi(val)
		if err != nil || n < 1 || n > 16 {
			return fmt.Errorf("tab.width must be 1-16")
		}
		c.TabWidth = n
	case key == "auto.indent":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.AutoIndent = b
	case key == "menu.key":
		keys, err := ParseKeys(val)
		if err != nil {
			return err
		}
		c.MenuKeys = keys
	case key == "cursor":
		switch v := strings.ToLower(val); v {
		case "block", "underscore":
			c.Cursor = v
		case "underline":
			c.Cursor = "underscore"
		default:
			return fmt.Errorf("cursor must be block or underscore, got %q", val)
		}
	case key == "truecolor":
		b, err := parseBool(val)
		if err != nil {
			return err
		}
		c.TrueColor = b
	default:
		return fmt.Errorf("unknown setting %q", key)
	}
	return nil
}

// Load reads the config file. A missing file gives the defaults.
func Load(path string) (*Config, []string) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Default(), nil
		}
		return Default(), []string{err.Error()}
	}
	return Parse(string(data))
}

// Template is the text used when creating a new config file.
func Template() string {
	var sb strings.Builder
	sb.WriteString("# ackyEdit configuration\n")
	sb.WriteString("# Colours: #RRGGBB or a DOS name (blue, lightgrey, brightyellow, ...)\n")
	sb.WriteString("# written as \"foreground on background\". Restart or use\n")
	sb.WriteString("# Options > Reload Configuration to apply changes.\n\n")
	width := 0
	for _, d := range defaultColors {
		width = max(width, len(d.name))
	}
	for _, d := range defaultColors {
		fmt.Fprintf(&sb, "color.%-*s = %s\n", width, d.name, d.spec)
	}
	sb.WriteString("\n# key(s) that open the menus, comma separated: ctrl+space, f10, alt+m, ...\n")
	sb.WriteString("menu.key    = " + DefaultMenuKeys + "\n")
	sb.WriteString("\ntab.width   = 4\nauto.indent = true\n")
	sb.WriteString("# cursor shape: block or underscore\ncursor      = block\n")
	sb.WriteString("# force 24-bit colour so the terminal theme can't change the blues\ntruecolor   = true\n")
	return sb.String()
}
