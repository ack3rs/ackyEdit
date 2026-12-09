// Package clipboard bridges the editor and the system clipboard.
//
// Copy sends text two ways at once: OSC 52 (through the terminal, works over
// SSH and in Ghostty) and the OS clipboard tool (pbcopy etc.) when running
// locally — so copying still works if a multiplexer swallows OSC 52.
// Paste reads the OS clipboard locally; over SSH, where the remote side can't
// read your Mac's clipboard, it falls back to the editor's own last copy.
package clipboard

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Terminal is the part of tcell.Screen used for OSC 52.
type Terminal interface{ SetClipboard([]byte) }

// Clipboard remembers the last copy and knows whether we're remote.
type Clipboard struct {
	internal string
	Remote   bool
}

// New detects an SSH session from the environment.
func New() *Clipboard {
	return &Clipboard{Remote: os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != ""}
}

// Copy puts text on the system clipboard.
func (c *Clipboard) Copy(t Terminal, text string) error {
	c.internal = text
	if t != nil {
		t.SetClipboard([]byte(text))
	}
	if c.Remote {
		return nil
	}
	return run(copyCmd(), text)
}

// Paste returns the system clipboard text (or the internal copy as a fallback).
func (c *Clipboard) Paste() string {
	if !c.Remote {
		if cmd := pasteCmd(); cmd != nil {
			if out, err := output(cmd); err == nil {
				return out
			}
		}
	}
	return c.internal
}

// utf8Env forces a UTF-8 locale: pbcopy/pbpaste mangle non-ASCII text otherwise.
func utf8Env() []string {
	return append(os.Environ(), "LANG=en_US.UTF-8", "LC_ALL=en_US.UTF-8", "LC_CTYPE=UTF-8")
}

func have(name string) bool { _, err := exec.LookPath(name); return err == nil }

func copyCmd() []string {
	switch {
	case runtime.GOOS == "darwin":
		return []string{"pbcopy"}
	case os.Getenv("WAYLAND_DISPLAY") != "" && have("wl-copy"):
		return []string{"wl-copy"}
	case have("xclip"):
		return []string{"xclip", "-selection", "clipboard"}
	case have("xsel"):
		return []string{"xsel", "--clipboard", "--input"}
	}
	return nil
}

func pasteCmd() []string {
	switch {
	case runtime.GOOS == "darwin":
		return []string{"pbpaste"}
	case os.Getenv("WAYLAND_DISPLAY") != "" && have("wl-paste"):
		return []string{"wl-paste", "--no-newline"}
	case have("xclip"):
		return []string{"xclip", "-selection", "clipboard", "-o"}
	case have("xsel"):
		return []string{"xsel", "--clipboard", "--output"}
	}
	return nil
}

func run(argv []string, input string) error {
	if argv == nil {
		return errors.New("no clipboard tool found")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = utf8Env()
	cmd.Stdin = strings.NewReader(input)
	return cmd.Run()
}

func output(argv []string) (string, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = utf8Env()
	out, err := cmd.Output()
	return string(out), err
}
