# sshterm

An enhanced SSH terminal.

## Architecture

Sshterm uses a 3-layer architecture:

```
┌──────────────────────────────────────────────┐
│  UI Layer (Bubble Tea + Lipgloss)            │
│  Renders screen buffer, captures keyboard    │
│  input, manages layout (header, terminal,    │
│  status bar, forms)                          │
├──────────────────────────────────────────────┤
│  Terminal Engine (vt10x)                     │
│  Parses ANSI escape sequences, maintains     │
│  screen buffer (cells with char, fg, bg,     │
│  styles), cursor position, terminal modes    │
├──────────────────────────────────────────────┤
│  SSH Transport (crypto/ssh)                  │
│  Manages SSH connection, PTY channel,        │
│  auth (keys, agent, password), resize,       │
│  Read/Write raw bytes                        │
└──────────────────────────────────────────────┘
```

### Layer 1 — SSH Transport (`internal/ssh`)

Low-level transport that holds the SSH connection and provides:

- `Write([]byte)` — send bytes to remote shell
- `Read() ([]byte)` — receive bytes from remote shell
- `Resize(rows, cols)` — notify remote PTY of size changes
- `Close()` — clean shutdown

Authentication methods:
- SSH keys from `~/.ssh/` (`id_ed25519`, `id_rsa`, `id_ecdsa`)
- SSH agent (`SSH_AUTH_SOCK`)
- Password (via connection form)

### Layer 2 — Terminal Engine (`internal/term`)

Wraps a vt10x virtual terminal emulator:

- Feeds raw bytes from the SSH transport
- Parses ANSI escape sequences (colors, cursor movement, scrolling, etc.)
- Maintains screen buffer: each cell stores character, foreground/background color, bold/italic
- Exposes `Snapshot()` for the UI layer to read the current screen state
- Handles resize events

### Layer 3 — UI (`internal/tui`)

Bubble Tea TUI that:

- Renders the terminal screen buffer cell-by-cell using Lipgloss
- Captures keyboard input and maps `KeyMsg` → ANSI byte sequences for the transport
- Manages screen states: main menu, connection form, live terminal, theme picker
- Updates terminal at ~30fps via tick-based rendering

## Features

- **SSH Terminal** — full interactive terminal inside the TUI (vim, htop, etc.)
- **Host Picker** — quick connect to hosts from `~/.ssh/config` with fuzzy filter
- **Connection Form** — manual host, port, user, password input
- **Theme Picker** — multiple color themes with live preview
- **Keyboard-driven** — all navigation via intuitive keybinds

## Installation

### Build from Source

```bash
cd sshterm-vt10x-7f04145
go build -o sshterm ./cmd/sshterm
```

## Usage

```
sshterm
```

### Keybindings

#### Main screen

| Key | Action |
|-----|--------|
| `c` | Open host picker |
| `t` | Open theme picker |
| `q` | Quit |
| `Ctrl+C` | Force quit |

#### Host picker

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| type | Filter hosts by alias/hostname |
| `Backspace` | Delete filter character |
| `Enter` | Connect to selected host |
| `m` | Switch to manual connection form |
| `Esc` | Cancel |

#### Connect screen (manual)

| Key | Action |
|-----|--------|
| `Tab` | Next field |
| `Shift+Tab` | Previous field |
| `Enter` | Connect |
| `Esc` | Cancel |

#### Terminal screen

| Key | Action |
|-----|--------|
| All keys | Forwarded to remote shell |
| `Esc` (after disconnect) | Return to main screen |

#### Theme picker

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `Enter` | Select theme |
| `Esc` | Cancel |

## Themes

| Theme | Description |
|-------|-------------|
| Tokyo Night | Cool blue tones |
| Gruvbox | Warm vintage palette |
| Catppuccin | Soft lavender and peach |
| Matrix | Black screen, neon green |
| Cyberpunk | Dark purple, neon pink and teal |

## Project Structure

```
sshterm/
├── cmd/sshterm/main.go          # Entry point
├── internal/
│   ├── ssh/
│   │   ├── client.go            # SSH transport layer
│   │   └── config.go            # ~/.ssh/config parser (Include, Host, etc.)
│   ├── term/engine.go           # Terminal engine (vt10x wrapper)
│   ├── tui/
│   │   ├── tui.go               # Main TUI model, screens, layout
│   │   ├── connect.go           # Connection form + terminal rendering
│   │   ├── hosts.go             # Host picker with filter and scroll
│   │   └── keymap.go            # KeyMsg → ANSI byte mapping
│   └── theme/                   # Color themes
│       ├── theme.go             # Palette type, default theme
│       ├── tokyonight.go
│       ├── gruvbox.go
│       ├── catppuccin.go
│       ├── matrix.go
│       └── cyberpunk.go
├── go.mod
├── Makefile
└── README.md
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — terminal styling
- [Bubbles](https://github.com/charmbracelet/bubbles) — TUI components (text input, spinner)
- [vt10x](https://github.com/hinshun/vt10x) — virtual terminal emulator (ANSI parser + screen buffer)
- [crypto/ssh](https://pkg.go.dev/golang.org/x/crypto/ssh) — SSH client + agent support

## License

MIT
