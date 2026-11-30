//go:build windows

package term

import (
	"os"
	"syscall"
	"unsafe"

	"github.com/erinwnash/ViSeen/internal/color"
	"golang.org/x/sys/windows"
)

var (
	kernel32                         = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleScreenBufferInfoEx = kernel32.NewProc("GetConsoleScreenBufferInfoEx")
	procSetConsoleScreenBufferInfoEx = kernel32.NewProc("SetConsoleScreenBufferInfoEx")
	procSetConsoleTextAttribute      = kernel32.NewProc("SetConsoleTextAttribute")
)

type coord struct {
	X, Y int16
}

type smallRect struct {
	Left, Top, Right, Bottom int16
}

type consoleScreenBufferInfoEx struct {
	CbSize               uint32
	DwSize               coord
	DwCursorPosition     coord
	WAttributes          uint16
	SrWindow             smallRect
	DwMaximumWindowSize  coord
	WPopupAttributes     uint16
	BFullscreenSupported int32
	ColorTable           [16]uint32
}

func openConOut() (windows.Handle, error) {
	path, err := windows.UTF16PtrFromString("CONOUT$")
	if err != nil {
		return windows.InvalidHandle, err
	}
	return windows.CreateFile(
		path,
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
}

func applyPlatform(p color.Palette, opts ApplyOptions) error {
	seq := BuildOSCSequenceWithOptions(p, opts)
	h, err := openConOut()
	if err != nil {
		// Likely running under a PTY (e.g., Git Bash / MSYS2 / SSH) without a Win32 console.
		_, werr := os.Stdout.Write(seq)
		return werr
	}
	defer windows.CloseHandle(h)

	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		_, werr := os.Stdout.Write(seq)
		return werr
	}

	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING == 0 {
		if err := windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING); err != nil {
			// Legacy conhost.exe (pre-Windows 10 build 1511): map 16 COLORREF slots directly.
			return applyLegacyConhost(h, p)
		}
	}

	// Classic Windows 10/11 conhost.exe (standalone cmd.exe) enables VT processing
	// for SGR codes but ignores OSC 4/10/11 palette sequences; updating the Win32
	// console color table ensures standalone cmd.exe applies the palette immediately,
	// while emitting OSC below handles Windows Terminal, ConPTY, WezTerm, and Alacritty.
	if os.Getenv("WT_SESSION") == "" {
		_ = applyLegacyConhost(h, p)
	}

	var written uint32
	return windows.WriteFile(h, seq, &written, nil)
}

func writeRawPlatform(seq []byte) error {
	h, err := openConOut()
	if err != nil {
		_, werr := os.Stdout.Write(seq)
		return werr
	}
	defer windows.CloseHandle(h)

	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err == nil {
		if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING == 0 {
			_ = windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
		}
	}

	var written uint32
	return windows.WriteFile(h, seq, &written, nil)
}

// applyLegacyConhost updates the 16-color Win32 console palette directly via
// SetConsoleScreenBufferInfoEx for pre-VT conhost.exe environments.
func applyLegacyConhost(h windows.Handle, p color.Palette) error {
	var info consoleScreenBufferInfoEx
	info.CbSize = uint32(unsafe.Sizeof(info))

	r1, _, e1 := procGetConsoleScreenBufferInfoEx.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(&info)),
	)
	if r1 == 0 {
		return e1
	}

	// Preserve current window dimensions (GetConsoleScreenBufferInfoEx reports inclusive-1).
	info.SrWindow.Right++
	info.SrWindow.Bottom++

	// Win32 console color table uses BGR bit order (swap Red/Blue indices vs ANSI).
	ansiToWin := [16]int{0, 4, 2, 6, 1, 5, 3, 7, 8, 12, 10, 14, 9, 13, 11, 15}
	for winIdx, ansiIdx := range ansiToWin {
		info.ColorTable[winIdx] = p.ANSI[ansiIdx].COLORREF()
	}

	// Update BOTH the standard 0/7 slots AND the console's active background/foreground
	// attribute slots (e.g., classic powershell.exe uses slot 5 for blue background and
	// slot 6 for foreground, whereas cmd.exe uses slot 0 and slot 7).
	bgSlot := (info.WAttributes >> 4) & 0x0F
	fgSlot := info.WAttributes & 0x0F
	info.ColorTable[0] = p.Background.COLORREF()
	info.ColorTable[7] = p.Foreground.COLORREF()
	info.ColorTable[bgSlot] = p.Background.COLORREF()
	info.ColorTable[fgSlot] = p.Foreground.COLORREF()

	r1, _, e1 = procSetConsoleScreenBufferInfoEx.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(&info)),
	)
	if r1 == 0 {
		return e1
	}
	_, _, _ = procSetConsoleTextAttribute.Call(uintptr(h), uintptr(info.WAttributes))
	return nil
}
