//go:build !windows

package term

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/erinwnash/ViSeen/internal/color"
)

func applyPlatform(p color.Palette, opts ApplyOptions) error {
	if err := writeRawPlatform(BuildOSCSequenceWithOptions(p, opts)); err != nil {
		return err
	}
	if runtime.GOOS == "darwin" && os.Getenv("TERM_PROGRAM") == "Apple_Terminal" {
		// Best-effort Apple_Terminal fallback for older macOS Terminal.app builds
		// with incomplete OSC 10/11/12 support.
		_ = applyAppleTerminal(p)
	}
	return nil
}

func writeRawPlatform(seq []byte) error {
	// Open /dev/tty directly so escape sequences work even inside subshells or pipes.
	f, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		_, werr := os.Stdout.Write(seq)
		return werr
	}
	defer f.Close()
	_, err = f.Write(seq)
	return err
}

// applyAppleTerminal updates macOS Terminal.app colors using strictly numeric RGB16 values.
// No external or untrusted strings are ever interpolated into the AppleScript.
func applyAppleTerminal(p color.Palette) error {
	bgR, bgG, bgB := p.Background.RGB16()
	fgR, fgG, fgB := p.Foreground.RGB16()
	cuR, cuG, cuB := p.Cursor.RGB16()

	script := fmt.Sprintf(
		`tell application "Terminal"
	if (count of windows) > 0 then
		set s to current settings of selected tab of front window
		set background color of s to {%d, %d, %d}
		set normal text color of s to {%d, %d, %d}
		set cursor color of s to {%d, %d, %d}
	end if
end tell`,
		bgR, bgG, bgB,
		fgR, fgG, fgB,
		cuR, cuG, cuB,
	)

	cmd := exec.Command("osascript", "-e", script)
	return cmd.Run()
}
