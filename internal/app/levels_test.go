package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// levelRepo builds a project on branch main with files, extra branches and
// an origin that git reads from the project itself while its configured URL
// says github.com/acme/demo, as a real clone would.
func levelRepo(t *testing.T, files map[string]string, branches ...string) string {
	t.Helper()
	repo := newGitRepo(t)
	gitIn(t, repo, "checkout", "--quiet", "-b", "main")
	for name, body := range files {
		full := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "--quiet", "-m", "c0")
	for _, b := range branches {
		gitIn(t, repo, "branch", b)
	}
	gitIn(t, repo, "remote", "add", "origin", "https://github.com/acme/demo.git")
	gitIn(t, repo, "config", "url."+filepath.ToSlash(repo)+".insteadOf", "https://github.com/acme/demo.git")
	return repo
}

const prWorkflow = "name: CI\non: [push, pull_request]\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./...\n"

var validEnvironments = `{"version": 1, "stages": [{"name": "dev", "branch": "develop"}, {"name": "prod", "branch": "main"}]}`

func guarded(context.Context, string, string) StageRules {
	return StageRules{Requires: []string{"1 revisión aprobada", "check «test»"}}
}

func unguarded(context.Context, string, string) StageRules { return StageRules{Unguarded: true} }

// noProduction guards every branch and has no production Environment.
func noProduction(ctx context.Context, branch, environment string) StageRules {
	if environment != "" {
		return StageRules{EnvironmentMissing: true, Unread: []string{"no existe"}}
	}
	return guarded(ctx, branch, environment)
}

func noChecks(context.Context) ([]string, string) { return nil, "no hay PRs mergeados con checks" }

func statuses(l ProjectLevels) string {
	var out []string
	for _, s := range l.Steps {
		out = append(out, s.Status)
	}
	return strings.Join(out, " ")
}

