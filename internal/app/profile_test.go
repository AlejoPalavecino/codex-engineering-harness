package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/AlejoPalavecino/codex-engineering-harness/v2/internal/manager"
)

// repoRoot is the trusted checkout the equivalence tests install from.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func requireInstallerShell(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("ejecuta el instalador real con PowerShell")
	}
	for _, name := range []string{"pwsh", "powershell"} {
		if _, err := exec.LookPath(name); err == nil {
			return
		}
	}
	t.Skip("requiere PowerShell")
}

// buildCLI compiles the real chuli binary once per test.
func buildCLI(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "chuli")
	if runtime.GOOS == "windows" {
		out += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", out, "./cmd/chuli")
	cmd.Dir = repoRoot(t)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build chuli: %v\n%s", err, b)
	}
	return out
}

func envHome(t *testing.T, client string) string {
	t.Helper()
	c, ok := manager.FindClient(client)
	if !ok {
		t.Fatalf("cliente %s", client)
	}
	return c.EnvHome
}

// runCLI runs chuli against the profile at home, exactly as a person would.
func runCLI(t *testing.T, bin, client, home string, args ...string) string {
	t.Helper()
	full := append([]string{"--client", client, "--source", repoRoot(t)}, args...)
	cmd := exec.Command(bin, full...)
	cmd.Env = append(os.Environ(), envHome(t, client)+"="+home)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("chuli %v: %v\n%s", full, err, out)
	}
	return string(out)
}

