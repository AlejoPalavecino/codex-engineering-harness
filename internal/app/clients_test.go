package app

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDiscoverClientsSubsetAndDegradation(t *testing.T) {
	t.Run("windows subset with claude and pwsh", func(t *testing.T) {
		have := map[string]string{
			"claude": `C:\tools\claude.exe`,
			"pwsh":   `C:\Program Files\PowerShell\7\pwsh.exe`,
		}
		got := DiscoverClients(ClientDiscovery{
			GOOS:   "windows",
			Getenv: func(string) string { return "" },
			LookPath: func(name string) (string, error) {
				if p, ok := have[name]; ok {
					return p, nil
				}
				return "", errors.New("not found")
			},
		})
		if len(got) != 4 {
			t.Fatalf("len(got) = %d, want 4", len(got))
		}
		wantOrder := []string{ClientCodex, ClientClaude, ClientAGY, ClientShell}
		for i, wantID := range wantOrder {
			if got[i].ID != wantID {
				t.Errorf("index %d: ID = %q, want %q", i, got[i].ID, wantID)
			}
		}
		if got[0].Available || got[0].Cause == "" || got[0].Hint == "" {
			t.Errorf("codex should report unavailable with cause and hint: %+v", got[0])
		}
		if !got[1].Available || got[1].Path != have["claude"] || got[1].Cause != "" {
			t.Errorf("claude should be available at %q: %+v", have["claude"], got[1])
		}
		if got[2].Available || got[2].Cause == "" || got[2].Hint == "" {
			t.Errorf("agy should report unavailable with cause and hint: %+v", got[2])
		}
		if !got[3].Available || got[3].Binary != "pwsh" || got[3].Path != have["pwsh"] {
			t.Errorf("shell should pick pwsh: %+v", got[3])
		}
	})

	t.Run("linux without AI CLIs falls back to $SHELL or sh", func(t *testing.T) {
		got := DiscoverClients(ClientDiscovery{
			GOOS:   "linux",
			Getenv: func(k string) string { return map[string]string{"SHELL": "/usr/bin/zsh"}[k] },
			LookPath: func(name string) (string, error) {
				if name == "/usr/bin/zsh" {
					return "/usr/bin/zsh", nil
				}
				return "", errors.New("not found")
			},
		})
		for _, id := range []string{ClientCodex, ClientClaude, ClientAGY} {
			idx := slices.IndexFunc(got, func(c AgentClient) bool { return c.ID == id })
			if idx < 0 || got[idx].Available || got[idx].Cause == "" || got[idx].Hint == "" {
				t.Errorf("%s should be unavailable with cause+hint: %+v", id, got)
			}
		}
		sh := got[3]
		if sh.ID != ClientShell || !sh.Available || sh.Path != "/usr/bin/zsh" || sh.Binary != filepath.Base("/usr/bin/zsh") {
			t.Errorf("shell fallback failed: %+v", sh)
		}
	})

	t.Run("windows falls back to powershell then cmd, linux to bash then sh", func(t *testing.T) {
		win := DiscoverClients(ClientDiscovery{
			GOOS:   "windows",
			Getenv: func(string) string { return "" },
			LookPath: func(name string) (string, error) {
				if name == "cmd" {
					return `C:\Windows\System32\cmd.exe`, nil
				}
				return "", errors.New("not found")
			},
		})
		if !win[3].Available || win[3].Binary != "cmd" {
			t.Errorf("windows cmd fallback = %+v", win[3])
		}

		ux := DiscoverClients(ClientDiscovery{
			GOOS:   "darwin",
			Getenv: func(string) string { return "" },
			LookPath: func(name string) (string, error) {
				if name == "sh" {
					return "/bin/sh", nil
				}
				return "", errors.New("not found")
			},
		})
		if !ux[3].Available || ux[3].Binary != "sh" || ux[3].Path != "/bin/sh" {
			t.Errorf("unix sh fallback = %+v", ux[3])
		}
	})
}

func TestBuildClientCommandNeverIncludesBypassFlags(t *testing.T) {
	forbidden := []string{
		"--dangerously-skip-permissions",
		"--allow-dangerously-skip-permissions",
		"--yolo",
		"--full-auto",
		"--ask-for-approval",
		"Bypass",
		"bypass",
	}
	disc := ClientDiscovery{
		GOOS:   "windows",
		Getenv: func(string) string { return "" },
		LookPath: func(name string) (string, error) {
			if name == "codex" || name == "claude" || name == "agy" || name == "pwsh" {
				return `C:\bin\` + name + `.exe`, nil
			}
			return "", errors.New("not found")
		},
	}

	for _, id := range []string{ClientCodex, ClientClaude, ClientAGY, ClientShell} {
		cmd, err := BuildClientCommand(id, disc)
		if err != nil {
			t.Fatalf("BuildClientCommand(%q): %v", id, err)
		}
		if cmd.Binary != `C:\bin\`+id+`.exe` && !(id == ClientShell && cmd.Binary == `C:\bin\pwsh.exe`) {
			t.Errorf("%s binary = %q", id, cmd.Binary)
		}
		joined := strings.Join(cmd.Args, " ")
		for _, f := range forbidden {
			if strings.Contains(joined, f) {
				t.Errorf("%s args %v contain forbidden bypass flag %q", id, cmd.Args, f)
			}
		}
	}

	if _, err := BuildClientCommand("desconocido", disc); err == nil {
		t.Fatal("expected error for unknown client")
	}
	if _, err := BuildClientCommand(ClientCodex, ClientDiscovery{
		GOOS:     "linux",
		Getenv:   func(string) string { return "" },
		LookPath: func(string) (string, error) { return "", errors.New("missing") },
	}); err == nil {
		t.Fatal("expected error for missing client")
	}
}