// v3.1 Corte 2 REQ-006 (decisions of 2026-12-08): the level is the highest
// step with every step below it met. Each step is still reported on its own.
func TestDetectLevelsClimbsTheStaircase(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name   string
		files  map[string]string
		rules  func(context.Context, string, string) StageRules
		level  int
		steps  string
		atLeat bool
	}{
		{"sin CI", map[string]string{"go.mod": "module x\n"}, unguarded, 0, "missing missing missing", false},
		{"solo pull_request_target", map[string]string{".github/workflows/t.yml": "on:\n  pull_request_target:\n  push:\njobs: {}\n"}, unguarded, 0, "missing missing missing", false},
		{"CI en PRs", map[string]string{".github/workflows/ci.yml": prWorkflow}, unguarded, 1, "met missing missing", false},
		{"CI en bloque", map[string]string{".github/workflows/ci.yaml": "\"on\":\n  push:\n    branches: [main]\n  pull_request:\n    types: [opened]\njobs: {}\n"}, unguarded, 1, "met missing missing", false},
		// Reviews alone do not make the default branch require the CI.
		{"solo revisiones", map[string]string{".github/workflows/ci.yml": prWorkflow}, func(context.Context, string, string) StageRules {
			return StageRules{Requires: []string{"1 revisión aprobada"}}
		}, 1, "met missing missing", false},
		{"rama protegida", map[string]string{".github/workflows/ci.yml": prWorkflow}, guarded, 2, "met met missing", false},
		{"entornos", map[string]string{".github/workflows/ci.yml": prWorkflow, environmentsFile: validEnvironments}, guarded, 3, "met met met", false},
		{"entornos sin CI", map[string]string{environmentsFile: validEnvironments}, guarded, 0, "missing met met", false},
		{"entornos inválidos", map[string]string{".github/workflows/ci.yml": prWorkflow, environmentsFile: `{"version": 1, "stages": [{"name": "dev", "branch": "develop"}]}`}, guarded, 2, "met met missing", false},
		{"reglas sin leer", map[string]string{".github/workflows/ci.yml": prWorkflow}, func(context.Context, string, string) StageRules {
			return StageRules{Unread: []string{"sin permiso"}}
		}, 1, "met unchecked missing", true},
	}
	for _, c := range cases {
		root := levelRepo(t, c.files, "develop")
		got := DetectLevels(ctx, root, LevelReaders{Rules: c.rules, Checks: noChecks})
		if got.Level != c.level || statuses(got) != c.steps || got.AtLeast != c.atLeat {
			t.Errorf("%s: nivel %d (al menos %v) pasos %q; se espera %d (%v) %q", c.name, got.Level, got.AtLeast, statuses(got), c.level, c.atLeat, c.steps)
		}
		if c.atLeat && !strings.Contains(got.Cause, "sin permiso") {
			t.Errorf("%s: causa = %q", c.name, got.Cause)
		}
		if (got.Next == nil) != (c.level == 3) {
			t.Errorf("%s: propuesta = %+v", c.name, got.Next)
		}
		if got.Next != nil && (got.Next.From != c.level || got.Next.To != c.level+1 || got.Next.Gain == "") {
			t.Errorf("%s: propuesta %d→%d sin qué se gana: %+v", c.name, got.Next.From, got.Next.To, got.Next)
		}
	}

	// Without a readable origin the default branch is unknown: at least 1.
	root := levelRepo(t, map[string]string{".github/workflows/ci.yml": prWorkflow})
	gitIn(t, root, "config", "--unset", "url."+filepath.ToSlash(root)+".insteadOf")
	gitIn(t, root, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "no-hay-repo"))
	got := DetectLevels(ctx, root, LevelReaders{Rules: guarded, Checks: noChecks})
	if got.Level != 1 || !got.AtLeast || statuses(got) != "met unchecked missing" || !strings.Contains(got.Cause, "rama por defecto") {
		t.Errorf("sin remoto: %+v", got)
	}
	// Without a rules reader nothing is guessed either.
	got = DetectLevels(ctx, levelRepo(t, map[string]string{".github/workflows/ci.yml": prWorkflow}), LevelReaders{})
	if got.Level != 1 || !got.AtLeast {
		t.Errorf("sin lector de reglas: %+v", got)
	}
}

