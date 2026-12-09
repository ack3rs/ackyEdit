// ackyEdit: a small terminal text editor in the style of MS-DOS EDIT.
package main

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"

	"ackyedit/internal/config"
	"ackyedit/internal/editor"
)

// version is set at build time: -ldflags "-X main.version=v1.2.3"
var version = "dev"

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "-v" || os.Args[1] == "--version") {
		fmt.Println("ackyedit", version)
		return
	}
	if len(os.Args) > 2 || (len(os.Args) == 2 && (os.Args[1] == "-h" || os.Args[1] == "--help")) {
		fmt.Fprintln(os.Stderr, "usage: ackyedit [file]\n       ackyedit --version")
		os.Exit(2)
	}
	path := ""
	if len(os.Args) == 2 {
		path = os.Args[1]
	}

	cfg, warnings := config.Load(config.Path())
	if cfg.TrueColor && os.Getenv("COLORTERM") == "" {
		// keep the exact DOS blues even when a multiplexer drops COLORTERM
		os.Setenv("COLORTERM", "truecolor")
	}

	s, err := tcell.NewScreen()
	if err == nil {
		err = s.Init()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ackyedit:", err)
		os.Exit(1)
	}
	s.EnablePaste()

	ed, err := editor.New(s, cfg, warnings, path)
	if err != nil {
		s.Fini()
		fmt.Fprintln(os.Stderr, "ackyedit:", err)
		os.Exit(1)
	}

	defer func() {
		s.SetCursorStyle(tcell.CursorStyleDefault)
		s.Fini()
		if r := recover(); r != nil {
			panic(r)
		}
	}()
	ed.Run()
}
