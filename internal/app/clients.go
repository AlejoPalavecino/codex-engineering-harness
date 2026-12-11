package app

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Client identifiers supported by v3.2 Sesiones.
const (
	ClientCodex  = "codex"
	ClientClaude = "claude"
	ClientAGY    = "agy"
	ClientShell  = "shell"
)

// AgentClient describes whether a CLI or interactive shell is available in PATH
// without launching it (v3.2 REQ-001).
type AgentClient struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Binary    string `json:"binary"`
	Path      string `json:"path,omitempty"`
	Available bool   `json:"available"`
	Cause     string `json:"cause,omitempty"`
	Hint      string `json:"hint,omitempty"`
}

// ClientCommand holds the resolved binary and non-escalating arguments to start
// a session inside a PTY (v3.2 REQ-001, REQ-007).
type ClientCommand struct {
	Binary string
	Args   []string
}

// ClientDiscovery injects PATH/environment lookup for deterministic tests.
// Zero values default to exec.LookPath, os.Getenv and runtime.GOOS.
type ClientDiscovery struct {
	LookPath func(string) (string, error)
	Getenv   func(string) string
	GOOS     string
}

type clientSpec struct {
	id    string
	label string
	hint  string
}

var aiClientSpecs = []clientSpec{
	{ClientCodex, "Codex", "Instalá Codex CLI y asegurate de que «codex» esté en tu PATH."},
	{ClientClaude, "Claude Code", "Instalá Claude Code y asegurate de que «claude» esté en tu PATH."},
	{ClientAGY, "AGY CLI", "Instalá AGY CLI y asegurate de que «agy» esté en tu PATH."},
}

func (d ClientDiscovery) withDefaults() ClientDiscovery {
	if d.LookPath == nil {
		d.LookPath = exec.LookPath
	}
	if d.Getenv == nil {
		d.Getenv = os.Getenv
	}
	if d.GOOS == "" {
		d.GOOS = runtime.GOOS
	}
	return d
}

// DiscoverClients returns codex, claude, agy and the system interactive shell
// in fixed order, marking any missing binary with its cause and hint.
func DiscoverClients(d ClientDiscovery) []AgentClient {
	d = d.withDefaults()
	out := make([]AgentClient, 0, len(aiClientSpecs)+1)
	for _, spec := range aiClientSpecs {
		item := AgentClient{ID: spec.id, Label: spec.label, Binary: spec.id}
		if resolved, err := d.LookPath(spec.id); err == nil && resolved != "" {
			item.Available = true
			item.Path = resolved
		} else {
			item.Cause = fmt.Sprintf("no se encontró «%s» en PATH", spec.id)
			item.Hint = spec.hint
		}
		out = append(out, item)
	}
	out = append(out, discoverShellClient(d))
	return out
}

func discoverShellClient(d ClientDiscovery) AgentClient {
	candidates := shellCandidates(d)
	for _, c := range candidates {
		if resolved, err := d.LookPath(c); err == nil && resolved != "" {
			name := strings.TrimSuffix(filepath.Base(c), filepath.Ext(c))
			if d.GOOS != "windows" {
				name = filepath.Base(c)
			}
			return AgentClient{
				ID:        ClientShell,
				Label:     "Shell",
				Binary:    cmp.Or(name, c),
				Path:      resolved,
				Available: true,
			}
		}
	}
	return AgentClient{
		ID:     ClientShell,
		Label:  "Shell",
		Binary: cmp.Or(firstOrEmpty(candidates), "sh"),
		Cause:  "no se encontró una shell interactiva en PATH",
		Hint:   "Revisá la variable SHELL o PATH del sistema.",
	}
}

func shellCandidates(d ClientDiscovery) []string {
	if d.GOOS == "windows" {
		return []string{"pwsh", "powershell", "cmd"}
	}
	candidates := []string{}
	if sh := strings.TrimSpace(d.Getenv("SHELL")); sh != "" {
		candidates = append(candidates, sh)
	}
	return append(candidates, "bash", "zsh", "sh")
}

func firstOrEmpty(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return items[0]
}

// BuildClientCommand resolves the executable and safe default arguments for
// clientID. It never passes flags that bypass approvals or sandboxing.
func BuildClientCommand(clientID string, d ClientDiscovery) (ClientCommand, error) {
	for _, c := range DiscoverClients(d) {
		if c.ID != clientID {
			continue
		}
		if !c.Available {
			return ClientCommand{}, fmt.Errorf("%s no está disponible: %s", c.Label, c.Cause)
		}
		return ClientCommand{Binary: c.Path}, nil
	}
	return ClientCommand{}, fmt.Errorf("cliente desconocido: %q", clientID)
}
