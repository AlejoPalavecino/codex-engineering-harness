package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/integrations"
)

func toolsHome(t *testing.T, client string) (*Profiles, string) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(envHome(t, client), home)
	return NewProfiles(), home
}

func connection(t *testing.T, s *Profiles, client, id string) Connection {
	t.Helper()
	v, err := s.Tools(context.Background(), client)
	if err != nil || v.ConnectionsError != "" {
		t.Fatalf("%v %s", err, v.ConnectionsError)
	}
	for _, c := range v.Connections {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("falta %s", id)
	return Connection{}
}

func TestConnectionIsAddedAndRemovedOnlyWithItsPlan(t *testing.T) {
	for client, file := range map[string]string{"codex": "config.toml", "claude": ".claude.json", "agy": "mcp_config.json"} {
		t.Run(client, func(t *testing.T) {
			s, home := toolsHome(t, client)
			ctx := context.Background()
			plan, err := s.PrepareConnection(ctx, client, "exa", "configure")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(home, file)); !os.IsNotExist(err) {
				t.Fatal("el plan escribió la configuración")
			}
			if _, err := s.ApplyTool(ctx, plan.Token); err != nil {
				t.Fatal(err)
			}
			if _, err := s.ApplyTool(ctx, plan.Token); err == nil {
				t.Fatal("un plan se aplicó dos veces")
			}
			if got := connection(t, s, client, "exa").State; got != "managed" {
				t.Fatalf("estado %q", got)
			}
			plan, err = s.PrepareConnection(ctx, client, "exa", "undo")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.ApplyTool(ctx, plan.Token); err != nil {
				t.Fatal(err)
			}
			if got := connection(t, s, client, "exa").State; got != "none" {
				t.Fatalf("estado %q", got)
			}
		})
	}
}

func TestAnExternalConnectionCannotBeRemoved(t *testing.T) {
	s, home := toolsHome(t, "claude")
	raw := []byte(`{"mcpServers":{"exa":{"url":"https://mcp.exa.ai/mcp?key=SECRETO"}}}`)
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := connection(t, s, "claude", "exa").State; got != "external" {
		t.Fatalf("estado %q", got)
	}
	if _, err := s.PrepareConnection(context.Background(), "claude", "exa", "undo"); err == nil {
		t.Fatal("se ofreció quitar una conexión ajena")
	}
}

func TestToolsNeverShowKeys(t *testing.T) {
	s, home := toolsHome(t, "claude")
	t.Setenv("GITHUB_PAT_TOKEN", "SECRETO-env")
	raw := []byte(`{"mcpServers":{
		"uno":{"url":"https://user:SECRETO@api.example.com/SECRETO/mcp?key=SECRETO"},
		"dos":{"command":"C:\\Program Files\\nodejs\\npx.cmd","args":["-y","x","--api-key","SECRETO"],"env":{"K":"SECRETO"}},
		"tres":{"command":"env KEY=SECRETO npx"},
		"cuatro":{"command":"curl https://example.com/SECRETO"},
		"cinco":{"url":"::SECRETO"},
		"seis":{"command":"C:\\Program Files\\nodejs\\npx.cmd mcp-remote https://mcp.example.com/u/SECRETO"},
		"siete":{"command":["npx","--key","ab/SECRETO"]},
		"https://u:SECRETO@host":{"command":"npx"},
		"egolite":{"command":"npx"}}}`)
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := s.Tools(context.Background(), "claude")
	if err != nil || v.ConnectionsError != "" || len(v.Others) != 9 {
		t.Fatalf("%+v, %v", v, err)
	}
	out, _ := json.Marshal(v)
	if strings.Contains(string(out), "SECRETO") {
		t.Fatalf("se filtró una clave: %s", out)
	}
	if !strings.Contains(string(out), "api.example.com") || !strings.Contains(string(out), `"egolite"`) {
		t.Fatalf("no dice a dónde se conecta: %s", out)
	}
}

func TestServerPlace(t *testing.T) {
	program := filepath.Join(t.TempDir(), "Mis programas", "motor.exe")
	writeFile(t, filepath.Dir(program), "motor.exe", "x")
	for cmd, want := range map[string]string{
		"npx": "npx", "uvx.cmd": "uvx.cmd", program: "motor.exe", "": "programa local",
		// Whole lines written as the command.
		program + " --key SECRETO": "programa local",
		`C:\Program Files\nodejs\npx.cmd mcp-remote https://mcp.example.com/u/SECRETO`: "programa local",
		`C:\tools\srv.exe --key=ab/SECRETO`:                                            "programa local",
		"npx -y server --key abc/SECRETO":                                              "programa local",
		"/usr/bin/engram --key ab/SECRETO":                                             "programa local",
		`['npx', '-y', '@org/pkg', '--key', 'ab/SECRETO']`:                             "programa local",
		"A=SECRETO npx": "programa local",
	} {
		if got := serverPlace(integrations.ConfiguredServer{Transport: "stdio", Command: cmd}); got != want {
			t.Errorf("%q: %q, se esperaba %q", cmd, got, want)
		}
	}
}

