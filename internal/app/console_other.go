//go:build !windows

package app

import "strings"

// Outside Windows, PowerShell writes UTF-8; only invalid bytes are replaced.
func oemCodePage() uint32 { return 0 }

func decodeCodePage(b []byte, _ uint32) string {
	return strings.ToValidUTF8(string(b), "�")
}
