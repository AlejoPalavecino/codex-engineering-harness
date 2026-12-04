package app

import (
	"strings"
	"unicode/utf8"
)

// consoleText makes the output of a console program readable in the app.
// PowerShell writes to a pipe in the console's code page, not UTF-8; the
// CLI shows those bytes on a console that decodes them, the app does not.
// Valid UTF-8 is returned as is.
func consoleText(s string) string {
	return decodeLines(s, oemCodePage())
}

// decodeLines decodes each line on its own, because errors join UTF-8 text
// from Go with the script's output.
func decodeLines(s string, cp uint32) string {
	if utf8.ValidString(s) {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if utf8.ValidString(line) {
			continue
		}
		if rest, ok := afterCutRune(line); ok {
			lines[i] = rest
			continue
		}
		lines[i] = decodeCodePage([]byte(line), cp)
	}
	return strings.Join(lines, "\n")
}

// afterCutRune drops the tail of a UTF-8 rune cut at the start of a line,
// left by truncating UTF-8 output to its last bytes. It only does so when
// the rest is UTF-8 with some non-ASCII text, so a line in the code page
// that starts with an accent is decoded instead.
func afterCutRune(line string) (string, bool) {
	rest := line
	for i := 0; i < utf8.UTFMax-1 && len(rest) > 0 && !utf8.RuneStart(rest[0]); i++ {
		rest = rest[1:]
	}
	if len(rest) == len(line) || !utf8.ValidString(rest) {
		return "", false
	}
	for _, r := range rest {
		if r >= utf8.RuneSelf {
			return rest, true
		}
	}
	return "", false
}
