package app

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/manager"
)

// isolateConfig keeps the person's saved teams and package cache out of a test.
func isolateConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"APPDATA", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(name, dir)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	return config
}

func presetTeam(t *testing.T, client string, change map[string]manager.RoleModel) map[string]manager.RoleModel {
	t.Helper()
	c, _ := manager.FindClient(client)
	_, roles, err := manager.DefaultRolesForPreset(client, c.DefaultPreset)
	if err != nil {
		t.Fatal(err)
	}
	roles = maps.Clone(roles)
	maps.Copy(roles, change)
	return roles
}

func installedState(t *testing.T, home string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(home, "harness-install", "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	var state map[string]any
	if err := json.Unmarshal(b, &state); err != nil {
		t.Fatal(err)
	}
	return state
}

func applyRequest(t *testing.T, svc *Profiles, req ProfileRequest) ProfilePlan {
	t.Helper()
	plan, err := svc.Prepare(context.Background(), req)
	if err != nil || plan.Token == "" {
		t.Fatalf("prepare %+v = %+v, %v", req, plan, err)
	}
	if out, err := svc.Apply(context.Background(), plan.Token); err != nil {
		t.Fatalf("apply %+v: %v\n%s", req, err, out)
	}
	return plan
}

func agyHome(t *testing.T, root string) string {
	t.Helper()
	home := filepath.Join(root, ".gemini", "config")
	for _, dir := range []string{home, filepath.Join(root, ".gemini", "antigravity-cli")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

func agySettings(t *testing.T, home string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(filepath.Dir(home), "antigravity-cli", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func agyRecord(t *testing.T, home, name string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(home, name))
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]any
	if err := json.Unmarshal(b, &record); err != nil {
		t.Fatal(err)
	}
	if _, ok := record["target"].(string); !ok {
		t.Fatalf("registro de AGY sin destino: %s", b)
	}
	delete(record, "target")
	return record
}

func TestProfileTeamMatchesCLI(t *testing.T) {
	requireInstallerShell(t)
	cli := buildCLI(t)
	for _, c := range []struct {
		client string
		change map[string]manager.RoleModel
	}{
		{"codex", map[string]manager.RoleModel{"chuli_worker": {Model: "gpt-propio", Effort: "high"}}},
		{"claude", map[string]manager.RoleModel{"orchestrator": {Model: "sonnet", Effort: "low"}, "chuli_explorer": {Model: "inherit", Effort: "medium"}}},
		{"agy", map[string]manager.RoleModel{"chuli_worker": {Model: "flash", Effort: "xhigh"}}},
	} {
		t.Run(c.client, func(t *testing.T) {
			cliHome, appHome := t.TempDir(), t.TempDir()
			if c.client == "agy" {
				// AGY keeps the orchestrator's model in a sibling folder, which
				// the installer only touches in the real layout.
				cliHome, appHome = agyHome(t, cliHome), agyHome(t, appHome)
			}
			t.Setenv(envHome(t, c.client), appHome)
			svc := newProfiles(repoRoot(t))
			defer svc.Close()
			roles := presetTeam(t, c.client, c.change)
			args := []string{"install", "--apply"}
			for _, r := range manager.Roles() {
				args = append(args, "--role", r.ID+"="+roles[r.ID].Model+":"+roles[r.ID].Effort)
			}
			runCLI(t, cli, c.client, cliHome, args...)
			applyRequest(t, svc, ProfileRequest{Client: c.client, Action: "install", Roles: roles})
			cliTree, appTree := profileTree(t, cliHome), profileTree(t, appHome)
			if c.client == "agy" {
				// This record holds the absolute path of each profile.
				const record = "harness-install/agy-cli-settings.json"
				cliTree[record], appTree[record] = agyRecord(t, cliHome, record), agyRecord(t, appHome, record)
			}
			sameTree(t, "instalar con equipo", cliTree, appTree)
			if c.client == "agy" {
				cliSettings, appSettings := agySettings(t, cliHome), agySettings(t, appHome)
				if cliSettings != appSettings || !strings.Contains(appSettings, "Orchestrator (Neon)") {
					t.Fatalf("settings de AGY\nCLI: %s\nApp: %s", cliSettings, appSettings)
				}
			}

			for _, pc := range svc.Clients() {
				if pc.ID != c.client {
					continue
				}
				if !pc.Detected || pc.Installed == "" {
					t.Fatalf("estado = %+v", pc)
				}
				for id, want := range c.change {
					if got := pc.Roles[id]; got.Model != want.Model || got.Effort != want.Effort {
						t.Errorf("%s = %+v, se esperaba %+v", id, got, want)
					}
				}
			}
		})
	}
}

// Changing models keeps the version and the skills the person turned off.
func TestProfileModelsKeepVersionAndDisabledSkills(t *testing.T) {
	requireInstallerShell(t)
	isolateConfig(t)
	home := t.TempDir()
	t.Setenv(envHome(t, "claude"), home)
	m, err := manager.NewForClient(repoRoot(t), "claude")
	if err != nil {
		t.Fatal(err)
	}
	m.DisabledSkills = []string{"gentle-ai-bench"}
	p, err := m.Prepare(context.Background(), "local", false)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Cleanup()
	if _, err := m.Apply(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	before := installedState(t, home)
	// The upgrade itself is excluded by TestManagerActionNeverUpgradesOnModels
	// and the Manager's offline apply-local test; here one checkout does both.

	svc := newProfiles(repoRoot(t))
	defer svc.Close()
	var stages []string
	svc.OnProgress = func(p ProfileProgress) {
		if p.Token == "" {
			t.Error("progreso sin plan")
		}
		stages = append(stages, p.Stage)
	}
	roles := presetTeam(t, "claude", map[string]manager.RoleModel{"chuli_worker": {Model: "opus", Effort: "high"}})
	applyRequest(t, svc, ProfileRequest{Client: "claude", Action: "models", Roles: roles})

	after := installedState(t, home)
	if before["version"] != after["version"] {
		t.Errorf("cambió la versión: %v → %v", before["version"], after["version"])
	}
	if got, _ := json.Marshal(after["disabled_skills"]); string(got) != `["gentle-ai-bench"]` {
		t.Errorf("skills apagadas = %s", got)
	}
	if _, err := os.Stat(filepath.Join(home, "skills", "gentle-ai-bench")); !os.IsNotExist(err) {
		t.Errorf("la skill apagada volvió: %v", err)
	}
	agent, err := os.ReadFile(filepath.Join(home, "agents", "chuli_worker.md"))
	if err != nil || !strings.Contains(string(agent), "model: opus") {
		t.Errorf("agente = %v\n%s", err, agent)
	}
	if !slices.Contains(stages, "apply") || !slices.Contains(stages, "done") {
		t.Errorf("etapas = %v", stages)
	}
}

// Without --source, models must use the installed version, never the latest.
func TestManagerActionNeverUpgradesOnModels(t *testing.T) {
	roles := map[string]manager.RoleModel{"orchestrator": {Model: "opus", Effort: "high"}}
	opts, err := managerAction(ProfileRequest{Action: "models", Roles: roles}, "3.0.0", false)
	if err != nil || opts.Action != "apply-local" || !opts.ConfigureModels {
		t.Fatalf("models = %+v, %v", opts, err)
	}
	for _, action := range []string{"install", "update"} {
		if opts, err := managerAction(ProfileRequest{Action: action}, "3.0.0", false); err != nil || opts.Action != "latest" || opts.ConfigureModels {
			t.Fatalf("%s = %+v, %v", action, opts, err)
		}
	}
}

func TestProfileTeamValidation(t *testing.T) {
	isolateConfig(t)
	for _, c := range []string{"codex", "claude", "agy"} {
		t.Setenv(envHome(t, c), t.TempDir())
	}
	svc := newProfiles(repoRoot(t))
	defer svc.Close()
	missing := presetTeam(t, "claude", nil)
	delete(missing, "chuli_worker")
	cases := map[string]ProfileRequest{
		"modelos sin instalación": {Client: "claude", Action: "models", Roles: presetTeam(t, "claude", nil)},
		"falta un rol":            {Client: "claude", Action: "install", Roles: missing},
		"esfuerzo ajeno":          {Client: "claude", Action: "install", Roles: presetTeam(t, "claude", map[string]manager.RoleModel{"chuli_worker": {Model: "opus", Effort: "xhigh"}})},
		"modelo inválido":         {Client: "codex", Action: "install", Roles: presetTeam(t, "codex", map[string]manager.RoleModel{"chuli_worker": {Model: "a b;c", Effort: "low"}})},
		"modelo exacto en AGY":    {Client: "agy", Action: "install", Roles: presetTeam(t, "agy", map[string]manager.RoleModel{"chuli_worker": {Model: "gemini-4-neon-high", Effort: "high"}})},
		"rol desconocido":         {Client: "claude", Action: "install", Roles: presetTeam(t, "claude", map[string]manager.RoleModel{"intruso": {Model: "opus", Effort: "low"}})},
		"etiqueta fuera de AGY":   {Client: "claude", Action: "install", Roles: presetTeam(t, "claude", map[string]manager.RoleModel{"orchestrator": {Model: "opus", Effort: "low", Label: "Otro"}})},
	}
	for name, req := range cases {
		if plan, err := svc.Prepare(context.Background(), req); err == nil {
			t.Errorf("%s: aceptado %+v", name, plan)
		}
	}
	if _, err := managerAction(ProfileRequest{Action: "rollback", Roles: presetTeam(t, "codex", nil)}, "3.0.0", false); err == nil {
		t.Error("revertir aceptó un equipo")
	}
	if err := svc.SaveTeam("claude", "Roto", cases["rol desconocido"].Roles, false); err == nil {
		t.Error("guardó un rol desconocido")
	}
}

func TestProfileSavedTeams(t *testing.T) {
	config := isolateConfig(t)
	home := t.TempDir()
	t.Setenv(envHome(t, "claude"), home)
	svc := newProfiles("")
	defer svc.Close()

	first := presetTeam(t, "claude", nil)
	if err := svc.SaveTeam("claude", "Mi equipo", first, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(config, "chuli", "ai-profiles.json")); err != nil {
		t.Fatalf("no quedó donde lo lee el Manager: %v", err)
	}
	second := presetTeam(t, "claude", map[string]manager.RoleModel{"chuli_worker": {Model: "opus", Effort: "high"}})
	if err := svc.SaveTeam("claude", " mi EQUIPO ", second, false); err == nil {
		t.Fatal("reemplazó un perfil sin pedirlo")
	}
	list, err := svc.Saved("claude")
	if err != nil || len(list) != 1 || list[0].Roles["chuli_worker"] != first["chuli_worker"] {
		t.Fatalf("guardados = %+v, %v", list, err)
	}
	if err := svc.SaveTeam("claude", "Mi equipo", second, true); err != nil {
		t.Fatal(err)
	}
	if list, _ = svc.Saved("claude"); len(list) != 1 || list[0].Roles["chuli_worker"].Model != "opus" {
		t.Fatalf("reemplazo = %+v", list)
	}
	if other, err := svc.Saved("codex"); err != nil || len(other) != 0 {
		t.Fatalf("codex ve perfiles de claude: %+v, %v", other, err)
	}
	if err := svc.SaveTeam("claude", "../afuera", second, false); err == nil {
		t.Fatal("aceptó un nombre inválido")
	}
	if err := svc.DeleteTeam("claude", "Mi equipo"); err != nil {
		t.Fatal(err)
	}
	if list, _ = svc.Saved("claude"); len(list) != 0 {
		t.Fatalf("sigue guardado: %+v", list)
	}
	if tree := profileTree(t, home); len(tree) != 0 {
		t.Fatalf("guardar un perfil tocó la herramienta: %v", tree)
	}
}

func optionIDs(options []manager.ModelOption) []string {
	var ids []string
	for _, o := range options {
		ids = append(ids, o.ID)
	}
	return ids
}

func TestProfileModelCatalog(t *testing.T) {
	isolateConfig(t)
	home := t.TempDir()
	t.Setenv(envHome(t, "claude"), home)
	t.Setenv("PATH", t.TempDir()) // no agy
	svc := newProfiles("")
	defer svc.Close()

	c, err := svc.Models(context.Background(), "claude")
	if err != nil || c.Source != "catálogo incluido en Chuli" || !slices.Contains(optionIDs(c.Orchestrator), "opus") {
		t.Fatalf("sin caché = %+v, %v", c, err)
	}
	writeFile(t, home, "cache/model-catalog/x-cc.json", `{"version":2,"catalog":{"surface":"cc","config":{"id":"cc","models":[{"id":"claude-nuevo"}]}}}`)
	c, err = svc.Models(context.Background(), "claude")
	want := []string{"claude-nuevo", "inherit", "opus", "sonnet", "haiku"}
	if err != nil || c.Source != "caché de Claude Code" || !slices.Equal(optionIDs(c.Specialists), want) {
		t.Fatalf("con caché = %+v, %v", c, err)
	}
	if c.Names["claude-opus-5-6"] != "Opus 5.6" {
		t.Fatalf("un equipo usa un modelo sin nombre: %v", c.Names)
	}
	c, err = svc.Models(context.Background(), "agy")
	if err != nil || !slices.Equal(optionIDs(c.Specialists), []string{"inherit", "pro", "flash", "flash_lite"}) || slices.Contains(optionIDs(c.Orchestrator), "flash") || !slices.Contains(c.Efforts, "xhigh") {
		t.Fatalf("agy = %+v, %v", c, err)
	}
	if _, err := svc.Models(context.Background(), "otro"); err == nil {
		t.Fatal("aceptó un cliente desconocido")
	}
}

func TestProfilePreflightReportsMissingTools(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	svc := newProfiles("")
	defer svc.Close()
	if r := svc.Preflight(context.Background()); r.PowerShellOK || r.PythonOK || r.Detail == "" {
		t.Fatalf("sin herramientas = %+v", r)
	}
}

// A preset asked by name must install the models this app shows for it, even
// when the installed package has another catalog.
func TestProfilePresetUsesTheModelsShown(t *testing.T) {
	requireInstallerShell(t)
	isolateConfig(t)
	old := filepath.Join(t.TempDir(), "viejo")
	if out, err := exec.Command("git", "clone", "--quiet", "--no-hardlinks", repoRoot(t), old).CombinedOutput(); err != nil {
		t.Skipf("sin clon local: %v\n%s", err, out)
	}
	path := filepath.Join(old, "config", "models.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	b = []byte(strings.NewReplacer("claude-opus-5-6", "claude-opus-viejo", "claude-opus-5-5", "claude-opus-viejo").Replace(string(b)))
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv(envHome(t, "claude"), home)
	svc := newProfiles(old)
	defer svc.Close()
	applyRequest(t, svc, ProfileRequest{Client: "claude", Action: "install", Preset: "claude-fable-max"})
	_, want, _ := manager.DefaultRolesForPreset("claude", "claude-fable-max")
	state := installedState(t, home)
	got := state["role_models"].(map[string]any)["chuli_worker"].(map[string]any)["model"]
	if got != want["chuli_worker"].Model || state["preset"] != "claude-fable-max" {
		t.Fatalf("instaló %v con preset %v; la app muestra %s", got, state["preset"], want["chuli_worker"].Model)
	}
}

func TestTeamKeepsRecordedAGYValues(t *testing.T) {
	recorded := presetTeam(t, "agy", map[string]manager.RoleModel{
		"orchestrator": {Model: "gemini-4-neon-high", Effort: "high", Label: "Gemini Neon (High)"},
		"chuli_worker": {Model: "gemini-4-neon-high", Effort: "high"},
	})
	team := maps.Clone(recorded)
	team["quality_reviewer"] = manager.RoleModel{Model: "flash", Effort: "high"}
	if err := manager.ValidateTeam("agy", team, recorded); err != nil {
		t.Fatalf("un valor ya instalado bloqueó otro cambio: %v", err)
	}
	if err := manager.ValidateTeam("agy", team, nil); err == nil {
		t.Fatal("aceptó un modelo exacto nuevo en un especialista")
	}
	if got := withoutStaleLabel(team, recorded)["orchestrator"].Label; got != "Gemini Neon (High)" {
		t.Fatalf("perdió la etiqueta vigente: %q", got)
	}
	team["orchestrator"] = manager.RoleModel{Model: "gemini-4-carbon", Effort: "low", Label: "Gemini Neon (High)"}
	if got := withoutStaleLabel(team, recorded)["orchestrator"].Label; got != "" {
		t.Fatalf("una etiqueta ajena manda sobre el modelo: %q", got)
	}
}
