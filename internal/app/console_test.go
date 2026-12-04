package app

import (
	"runtime"
	"testing"
)

// PowerShell writes to a pipe in the console's OEM code page, not UTF-8:
// "Versión" arrives as "Versi\xa2n" with code page 850.
func TestConsoleTextDecodesOEMOutput(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("las páginas de códigos OEM son de Windows")
	}
	if got := decodeCodePage([]byte("Versi\xa2n registrada"), 850); got != "Versión registrada" {
		t.Fatalf("850 → %q", got)
	}
}

func TestConsoleTextKeepsUTF8(t *testing.T) {
	for _, s := range []string{"", "Errores: 0", "Versión registrada", "✓ listo"} {
		if got := consoleText(s); got != s {
			t.Fatalf("%q → %q", s, got)
		}
	}
}

// Errors mix UTF-8 text from Go with the script's output in the console's
// code page; each line is decoded on its own.
func TestConsoleTextDecodesEachLine(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("las páginas de códigos OEM son de Windows")
	}
	in := "preflight rechazado: install.ps1 falló: exit status 1\nVersi\xa2n registrada"
	if got := decodeLines(in, 850); got != "preflight rechazado: install.ps1 falló: exit status 1\nVersión registrada" {
		t.Fatalf("mixto → %q", got)
	}
}

// Output truncated to its last bytes may start in the middle of a UTF-8 rune.
func TestConsoleTextDropsACutRune(t *testing.T) {
	cut := "Versión registrada: versión"[6:] // starts at the second byte of "ó"
	if got := decodeLines(cut, 850); got != "n registrada: versión" {
		t.Fatalf("cortado → %q", got)
	}
	// A line in the code page that starts with an accent is not a cut rune.
	if runtime.GOOS == "windows" {
		if got := decodeLines("\xa2rbita OK", 850); got != "órbita OK" {
			t.Fatalf("850 con acento inicial → %q", got)
		}
	}
}
