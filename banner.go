package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
)

// Static, ASCII-only art: safe on terminals without Unicode glyph support.
var bannerLines = []string{
	"      .-==========-.      // WPMAPPER",
	"    .'              '.    ===========================",
	"   /   W   W   W      \\   WORDPRESS ASSESSMENT",
	"  |    W   W   W       |  ",
	"  |    W W W W W    _--+--[ signal / trace ]",
	"  |     W   W      |   |  ",
	"   \\              _|  /   [ HTML ] [ HTTPS ]",
	"    '.___________|_ .'    Evidence over assumptions.",
	"      '-=========-'",
}

func bannerColorEnabled(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("CLICOLOR") == "0" {
		return false
	}
	if v := os.Getenv("CLICOLOR_FORCE"); v != "" && v != "0" {
		return true
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	term := strings.ToLower(os.Getenv("TERM"))
	if term == "dumb" {
		return false
	}
	if runtime.GOOS == "windows" {
		// Avoid printing escape sequences in older Windows consoles.
		return os.Getenv("WT_SESSION") != "" ||
			os.Getenv("ANSICON") != "" ||
			os.Getenv("ConEmuANSI") == "ON" ||
			strings.Contains(term, "xterm")
	}
	return term != ""
}

func printBanner(w io.Writer, color bool) error {
	// Interpolate WordPress blue to icy white, line by line.
	for i, line := range bannerLines {
		line = strings.TrimRight(line, " ")
		if color {
			n := len(bannerLines) - 1
			r := 35 + (245-35)*i/n
			g := 113 + (250-113)*i/n
			b := 177 + (255-177)*i/n
			line = fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", r, g, b, line)
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w)
	return err
}
