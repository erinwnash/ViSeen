# Project Specification: `eyesafe` — Portable Cross-Platform Eye-Safe Terminal Configurator

## 1. Objective & Architecture Overview
Build a single-binary, zero-dependency CLI utility named `eyesafe` that dynamically configures terminal color palettes and eye-safety parameters across Windows (`cmd.exe`, PowerShell, Windows Terminal), macOS (`Terminal.app`, iTerm2), and Linux (`foot`, Alacritty, Kitty, GNOME Terminal, raw TTY/SSH sessions).

### Core Architectural Principles
1. **Language & Build Target:** Implement in **Go** (or **Rust**) with zero external Cgo dependencies to enable effortless cross-compilation into tiny (<2–3 MB), statically linked binaries for `linux/amd64`, `linux/arm64`, `windows/amd64`, `darwin/amd64`, and `darwin/arm64`.
2. **State vs. Injection Separation:** Instead of managing disparate config files (`foot.ini`, `settings.json`, macOS `.plist`), inject terminal colors dynamically via **ANSI Operating System Command (OSC) escape sequences** emitted directly to `stdout` (or `/dev/tty` / `CONOUT$`).
3. **Deterministic Bi-Directional Phrase Encoding:** Serialize the entire configuration state into a compact **33-bit payload** (25 bits state + 8-bit CRC checksum) mapped to a **3-word mnemonic phrase** using an embedded 2,048-word dictionary ($2^{11} = 2048$).

---

## 2. Bit-Packed State Schema (33 Bits Total)
Constrained perceptual parameters prevent visual strain while keeping the serialized state small enough for a 3-word phrase (`word1-word2-word3`).

| Bit Range | Width | Parameter | Range / Description |
| :--- | :--- | :--- | :--- |
| `0..5` | 6 bits | **Background Luminance ($L_{bg}$)** | `0` = high-luminance light stone/paper (`L* ~93`, positive polarity) through `63` = low-glare dark charcoal (`L* ~12`). Avoid pure `#000000` / `#FFFFFF` harsh extremes unless explicitly at boundaries. |
| `6..9` | 4 bits | **Contrast Ratio Target** | `0..15` mapping to WCAG contrast ratios from `5.5:1` up to `14.0:1`. Automatically derives foreground luminance ($L_{fg}$) from $L_{bg}$ to guarantee readability. |
| `10..13` | 4 bits | **Color Temperature / Warmth** | `0` = 6500K (Neutral Daylight) to `15` = 2700K (Warm Amber/Sepia blue-light filter). |
| `14..17` | 4 bits | **Chroma / Saturation Cap** | `0..15` clamping maximum OKLCH chroma ($C$) of ANSI accents `1..15` to prevent chromatic aberration and neon eye-strain. |
| `18..22` | 5 bits | **Base Palette Harmony** | `0..31` preset hue/tint distributions (e.g., Paper Stone, Warm Sepia, Solarized Light/Dark, Gruvbox, Nord, Forest, Monochrome Amber, Slate). |
| `23..24` | 2 bits | **Cursor Style** | `0` = Terminal Default, `1` = Steady Block, `2` = Steady Bar (`|`), `3` = Steady Underline (`_`). |
| `25..32` | 8 bits | **Checksum** | `CRC-8` computed over bits `0..24` to catch typos during manual entry. |

---

## 3. Perceptual Color Generation Engine (OKLCH)
Implement an internal **OKLCH $\rightarrow$ Linear sRGB $\rightarrow$ sRGB Hex** converter (no external color libraries required):
1. **Background (`OSC 11`):** Compute from $L_{bg}$, base theme hue, low base chroma, and color temperature white-point shift (Bradford chromatic adaptation or Planckian locus RGB multiplier).
2. **Foreground (`OSC 10`):** Compute luminance $L_{fg}$ dynamically from $L_{bg}$ and the target contrast ratio (flipping polarity automatically when $L_{bg} > 0.5$ so dark text renders on light backgrounds and vice versa).
3. **16-Color ANSI Palette (`OSC 4;0` through `OSC 4;15`):**
   * Generate standard hues (Red, Green, Yellow, Blue, Magenta, Cyan) + bright variants.
   * Clamp every color's OKLCH Chroma ($C$) to the user's **Chroma Cap**.
   * Enforce minimum contrast against `OSC 11` background so syntax highlighting (e.g., dark blue on dark grey, or yellow on light stone) never becomes illegible.
4. **Cursor (`OSC 12` & `DECSCUSR`):** Set high-visibility accent cursor color (`OSC 12`) and emit `\x1b[<n> q` for cursor shape.

---

## 4. Hashed Dictionary & Phrase Codec
1. **Embedded Wordlist:** Embed a static array of **2,048 distinct, lowercase, unambiguous English words** (4–7 letters, no homophones, easy to type) using `//go:embed` (or Rust `include_str!`).
2. **Encoding (`State -> Phrase`):**
   * Pack the 25 parameter bits into a `uint64`.
   * Calculate an 8-bit CRC over those 4 bytes and append it as the lowest 8 bits (`total = 33 bits`).
   * Split into three 11-bit integers:
     * `idx0 = (val >> 22) & 0x7FF`
     * `idx1 = (val >> 11) & 0x7FF`
     * `idx2 = val & 0x7FF`
   * Output `wordlist[idx0] + "-" + wordlist[idx1] + "-" + wordlist[idx2]`.
