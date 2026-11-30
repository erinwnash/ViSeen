# `ViSeen`

A single-binary, zero-Cgo, cross-platform CLI utility that dynamically configures eye-safe terminal color palettes via ANSI OSC escape sequences (and Win32 Console API on Windows `cmd.exe`)—encoded deterministically as a 3-word mnemonic phrase.

![ViSeen in operation from C:\>](docs/screenshot.png)

Works across **Windows** (`cmd.exe`, PowerShell, Windows Terminal, ConPTY, legacy `conhost.exe`), **macOS** (`Terminal.app`, iTerm2), and **Linux** (`foot`, Alacritty, Kitty, GNOME Terminal, WezTerm, raw TTY, SSH, and `tmux`).

---

## Safe Templates (Instant One-Word Commands)

Pick any built-in eye-safe template right away—no 3-word phrase needed:

| Command | Template | Description |
| :--- | :--- | :--- |
| `ViSeen dark` | **Paper Stone Dark** | Low-glare warm charcoal (10:1 WCAG AAA, 5200K) |
| `ViSeen light` | **Paper Stone Light** | Soft daylight stone, zero harsh white (5500K) |
| `ViSeen sepia` | **Warm Sepia** | Book-paper light mode with blue-light filter (4000K) |
| `ViSeen amber` | **Night Amber** | 2700K dark charcoal for late-night sessions |
| `ViSeen forest` | **Forest Dark** | Calm green-tinted low-glare dark mode |
| `ViSeen nord` | **Nordic Slate** | Cool balanced dark charcoal |
| `ViSeen mono` | **Monochrome Amber** | Zero chromatic aberration retro amber |

Run `ViSeen presets` to list all templates with their hex colors, WCAG contrast, and shareable 3-word phrase.

---

## Quick Install

### Windows (`cmd.exe`)
```cmd
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/install.ps1 | iex"
```

### Windows (PowerShell)
```powershell
irm https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/install.ps1 | iex
```

### Linux / macOS
```bash
curl -fsSL https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/install.sh | bash
```

### Via Go (all platforms)
```bash
go install github.com/erinwnash/ViSeen/cmd/ViSeen@latest
```

---

## Quick Uninstall / Remove

### Built-in command (all platforms)
```bash
ViSeen uninstall
```

### Windows (`cmd.exe`) one-liner (also cleans `PATH` and legacy files)
```cmd
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/uninstall.ps1 | iex"
```

### Windows (PowerShell) one-liner
```powershell
irm https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/uninstall.ps1 | iex
```

### Linux / macOS one-liner
```bash
curl -fsSL https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/uninstall.sh | bash
```

---

## Usage

```bash
# Interactive live terminal palette tuner (hjkl / arrow keys, Enter to save, Esc to revert)
ViSeen tune

# Apply and save a 3-word mnemonic phrase (with optional foot.ini sync)
ViSeen apply [--sync-foot] <word1-word2-word3>

# Silent fast-path (<5ms) restore for shell startup profiles
ViSeen init [--yolo]

# Run any stubborn 24-bit TrueColor TUI/CLI through real-time color & OSC enforcement
ViSeen run [--yolo] <command> [args...]

# Toggle universal color-hijack guards (all ON by default)
ViSeen guard status
ViSeen guard on
ViSeen guard off          # or: ViSeen yolo
ViSeen guard set <remap256|truecolor|prompt> <on|off>

# Safely install or remove an idempotent startup hook (bash, zsh, fish, pwsh, cmd)
ViSeen install-hook [--shell <bash|zsh|fish|pwsh|cmd>]
ViSeen uninstall-hook [--shell <bash|zsh|fish|pwsh|cmd>]

# Export native static terminal config snippets
ViSeen export <foot|alacritty|windows-terminal|wezterm> [phrase]

# Inspect active saved phrase and WCAG contrast metrics
ViSeen current

# Restore terminal built-in default colors
ViSeen reset

# Remove hooks, config, reset colors, and uninstall binary
ViSeen uninstall
```

---

## Architecture

### 33-Bit State Schema → 3-Word Mnemonic
Every configuration packs into 25 parameter bits + 8-bit `CRC-8/SMBUS` checksum (33 bits = 3 × 11-bit indices into an embedded 2,048-word lowercase dictionary):

| Bits | Width | Parameter | Range |
| :--- | :--- | :--- | :--- |
| `0..5` | 6 bits | Background Luminance ($L_{bg}$) | `0..31` light paper/stone, `32..63` dark charcoal |
| `6..9` | 4 bits | Contrast Ratio Target | `5.5:1` to `14.0:1` WCAG 2.1 (auto polarity flip) |
| `10..13` | 4 bits | Color Temperature / Warmth | `6500K` neutral daylight to `2700K` warm amber |
| `14..17` | 4 bits | Chroma / Saturation Cap | OKLCH chroma cap `0.00` (monochrome) to `0.16` |
| `18..22` | 5 bits | Base Palette Harmony | 32 curated eye-safe hue distributions |
| `23..24` | 2 bits | Cursor Style | Default, Steady Block, Steady Bar, Steady Underline |
| `25..32` | 8 bits | Checksum | `CRC-8` over bits `0..24` (catches manual typos) |

### Security Model
- **Zero escape injection:** OSC sequences are formatted exclusively from `uint8` RGB integers (`#rrggbb`), and macOS `osascript` fallback uses strictly numeric 16-bit RGB integers—no untrusted strings are ever interpolated.
- **No runtime network calls or shell `eval`:** Pure local deterministic math.
- **Safe file handling:** Config files (`~/.config/viseen/current`, `%APPDATA%\viseen\current`) and `foot` configs are written atomically with `0600` permissions, bounded read sizes (128 bytes max), and symlink checks to prevent symlink-following attacks.
- **Idempotent, non-breaking hooks:** Shell hooks guard execution with `command -v ViSeen` / `Get-Command ViSeen` / `where ViSeen` so uninstalling never breaks shell startup.
- **Supply-chain hygiene:** Zero Cgo; only Go standard library + official `golang.org/x/sys` and `golang.org/x/term`. Release installers verify SHA256 checksums.
