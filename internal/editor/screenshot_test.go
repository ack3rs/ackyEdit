package editor

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"ackyedit/internal/buffer"
)

// TestScreenshots regenerates the SVG screenshots used in the README:
//
//	SCREENSHOTS=docs/images go test ./internal/editor -run Screenshots
func TestScreenshots(t *testing.T) {
	dir := os.Getenv("SCREENSHOTS")
	if dir == "" {
		t.Skip("set SCREENSHOTS=<dir> to regenerate")
	}
	sample := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(sample, []byte(strings.Join([]string{
		"# ackyEdit understands .env files",
		"",
		"export APP_ENV=production",
		"DB_HOST=localhost",
		"DB_PORT=5432",
		`DB_PASS="s3cr3t # not a comment"`,
		"DATABASE_URL=postgres://${DB_HOST}:$DB_PORT/app",
		"",
		"FEATURE_FLAGS='beta,dark-mode'   # inline comment",
		"this line is missing an equals sign",
		"",
	}, "\n")), 0o644)

	shots := []struct {
		name  string
		setup func(e *Editor)
		after func(e *Editor)
	}{
		{"editor.svg", func(e *Editor) {
			e.cur.Line = 3
			e.handle(key(tcell.KeyEnd, tcell.ModShift))
			e.handle(key(tcell.KeyDown, tcell.ModShift))
		}, nil},
		{"menu.svg", func(e *Editor) {}, func(e *Editor) {
			e.s.HideCursor()
			e.drawMenuBar(1)
			e.drawDropdown(1, 3)
		}},
		{"dialog.svg", func(e *Editor) {}, func(e *Editor) {
			x, y, bw := e.dialogBox("ackyEdit", 34, 6, false)
			e.puts(x+3, y+2, x+bw-2, "Save changes to .env?", e.cfg.Style("dialog"))
			e.drawButtons(x+bw/2, y+4, []string{"Yes", "No", "Cancel"}, 0)
		}},
	}
	goSample := filepath.Join(t.TempDir(), "main.go")
	os.WriteFile(goSample, []byte(strings.Join([]string{
		"// Command hello greets the world.",
		"package main",
		"",
		`import "fmt"`,
		"",
		"/* Greeting is used",
		"   when nobody is named. */",
		"const Greeting = `Hello`",
		"",
		"func main() {",
		"	for i := 0; i < 3; i++ {",
		`		fmt.Printf("%s #%d\n", Greeting, i+1)`,
		"	}",
		"	if err := run(); err != nil {",
		"		panic(err)",
		"	}",
		"}",
	}, "\n")), 0o644)
	shSample := filepath.Join(t.TempDir(), "deploy.sh")
	os.WriteFile(shSample, []byte(strings.Join([]string{
		"#!/usr/bin/env bash",
		"set -euo pipefail",
		"",
		"TARGET=${1:-staging}   # default environment",
		`echo "Deploying to $TARGET as $(whoami)"`,
		"",
		"for f in dist/*.tar.gz; do",
		`  if [ -s "$f" ]; then`,
		`    scp "$f" 'deploy@host:/srv/app/'`,
		"  else",
		`    echo "skipping empty $f" >&2`,
		"    exit 1",
		"  fi",
		"done",
	}, "\n")), 0o644)
	yamlSample := filepath.Join(t.TempDir(), "service.yaml")
	os.WriteFile(yamlSample, []byte(strings.Join([]string{
		"# deployment settings",
		"---",
		"name: ackyedit-demo",
		"replicas: 3",
		"debug: false",
		"timeout: 2.5   # seconds",
		"defaults: &defaults",
		"  region: \"eu-west-2\"",
		"  tags: [web, 'blue', 42]",
		"production:",
		"  <<: *defaults",
		"  owner: ~",
		"  startup: |",
		"    echo \"starting\"",
		"    exec ./server --port 8080",
		"  ports:",
		"    - 8080",
		"    - 8443",
	}, "\n")), 0o644)
	files := map[string]string{"yaml.svg": yamlSample, "editor.svg": sample, "menu.svg": sample, "dialog.svg": sample, "go.svg": goSample, "shell.svg": shSample}
	shots = append(shots,
		struct {
			name  string
			setup func(e *Editor)
			after func(e *Editor)
		}{"go.svg", func(e *Editor) { e.cur = buffer.Pos{Line: 9, Col: 13} }, nil},
		struct {
			name  string
			setup func(e *Editor)
			after func(e *Editor)
		}{"shell.svg", func(e *Editor) { e.cur = buffer.Pos{Line: 4, Col: 0} }, nil},
		struct {
			name  string
			setup func(e *Editor)
			after func(e *Editor)
		}{"yaml.svg", func(e *Editor) { e.cur = buffer.Pos{Line: 2, Col: 6} }, nil},
	)
	for _, sh := range shots {
		e, s := newTestEditor(t, files[sh.name])
		s.SetSize(80, 22)
		sh.setup(e)
		e.render()
		if sh.after != nil {
			sh.after(e)
		}
		s.Show()
		if err := os.WriteFile(filepath.Join(dir, sh.name), []byte(toSVG(s)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func hexOf(c tcell.Color, fallback string) string {
	if c == tcell.ColorDefault || !c.Valid() {
		return fallback
	}
	r, g, b := c.RGB()
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

// toSVG draws the simulated screen as an SVG "terminal window".
func toSVG(s tcell.SimulationScreen) string {
	const cw, ch, pad, bar = 10, 20, 14, 30
	cells, w, h := s.GetContents()
	W, H := w*cw+2*pad, h*ch+2*pad+bar
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", W, H, W, H)
	fmt.Fprintf(&sb, `<rect width="%d" height="%d" rx="10" fill="#1d1f21"/>`+"\n", W, H)
	for i, c := range []string{"#ff5f57", "#febc2e", "#28c840"} {
		fmt.Fprintf(&sb, `<circle cx="%d" cy="15" r="6" fill="%s"/>`+"\n", 20+i*20, c)
	}
	fmt.Fprintf(&sb, `<g transform="translate(%d %d)" font-family="'DejaVu Sans Mono','Menlo','Consolas',monospace" font-size="16">`+"\n", pad, bar+pad/2)

	cx, cy, cursorOn := s.GetCursor()
	// backgrounds: one rect per run of equal colour
	for y := 0; y < h; y++ {
		for x := 0; x < w; {
			_, bg, _ := cells[y*w+x].Style.Decompose()
			col, run := hexOf(bg, "#0000AA"), 1
			for x+run < w {
				_, b2, _ := cells[y*w+x+run].Style.Decompose()
				if hexOf(b2, "#0000AA") != col {
					break
				}
				run++
			}
			fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, x*cw, y*ch, run*cw+1, ch+1, col)
			x += run
		}
		sb.WriteString("\n")
	}
	// text: one <text> per run of equal colour, each glyph pinned to its cell
	for y := 0; y < h; y++ {
		for x := 0; x < w; {
			fg, _, _ := cells[y*w+x].Style.Decompose()
			col := hexOf(fg, "#AAAAAA")
			var xs []string
			var txt strings.Builder
			run := 0
			for x+run < w {
				c := cells[y*w+x+run]
				f2, _, _ := c.Style.Decompose()
				if hexOf(f2, "#AAAAAA") != col {
					break
				}
				if len(c.Runes) > 0 && c.Runes[0] != ' ' {
					xs = append(xs, fmt.Sprint((x+run)*cw))
					txt.WriteString(html.EscapeString(string(c.Runes)))
				}
				run++
			}
			if len(xs) > 0 {
				fmt.Fprintf(&sb, `<text x="%s" y="%d" fill="%s">%s</text>`, strings.Join(xs, " "), y*ch+15, col, txt.String())
			}
			x += run
		}
		sb.WriteString("\n")
	}
	if cursorOn {
		// block cursor (the default); translucent so the character under it shows
		fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="%d" height="%d" fill="#FFFFFF" fill-opacity="0.6"/>`+"\n", cx*cw, cy*ch, cw, ch)
	}
	sb.WriteString("</g>\n</svg>\n")
	return sb.String()
}