3. **Decoding (`Phrase -> State`):**
   * Normalize input (lowercase, trim whitespace, accept `-` or spaces as delimiters).
   * Look up each word via a precomputed `map[string]uint16` (O(1) lookup).
   * Reconstruct the 33-bit integer, recompute `CRC-8` on the upper 25 bits, and abort with a clear error message if the checksum fails.

---

## 5. Cross-Platform Terminal Injection Layer
Implement platform-specific output handlers behind a clean interface (`ApplyPalette(p Palette)`):

1. **POSIX (Linux `foot`, Alacritty, Kitty, macOS `Terminal.app`, iTerm2, SSH):**
   * Open `/dev/tty` directly (falling back to `os.Stdout`) so escape sequences work even inside subshells or piped contexts.
   * Emit standard OSC sequences:
     * `\x1b]10;#RRGGBB\x07` (Foreground)
     * `\x1b]11;#RRGGBB\x07` (Background)
     * `\x1b]12;#RRGGBB\x07` (Cursor Color)
     * `\x1b]4;0;#RRGGBB;1;#RRGGBB;...;15;#RRGGBB\x07` (16-color palette)
   * **macOS `Terminal.app` Fallback:** Because older versions of macOS `Terminal.app` have incomplete OSC 4/10/11 support, detect `TERM_PROGRAM=Apple_Terminal` and optionally execute an inline `osascript` command to update the active window's `background color`, `normal text color`, and `cursor color`.
   * **`foot` Native Config Helper (Optional Flag `--sync-foot`):** Optionally write `~/.config/foot/eyesafe.ini` so new `foot` windows launch with zero flash before shell init runs.
2. **Windows (`cmd.exe`, PowerShell, Windows Terminal, ConPTY):**
   * Use `golang.org/x/sys/windows` (or Win32 syscalls) to open `CONOUT$`.
   * Call `GetConsoleMode` and `SetConsoleMode` to enable `ENABLE_VIRTUAL_TERMINAL_PROCESSING` (`0x0004`).
   * Emit the exact same OSC 4/10/11/12 escape sequences to `CONOUT$`.
   * **Legacy `conhost.exe` Fallback:** If `SetConsoleMode` fails (pre-Windows 10 build 1511), call `SetConsoleScreenBufferInfoEx` via Win32 API to map the 16 `COLORREF` slots directly.

---

## 6. CLI Commands & Interactive TUI
Design a minimal, fast CLI interface:

* `eyesafe apply <word1-word2-word3>`
  Decodes phrase, validates CRC-8, applies palette immediately to the active terminal, and saves the phrase to `~/.config/eyesafe/current` (or `%APPDATA%\eyesafe\current`).
* `eyesafe init`
  Silent fast-path command (<5ms execution) meant to be placed in `.bashrc`, `.zshrc`, `Microsoft.PowerShell_profile.ps1`, or Windows `HKCU\Software\Microsoft\Command Processor\AutoRun`. Reads the saved phrase and emits the OSC sequences immediately.
* `eyesafe tune`
  Launches a lightweight raw-mode interactive TUI right inside the terminal (using ANSI cursor movement—no heavy TUI framework needed):
  * Renders live color swatches, sample code/prose preview, and current WCAG contrast ratio.
  * Arrow keys / `hjkl` adjust **Luminance**, **Contrast**, **Warmth**, **Chroma**, **Theme**, and **Cursor**.
  * Every keypress updates the terminal colors **live** via OSC and displays the updated 3-word phrase at the bottom.
  * Pressing `Enter` saves the active phrase; `Esc` reverts to the previous state.
* `eyesafe install-hook`
  Auto-detects the current shell (`bash`, `zsh`, `fish`, `pwsh`, `cmd`) and appends the `eyesafe init` hook safely (idempotent) to the user's shell startup profile.
* `eyesafe export [foot|alacritty|windows-terminal|wezterm]`
  Outputs native static config snippets for users who also want native startup files.

---

## 7. Deliverables & Build Instructions for Agent
1. Organize cleanly as:
   * `cmd/eyesafe/main.go` (CLI routing & TUI)
   * `internal/codec/` (2048-word dictionary, bit-packer, CRC-8)
   * `internal/color/` (OKLCH math, contrast solver, warmth shift, palette generator)
   * `internal/term/` (POSIX `/dev/tty`, Windows `CONOUT$` + VT enabler, macOS `Apple_Terminal` bridge)
   * `Makefile` / build script producing stripped release binaries (`-ldflags="-s -w"`) for Linux, Windows, and macOS.
2. Include unit tests verifying round-trip `Encode -> Decode` across random bit states, CRC error detection on single-word typos, and WCAG contrast guarantees across all luminance/warmth combinations.

## 8. Hard Requirements
1. Ensure it is secure and does not introduce any security issues in any terminal session or the system at large
2. Ensure it is fast and easy to install from a simple command line command