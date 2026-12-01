# `ViSeen`

A single-binary, zero-Cgo, cross-platform CLI utility that dynamically configures eye-safe terminal color palettes via ANSI OSC escape sequences (and Win32 Console API on Windows `cmd.exe`)—encoded deterministically as a 3-word mnemonic phrase.

![ViSeen in operation from C:\>](docs/screenshot.png)

Works across **Windows** (`cmd.exe`, PowerShell, Windows Terminal, ConPTY, legacy `conhost.exe`), **macOS** (`Terminal.app`, iTerm2), and **Linux** (`foot`, Alacritty, Kitty, GNOME Terminal, WezTerm, raw TTY, SSH, and `tmux`).

---

## Safe Templates (Evidence-Based Eye-Strain Reduction)

Pick any built-in template right away—positive polarity lights first (smaller pupil, sharper focus, zero `#FFFFFF` glare), followed by elevated mid-dark backgrounds with **no near-black** to prevent astigmatic halation:

| Command | Template | Description |
| :--- | :--- | :--- |
| `ViSeen --paper` | **Daylight Paper** | Matte stone paper, zero `#FFFFFF` glare (`5200K`, `9.5:1` WCAG AAA) |
| `ViSeen --sepia` | **Warm Parchment** | Book-paper light with `4000K` blue-light filter (`9.5:1` WCAG AAA) |
| `ViSeen --sage` | **Soft Sage** | `555nm` low-fatigue green-tinted paper (`5000K`, `9.5:1` WCAG AAA) |
| `ViSeen --slate` | **Elevated Slate** | Mid-dark charcoal, avoids near-black halation (`5500K`, `8.9:1` WCAG AAA) |
| `ViSeen --dusk` | **Warm Charcoal** | Elevated warm dark for evening work (`4200K`, `8.9:1` WCAG AAA) |
| `ViSeen --forest` | **Elevated Moss** | Muted pine dark with low chromatic aberration (`5000K`, `9.0:1` WCAG AAA) |
| `ViSeen --amber` | **Night Amber** | Elevated `2700K` monochrome amber, melatonin-safe (`9.0:1` WCAG AAA) |

Run `ViSeen --presets` to list all templates with their hex colors, WCAG contrast, and 3-word phrase. Inside `ViSeen --tune`, press **`1`–`7`** for presets, **`0`** to revert to unadjusted terminal defaults, and use **`BG Hue`** / **`FG Hue`** to rotate background and text colors around the 360° OKLCH wheel.

---

## Quick Install (Universal `curl`)

### Windows (`cmd.exe`)
```cmd
curl -fsSL https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/install.ps1 | powershell -NoProfile -ExecutionPolicy Bypass -Command -
```

### Windows (PowerShell)
```powershell
curl.exe -fsSL https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/install.ps1 | iex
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
ViSeen --uninstall
```

### Windows (`cmd.exe`) one-liner (also cleans `PATH`)
```cmd
curl -fsSL https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/uninstall.ps1 | powershell -NoProfile -ExecutionPolicy Bypass -Command -
```

### Windows (PowerShell) one-liner
```powershell
curl.exe -fsSL https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/uninstall.ps1 | iex
```

### Linux / macOS one-liner
```bash
curl -fsSL https://raw.githubusercontent.com/erinwnash/ViSeen/main/scripts/uninstall.sh | bash
```

---

## Usage

