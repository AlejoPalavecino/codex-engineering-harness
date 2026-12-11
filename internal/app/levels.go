package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Step status of a level: GitHub and the repository say it is met, not met,
// or it could not be checked.
const (
	LevelMet       = "met"
	LevelMissing   = "missing"
	LevelUnchecked = "unchecked"
)

// LevelStep is one step of the staircase (v3.1 Corte 2 REQ-006), reported
// on its own even when a step below it is missing.
type LevelStep struct {
	Level  int    `json:"level"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Cause  string `json:"cause,omitempty"`
}

// ProposalFile is a file the person or an agent may copy into place.
type ProposalFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Proposal is what to copy to go from one level to the next. The app never
// applies it: no file is written and no command is run.
type Proposal struct {
	From    int            `json:"from"`
	To      int            `json:"to"`
	Gain    string         `json:"gain"`
	Files   []ProposalFile `json:"files"`
	Command string         `json:"command,omitempty"`
	Notes   []string       `json:"notes,omitempty"`
}

// ProjectLevels is where a project stands. Level is the highest step with
// every step below it met (decision of 2026-12-08). AtLeast means the next
// step could not be checked; Cause says why. Next is nil on the last level.
type ProjectLevels struct {
	Level   int         `json:"level"`
	AtLeast bool        `json:"atLeast"`
	Cause   string      `json:"cause,omitempty"`
	Steps   []LevelStep `json:"steps"`
	Next    *Proposal   `json:"next,omitempty"`
}

// LevelReaders read GitHub for the levels: GitHub.StageRules and, for
// Checks, RecentChecks over the project's PRs in the app; stubs in tests.
// Checks returns the names to require, or the cause there are none.
type LevelReaders struct {
	Rules  func(ctx context.Context, branch, environment string) StageRules
	Checks func(ctx context.Context) ([]string, string)
}

const (
	workflowsDir  = ".github/workflows"
	proposedCI    = workflowsDir + "/ci.yml"
	recentChecksN = 5
	placeholderGH = "repos/<owner>/<repo>/rulesets"
)

var (
	onKey      = regexp.MustCompile(`^(?:on|"on"|'on')\s*:(.*)$`)
	prEvent    = regexp.MustCompile(`(?:^|[^\w-])pull_request(?:[^\w-]|$)`)
	nestedPR   = regexp.MustCompile(`^(?:-\s*)?pull_request\s*(?::.*)?$`)
	childKey   = regexp.MustCompile(`^([A-Za-z0-9_-]+)\s*:$`)
	jobName    = regexp.MustCompile(`^name\s*:\s*(.+)$`)
	plainRepo  = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	stageOrder = []struct {
		name     string
		branches []string
	}{
		{"dev", []string{"develop", "dev", "development"}},
		{"qa", []string{"qa", "test", "testing"}},
		{"staging", []string{"staging", "release", "preprod"}},
	}
)

// DetectLevels places the project at root on the staircase and proposes
// the next step. It reads files under root, origin with ls-remote and
// GitHub through r; it writes nothing.
func DetectLevels(ctx context.Context, root string, r LevelReaders) ProjectLevels {
	ci, ciCause, workflows := detectCI(root)
	steps := []LevelStep{
		{Level: 1, Title: "CI en PRs", Status: ci, Cause: ciCause},
		{Level: 2, Title: "Rama principal protegida"},
		{Level: 3, Title: "Entornos"},
	}

	def, defErr := defaultBranch(ctx, root)
	switch {
	case defErr != nil:
		steps[1].Status, steps[1].Cause = LevelUnchecked, "no se pudo leer la rama por defecto del remoto origin"
	case r.Rules == nil:
		steps[1].Status, steps[1].Cause = LevelUnchecked, "no se pudieron consultar las reglas en GitHub"
	default:
		rules := r.Rules(ctx, def, "")
		requiresCI := slices.ContainsFunc(rules.Requires, func(s string) bool { return strings.HasPrefix(s, "check «") })
		switch {
		case requiresCI:
			steps[1].Status = LevelMet
		case len(rules.Unread) > 0:
			steps[1].Status, steps[1].Cause = LevelUnchecked, strings.Join(rules.Unread, "; ")
		default:
			steps[1].Status = LevelMissing
		}
	}

	env, err := ReadEnvironments(root)
	switch {
	case err != nil:
		steps[2].Status, steps[2].Cause = LevelUnchecked, err.Error()
	case env.Found && len(env.Problems) == 0:
		steps[2].Status = LevelMet
	default:
		steps[2].Status = LevelMissing
	}

	out := ProjectLevels{Steps: steps, Level: 3}
	for _, s := range steps {
		if s.Status != LevelMet {
			out.Level = s.Level - 1
			out.AtLeast, out.Cause = s.Status == LevelUnchecked, s.Cause
			break
		}
	}
	switch out.Level {
	case 0:
		out.Next = workflowProposal(root)
	case 1:
		out.Next = rulesetProposal(ctx, root, r, workflows)
	case 2:
		out.Next = environmentsProposal(ctx, root, r, def)
	}
	return out
}

// detectCI reports whether a workflow runs on pull_request, and returns the
// text of those that do.
func detectCI(root string) (status, cause string, workflows []string) {
	dir, err := resolveFileInside(root, workflowsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return LevelMissing, "", nil
	}
	var entries []os.DirEntry
	if err == nil {
		entries, err = os.ReadDir(dir)
	}
	if err != nil {
		return LevelUnchecked, "no se pudo leer " + workflowsDir, nil
	}
	for _, e := range entries {
		if ext := path.Ext(e.Name()); e.IsDir() || (ext != ".yml" && ext != ".yaml") {
			continue
		}
		full, err := resolveFileInside(root, workflowsDir+"/"+e.Name())
		if err != nil {
			continue
		}
		data, err := readBounded(full, maxEnvironmentsBytes)
		if err == nil && runsOnPullRequest(string(data)) {
			workflows = append(workflows, string(data))
		}
	}
	if len(workflows) == 0 {
		return LevelMissing, "", nil
	}
	return LevelMet, "", workflows
}

func lines(text string) []string {
	return strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
}

// block returns the indented lines that follow a top-level key, skipping
// blank lines and comments.
func block(ls []string) []string {
	var out []string
	for _, l := range ls {
		if t := strings.TrimSpace(l); t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if l[0] != ' ' && l[0] != '\t' {
			break
		}
		out = append(out, l)
	}
	return out
}

// split returns the indentation of a line and its text without comment.
func split(l string) (lead, text string) {
	t := strings.TrimLeft(l, " \t")
	return l[:len(l)-len(t)], uncomment(t)
}

func uncomment(s string) string {
	if i := strings.Index(s, " #"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// runsOnPullRequest reads the top-level on: key of a workflow, inline or as
// a block, without a YAML parser. pull_request_target does not count.
func runsOnPullRequest(text string) bool {
	ls := lines(text)
	for i, l := range ls {
		m := onKey.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if rest := uncomment(m[1]); rest != "" && !strings.HasPrefix(rest, "#") {
			return prEvent.MatchString(rest)
		}
		first := ""
		for _, n := range block(ls[i+1:]) {
			lead, t := split(n)
			if first == "" {
				first = lead
			}
			if lead == first && nestedPR.MatchString(t) {
				return true
			}
		}
		return false
	}
	return false
}

// workflowJobs lists the check names of the jobs of a workflow: its literal
// name or its id. Jobs with a matrix or an expression in the name produce
// names that cannot be known here, so they are skipped and named.
func workflowJobs(text string) (names, skipped []string) {
	ls := lines(text)
	start := slices.IndexFunc(ls, func(l string) bool { return uncomment(l) == "jobs:" })
	if start < 0 {
		return nil, nil
	}
	first := ""
	id, name, matrix := "", "", false
	flush := func() {
		switch {
		case id == "":
		case matrix || strings.Contains(name, "${{"):
			skipped = append(skipped, id)
		default:
			names = append(names, strings.Trim(strings.TrimSpace(cmpOr(name, id)), `"'`))
		}
	}
	jobIndent := ""
	for _, l := range block(ls[start+1:]) {
		lead, t := split(l)
		if first == "" {
			first = lead
		}
		if lead == first {
			flush()
			id, name, matrix, jobIndent = "", "", false, ""
			if m := childKey.FindStringSubmatch(t); m != nil {
				id = m[1]
			}
			continue
		}
		if jobIndent == "" {
			jobIndent = lead
		}
		if m := jobName.FindStringSubmatch(t); m != nil && lead == jobIndent && name == "" {
			name = m[1]
		}
		if t == "matrix:" {
			matrix = true
		}
	}
	flush()
	return names, skipped
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// defaultBranch asks origin which branch its HEAD points at, without
// fetching.
func defaultBranch(ctx context.Context, root string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := gitCommand(ctx, root, "ls-remote", "--symref", "origin", "HEAD")
	cmd.Env = append(os.Environ(), remoteEnv...)
	hideConsole(cmd)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	for _, l := range lines(string(out)) {
		if ref, ok := strings.CutPrefix(l, "ref: refs/heads/"); ok {
			if b, _, ok := strings.Cut(ref, "\tHEAD"); ok {
				return b, nil
			}
		}
	}
	return "", errors.New("origin no informa su rama por defecto")
}

