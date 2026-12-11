<p align="center">
  <img src="docs/images/logo.svg" alt="ackyEdit" width="560">
</p>

<p align="center">
  <b>A small, modeless terminal text editor that looks like MS-DOS EDIT.</b><br>
  Blue screen, grey menus, drop shadows — and copy &amp; paste that actually works with your terminal.
</p>

<p align="center">
  <img src="docs/images/editor.svg" alt="ackyEdit editing a .env file" width="820">
</p>

---

## Why

Most terminal editors are either modal (the "how do I exit vim?" problem) or look nothing like
the friendly editor many of us learned on. ackyEdit is deliberately small: open a file, type,
select with Shift, copy, paste, save. No modes, no plugins, no surprises.

## Features

- **The classic look** — exact CGA colours (`#0000AA` blue, `#AAAAAA` grey, cyan status line),
  framed window, scrollbar, menus and dialogs with DOS-style drop shadows. Colours are sent as
  24-bit values so your terminal theme can't change them.
- **Modeless editing** with familiar keys, undo/redo, find, and replace.
- **Clipboard that just works** — copy goes to the system clipboard through the terminal *and*
  the OS at the same time; paste is verbatim (no staircase indentation). [How it works](#clipboard)
- **Syntax highlighting** for **Go**, **shell scripts** (sh/bash/zsh), **YAML**, **Makefiles** and **`.env`** files, in
  DOS-palette colours. [Details](#syntax-highlighting)
- **Unicode-aware** — accents, CJK and emoji (including skin tones and ZWJ sequences) move and
  delete as single characters.
- **Keeps your file as it was** — CRLF/LF line endings and file permissions are preserved.
- **Configurable** through a simple `~/.ackyedit` file.

## Install

**Homebrew** (macOS and Linux):

```sh
brew install ack3rs/tap/ackyedit
```

**Pre-built binaries** for macOS (Apple Silicon & Intel) and Linux (x86-64 & ARM64) are attached
to each [GitHub release](https://github.com/ack3rs/ackyEdit/releases). Unpack and put `ackyedit`
on your `PATH`:

```sh
tar -xzf ackyedit-v1.0.0-darwin-arm64.tar.gz
sudo mv ackyedit-v1.0.0-darwin-arm64/ackyedit /usr/local/bin/
```

(macOS may quarantine a downloaded binary; clear it with `xattr -d com.apple.quarantine /usr/local/bin/ackyedit`.)

**From source** (Go 1.24 or newer):

```sh
git clone https://github.com/ack3rs/ackyEdit.git && cd ackyEdit
make install          # or: go install .
```

Or just build it in place with `make build` and run `./ackyedit`.

## Usage

```sh
ackyedit              # new, untitled file
ackyedit notes.txt    # open (or create) a file
ackyedit .env         # .env files get syntax highlighting
```

Press **Ctrl+Space** for the menus, **F1** for help, **Ctrl+X** to save and exit.

<p align="center">
  <img src="docs/images/menu.svg" alt="The Edit menu" width="410">
  <img src="docs/images/dialog.svg" alt="Save changes dialog" width="410">
</p>

## Keys

| Key | Action | | Key | Action |
|---|---|---|---|---|
| **Ctrl+Space** / F10 | Open menus (at File) | | **F1** | Help |
| Alt+letter | Open a menu directly | | Esc | Close menu / clear selection |
| **Ctrl+S** | Save | | **Ctrl+X** | Save and exit |
| Ctrl+Q | Quit (asks to save) | | Ctrl+N / Ctrl+O | New / Open |
| **Ctrl+C** | Copy | | **Ctrl+V** | Paste |
| Shift+Del | Cut | | Ctrl+A | Select all |
| Ctrl+Z | Undo | | Ctrl+Y | Redo |
| Ctrl+F | Find | | F3 | Find next |
| Ctrl+R | Replace | | Tab | Indent to next tab stop |
| Shift+arrows, Shift+Home/End | Select | | Ctrl+←/→ | Move by word |
| Home | Toggle indent / column 1 | | Ctrl+Home/End | Start / end of file |

Inside menus use the arrow keys and Enter, or press the highlighted letter. In dialogs,
Tab moves between the field and the buttons.

> **Why not Ctrl+H for Replace?** Terminals send the same code for Ctrl+H and Backspace,
> so the editor can't tell them apart.

## Clipboard

Copy and paste were the one thing ackyEdit had to get right, so it covers every route:

| Action | What happens |
|---|---|
| **Ctrl+C** / Shift+Del | The selection goes to the system clipboard **two ways at once**: an OSC 52 escape sequence through the terminal (works over SSH) *and* `pbcopy` when running locally (works even if a multiplexer like tmux or Herdr swallows OSC 52). |
| **Ctrl+V** | Pastes from the system clipboard (`pbpaste`), so it always matches Cmd+V. Over SSH — where the remote side can't read your Mac's clipboard — it pastes ackyEdit's own last copy. |
| **Cmd+V** | Arrives as a *bracketed paste*: inserted verbatim as one undo step, with auto-indent switched off so pasted code doesn't staircase. |
| Mouse selection | ackyEdit doesn't capture the mouse, so the terminal's own selection still works — but it copies the frame and scrollbar characters too. Prefer Shift+arrows and Ctrl+C. |

`pbcopy`/`pbpaste` are run with a UTF-8 locale; without it they garble anything that isn't ASCII.
On Linux, `wl-copy`/`wl-paste`, `xclip` or `xsel` are used when available.

## Syntax highlighting

| Language | Files |
|---|---|
| Go | `*.go` |
| YAML | `*.yaml`, `*.yml` |
| Makefile | `Makefile`, `makefile`, `GNUmakefile`, `*.mk`, `*.mak` |
| Shell | `*.sh`, `*.bash`, `*.zsh`, `*.ksh`, `.bashrc`, `.zshrc`, `.profile` and friends, or any file starting with a `#!` line for `sh`, `bash`, `zsh`, `ksh` or `dash` (including `#!/usr/bin/env bash`) |
| `.env` | `.env`, `.env.*` (e.g. `.env.local`), `*.env`, and ackyEdit's own `.ackyedit` |

Go, shell and YAML share one colour scheme: keywords yellow, builtins, types and YAML keys white,
strings green, numbers, `$variables` and YAML anchors/aliases/tags magenta, comments cyan. YAML
`true`/`false`/`null`, `---` and block-scalar markers (`|`, `>`) are yellow. Multi-line constructs —
Go block comments and raw strings, shell strings, YAML `|`/`>` blocks — are tracked correctly even
when their first line is scrolled off screen.
Makefiles use the same colours: directives (`ifeq`, `include`, `define`…), special targets like
`.PHONY` and functions like `$(wildcard …)` yellow, targets and variable names white,
`$(VARS)` and `$@`-style automatic variables magenta. Recipe lines are highlighted as shell, and
`define … endef` blocks and `\` continuations are tracked across lines.
A new, untitled file picks up shell highlighting as soon as you type a `#!/bin/bash` line.

<p align="center">
  <img src="docs/images/go.svg" alt="Go highlighting" width="410">
  <img src="docs/images/shell.svg" alt="Shell highlighting" width="410">
</p>
<p align="center">
  <img src="docs/images/yaml.svg" alt="YAML highlighting" width="410">
</p>

### `.env` files

```sh
# comment                              → cyan
export APP_ENV=production              → "export" grey, key yellow, value white
DB_PASS="s3cr3t # not a comment"       → quoted string green ('#' inside quotes is text)
URL=https://${HOST}:$PORT/app          → ${VAR} and $VAR magenta
FLAGS=a,b   # inline comment           → '#' after whitespace starts a comment
this line has no equals sign           → red
```

An inline comment needs whitespace on both sides of `#`, so colour values like
`#AAAAAA on #0000AA` are not mistaken for comments.

## Configuration

Settings live in **`~/.ackyedit`**, in the same `KEY=VALUE` format as a `.env` file (so ackyEdit
highlights its own config). Use **Options → Edit Configuration** to open it — if it doesn't exist
yet it's created pre-filled with every default. Saving it reloads the settings immediately.

```sh
# colours: "#RRGGBB" or a DOS name, written as "foreground on background"
color.text      = lightgrey on blue
color.env.key   = brightyellow

menu.key        = ctrl+space, f10   # key(s) that open the menus
tab.width       = 4
auto.indent     = true
truecolor       = true              # force 24-bit colour (see below)
cursor          = block             # or underscore
```

A bad line never stops the editor: it's skipped and reported in the status bar.

### Settings

| Setting | Default | Meaning |
|---|---|---|
| `menu.key` | `ctrl+space, f10` | Comma-separated keys that open the menus. Modifiers `ctrl`, `alt`, `shift` + `space`, `f1`–`f12`, `esc`, `tab`, `enter` or a single character (letters need `ctrl` or `alt`). |
| `tab.width` | `4` | Tab stop width (1–16). Tab inserts spaces; existing tab characters display at this width. |
| `auto.indent` | `true` | Enter copies the current line's indentation. |
| `cursor` | `block` | Cursor shape: `block` or `underscore`. |
| `truecolor` | `true` | Sets `COLORTERM=truecolor` if it's missing, so colours stay exact inside multiplexers. Set `false` if colours look wrong in an older terminal. |

### Colours

DOS names: `black`, `blue`, `green`, `cyan`, `red`, `magenta`, `brown`, `lightgrey`, `darkgrey`,
`brightblue`, `brightgreen`, `brightcyan`, `brightred`, `brightmagenta`, `yellow`, `white`.

| Setting | Default | |
|---|---|---|
| `color.text` | `#AAAAAA on #0000AA` | Editing area |
| `color.selection` | `#0000AA on #AAAAAA` | Selected text |
| `color.frame` / `color.title` | grey on blue / blue on grey | Window frame and filename |
| `color.scrollbar` | `#000000 on #AAAAAA` | Vertical scrollbar |
| `color.menu` / `color.menu.hotkey` | black / white on grey | Menu bar and highlighted letters |
| `color.menu.selected` / `color.menu.disabled` | grey on black / dark grey | |
| `color.status` / `color.status.error` | black on cyan / white on red | Status line and warnings |
| `color.dialog` / `color.dialog.input` | black on grey / white on blue | Dialog boxes and text fields |
| `color.dialog.button` / `color.dialog.button.selected` | black on grey / white on black | |
| `color.shadow` | `#555555 on #000000` | Drop shadows |
| `color.env.key`, `.value`, `.string`, `.var`, `.comment`, `.error`, `.export` | yellow, white, green, magenta, cyan, red, grey | `.env` highlighting (background follows `color.text`) |
| `color.syntax.keyword`, `.type`, `.string`, `.number`, `.comment`, `.var`, `.key` | yellow, white, green, magenta, cyan, magenta, white | Go, shell and YAML highlighting (`.key` = YAML keys and shell `NAME=` assignments) |

## Terminal notes

- **Ghostty (macOS):** to use Alt+letter for menus, add `macos-option-as-alt = true` to your Ghostty
  config. Ctrl+Space and F10 work without it.
- **Ctrl+Space on macOS:** macOS uses Ctrl+Space for *Select the previous input source* and
  swallows it before the terminal sees it when that shortcut is on. Turn it off in
  **System Settings → Keyboard → Keyboard Shortcuts… → Input Sources**, or pick another key with
  `menu.key`. To check what reaches the terminal, run `cat -v` and press Ctrl+Space: you should see `^@`.
- **Multiplexers (tmux, Herdr, …):** if Ctrl+Space works in a plain terminal but not inside the
  multiplexer, the multiplexer is using it — change `menu.key`. Copy keeps working locally even if
  OSC 52 is blocked.
- **Shift+Del** on a Mac laptop keyboard is Fn+Shift+Backspace.

## Project layout

```
main.go                     entry point: config, screen setup
internal/buffer             text storage, undo/redo, search, load/save
internal/editor             UI: drawing, keys, menus, dialogs, grapheme-aware cursor
internal/clipboard          OSC 52 + pbcopy/pbpaste bridge
internal/config             ~/.ackyedit parsing, colours, key specs
internal/syntax             highlighters: .env, Go, shell, YAML, Makefile
docs/superpowers/specs      design notes
docs/images                 logo and screenshots
.github/workflows           CI: test, cross-compile, release + Homebrew tap on tags
scripts/homebrew-formula.sh generates the Homebrew formula for a release
```

Built on [tcell](https://github.com/gdamore/tcell) for terminal handling and
[uniseg](https://github.com/rivo/uniseg) for Unicode grapheme clusters.

## Development

```sh
make               # build ./ackyedit for this machine
make test          # run all tests (the UI is tested on tcell's simulated screen)
make vet           # go vet + gofmt check
make dist          # macOS + Linux, amd64 + arm64 → dist/*.tar.gz + SHA256SUMS
make screenshots   # regenerate docs/images/*.svg from the real renderer
```

`make dist` stamps the version from `git describe` (see `ackyedit --version`); override it with
`make dist VERSION=v1.2.3`. Binaries are static (`CGO_ENABLED=0`) and need nothing installed.

### CI and releases

[`.github/workflows/build.yml`](.github/workflows/build.yml) runs on every push and pull request:
tests on Linux and macOS, then `make dist`, uploading the archives as a build artifact.
Pushing a version tag publishes a GitHub release with the archives attached, then updates the
formula in [ack3rs/homebrew-tap](https://github.com/ack3rs/homebrew-tap):

```sh
git tag v1.0.1 && git push origin v1.0.1
```

The tap update needs a repository secret `HOMEBREW_TAP_TOKEN`: a fine-grained personal access
token with **Contents: read and write** on `ack3rs/homebrew-tap`. Without it the step is skipped
with a warning, and you can update the tap by hand with
`scripts/homebrew-formula.sh vX.Y.Z dist/SHA256SUMS > Formula/ackyedit.rb`.

The screenshots are produced by the editor's own drawing code, so they can't drift from what
the program actually looks like.

## License

[MIT](LICENSE)

## Acknowledgements

Inspired by MS-DOS EDIT and by Microsoft's modern [Edit](https://github.com/microsoft/edit).
ackyEdit is an independent project, not affiliated with Microsoft.
