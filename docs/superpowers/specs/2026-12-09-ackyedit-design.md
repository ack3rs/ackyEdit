# ackyEdit — design

## Intent
A small, modeless terminal text editor in Go that looks like MS-DOS EDIT
(blue screen, grey menu bar, framed window, scrollbars, DOS-style dialogs).
Used daily by its author in Ghostty, usually inside the Herdr multiplexer.
The one thing it must get right: copy and paste with the terminal/system clipboard.

## Goals
- Faithful DOS EDIT look using exact CGA colours (24-bit, so terminal themes can't shift them).
- Modeless editing with modern keys.
- Clipboard that "just works":
  - **Ctrl+C / Shift+Del (cut)** put the selection on the system clipboard via OSC 52 *and* `pbcopy`
    (local only, forced UTF-8 locale) so it works even if Herdr swallows OSC 52.
  - **Ctrl+V** pastes from the system clipboard (`pbpaste`); over SSH falls back to the
    editor's own last copy. Cmd+V works via bracketed paste (inserted verbatim, no auto-indent).
- `.env` syntax highlighting (KEY, value, quoted strings, `${VAR}`/`$VAR`, comments,
  `export`, malformed lines in red). Applies to `.env`, `.env.*`, `*.env`, `.ackyedit`.
- Go and shell highlighting (added later): line-based lexers with carried state for
  block comments / raw strings / multi-line quotes; shell detected by name or shebang.
- `~/.ackyedit` config in KEY=VALUE format: colours (hex or DOS names, `fg on bg`),
  `tab.width`, `auto.indent`, `truecolor`. Bad lines produce a status-bar warning, never a crash.

## Non-goals
Mouse, large files, multiple open files, word wrap, highlighting beyond Go/shell/YAML/.env,
per-project config (possible later).

## Approach
Go + `tcell/v2` (screen, keys, bracketed paste, OSC 52). Alternatives: hand-rolled
terminal layer (as Microsoft's Rust `edit` does) — far more work for no user-visible gain;
Bubble Tea — its model/view layer adds nothing for a single-screen editor.

## Keys
Ctrl+N/O/S new/open/save, Ctrl+Q quit, **Ctrl+X save and exit**, Ctrl+Z/Y undo/redo,
Ctrl+A select all, Ctrl+C copy, Shift+Del cut (the original DOS EDIT key), Ctrl+V paste,
Ctrl+F find, F3 find next, **Ctrl+R replace** (Ctrl+H is indistinguishable from Backspace
in terminals), Shift+movement selects, Ctrl+Left/Right by word, F1 help.
Menus open with **Ctrl+Space** (configurable via `menu.key`, default `ctrl+space, f10`) or Alt+letter.
Tab inserts spaces to the next tab stop; Enter auto-indents.

## Builder's calls
- Text stored as lines of runes; cursor moves by grapheme cluster (emoji, accents) using `uniseg`.
- Undo = snapshots of the line slice (cheap; files are small). Typing/backspace/delete coalesce until the cursor moves.
- Line endings detected (CRLF if present) and preserved on save.
- Replace walks the whole document from the top with Yes / No / All / Cancel.
- Find is case-insensitive.
- Options menu: Edit Configuration (opens `~/.ackyedit`, pre-filled with defaults if missing), Reload Configuration.
- `truecolor = true` (default) sets `COLORTERM=truecolor` if unset so colours stay exact inside Herdr.