func exists(root, rel string) bool {
	_, err := resolveFileInside(root, rel)
	return err == nil
}

// workflowProposal is a minimal CI workflow with the test command of the
// manifests found at root, or a commented placeholder.
func workflowProposal(root string) *Proposal {
	var steps []string
	if exists(root, "go.mod") {
		steps = append(steps, "      - uses: actions/setup-go@v5\n        with:\n          go-version-file: go.mod\n      - run: go test ./...")
	}
	if exists(root, "package.json") {
		install := "npm install"
		if exists(root, "package-lock.json") {
			install = "npm ci"
		}
		steps = append(steps, "      - uses: actions/setup-node@v4\n        with:\n          node-version: lts/*\n      - run: "+install+"\n      - run: npm test")
	}
	if exists(root, "pyproject.toml") {
		steps = append(steps, "      - uses: actions/setup-python@v5\n        with:\n          python-version: \"3.x\"\n      - run: python -m pip install . pytest\n      - run: python -m pytest")
	}
	if len(steps) == 0 {
		steps = append(steps, "      # Agregá acá el comando que corre las pruebas, por ejemplo:\n      # - run: make test\n      - run: echo \"Sin comando de pruebas todavía\"")
	}
	body := "name: CI\non:\n  pull_request:\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@v4\n" +
		strings.Join(steps, "\n") + "\n"
	return &Proposal{From: 0, To: 1, Gain: "Cada PR corre las pruebas antes de mergear y el resultado se ve en GitHub.",
		Files: []ProposalFile{{Path: proposedCI, Content: body}}}
}