// Each proposal is valid for its destination: the workflow puts the project
// on level 1, and the environments file passes the TASK-001 validation.
func TestLevelProposalsFitTheProject(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		manifest string
		want     []string
	}{
		{"go.mod", []string{"actions/setup-go@v5", "go-version-file: go.mod", "run: go test ./..."}},
		{"package.json", []string{"actions/setup-node@v4", "run: npm install", "run: npm test"}},
		{"pyproject.toml", []string{"actions/setup-python@v5", "run: python -m pip install . pytest", "run: python -m pytest"}},
		{"", []string{"# Agregá acá el comando que corre las pruebas"}},
	} {
		files := map[string]string{}
		if c.manifest != "" {
			files[c.manifest] = "{}\n"
		}
		got := DetectLevels(ctx, levelRepo(t, files), LevelReaders{Rules: unguarded, Checks: noChecks})
		if got.Next == nil || len(got.Next.Files) != 1 || got.Next.Files[0].Path != ".github/workflows/ci.yml" {
			t.Fatalf("%s: propuesta = %+v", c.manifest, got.Next)
		}
		body := got.Next.Files[0].Content
		for _, w := range c.want {
			if !strings.Contains(body, w) {
				t.Errorf("%s: el workflow no tiene %q:\n%s", c.manifest, w, body)
			}
		}
		applied := levelRepo(t, map[string]string{got.Next.Files[0].Path: body})
		if l := DetectLevels(ctx, applied, LevelReaders{Rules: unguarded, Checks: noChecks}); l.Level != 1 {
			t.Errorf("%s: con el workflow propuesto el nivel es %d", c.manifest, l.Level)
		}
	}

	// 1 → 2: the ruleset requires the checks that passed on the newest PR.
	root := levelRepo(t, map[string]string{".github/workflows/ci.yml": prWorkflow})
	got := DetectLevels(ctx, root, LevelReaders{Rules: unguarded, Checks: func(context.Context) ([]string, string) {
		return []string{"app", "go"}, ""
	}})
	contexts, target := rulesetOf(t, got.Next)
	if !reflect.DeepEqual(contexts, []string{"app", "go"}) || target != "~DEFAULT_BRANCH" {
		t.Errorf("ruleset = %v sobre %q", contexts, target)
	}
	if got.Next.Command != "gh api --method POST repos/acme/demo/rulesets --input ruleset.json" {
		t.Errorf("comando = %q", got.Next.Command)
	}

	// Without such a PR, the jobs of the workflow, with a warning.
	root = levelRepo(t, map[string]string{".github/workflows/ci.yml": "on: pull_request\njobs:\n  test:\n    runs-on: ubuntu-latest\n" +
		"  lint:\n    name: Lint\n    runs-on: ubuntu-latest\n  build:\n    name: build ${{ matrix.os }}\n    strategy:\n      matrix:\n        os: [a, b]\n"})
	got = DetectLevels(ctx, root, LevelReaders{Rules: unguarded, Checks: noChecks})
	if contexts, _ := rulesetOf(t, got.Next); !reflect.DeepEqual(contexts, []string{"Lint", "test"}) {
		t.Errorf("checks desde los jobs = %v", contexts)
	}
	if notes := strings.Join(got.Next.Notes, " "); !strings.Contains(notes, "build") || !strings.Contains(notes, "comprobá") {
		t.Errorf("avisos = %q", notes)
	}

	// 2 → 3: known branches in promotion order; production is a deployment.
	root = levelRepo(t, map[string]string{".github/workflows/ci.yml": prWorkflow}, "develop", "release", "feature/x")
	production := func(_ context.Context, branch, environment string) StageRules {
		if environment == "production" {
			return StageRules{}
		}
		return guarded(context.Background(), branch, environment)
	}
	got = DetectLevels(ctx, root, LevelReaders{Rules: production, Checks: noChecks})
	if env := proposedEnvironments(t, got.Next); stageList(env) != "dev=develop staging=release prod=production" {
		t.Errorf("etapas = %s", stageList(env))
	}
	got = DetectLevels(ctx, root, LevelReaders{Rules: func(_ context.Context, b, e string) StageRules {
		if e != "" {
			return StageRules{EnvironmentMissing: true, Unread: []string{"no existe"}}
		}
		return guarded(context.Background(), b, e)
	}, Checks: noChecks})
	if env := proposedEnvironments(t, got.Next); stageList(env) != "dev=develop staging=release prod=main" {
		t.Errorf("sin production: %s", stageList(env))
	}
	// With fewer than two stages found, a valid example that says what is missing.
	got = DetectLevels(ctx, levelRepo(t, map[string]string{".github/workflows/ci.yml": prWorkflow}), LevelReaders{Rules: guarded, Checks: noChecks})
	if env := proposedEnvironments(t, got.Next); stageList(env) != "dev=develop prod=main" || !strings.Contains(strings.Join(got.Next.Notes, " "), "develop") {
		t.Errorf("ejemplo: %s / %v", stageList(env), got.Next.Notes)
	}
}