```bash
# Interactive live terminal palette tuner (arrows/hjkl, 1-7 for presets, Enter to save)
ViSeen --tune

# Apply a shared 3-word palette phrase
ViSeen --apply word1-word2-word3

# Show active palette and WCAG contrast
ViSeen --current

# Restore terminal built-in default colors
ViSeen --reset

# Auto-apply on shell startup (or remove the startup hook)
ViSeen --install-hook
ViSeen --uninstall-hook

# Universal color-hijack guards (all ON by default)
ViSeen --guard-status
ViSeen --guard-on
ViSeen --guard-off
ViSeen --guard-remap256-off
ViSeen --guard-truecolor-off
ViSeen --guard-prompt-off

# Run a stubborn 24-bit TrueColor TUI/CLI through live color filtering
ViSeen --run COMMAND

# Export native static terminal config snippets
ViSeen --export-windows-terminal
ViSeen --export-alacritty
ViSeen --export-foot
ViSeen --export-wezterm

# Self-update to the latest SHA256-verified release
ViSeen --update

# Reset colors and completely uninstall ViSeen
ViSeen --uninstall
```

---

## Architecture

### 39-Bit State Schema → 3-Word Mnemonic (8,192-Word Dictionary)
Every configuration packs into 31 parameter bits + 8-bit `CRC-8/SMBUS` checksum (39 bits = 3 × 13-bit indices into an embedded 8,192-word lowercase dictionary):

| Bits | Width | Parameter | Range |
| :--- | :--- | :--- | :--- |
| `0..4` | 5 bits | Background Luminance ($L_{bg}$) | `0..15` matte light paper, `16..31` elevated dark charcoal (no near-black) |
| `5..7` | 3 bits | Contrast Ratio Target | `5.5:1` to `14.0:1` WCAG 2.1 (auto polarity flip) |
| `8..11` | 4 bits | Color Temperature / Warmth | `6500K` neutral daylight to `2700K` warm amber |
| `12..14` | 3 bits | Chroma / Saturation Cap | OKLCH chroma cap `0.00` (monochrome) to `0.16` |
| `15..18` | 4 bits | Accent Harmony (Theme) | 16 curated eye-safe ANSI accent distributions |
| `19..23` | 5 bits | BG Hue Rotation | 32 steps (`0°–349°`, `11.25°` per step) |
| `24..28` | 5 bits | FG Hue Rotation | 32 steps (`0°–349°`, `11.25°` per step; cursor matches text) |
| `29..30` | 2 bits | Cursor Style | Default, Steady Block, Steady Bar, Steady Underline |
| `31..38` | 8 bits | Checksum | `CRC-8` over bits `0..30` (catches manual typos) |

### Security Model
- **Zero escape injection:** OSC sequences are formatted exclusively from `uint8` RGB integers (`#rrggbb`), and macOS `osascript` fallback uses strictly numeric 16-bit RGB integers—no untrusted strings are ever interpolated.
- **No runtime network calls or shell `eval`:** Pure local deterministic math.
- **Safe file handling:** Config files (`~/.config/viseen/current`, `%APPDATA%\viseen\current`) and `foot` configs are written atomically with `0600` permissions, bounded read sizes (128 bytes max), and symlink checks to prevent symlink-following attacks.
- **Idempotent, non-breaking hooks:** Shell hooks guard execution with `command -v ViSeen` / `Get-Command ViSeen` / `where ViSeen` so uninstalling never breaks shell startup.
- **Supply-chain hygiene:** Zero Cgo; only Go standard library + official `golang.org/x/sys` and `golang.org/x/term`. Release installers verify SHA256 checksums.

---

## Support

This project is value for value, which means it is FOSS, but if there is any value you find in it I would be glad to get value back in return.

Said value takes the form of three Ts per the model created by Adam Curry:

Time, Talent, or Treasure

You can donate time to this project and my others by testing it, giving feedback and suggestions, and letting me know how it is useful or less than useful to you.

You can share talent with this project and my others by engaging in work on improving it, in your own fork or via communication. If you see glaring errors or major bugs you know how to fix please let me know.

You can donate treasure to this project and my others on ko-fi. If you find this project or my others have any value to you just give whatever feels right. That number will be different for everyone, and for some not possible at all, and that is ok, please see the first two Ts for how to give back.

https://ko-fi.com/erinwnash

---

## License

Licensed under the [Apache License, Version 2.0](LICENSE). See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for third-party component licenses.
