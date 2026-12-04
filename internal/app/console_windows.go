package app

import (
	"strings"

	"golang.org/x/sys/windows"
)

var procGetOEMCP = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetOEMCP")

// oemCodePage is the code page console programs use by default.
func oemCodePage() uint32 {
	if procGetOEMCP.Find() != nil {
		return 0
	}
	cp, _, _ := procGetOEMCP.Call()
	return uint32(cp)
}

// decodeCodePage converts text in a Windows code page to UTF-8. If Windows
// cannot convert it, invalid bytes are replaced so the text still shows.
func decodeCodePage(b []byte, cp uint32) string {
	if len(b) == 0 || cp == 0 {
		return strings.ToValidUTF8(string(b), "�")
	}
	n, err := windows.MultiByteToWideChar(cp, 0, &b[0], int32(len(b)), nil, 0)
	if err != nil || n == 0 {
		return strings.ToValidUTF8(string(b), "�")
	}
	w := make([]uint16, n)
	if _, err := windows.MultiByteToWideChar(cp, 0, &b[0], int32(len(b)), &w[0], n); err != nil {
		return strings.ToValidUTF8(string(b), "�")
	}
	return windows.UTF16ToString(w)
}