// Names from GitHub and from the clone reach the proposals only through
// JSON encoding or after validation; nothing is interpolated as is.
func TestLevelProposalsNeverInterpolateUntrustedNames(t *testing.T) {
	ctx := context.Background()
	hostile := []string{"a\"b", "c\\d", "e\nf", "$(rm -rf ~)", "`x`; y"}
	root := levelRepo(t, map[string]string{".github/workflows/ci.yml": prWorkflow}, "develop")
	gitIn(t, root, "checkout", "--quiet", "-b", "x;y")
	got := DetectLevels(ctx, root, LevelReaders{Rules: unguarded, Checks: func(context.Context) ([]string, string) { return hostile, "" }})
	contexts, _ := rulesetOf(t, got.Next)
	want := append([]string(nil), hostile...)
	if !reflect.DeepEqual(contexts, sortedCopy(want)) {
		t.Errorf("checks = %q", contexts)
	}
	if strings.Contains(got.Next.Command, "$(") || strings.Contains(got.Next.Command, "x;y") {
		t.Errorf("comando = %q", got.Next.Command)
	}

	// A default branch that is not a plain ref name never reaches the file.
	got = DetectLevels(ctx, root, LevelReaders{Rules: noProduction, Checks: noChecks})
	env := proposedEnvironments(t, got.Next)
	if strings.Contains(got.Next.Files[0].Content, "x;y") || stageList(env) != "dev=develop prod=main" {
		t.Errorf("rama por defecto inválida: %s\n%s", stageList(env), got.Next.Files[0].Content)
	}

	// An origin that is not a plain owner/repo keeps the placeholders.
	for _, badOrigin := range []string{"https://github.com/acme/de$mo.git", "https://github.com/../users", "https://github.com/acme/.."} {
		gitIn(t, root, "remote", "set-url", "origin", badOrigin)
		got = DetectLevels(ctx, root, LevelReaders{Rules: unguarded, Checks: noChecks})
		if got.Next.Command != "gh api --method POST repos/<owner>/<repo>/rulesets --input ruleset.json" {
			t.Errorf("%s: comando = %q", badOrigin, got.Next.Command)
		}
	}

	// Default branch names with ".." or trailing "/" pass branchValue regexp
	// alone, so environmentsProposal must reject them too.
	root2 := levelRepo(t, map[string]string{".github/workflows/ci.yml": prWorkflow}, "develop")
	for _, badBranch := range []string{"a..b", "main/"} {
		p := environmentsProposal(ctx, root2, LevelReaders{Rules: noProduction}, badBranch)
		env := proposedEnvironments(t, p)
		if strings.Contains(p.Files[0].Content, badBranch) || stageList(env) != "dev=develop prod=main" {
			t.Errorf("%s: rama inválida alcanzó la propuesta: %s\n%s", badBranch, stageList(env), p.Files[0].Content)
		}
	}
}

// The ruleset checks are the passing checks of the newest merged PR that
// has any, read in one call over the newest merged PRs.
func TestRecentChecksUseTheNewestMergedPR(t *testing.T) {
	prs := []GitHubPR{
		{Number: 1, State: "MERGED", MergedAt: "2026-12-01T10:00:00Z"},
		{Number: 2, State: "OPEN"},
		{Number: 3, State: "MERGED", MergedAt: "2026-12-03T10:00:00Z"},
		{Number: 4, State: "MERGED", MergedAt: "2026-12-02T10:00:00Z"},
	}
	var asked [][]int
	read := func(_ context.Context, numbers []int) map[int]PRChecks {
		asked = append(asked, numbers)
		return map[int]PRChecks{
			3: {},
			4: {Checks: []CheckResult{{"go", "SUCCESS"}, {"go", "SUCCESS"}, {"app", "SUCCESS"}, {"size", "SKIPPED"}, {"lint", "FAILURE"}}},
			1: {Checks: []CheckResult{{"viejo", "SUCCESS"}}},
		}
	}
	names, cause := RecentChecks(context.Background(), prs, read)
	if !reflect.DeepEqual(names, []string{"app", "go"}) || cause != "" {
		t.Errorf("checks = %v (%q)", names, cause)
	}
	if !reflect.DeepEqual(asked, [][]int{{3, 4, 1}}) {
		t.Errorf("pedidos = %v", asked)
	}
	if names, cause := RecentChecks(context.Background(), prs[1:2], read); names != nil || cause == "" {
		t.Errorf("sin PRs mergeados: %v (%q)", names, cause)
	}
}