// rulesetProposal is a ruleset for the default branch requiring the checks
// that passed on the newest PR, or the jobs of the PR workflows, and the gh
// command that creates it. Names travel only inside the JSON.
func rulesetProposal(ctx context.Context, root string, r LevelReaders, workflows []string) *Proposal {
	p := &Proposal{From: 1, To: 2, Gain: "GitHub no deja mergear en la rama por defecto si el CI falla."}
	var checks []string
	cause := "no se pudieron consultar los checks en GitHub"
	if r.Checks != nil {
		checks, cause = r.Checks(ctx)
	}
	if len(checks) == 0 {
		var skipped []string
		for _, w := range workflows {
			n, s := workflowJobs(w)
			checks, skipped = append(checks, n...), append(skipped, s...)
		}
		p.Notes = append(p.Notes, "Los checks salen de los jobs del workflow porque "+cause+
			": comprobá que coincidan con los nombres que muestra GitHub en un PR antes de crear el ruleset.")
		if len(skipped) > 0 {
			p.Notes = append(p.Notes, "Quedan afuera los jobs "+strings.Join(skipped, ", ")+
				": usan una matriz o una expresión en el nombre, así que su check se llama distinto en cada corrida.")
		}
	}
	slices.Sort(checks)
	checks = slices.Compact(checks)
	type check struct {
		Context string `json:"context"`
	}
	required := make([]check, 0, len(checks))
	for _, c := range checks {
		required = append(required, check{c})
	}
	ruleset := map[string]any{
		"name":        "CI requerido en la rama por defecto",
		"target":      "branch",
		"enforcement": "active",
		"conditions":  map[string]any{"ref_name": map[string]any{"include": []string{"~DEFAULT_BRANCH"}, "exclude": []string{}}},
		"rules": []any{map[string]any{"type": "required_status_checks", "parameters": map[string]any{
			"strict_required_status_checks_policy": false, "required_status_checks": required}}},
	}
	data, _ := json.MarshalIndent(ruleset, "", "  ")
	p.Files = []ProposalFile{{Path: "ruleset.json", Content: string(data) + "\n"}}

	endpoint := placeholderGH
	if remote, err := gitOutput(ctx, root, "", "config", "--get", "remote.origin.url"); err == nil {
		if repo := githubRepo(strings.TrimSpace(remote)); plainRepo.MatchString(repo) {
			endpoint = "repos/" + repo + "/rulesets"
		}
	}
	if endpoint == placeholderGH {
		p.Notes = append(p.Notes, "Reemplazá <owner>/<repo> por el repositorio de GitHub del proyecto.")
	}
	p.Command = "gh api --method POST " + endpoint + " --input ruleset.json"
	return p
}

