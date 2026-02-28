# stack-viewer

A focused TUI for browsing commit diffs on a branch. Like lazygit, but stripped down to just commit browsing and diffs.

Navigate commits with vim-like keybindings, view syntax-highlighted diffs, and toggle between patch and cumulative diff modes. Responsive layout adapts to your terminal width — side-by-side panes on wide terminals, full-screen stacked views on narrow ones.

## Installation

```sh
git clone https://github.com/alecswanson/stack-viewer.git
cd stack-viewer
go build -o stack-viewer .
```

Optionally move the binary somewhere on your `$PATH`:

```sh
mv stack-viewer ~/go/bin/
```

## Usage

Run from any git repo on a feature branch ahead of main/master:

```sh
stack-viewer
```

The tool auto-detects your default branch (`origin/main`, `origin/master`, `main`, or `master`) and shows all commits between it and HEAD.

## Keybindings

| Key | Select Mode | View Mode |
|-----|------------|-----------|
| `j`/`k`, `Up`/`Down` | Navigate commits | Scroll diff |
| `Enter` | View diff | — |
| `Esc` | — | Back to select |
| `d` | Toggle patch/branch diff | Toggle patch/branch diff |
| `Ctrl+d`/`Ctrl+u` | — | Half-page scroll |
| `PgDn`/`PgUp` | — | Full-page scroll |
| Mouse scroll | Scroll commit list | Scroll diff |
| `q` / `Ctrl+C` | Quit | Quit |

## Diff Modes

- **PATCH** (default) — diff between the selected commit and its parent
- **BRANCH** — diff between the default branch and the selected commit

## Layout

**Wide terminal (>= 120 cols):** diff on the left (~75%), commit list on the right (~25%). Diff updates live as you navigate commits.

**Narrow terminal (< 120 cols):** full-screen commit list in select mode, full-screen diff in view mode. Press `Enter`/`Esc` to switch between them.
