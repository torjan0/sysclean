package main

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

const (
	Reset      = "\033[0m"
	Bold       = "\033[1m"
	Dim        = "\033[2m"
	Red        = "\033[31m"
	Green      = "\033[32m"
	Yellow     = "\033[33m"
	Blue       = "\033[34m"
	Magenta    = "\033[35m"
	Cyan       = "\033[36m"
	White      = "\033[37m"
	BoldRed    = "\033[1;31m"
	BoldGreen  = "\033[1;32m"
	BoldYellow = "\033[1;33m"
	BoldBlue   = "\033[1;34m"
	BoldCyan   = "\033[1;36m"
	BoldWhite  = "\033[1;37m"
)

var globalNoColor bool

func colorize(color, text string) string {
	if globalNoColor {
		return text
	}
	return color + text + Reset
}

func usageColor(percent float64) string {
	if percent >= 90 {
		return BoldRed
	} else if percent >= 75 {
		return BoldYellow
	}
	return BoldGreen
}

func sizeColor(bytes int64) string {
	gb := bytes / (1024 * 1024 * 1024)
	if gb >= 1 {
		return BoldRed
	}
	mb := bytes / (1024 * 1024)
	if mb >= 100 {
		return BoldYellow
	}
	return White
}

func riskColor(risk string) string {
	switch risk {
	case "safe":
		return Green
	case "moderate":
		return Yellow
	case "caution":
		return Red
	default:
		return White
	}
}

func termWidth() int {
	type winsize struct {
		Row    uint16
		Col    uint16
		Xpixel uint16
		Ypixel uint16
	}
	ws := &winsize{}
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL,
		os.Stdout.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(ws)),
	)
	if err != 0 || ws.Col == 0 {
		return 80
	}
	return int(ws.Col)
}

func isTerminal() bool {
	var termios syscall.Termios
	_, _, err := syscall.Syscall6(syscall.SYS_IOCTL,
		os.Stdout.Fd(),
		0x5401, // TCGETS
		uintptr(unsafe.Pointer(&termios)),
		0, 0, 0,
	)
	return err == 0
}

func printHeader(title string) {
	w := termWidth()
	line := strings.Repeat("─", w-2)
	fmt.Println(colorize(BoldCyan, "┌"+line+"┐"))
	padding := w - 4 - len(title)
	if padding < 0 {
		padding = 0
	}
	left := padding / 2
	right := padding - left
	fmt.Printf("%s│%s%s%s│%s\n",
		colorize(BoldCyan, ""),
		strings.Repeat(" ", left+1),
		colorize(BoldWhite, title),
		strings.Repeat(" ", right+1),
		Reset,
	)
	fmt.Println(colorize(BoldCyan, "└"+line+"┘"))
}

func printSubHeader(title string) {
	fmt.Printf("\n%s %s\n", colorize(BoldCyan, "►"), colorize(Bold, title))
	fmt.Println(colorize(Dim, strings.Repeat("─", len(title)+4)))
}

func printScanStart(name string) {
	fmt.Printf("  %s Scanning %s...", colorize(Yellow, "●"), name)
}

func printScanDone(name string, result ScanResult) {
	if !globalNoColor {
		fmt.Print("\r\033[K") // clear line
	} else {
		fmt.Println() // just newline in no-color mode
	}
	if len(result.Items) == 0 && result.TotalSize == 0 && len(result.InfoLines) == 0 {
		fmt.Printf("  %s %s %s\n", colorize(Dim, "○"), name, colorize(Dim, "(nothing found)"))
		return
	}
	if result.Category == CatOverview {
		fmt.Printf("  %s %s\n", colorize(Green, "✓"), name)
		return
	}
	fmt.Printf("  %s %s — %s reclaimable (%d items)\n",
		colorize(Green, "✓"), name,
		colorize(sizeColor(result.TotalSize), formatSize(result.TotalSize)),
		len(result.Items),
	)
}

func printBar(used, total float64) string {
	barWidth := 20
	filled := int((used / total) * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}
	empty := barWidth - filled

	pct := (used / total) * 100
	color := usageColor(pct)

	bar := color + strings.Repeat("█", filled) + Dim + strings.Repeat("░", empty) + Reset
	return bar
}