// profileTree maps every file of a profile to its hash. state.json is
// compared as data, without the fields that differ between any two runs.
func profileTree(t *testing.T, home string) map[string]any {
	t.Helper()
	tree := map[string]any{}
	err := filepath.WalkDir(home, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(home, p)
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if rel == "harness-install/state.json" {
			var state map[string]any
			if err := json.Unmarshal(data, &state); err != nil {
				return err
			}
			delete(state, "installed_at")
			if b, ok := state["backup_dir"].(string); ok {
				state["backup_dir"] = filepath.Base(filepath.Dir(b)) // per-run folder name
			}
			tree[rel] = state
			return nil
		}
		if strings.HasPrefix(rel, "backups/") || strings.HasPrefix(rel, "tmp/") {
			// Backup folders are named after the run time, and the Codex CLI
			// (when installed) keeps helpers in tmp/<kind>/<random>/: compare
			// their content.
			parts := strings.SplitN(rel, "/", 4)
			if len(parts) == 4 {
				rel = parts[0] + "/" + parts[1] + "/<run>/" + parts[3]
			}
		}
		sum := sha256.Sum256(data)
		tree[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func sameTree(t *testing.T, what string, cli, app map[string]any) {
	t.Helper()
	if reflect.DeepEqual(cli, app) {
		return
	}
	for k, v := range cli {
		if w, ok := app[k]; !ok {
			t.Errorf("%s: falta en la app: %s", what, k)
		} else if !reflect.DeepEqual(v, w) {
			t.Errorf("%s: difiere %s", what, k)
		}
	}
	for k := range app {
		if _, ok := cli[k]; !ok {
			t.Errorf("%s: sobra en la app: %s", what, k)
		}
	}
}

// withoutHome hides the profile folder in a report, also where a tool
// prints it with escaped backslashes.
func withoutHome(report, home string) string {
	forms := []string{home}
	// TEMP may be an 8.3 short path (C:\Users\RUNNER~1 on GitHub runners)
	// while the scripts print the long one.
	if long, err := filepath.EvalSymlinks(home); err == nil && long != home {
		forms = append(forms, long)
	}
	for _, h := range forms {
		report = strings.ReplaceAll(report, strings.ReplaceAll(h, `\`, `\\`), "<HOME>")
		report = strings.ReplaceAll(report, h, "<HOME>")
	}
	return report
}

func TestProfileMatchesCLI(t *testing.T) {
	requireInstallerShell(t)
	cli := buildCLI(t)
	// The UI sends Preset "" unless the person picks one, like `chuli`
	// without --preset: models already in the profile are kept.
	const ownModels = "model = \"gpt-mine\"\nmodel_reasoning_effort = \"low\"\n"
	for _, c := range []struct{ client, preset, config string }{{"codex", "", ownModels}, {"claude", "claude-balanced", ""}} {
		t.Run(c.client, func(t *testing.T) {
			cliHome, appHome := t.TempDir(), t.TempDir()
			if c.config != "" {
				for _, h := range []string{cliHome, appHome} {
					writeFile(t, h, "config.toml", c.config)
				}
			}
			t.Setenv(envHome(t, c.client), appHome)
			svc := newProfiles(repoRoot(t))
			defer svc.Close()

			args := []string{"install", "--apply"}
			if c.preset != "" {
				args = []string{"install", "--preset", c.preset, "--apply"}
			}
			runCLI(t, cli, c.client, cliHome, args...)
			plan, err := svc.Prepare(context.Background(), ProfileRequest{Client: c.client, Action: "install", Preset: c.preset})
			if err != nil || plan.Token == "" || plan.Preview == "" {
				t.Fatalf("prepare = %+v, %v", plan, err)
			}
			if _, err := svc.Apply(context.Background(), plan.Token); err != nil {
				t.Fatalf("apply: %v", err)
			}
			sameTree(t, "instalar", profileTree(t, cliHome), profileTree(t, appHome))
			if c.config != "" {
				if b, _ := os.ReadFile(filepath.Join(appHome, "config.toml")); !strings.Contains(string(b), `model = "gpt-mine"`) {
					t.Fatalf("la app reemplazó los modelos propios:\n%s", b)
				}
			}

			// Through a pipe the CLI gives the console's code page; compare what
			// a person reads on the console, as the app shows it.
			cliDoctor := withoutHome(consoleText(runCLI(t, cli, c.client, cliHome, "doctor")), cliHome)
			appDoctor := svc.Doctor(context.Background(), c.client)
			if appDoctor.Error != "" {
				t.Fatalf("doctor: %s\n%s", appDoctor.Error, appDoctor.Output)
			}
			if got := withoutHome(appDoctor.Output, appHome); strings.TrimSpace(got) != strings.TrimSpace(cliDoctor) {
				t.Fatalf("doctor difiere\nCLI:\n%s\nApp:\n%s", cliDoctor, got)
			}
			// Both sides go through consoleText above; check the decoding itself.
			if !strings.Contains(appDoctor.Output, "Versión registrada") || strings.ContainsAny(appDoctor.Output, "�├") {
				t.Fatalf("el informe no se lee bien:\n%s", appDoctor.Output)
			}

			runCLI(t, cli, c.client, cliHome, "rollback", "--apply")
			back, err := svc.Prepare(context.Background(), ProfileRequest{Client: c.client, Action: "rollback"})
			if err != nil {
				t.Fatalf("prepare rollback: %v", err)
			}
			if _, err := svc.Apply(context.Background(), back.Token); err != nil {
				t.Fatalf("apply rollback: %v", err)
			}
			sameTree(t, "revertir", profileTree(t, cliHome), profileTree(t, appHome))
		})
	}
}

const gentleBlock = "# Personal\n<!-- gentle-ai:orchestrator -->\nGentle routes here.\n<!-- /gentle-ai:orchestrator -->\n"

func TestProfileGentleAdoptionNeedsItsOwnPlan(t *testing.T) {
	requireInstallerShell(t)
	cli := buildCLI(t)
	cliHome, appHome := t.TempDir(), t.TempDir()
	for _, h := range []string{cliHome, appHome} {
		writeFile(t, h, "AGENTS.md", gentleBlock)
	}
	t.Setenv(envHome(t, "codex"), appHome)
	svc := newProfiles(repoRoot(t))
	defer svc.Close()

	plan, err := svc.Prepare(context.Background(), ProfileRequest{Client: "codex", Action: "install"})
	if err != nil || !plan.GentleConflict || plan.Token != "" {
		t.Fatalf("sin adopción debe frenarse sin plan aplicable: %+v, %v", plan, err)
	}
	adopt, err := svc.Prepare(context.Background(), ProfileRequest{Client: "codex", Action: "install", AdoptGentle: true})
	if err != nil || adopt.Token == "" || !adopt.Adopt {
		t.Fatalf("plan de adopción = %+v, %v", adopt, err)
	}
	if b, _ := os.ReadFile(filepath.Join(appHome, "AGENTS.md")); string(b) != gentleBlock {
		t.Fatal("preparar la adopción modificó el perfil")
	}
	if _, err := svc.Apply(context.Background(), adopt.Token); err != nil {
		t.Fatalf("apply: %v", err)
	}
	runCLI(t, cli, "codex", cliHome, "install", "--adopt-gentle-routing", "--apply")
	sameTree(t, "adoptar", profileTree(t, cliHome), profileTree(t, appHome))
}

func TestProfileNothingChangesWithoutConfirmation(t *testing.T) {
	requireInstallerShell(t)
	home := t.TempDir()
	t.Setenv(envHome(t, "codex"), home)
	svc := newProfiles(repoRoot(t))
	defer svc.Close()

	plan, err := svc.Prepare(context.Background(), ProfileRequest{Client: "codex", Action: "install"})
	if err != nil {
		t.Fatal(err)
	}
	if tree := profileTree(t, home); len(tree) != 0 {
		t.Fatalf("preparar escribió en el perfil: %v", tree)
	}
	svc.Discard(plan.Token)
	if _, err := svc.Apply(context.Background(), plan.Token); err == nil {
		t.Fatal("aplicó un plan descartado")
	}
	if tree := profileTree(t, home); len(tree) != 0 {
		t.Fatalf("el perfil cambió sin confirmación: %v", tree)
	}

	plan, err = svc.Prepare(context.Background(), ProfileRequest{Client: "codex", Action: "install"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Apply(context.Background(), plan.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Apply(context.Background(), plan.Token); err == nil {
		t.Fatal("un plan confirmado se aplicó dos veces")
	}
}

func TestProfileApplyRejectsUnknownPlans(t *testing.T) {
	home := t.TempDir()
	t.Setenv(envHome(t, "codex"), home)
	svc := newProfiles("")
	defer svc.Close()
	for _, token := range []string{"", "inventado"} {
		if _, err := svc.Apply(context.Background(), token); err == nil {
			t.Fatalf("aplicó el plan %q sin prepararlo", token)
		}
	}
	if tree := profileTree(t, home); len(tree) != 0 {
		t.Fatalf("el perfil cambió: %v", tree)
	}
}

func TestProfilePlansExpire(t *testing.T) {
	svc := newProfiles("")
	defer svc.Close()
	now := time.Now()
	svc.now = func() time.Time { return now }
	svc.plans["viejo"] = &pendingPlan{client: "codex", created: now.Add(-planTTL - time.Second)}
	if _, err := svc.Apply(context.Background(), "viejo"); err == nil || !strings.Contains(err.Error(), "venció") {
		t.Fatalf("plan vencido: %v", err)
	}
	if _, ok := svc.plans["viejo"]; ok {
		t.Fatal("el plan vencido sigue pendiente")
	}
}

func TestProfileRequestValidation(t *testing.T) {
	svc := newProfiles("")
	defer svc.Close()
	cases := []ProfileRequest{
		{Client: "otro", Action: "install"},
		{Client: "codex", Action: "borrar"},
		{Client: "codex", Action: "rollback", Preset: "codex-balanced"},
		{Client: "codex", Action: "rollback", AdoptGentle: true},
		{Client: "codex", Action: "install", Preset: "no-existe"},
	}
	for _, req := range cases {
		if plan, err := svc.Prepare(context.Background(), req); err == nil {
			t.Errorf("%+v aceptado: %+v", req, plan)
		}
	}
}

func TestProfileClientsListsEveryClient(t *testing.T) {
	home := t.TempDir()
	t.Setenv(envHome(t, "claude"), home)
	svc := newProfiles("")
	defer svc.Close()
	clients := svc.Clients()
	if len(clients) != len(manager.Clients()) {
		t.Fatalf("clientes = %d", len(clients))
	}
	for _, c := range clients {
		if c.ID == "claude" {
			if c.Home != home || c.Installed != "" || len(c.Presets) == 0 || c.DefaultPreset == "" {
				t.Fatalf("claude = %+v", c)
			}
		}
	}
}

// One profile operation at a time: while a change is applied, diagnosing or
// preparing would read a half-written profile.
func TestProfileOneOperationAtATime(t *testing.T) {
	t.Setenv(envHome(t, "codex"), t.TempDir())
	svc := newProfiles("")
	defer svc.Close()
	svc.busy.Lock() // a change is being applied
	if r := svc.Doctor(context.Background(), "codex"); !strings.Contains(r.Error, "en curso") {
		t.Fatalf("doctor durante un cambio: %+v", r)
	}
	if _, err := svc.Prepare(context.Background(), ProfileRequest{Client: "codex", Action: "install"}); err == nil || !strings.Contains(err.Error(), "en curso") {
		t.Fatalf("prepare durante un cambio: %v", err)
	}
	svc.mu.Lock()
	svc.plans["t"] = &pendingPlan{client: "codex", created: time.Now()}
	svc.mu.Unlock()
	if _, err := svc.Apply(context.Background(), "t"); err == nil || !strings.Contains(err.Error(), "en curso") {
		t.Fatalf("apply durante un cambio: %v", err)
	}
	if _, ok := svc.plans["t"]; !ok {
		t.Fatal("un apply rechazado por estar ocupado no debe consumir el plan")
	}
	svc.busy.Unlock()
}

// Closing waits for the running operation and nothing runs afterwards.
func TestProfileCloseWaitsAndStops(t *testing.T) {
	t.Setenv(envHome(t, "codex"), t.TempDir())
	svc := newProfiles("")
	svc.busy.Lock()
	closed := make(chan struct{})
	go func() { svc.Close(); close(closed) }()
	select {
	case <-closed:
		t.Fatal("Close no esperó la operación en curso")
	case <-time.After(200 * time.Millisecond):
	}
	svc.busy.Unlock()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("Close no terminó")
	}
	if _, err := svc.Prepare(context.Background(), ProfileRequest{Client: "codex", Action: "install"}); err == nil {
		t.Fatal("preparó después de cerrar")
	}
}

// Closing stops a read-only operation instead of waiting for it: the window
// is already gone and the process would linger. Only Apply is waited for.
func TestProfileCloseCancelsReadOnlyWork(t *testing.T) {
	svc := newProfiles("")
	ctx, done := svc.readOnly(context.Background(), time.Minute)
	svc.busy.Lock()
	go func() { // a Prepare or Doctor that honours its context
		defer svc.busy.Unlock()
		<-ctx.Done()
	}()
	closed := make(chan struct{})
	go func() { svc.Close(); close(closed) }()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("Close esperó una operación de solo lectura")
	}
	done()
}