func rulesetOf(t *testing.T, p *Proposal) (contexts []string, target string) {
	t.Helper()
	if p == nil || p.From != 1 || len(p.Files) != 1 || p.Files[0].Path != "ruleset.json" {
		t.Fatalf("propuesta 1→2 = %+v", p)
	}
	var rs struct {
		Target     string `json:"target"`
		Conditions struct {
			RefName struct {
				Include []string `json:"include"`
			} `json:"ref_name"`
		} `json:"conditions"`
		Rules []struct {
			Type       string `json:"type"`
			Parameters struct {
				Checks []struct {
					Context string `json:"context"`
				} `json:"required_status_checks"`
			} `json:"parameters"`
		} `json:"rules"`
	}
	if err := json.Unmarshal([]byte(p.Files[0].Content), &rs); err != nil || rs.Target != "branch" || len(rs.Rules) != 1 || rs.Rules[0].Type != "required_status_checks" {
		t.Fatalf("ruleset inválido (%v):\n%s", err, p.Files[0].Content)
	}
	for _, c := range rs.Rules[0].Parameters.Checks {
		contexts = append(contexts, c.Context)
	}
	return contexts, strings.Join(rs.Conditions.RefName.Include, ",")
}

func proposedEnvironments(t *testing.T, p *Proposal) Environments {
	t.Helper()
	if p == nil || p.From != 2 || len(p.Files) != 1 || p.Files[0].Path != environmentsFile {
		t.Fatalf("propuesta 2→3 = %+v", p)
	}
	dir := t.TempDir()
	full := filepath.Join(dir, filepath.FromSlash(environmentsFile))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(p.Files[0].Content), 0o644); err != nil {
		t.Fatal(err)
	}
	env, err := ReadEnvironments(dir)
	if err != nil || len(env.Problems) != 0 {
		t.Fatalf("el archivo propuesto no pasa la validación: %v %+v\n%s", err, env.Problems, p.Files[0].Content)
	}
	return env
}

func stageList(env Environments) string {
	var out []string
	for _, s := range env.Stages {
		out = append(out, s.Name+"="+s.Branch+s.Deployment)
	}
	return strings.Join(out, " ")
}

func sortedCopy(s []string) []string {
	out := slices.Clone(s)
	slices.Sort(out)
	return out
}

// v3.1 Corte 2 REQ-008: .github/workflows and manifests linked outside the
// project are ignored by DetectLevels without reading outside files.
func TestDetectLevelsIgnoresExternalLinks(t *testing.T) {
	root := levelRepo(t, map[string]string{})
	outside := t.TempDir()
	writeFile(t, outside, "ci.yml", prWorkflow)
	writeFile(t, outside, "go.mod", "module outside.invalid/x\n")
	if err := os.MkdirAll(filepath.Join(root, ".github"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !linkDir(t, outside, filepath.Join(root, ".github", "workflows")) {
		t.Skip("sin enlaces de carpeta en este sistema")
	}
	_ = os.Symlink(filepath.Join(outside, "go.mod"), filepath.Join(root, "go.mod"))
	got := DetectLevels(context.Background(), root, LevelReaders{Rules: unguarded, Checks: noChecks})
	if got.Level != 0 || got.Steps[0].Status != LevelUnchecked {
		t.Errorf("un enlace externo en .github/workflows debe rechazarse como unchecked, no met: %+v", got)
	}
	// Also verify a real .github/workflows folder with an externally linked workflow file is ignored.
	if err := os.Remove(filepath.Join(root, ".github", "workflows")); err == nil {
		if err := os.MkdirAll(filepath.Join(root, ".github", "workflows"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(outside, "ci.yml"), filepath.Join(root, ".github", "workflows", "ci.yml")); err == nil {
			got2 := DetectLevels(context.Background(), root, LevelReaders{Rules: unguarded, Checks: noChecks})
			if got2.Level != 0 || got2.Steps[0].Status != LevelMissing {
				t.Errorf("archivo de workflow enlazado afuera no debería contar: %+v", got2)
			}
		}
	}
}
