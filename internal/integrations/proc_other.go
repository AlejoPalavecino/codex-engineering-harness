//go:build !windows

package integrations

import "os/exec"

func hideConsole(*exec.Cmd) {}