func skillAt(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	writeFile(t, dir, "SKILL.md", "---\nname: "+name+"\ndescription: Toma notas\n---\nTexto\n")
	writeFile(t, dir, "scripts/run.py", "print(1)\n")
	return dir
}

func TestSkillIsCopiedOnlyAsReviewed(t *testing.T) {
	s, home := toolsHome(t, "claude")
	ctx := context.Background()
	dir := skillAt(t, "notas")
	dest := filepath.Join(home, "skills", "notas")

	plan, err := s.PrepareSkill(ctx, "claude", dir)
	if err != nil || !strings.Contains(plan.Preview, "scripts/run.py") {
		t.Fatalf("%+v, %v", plan, err)
	}
	writeFile(t, dir, "scripts/run.py", "print('otra cosa')\n")
	if _, err := s.ApplyTool(ctx, plan.Token); err == nil || !strings.Contains(err.Error(), "cambió") {
		t.Fatalf("se copió algo sin revisar: %v", err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("un plan rechazado dejó archivos")
	}

	plan, err = s.PrepareSkill(ctx, "claude", dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyTool(ctx, plan.Token); err != nil {
		t.Fatal(err)
	}
	v, err := s.Tools(ctx, "claude")
	if err != nil || len(v.Skills) != 1 || !v.Skills[0].Own || v.Skills[0].Description != "Toma notas" {
		t.Fatalf("%+v, %v", v.Skills, err)
	}
}

func TestSkillPlanRejectsWrongFolders(t *testing.T) {
	s, _ := toolsHome(t, "claude")
	ctx := context.Background()
	if _, err := s.PrepareSkill(ctx, "claude", t.TempDir()); err == nil {
		t.Error("se aceptó una carpeta sin SKILL.md")
	}
	big := skillAt(t, "grande")
	for i := range maxSkillFiles {
		writeFile(t, big, filepath.Join("f", strings.Repeat("a", i%50+1)+string(rune('a'+i/50))+".md"), "x")
	}
	if _, err := s.PrepareSkill(ctx, "claude", big); err == nil {
		t.Error("se aceptó una carpeta enorme")
	}
}

func TestToolPlanExpiresAndWaitsItsTurn(t *testing.T) {
	s, home := toolsHome(t, "claude")
	ctx := context.Background()
	plan, err := s.PrepareSkill(ctx, "claude", skillAt(t, "notas"))
	if err != nil {
		t.Fatal(err)
	}
	s.busy.Lock()
	if _, err := s.ApplyTool(ctx, plan.Token); err != errBusy {
		t.Fatalf("no esperó al instalador: %v", err)
	}
	s.busy.Unlock()
	now := time.Now()
	s.now = func() time.Time { return now.Add(planTTL + time.Minute) }
	if _, err := s.ApplyTool(ctx, plan.Token); err == nil {
		t.Fatal("se aplicó un plan vencido")
	}
	if _, err := os.Stat(filepath.Join(home, "skills")); !os.IsNotExist(err) {
		t.Fatal("dejó archivos")
	}
}

func TestSkillPlanShowsEveryFileAndRejectsEarly(t *testing.T) {
	s, home := toolsHome(t, "claude")
	ctx := context.Background()
	dir := skillAt(t, "notas")
	for i := range 40 {
		writeFile(t, dir, "docs/"+strings.Repeat("a", i+1)+".md", "x")
	}
	plan, err := s.PrepareSkill(ctx, "claude", dir)
	if err != nil || strings.Count(plan.Preview, ".md\n") < 41 || !strings.Contains(plan.Preview, "scripts/run.py") {
		t.Fatalf("faltan archivos en el plan: %v\n%s", err, plan.Preview)
	}
	s.Discard(plan.Token)
	if _, err := s.ApplyTool(ctx, plan.Token); err == nil {
		t.Fatal("se aplicó un plan cancelado")
	}
	writeFile(t, home, "skills/notas/mio.md", "x")
	if _, err := s.PrepareSkill(ctx, "claude", dir); err == nil {
		t.Fatal("se ofreció ocupar una carpeta existente")
	}
}
