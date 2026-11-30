# `eyesafe` (ViSeen)

A single-binary, zero-Cgo, cross-platform CLI utility that dynamically configures eye-safe terminal color palettes via ANSI OSC escape sequences—encoded deterministically as a 3-word mnemonic phrase.

Works across **Windows** (`cmd.exe`, PowerShell, Windows Terminal, ConPTY, legacy `conhost.exe`), **macOS** (`Terminal.app`, iTerm2), and **Linux** (`foot`, Alacritty, Kitty, GNOME Terminal, WezTerm, raw TTY, SSH, and `tmux`).

---

## Quick Install

### Via Go (all platforms)
```bash
go install github.com/erinwnash/ViSeen/cmd/eyesafe@latest
```

### Linux / macOS (one-line installer, SHA256-verified)
```bash
curl -fsSL https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/install.sh | bash
```

### Windows PowerShell (one-line installer, SHA256-verified)
```powershell
irm https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/install.ps1 | iex
```

### Enable automatic startup restore
```bash
eyesafe install-hook
```

---

## Usage

```bash
# Interactive live terminal palette tuner (hjkl / arrow keys, Enter to save, Esc to revert)
eyesafe tune

# Apply and save a 3-word mnemonic phrase (with optional foot.ini sync)
eyesafe apply [--sync-foot] <word1-word2-word3>

# Silent fast-path (<5ms) restore for shell startup profiles
eyesafe init

# Safely install an idempotent startup hook (bash, zsh, fish, pwsh, cmd)
eyesafe install-hook [--shell <bash|zsh|fish|pwsh|cmd>]

# Export native static terminal config snippets
eyesafe export <foot|alacritty|windows-terminal|wezterm> [phrase]

# Inspect active saved phrase and WCAG contrast metrics
eyesafe current

# Restore terminal built-in default colors
eyesafe reset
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

### Perceptual OKLCH Engine
- Pure-Go **OKLCH → OKLab → Linear sRGB → sRGB** converter with chroma-preserving gamut mapping.
- Linear-light Planckian warmth attenuation (blue-light filter) applied prior to WCAG 2.1 contrast solving so every luminance × warmth combination guarantees legible foreground (`≥ 5.5:1`), cursor, and 16-color ANSI accents.

### Security Model
- **Zero escape injection:** OSC sequences are formatted exclusively from `uint8` RGB integers (`#rrggbb`), and macOS `osascript` fallback uses strictly numeric 16-bit RGB integers—no untrusted strings are ever interpolated.
- **No runtime network calls or shell `eval`:** Pure local deterministic math.
- **Safe file handling:** Config files (`~/.config/eyesafe/current`, `%APPDATA%\eyesafe\current`) and `foot` configs are written atomically with `0600` permissions, bounded read sizes (128 bytes max), and symlink checks to prevent symlink-following attacks.
- **Idempotent, non-breaking hooks:** Shell hooks guard execution with `command -v eyesafe` / `Get-Command eyesafe` / `where eyesafe` so uninstalling never breaks shell startup.
- **Supply-chain hygiene:** Zero Cgo; only Go standard library + official `golang.org/x/sys` and `golang.org/x/term`. Release installers verify SHA256 checksums.

---

## Building from Source

```bash
# Linux / macOS
make test
make release

# Windows PowerShell
go test ./...
.\scripts\build.ps1
```