// environmentsProposal builds an environments file from the branches with
// a known name, in promotion order, ending at the default branch or at the
// production Environment when it exists. Every value is checked against
// the same patterns as the file itself.
func environmentsProposal(ctx context.Context, root string, r LevelReaders, def string) *Proposal {
	p := &Proposal{From: 2, To: 3, Gain: "La app muestra en qué etapa está cada cambio y qué le falta para pasar a la siguiente."}
	type stage struct {
		Name       string `json:"name"`
		Branch     string `json:"branch,omitempty"`
		Deployment string `json:"deployment,omitempty"`
	}
	var stages []stage
	branches, _, _ := lsRemote(ctx, root)
	for _, s := range stageOrder {
		for _, b := range s.branches {
			if _, ok := branches[b]; ok && b != def {
				stages = append(stages, stage{Name: s.name, Branch: b})
				break
			}
		}
	}
	last := stage{Name: "prod"}
	if r.Rules != nil {
		if rules := r.Rules(ctx, "", "production"); !rules.EnvironmentMissing && len(rules.Unread) == 0 {
			last.Deployment = "production"
		}
	}
	if last.Deployment == "" && branchValue.MatchString(def) && !strings.Contains(def, "..") && !strings.HasSuffix(def, "/") {
		last.Branch = def
	}
	if last.Branch != "" || last.Deployment != "" {
		stages = append(stages, last)
	}
	if len(stages) < 2 {
		stages = []stage{{Name: "dev", Branch: "develop"}, {Name: "prod", Branch: "main"}}
		p.Notes = append(p.Notes, "No se encontraron dos etapas con ramas conocidas, así que este es un ejemplo con develop y main. "+
			"Creá esas ramas o cambiá los nombres por los de tu proyecto.")
	}
	data, _ := json.MarshalIndent(map[string]any{"version": 1, "stages": stages}, "", "  ")
	p.Files = []ProposalFile{{Path: environmentsFile, Content: string(data) + "\n"}}
	return p
}

// RecentChecks returns the names of the checks that passed on the newest
// merged PR that has any, reading the newest merged PRs in one call.
func RecentChecks(ctx context.Context, prs []GitHubPR, read func(context.Context, []int) map[int]PRChecks) ([]string, string) {
	var merged []GitHubPR
	for _, pr := range prs {
		if pr.State == "MERGED" {
			merged = append(merged, pr)
		}
	}
	if len(merged) == 0 || read == nil {
		return nil, "no hay PRs mergeados con checks"
	}
	slices.SortStableFunc(merged, func(a, b GitHubPR) int { return strings.Compare(b.MergedAt, a.MergedAt) })
	var numbers []int
	for _, pr := range merged[:min(len(merged), recentChecksN)] {
		numbers = append(numbers, pr.Number)
	}
	got := read(ctx, numbers)
	for _, n := range numbers {
		var names []string
		for _, c := range got[n].Checks {
			if c.State == "SUCCESS" {
				names = append(names, c.Name)
			}
		}
		if len(names) > 0 {
			slices.Sort(names)
			return slices.Compact(names), ""
		}
	}
	return nil, fmt.Sprintf("ninguno de los %d PRs mergeados más recientes tiene checks que hayan pasado", len(numbers))
}
