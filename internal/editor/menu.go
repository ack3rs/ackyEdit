package editor

import (
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

// menuItem label uses '&' before the hotkey letter, e.g. "&Open...".
type menuItem struct {
	label    string
	shortcut string
	action   func(*Editor)
}

type menu struct {
	title string // with '&' hotkey marker
	items []menuItem
	right bool // right-aligned (Help)
}

var separator = menuItem{}

var menus []menu

func init() { menus = menuTable() }

func menuTable() []menu {
	return []menu{
		{title: "&File", items: []menuItem{
			{"&New", "Ctrl+N", (*Editor).newFile},
			{"&Open...", "Ctrl+O", (*Editor).open},
			{"&Save", "Ctrl+S", func(e *Editor) { e.save() }},
			{"Save &As...", "", func(e *Editor) { e.saveAs() }},
			separator,
			{"Sa&ve and Exit", "Ctrl+X", (*Editor).saveAndExit},
			{"E&xit", "Ctrl+Q", (*Editor).exit},
		}},
		{title: "&Edit", items: []menuItem{
			{"&Undo", "Ctrl+Z", (*Editor).undo},
			{"&Redo", "Ctrl+Y", (*Editor).redo},
			separator,
			{"Cu&t", "Shift+Del", (*Editor).cut},
			{"&Copy", "Ctrl+C", func(e *Editor) { e.copy() }},
			{"&Paste", "Ctrl+V", (*Editor).paste},
			separator,
			{"Select &All", "Ctrl+A", (*Editor).selectAll},
		}},
		{title: "&Search", items: []menuItem{
			{"&Find...", "Ctrl+F", (*Editor).find},
			{"Find &Next", "F3", (*Editor).findNext},
			{"&Replace...", "Ctrl+R", (*Editor).replace},
		}},
		{title: "&Options", items: []menuItem{
			{"&Edit Configuration", "", (*Editor).editConfig},
			{"&Reload Configuration", "", (*Editor).reloadConfig},
		}},
		{title: "&Help", right: true, items: []menuItem{
			{"&Keyboard Shortcuts", "F1", (*Editor).help},
			{"&About", "", (*Editor).about},
		}},
	}
}

// splitHotkey turns "&Open" into "Open", hotkey 'o', index 0.
func splitHotkey(label string) (string, rune, int) {
	i := strings.IndexByte(label, '&')
	if i < 0 || i+1 >= len(label) {
		return label, 0, -1
	}
	plain := label[:i] + label[i+1:]
	return plain, unicode.ToLower(rune(label[i+1])), i
}

// menuX returns the screen column of each menu title.
func menuX(w int) []int {
	xs := make([]int, len(menus))
	x := 1
	for i, m := range menus {
		plain, _, _ := splitHotkey(m.title)
		if m.right {
			xs[i] = w - len(plain) - 3
			continue
		}
		xs[i] = x
		x += len(plain) + 2
	}
	return xs
}

// putLabel draws " label " with the hotkey letter highlighted.
func (e *Editor) putLabel(x, y int, label string, st, hot tcell.Style) int {
	plain, _, hi := splitHotkey(label)
	e.s.SetContent(x, y, ' ', nil, st)
	x++
	for i, r := range plain {
		s := st
		if i == hi {
			s = hot
		}
		e.s.SetContent(x, y, r, nil, s)
		x++
	}
	e.s.SetContent(x, y, ' ', nil, st)
	return x + 1
}

// hotStyle is the hotkey colour on top of a given background.
func (e *Editor) hotStyle(base tcell.Style) tcell.Style {
	fg, _, _ := e.cfg.Style("menu.hotkey").Decompose()
	return base.Foreground(fg)
}

func (e *Editor) drawMenuBar(active int) {
	w, _ := e.s.Size()
	st := e.cfg.Style("menu")
	e.fill(0, 0, w, 1, ' ', st)
	for i, x := range menuX(w) {
		s := st
		if i == active {
			s = e.cfg.Style("menu.selected")
		}
		e.putLabel(x, 0, menus[i].title, s, e.hotStyle(s))
	}
}

func menuWidth(m menu) (labelW, total int) {
	shortW := 0
	for _, it := range m.items {
		plain, _, _ := splitHotkey(it.label)
		labelW = max(labelW, uniseg.StringWidth(plain))
		shortW = max(shortW, len(it.shortcut))
	}
	total = labelW + 4
	if shortW > 0 {
		total += shortW + 3
	}
	return labelW, total
}

func (e *Editor) drawDropdown(mi, sel int) {
	w, _ := e.s.Size()
	m := menus[mi]
	_, bw := menuWidth(m)
	bw += 2
	x := min(menuX(w)[mi]-1, w-bw-2)
	x = max(0, x)
	bh := len(m.items) + 2
	st := e.cfg.Style("menu")
	e.box(x, 1, bw, bh, "", st)
	for i, it := range m.items {
		y := 2 + i
		if it.label == "" {
			e.s.SetContent(x, y, '├', nil, st)
			e.fill(x+1, y, bw-2, 1, '─', st)
			e.s.SetContent(x+bw-1, y, '┤', nil, st)
			continue
		}
		s := st
		if i == sel {
			s = e.cfg.Style("menu.selected")
		}
		e.fill(x+1, y, bw-2, 1, ' ', s)
		e.putLabel(x+1, y, it.label, s, e.hotStyle(s))
		if it.shortcut != "" {
			e.puts(x+bw-2-len(it.shortcut), y, x+bw-1, it.shortcut, s)
		}
	}
	e.shadow(x, 1, bw, bh)
}

func (e *Editor) openMenuByHotkey(r rune) {
	r = unicode.ToLower(r)
	for i, m := range menus {
		if _, k, _ := splitHotkey(m.title); k == r {
			e.openMenu(i)
			return
		}
	}
}

func nextItem(m menu, i, dir int) int {
	n := len(m.items)
	for k := 0; k < n; k++ {
		i = (i + dir + n) % n
		if m.items[i].label != "" {
			return i
		}
	}
	return i
}

// openMenu runs the menu loop, then performs the chosen action.
func (e *Editor) openMenu(mi int) {
	sel := 0
	var chosen func(*Editor)
loop:
	for {
		e.render()
		e.s.HideCursor()
		e.drawMenuBar(mi)
		e.drawDropdown(mi, sel)
		e.s.Show()

		switch ev := e.s.PollEvent().(type) {
		case *tcell.EventResize:
			e.s.Sync()
		case *tcell.EventKey:
			if e.isMenuKey(ev) {
				break loop
			}
			switch ev.Key() {
			case tcell.KeyEsc:
				break loop
			case tcell.KeyLeft:
				mi, sel = (mi+len(menus)-1)%len(menus), 0
			case tcell.KeyRight:
				mi, sel = (mi+1)%len(menus), 0
			case tcell.KeyUp:
				sel = nextItem(menus[mi], sel, -1)
			case tcell.KeyDown:
				sel = nextItem(menus[mi], sel, 1)
			case tcell.KeyHome:
				sel = 0
			case tcell.KeyEnd:
				sel = nextItem(menus[mi], 0, -1)
			case tcell.KeyEnter:
				chosen = menus[mi].items[sel].action
				break loop
			case tcell.KeyRune:
				r := unicode.ToLower(ev.Rune())
				if ev.Modifiers()&tcell.ModAlt != 0 {
					for i, m := range menus {
						if _, k, _ := splitHotkey(m.title); k == r {
							mi, sel = i, 0
						}
					}
					continue
				}
				for _, it := range menus[mi].items {
					if _, k, _ := splitHotkey(it.label); k == r && it.label != "" {
						chosen = it.action
						break loop
					}
				}
			}
		}
	}
	if chosen != nil {
		e.draw()
		chosen(e)
	}
}
