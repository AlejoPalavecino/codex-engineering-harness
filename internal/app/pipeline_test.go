package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// commitAt makes an empty commit at a fixed time on the current branch of
// repo and returns its hash.
func commitAt(t *testing.T, repo, msg string, unix int) string {
	t.Helper()
	cmd := exec.Command("git", "-c", "core.fsmonitor=false", "-c", "user.name=t", "-c", "user.email=t@example.invalid",
		"-C", repo, "commit", "--allow-empty", "--quiet", "-m", msg)
	date := fmt.Sprintf("%d +0000", unix)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v %s", err, out)
	}
	return strings.TrimSpace(gitIn(t, repo, "rev-parse", "HEAD"))
}

// stagedRepo builds a project whose origin is itself, with this history:
//
//	main:    c0 ─ a1                       (prod: PR #1)
//	release: c0 ─ a1 ─ a2 ─ r1             (preprod: #1, #2 and r1, the cherry-pick of a4 by PR #5)
//	develop: c0 ─ a1 ─ a2 ─ a3 ─ a4        (dev: #1…#4)
//
// It returns the repo and the merge commit of each PR by number.
func stagedRepo(t *testing.T) (string, map[int]string) {
	t.Helper()
	repo := newGitRepo(t)
	gitIn(t, repo, "checkout", "--quiet", "-b", "main")
	commitAt(t, repo, "c0", 1_700_000_000)
	pr := map[int]string{}
	pr[1] = commitAt(t, repo, "a1", 1_700_000_100)
	gitIn(t, repo, "checkout", "--quiet", "-b", "develop")
	pr[2] = commitAt(t, repo, "a2", 1_700_000_200)
	gitIn(t, repo, "branch", "release")
	pr[3] = commitAt(t, repo, "a3", 1_700_000_300)
	pr[4] = commitAt(t, repo, "a4", 1_700_000_400)
	gitIn(t, repo, "checkout", "--quiet", "release")
	pr[5] = commitAt(t, repo, "r1 (cherry-pick de a4)", 1_700_000_500)
	gitIn(t, repo, "checkout", "--quiet", "develop")
	gitIn(t, repo, "remote", "add", "origin", repo)
	return repo, pr
}

func stages(defs ...Stage) Environments {
	return Environments{Path: environmentsFile, Found: true, Stages: defs, Problems: []TraceProblem{}}
}

var branchStages = stages(
	Stage{Name: "dev", Signal: "branch", Branch: "develop"},
	Stage{Name: "preprod", Signal: "branch", Branch: "release"},
	Stage{Name: "prod", Signal: "branch", Branch: "main"},
)

func mergedPR(n int, commit, base, body string) GitHubPR {
	return GitHubPR{Number: n, Title: fmt.Sprintf("PR %d", n), State: "MERGED", URL: fmt.Sprintf("https://github.com/acme/demo/pull/%d", n),
		MergedAt: "2026-12-01T10:00:00Z", MergeCommit: commit, BaseRef: base, Body: body}
}

// marks renders a PR's stage marks as "dev=present preprod=absent …".
func marks(p PipelinePR) string {
	var out []string
	for _, m := range p.Stages {
		out = append(out, m.Stage+"="+m.Status)
	}
	return strings.Join(out, " ")
}

func noDeployments(context.Context, []string) map[string]DeploymentHead { return nil }

// v3.1 Corte 2 REQ-002: each merged PR is in every stage whose commit has
// its merge commit as an ancestor; its current stage is the most advanced.
// Squash and rebase merges are just a different merge commit.
func TestBuildPipelinePlacesPRsByAncestry(t *testing.T) {
	repo, c := stagedRepo(t)
	prs := []GitHubPR{
		mergedPR(1, c[1], "develop", ""), mergedPR(2, c[2], "develop", ""), mergedPR(3, c[3], "develop", ""),
		{Number: 9, Title: "Abierto", State: "OPEN", BaseRef: "develop"},
	}
	p := BuildPipeline(context.Background(), repo, branchStages, prs, noDeployments)
	if len(p.Problems) != 0 {
		t.Fatalf("problemas: %s", fmtProblems(p.Problems))
	}
	wantHeads := []StageHead{
		{Name: "dev", Signal: "branch", Ref: "develop", Commit: c[4], Checked: true},
		{Name: "preprod", Signal: "branch", Ref: "release", Commit: c[5], Checked: true},
		{Name: "prod", Signal: "branch", Ref: "main", Commit: c[1], Checked: true},
	}
	if !reflect.DeepEqual(p.Stages, wantHeads) {
		t.Fatalf("etapas:\n got %+v\nwant %+v", p.Stages, wantHeads)
	}
	want := map[int]string{
		1: "prod|dev=present preprod=present prod=present",
		2: "preprod|dev=present preprod=present prod=absent",
		3: "dev|dev=present preprod=absent prod=absent",
	}
	if len(p.PullRequests) != len(want) {
		t.Fatalf("PRs = %+v (los abiertos quedan afuera)", p.PullRequests)
	}
	for _, pr := range p.PullRequests {
		if got := pr.Current + "|" + marks(pr); got != want[pr.Number] {
			t.Errorf("#%d: %s, quiero %s", pr.Number, got, want[pr.Number])
		}
	}
}

// v3.1 Corte 2 REQ-002 (E5): a cherry-picked promotion is recognised by the
// «Promoción: #N» or «Back-merge: #N» line of the PR that carried it, also
// through a chain of such PRs; a story is in the stage all its PRs reached.
func TestBuildPipelineRecognisesNamedPromotions(t *testing.T) {
	repo, c := stagedRepo(t)
	prs := []GitHubPR{
		mergedPR(1, c[1], "develop", ""), mergedPR(2, c[2], "develop", ""), mergedPR(3, c[3], "develop", ""),
		mergedPR(4, c[4], "develop", ""),
		mergedPR(5, c[5], "release", "## Trazabilidad\r\n\r\nTareas: x#TASK-001\r\n- **Promoción:** #4\r\n"),
		mergedPR(6, c[3], "develop", "## Otra\n\nBack-merge: #3\n\n## Trazabilidad\n\n<!-- Back-merge: #2 -->\nBack-merge: #404\n"),
	}
	p := BuildPipeline(context.Background(), repo, branchStages, prs, noDeployments)
	got := map[int]string{}
	for _, pr := range p.PullRequests {
		got[pr.Number] = pr.Current
	}
	// #4 reached preprod through #5; #6 names #3 outside its section and #2
	// only inside a comment, so neither counts; #404 does not exist.
	want := map[int]string{1: "prod", 2: "preprod", 3: "dev", 4: "preprod", 5: "preprod", 6: "dev"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("etapas = %v, quiero %v", got, want)
	}
	if want := []string{"Back-merge: #404"}; !reflect.DeepEqual(p.PullRequests[5].Named, want) {
		t.Errorf("líneas de #6 = %q (solo cuenta la de la sección, sin comentarios)", p.PullRequests[5].Named)
	}

	for _, c := range []struct {
		prs  []int
		want string
	}{{[]int{1, 2}, "preprod"}, {[]int{1, 4}, "preprod"}, {[]int{1, 2, 3}, "dev"}, {[]int{1}, "prod"}, {nil, ""}, {[]int{77}, ""}} {
		if got := p.StageOfAll(c.prs); got != c.want {
			t.Errorf("StageOfAll(%v) = %q, quiero %q", c.prs, got, c.want)
		}
	}
}

// v3.1 Corte 2 REQ-002: a tag stage is the newest matching tag by commit
// date; a deployment stage is the commit of its last successful deployment.
func TestBuildPipelineResolvesTagAndDeploymentStages(t *testing.T) {
	repo, c := stagedRepo(t)
	gitIn(t, repo, "tag", "v1.0", c[2]) // newer commit
	// Annotated tags need a tagger: CI machines have no git identity.
	gitIn(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "tag", "-a", "v0.9", "-m", "anotado", c[1]) // older, annotated
	gitIn(t, repo, "tag", "otra", c[4])
	env := stages(
		Stage{Name: "dev", Signal: "branch", Branch: "develop"},
		Stage{Name: "staging", Signal: "deployment", Deployment: "staging", Branch: "develop"},
		Stage{Name: "prod", Signal: "tag", Tag: "v*"},
	)
	var asked []string
	deploy := func(_ context.Context, envs []string) map[string]DeploymentHead {
		asked = envs
		return map[string]DeploymentHead{"staging": {Commit: c[3]}}
	}
	p := BuildPipeline(context.Background(), repo, env, []GitHubPR{mergedPR(2, c[2], "develop", ""), mergedPR(4, c[4], "develop", "")}, deploy)
	if !reflect.DeepEqual(asked, []string{"staging"}) {
		t.Fatalf("deployments pedidos = %v", asked)
	}
	heads := map[string]string{}
	for _, h := range p.Stages {
		heads[h.Name] = h.Ref + "@" + h.Commit
	}
	want := map[string]string{"dev": "develop@" + c[4], "staging": "staging@" + c[3], "prod": "v1.0@" + c[2]}
	if !reflect.DeepEqual(heads, want) {
		t.Fatalf("etapas = %v, quiero %v", heads, want)
	}
	if got := p.PullRequests[0].Current + " " + p.PullRequests[1].Current; got != "prod dev" {
		t.Fatalf("etapas actuales = %q", got)
	}
}

// v3.1 Corte 2 REQ-002: when the commit of a stage is not in the local clone
// (or the clone is shallow, or the remote cannot be read), the stage is
// unchecked with the fix; no PR is said to be in it or not.
func TestBuildPipelineNeverGuessesUncheckedStages(t *testing.T) {
	repo, c := stagedRepo(t)
	// origin has a release commit this clone never fetched.
	remote := t.TempDir()
	gitIn(t, remote, "clone", "--quiet", repo, ".")
	gitIn(t, remote, "checkout", "--quiet", "release")
	commitAt(t, remote, "sin traer", 1_700_000_900)
	gitIn(t, repo, "remote", "set-url", "origin", remote)
	env := stages(
		Stage{Name: "dev", Signal: "branch", Branch: "develop"},
		Stage{Name: "preprod", Signal: "branch", Branch: "release"},
		Stage{Name: "qa", Signal: "branch", Branch: "no-existe"},
		Stage{Name: "prod", Signal: "deployment", Deployment: "production"},
	)
	deploy := func(context.Context, []string) map[string]DeploymentHead {
		return map[string]DeploymentHead{"production": {Cause: "ningún deployment exitoso en production"}}
	}
	p := BuildPipeline(context.Background(), repo, env, []GitHubPR{mergedPR(1, c[1], "develop", "")}, deploy)
	byName := map[string]StageHead{}
	for _, h := range p.Stages {
		byName[h.Name] = h
	}
	if h := byName["preprod"]; h.Checked || !strings.Contains(h.Cause, "no está en este clon") || !strings.Contains(h.Hint, "git fetch") {
		t.Errorf("preprod = %+v", h)
	}
	if h := byName["qa"]; h.Checked || !strings.Contains(h.Cause, "no-existe") {
		t.Errorf("qa = %+v", h)
	}
	if h := byName["prod"]; h.Checked || h.Cause != "ningún deployment exitoso en production" {
		t.Errorf("prod = %+v", h)
	}
	if got := marks(p.PullRequests[0]); got != "dev=present preprod=unchecked qa=unchecked prod=unchecked" {
		t.Errorf("marcas = %s", got)
	}

	// A remote that cannot be read leaves every stage unchecked.
	gitIn(t, repo, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "no-hay-repo"))
	p = BuildPipeline(context.Background(), repo, branchStages, []GitHubPR{mergedPR(1, c[1], "develop", "")}, noDeployments)
	for _, h := range p.Stages {
		if h.Checked || !strings.Contains(h.Cause, "remoto origin") {
			t.Errorf("sin remoto: %+v", h)
		}
	}
	if got := marks(p.PullRequests[0]); got != "dev=unchecked preprod=unchecked prod=unchecked" || p.PullRequests[0].Current != "" {
		t.Errorf("sin remoto: %s / %q", got, p.PullRequests[0].Current)
	}

	// A shallow clone cannot prove that a commit is missing.
	shallow := t.TempDir()
	gitIn(t, shallow, "clone", "--quiet", "--depth", "1", "--no-single-branch", "file://"+filepath.ToSlash(repo), ".")
	p = BuildPipeline(context.Background(), shallow, branchStages, []GitHubPR{mergedPR(1, c[1], "develop", "")}, noDeployments)
	for _, h := range p.Stages {
		if h.Checked || !strings.Contains(h.Hint, "--unshallow") {
			t.Errorf("clon superficial: %+v", h)
		}
	}
}

// v3.1 Corte 2 §3: with 200 PRs and 3 stages over a 5000-commit history,
// placing the PRs takes under 2 s, not counting gh or ls-remote. The
// history is generated with git fast-import. The time is always logged;
// the threshold is asserted only with CHULI_PERF=1, since shared CI
// machines make timings noisy.
func TestBuildPipelinePerformance(t *testing.T) {
	const commits, every = 5000, 25
	repo := newGitRepo(t)
	var in strings.Builder
	for i := 1; i <= commits; i++ {
		fmt.Fprintf(&in, "commit refs/heads/develop\nmark :%d\ncommitter t <t@example.invalid> %d +0000\ndata 2\nc\n", i, 1_700_000_000+i)
		if i > 1 {
			fmt.Fprintf(&in, "from :%d\n", i-1)
		}
		in.WriteString("\n")
	}
	fmt.Fprintf(&in, "reset refs/heads/release\nfrom :%d\n\nreset refs/heads/main\nfrom :%d\n\n", 3500, 2000)
	cmd := exec.Command("git", "-C", repo, "fast-import", "--quiet")
	cmd.Stdin = strings.NewReader(in.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fast-import: %v %s", err, out)
	}
	gitIn(t, repo, "remote", "add", "origin", repo)
	shas := strings.Fields(gitIn(t, repo, "rev-list", "--reverse", "develop"))
	var prs []GitHubPR
	for i := every; i <= commits; i += every {
		prs = append(prs, mergedPR(i/every, shas[i-1], "develop", ""))
	}
	ctx := context.Background()
	start := time.Now()
	if _, _, err := lsRemote(ctx, repo); err != nil {
		t.Fatal(err)
	}
	remote := time.Since(start)
	start = time.Now()
	p := BuildPipeline(ctx, repo, branchStages, prs, noDeployments)
	total := time.Since(start)
	placing := total - remote
	t.Logf("%d PRs, %d etapas, %d commits: BuildPipeline %s, ls-remote %s, sin ls-remote %s", len(prs), len(p.Stages), commits, total, remote, placing)
	if got := p.StageOfAll([]int{1, 80}) + " " + p.PullRequests[100].Current + " " + p.PullRequests[199].Current; got != "prod preprod dev" {
		t.Fatalf("etapas = %q", got)
	}
	if os.Getenv("CHULI_PERF") == "1" && placing > 2*time.Second {
		t.Fatalf("ubicar los PRs tardó %s, el umbral es 2 s", placing)
	}
}

// v3.1 Corte 2 REQ-004: a hotfix that reached prod without passing through
// dev and preprod has a back-merge gap per missing stage, with a task to
// copy; the gap closes by ancestry or by «Back-merge: #N». Bad lines are
// problems of the PR.
func TestBuildPipelineTracksHotfixBackMerges(t *testing.T) {
	repo, c := stagedRepo(t)
	// h1 is a hotfix committed straight on main (prod).
	gitIn(t, repo, "checkout", "--quiet", "main")
	h1 := commitAt(t, repo, "h1 hotfix", 1_700_000_600)
	gitIn(t, repo, "checkout", "--quiet", "develop")
	hotfix := "## Trazabilidad\n\nHotfix: prod — Caída del login\n"
	prs := []GitHubPR{
		mergedPR(1, c[1], "develop", ""),
		mergedPR(20, h1, "main", hotfix),
	}
	prs[1].Title = "Arreglar login\ncon salto"
	p := BuildPipeline(context.Background(), repo, branchStages, prs, noDeployments)
	hf := p.PullRequests[1]
	if hf.Hotfix == nil || *hf.Hotfix != (HotfixLine{Stage: "prod", Reason: "Caída del login"}) || hf.Current != "prod" {
		t.Fatalf("hotfix = %+v, etapa %q", hf.Hotfix, hf.Current)
	}
	var gaps []string
	for _, g := range p.Gaps {
		gaps = append(gaps, fmt.Sprintf("%s #%d %s", g.Kind, g.PR, g.Stage))
	}
	if want := []string{"hotfix-sin-back-merge #20 dev", "hotfix-sin-back-merge #20 preprod"}; !reflect.DeepEqual(gaps, want) {
		t.Fatalf("huecos = %q, quiero %q", gaps, want)
	}
	task := p.Gaps[0].Task
	for _, part := range []string{"### TASK-XXX — Back-merge del hotfix #20 a dev", "- **State:** READY",
		"Arreglar login con salto", `"kind":"review"`, "- **Evidence:** none"} {
		if !strings.Contains(task, part) {
			t.Errorf("la tarea propuesta no tiene %q:\n%s", part, task)
		}
	}
	if strings.Count(task, "\n### ") != 0 || !strings.HasPrefix(task, "### TASK-XXX") {
		t.Errorf("el título del PR no puede abrir otra tarea:\n%s", task)
	}

	// Merging main into release closes the preprod gap by ancestry; a
	// cherry-pick onto develop named with Back-merge closes the dev one.
	gitIn(t, repo, "checkout", "--quiet", "release")
	gitIn(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "merge", "--quiet", "--no-edit", "main")
	gitIn(t, repo, "checkout", "--quiet", "develop")
	pick := commitAt(t, repo, "cherry-pick de h1", 1_700_000_700)
	prs = append(prs, mergedPR(21, pick, "develop", "## Trazabilidad\n\nBack-merge: #20\n"))
	p = BuildPipeline(context.Background(), repo, branchStages, prs, noDeployments)
	if len(p.Gaps) != 0 {
		t.Fatalf("huecos tras el back-merge: %+v", p.Gaps)
	}
	if got := marks(p.PullRequests[1]); got != "dev=present preprod=present prod=present" {
		t.Errorf("hotfix tras el back-merge: %s", got)
	}
}

// v3.1 Corte 2 REQ-004: a hotfix without a reason or with an unknown stage,
// and a Promoción or Back-merge naming a PR that was not read, are problems
// of the PR; an unchecked stage never becomes a gap.
func TestBuildPipelineReportsBadHotfixLines(t *testing.T) {
	repo, c := stagedRepo(t)
	prs := []GitHubPR{
		mergedPR(2, c[2], "develop", "## Trazabilidad\n\nHotfix: preprod\n"),
		mergedPR(3, c[3], "develop", "## Trazabilidad\n\nHotfix: staging — no existe\nBack-merge: #404\nPromoción: #2\n"),
	}
	p := BuildPipeline(context.Background(), repo, branchStages, prs, noDeployments)
	want := []TraceProblem{
		{Path: "https://github.com/acme/demo/pull/2", ID: "#2", Message: "Hotfix sin motivo: se espera «Hotfix: <etapa> — <motivo>»"},
		{Path: "https://github.com/acme/demo/pull/3", ID: "#3", Message: "Hotfix con una etapa que no existe: staging"},
		{Path: "https://github.com/acme/demo/pull/3", ID: "#3", Message: "Back-merge: #404 nombra un PR que no está entre los PRs leídos"},
	}
	if !reflect.DeepEqual(p.Problems, want) {
		t.Fatalf("problemas:\n got %s\nwant %s", fmtProblems(p.Problems), fmtProblems(want))
	}
	if p.PullRequests[0].Hotfix != nil || p.PullRequests[1].Hotfix != nil {
		t.Errorf("una línea Hotfix inválida no marca el PR: %+v", p.PullRequests)
	}

	// With dev unchecked, a prod hotfix has a gap only for preprod.
	gitIn(t, repo, "checkout", "--quiet", "main")
	h := commitAt(t, repo, "h", 1_700_000_800)
	gitIn(t, repo, "checkout", "--quiet", "develop")
	env := stages(
		Stage{Name: "dev", Signal: "branch", Branch: "no-existe"},
		Stage{Name: "preprod", Signal: "branch", Branch: "release"},
		Stage{Name: "prod", Signal: "branch", Branch: "main"},
	)
	p = BuildPipeline(context.Background(), repo, env, []GitHubPR{mergedPR(30, h, "main", "## Trazabilidad\n\nHotfix: prod — urgente\n")}, noDeployments)
	if len(p.Gaps) != 1 || p.Gaps[0].Stage != "preprod" {
		t.Fatalf("huecos = %+v (dev sin comprobar no es un hueco)", p.Gaps)
	}
}

// gateStages ends in a deployment stage deployed from main.
var gateStages = stages(
	Stage{Name: "dev", Signal: "branch", Branch: "develop"},
	Stage{Name: "preprod", Signal: "branch", Branch: "release"},
	Stage{Name: "prod", Signal: "deployment", Deployment: "production", Branch: "main"},
)

// placed is a pipeline whose PR i+1 is currently in currents[i].
func placed(env Environments, currents ...string) Pipeline {
	p := Pipeline{}
	for _, s := range env.Stages {
		p.Stages = append(p.Stages, StageHead{Name: s.Name, Signal: s.Signal, Checked: true})
	}
	for i, c := range currents {
		p.PullRequests = append(p.PullRequests, PipelinePR{Number: i + 1, Current: c})
	}
	return p
}

func gateOf(p PipelinePR, kind string) Gate {
	for _, g := range p.Gates {
		if g.Kind == kind {
			return g
		}
	}
	return Gate{}
}

func task(id, status string) TraceTask {
	return TraceTask{ID: "b#" + id, Evidence: TraceEvidence{Status: status}}
}

// v3.1 Corte 2 REQ-003: each PR lists its gates toward the next stage, CI and
// rules from GitHub and evidence from the board, with the states agreed on
// 2026-12-08. Rules are read once per stage.
func TestAddGatesReportsCIEvidenceAndRules(t *testing.T) {
	p := placed(gateStages, "dev", "preprod", "prod", "", "dev")
	var asked [][]int
	var rulesFor []string
	readers := GateReaders{
		Checks: func(_ context.Context, numbers []int) map[int]PRChecks {
			asked = append(asked, numbers)
			return map[int]PRChecks{
				1: {Checks: []CheckResult{{"go", "SUCCESS"}, {"go", "SUCCESS"}, {"size", "SKIPPED"}, {"lint", "NEUTRAL"}}},
				2: {Checks: []CheckResult{{"go", "FAILURE"}, {"app", "PENDING"}, {"lint", "CANCELLED"}}},
				4: {Checks: []CheckResult{{"go", "SUCCESS"}, {"app", "IN_PROGRESS"}}},
				5: {Checks: []CheckResult{{"go", "SUCCESS"}}},
			}
		},
		Rules: func(_ context.Context, branch, environment string) StageRules {
			rulesFor = append(rulesFor, branch+"|"+environment)
			if environment == "production" {
				return StageRules{}
			}
			return StageRules{Requires: []string{"check «go»", "1 revisión aprobada"}}
		},
	}
	linked := map[int][]TraceTask{
		1: {task("TASK-001", EvidenceCurrent), task("TASK-002", EvidenceCurrent)},
		2: {task("TASK-003", EvidenceNone), task("TASK-004", EvidenceStale), task("TASK-005", EvidenceUnchecked)},
		4: {task("TASK-006", EvidenceNone), task("TASK-007", EvidenceCurrent)},
		5: {task("TASK-008", EvidenceCurrent)},
	}
	AddGates(context.Background(), &p, gateStages, linked, readers)

	if !reflect.DeepEqual(asked, [][]int{{1, 2, 4, 5}}) {
		t.Errorf("checks pedidos = %v: solo los PRs con etapa siguiente, en una llamada", asked)
	}
	if !reflect.DeepEqual(rulesFor, []string{"release|", "main|production", "develop|"}) {
		t.Errorf("reglas pedidas = %v: una vez por etapa siguiente", rulesFor)
	}
	want := map[int][]Gate{
		1: {
			{Kind: GateCI, Source: "github", Status: GateMet},
			{Kind: GateEvidence, Source: "tablero", Status: GateMet},
			{Kind: GateRules, Source: "github", Status: GatePending, Details: []string{"check «go»", "1 revisión aprobada"},
				Cause: "GitHub lo va a exigir al promover a «preprod»"},
		},
		2: {
			{Kind: GateCI, Source: "github", Status: GateFailed, Details: []string{"falló: go", "falló: lint", "sin terminar: app"}},
			{Kind: GateEvidence, Source: "tablero", Status: GateFailed,
				Details: []string{"b#TASK-003: none", "b#TASK-004: stale", "b#TASK-005: unchecked"}},
			{Kind: GateRules, Source: "github", Status: GateMet},
		},
		4: {
			{Kind: GateCI, Source: "github", Status: GatePending, Details: []string{"sin terminar: app"}},
			{Kind: GateEvidence, Source: "tablero", Status: GatePending, Details: []string{"b#TASK-006: none"}},
			{Kind: GateRules, Source: "github", Status: GatePending, Details: []string{"check «go»", "1 revisión aprobada"},
				Cause: "GitHub lo va a exigir al promover a «dev»"},
		},
	}
	next := map[int]string{1: "preprod", 2: "prod", 3: "", 4: "dev", 5: "preprod"}
	for _, pr := range p.PullRequests {
		if pr.Next != next[pr.Number] {
			t.Errorf("#%d: siguiente = %q, se espera %q", pr.Number, pr.Next, next[pr.Number])
		}
		if w, ok := want[pr.Number]; ok && !reflect.DeepEqual(pr.Gates, w) {
			t.Errorf("#%d puertas:\n got  %+v\n want %+v", pr.Number, pr.Gates, w)
		}
	}
	if g := p.PullRequests[2].Gates; len(g) != 0 {
		t.Errorf("un PR en la última etapa no tiene puertas: %+v", g)
	}
}

// v3.1 Corte 2 REQ-003: a gate without data or permission is unchecked with
// its cause, never met.
func TestAddGatesNeverPassesWithoutData(t *testing.T) {
	currents := make([]string, 53)
	for i := range currents {
		currents[i] = "dev"
	}
	p := placed(gateStages, currents...)
	var asked []int
	readers := GateReaders{
		Checks: func(_ context.Context, numbers []int) map[int]PRChecks {
			asked = numbers
			return map[int]PRChecks{
				1: {},
				2: {Cause: "GitHub CLI no tiene una sesión iniciada."},
			}
		},
		Rules: func(context.Context, string, string) StageRules {
			return StageRules{Requires: []string{"check «go»"}, Unread: []string{"la protección clásica de «release» solo deja leer sus revisiones requeridas a un administrador"}}
		},
	}
	linked := map[int][]TraceTask{
		2: {task("TASK-001", EvidenceUnchecked), task("TASK-002", EvidenceNone), task("TASK-003", EvidenceCurrent)},
	}
	AddGates(context.Background(), &p, gateStages, linked, readers)
	if len(asked) != gateChecksLimit || asked[0] != 1 {
		t.Errorf("checks pedidos para %d PRs, se esperan los %d primeros", len(asked), gateChecksLimit)
	}
	unchecked := func(pr PipelinePR, kind, cause string) {
		t.Helper()
		if g := gateOf(pr, kind); g.Status != GateUnchecked || g.Cause != cause {
			t.Errorf("#%d %s = %+v, se espera sin comprobar por %q", pr.Number, kind, g, cause)
		}
	}
	prs := p.PullRequests
	unchecked(prs[0], GateCI, "el PR no tiene checks")
	unchecked(prs[1], GateCI, "GitHub CLI no tiene una sesión iniciada.")
	unchecked(prs[2], GateCI, "GitHub no devolvió los checks de este PR")
	unchecked(prs[52], GateCI, "se leen los checks de los 50 PRs más recientes que pueden avanzar")
	unchecked(prs[0], GateEvidence, "el PR no nombra tareas en su sección ## Trazabilidad")
	unchecked(prs[1], GateEvidence, "alguna tarea tiene la evidencia sin comprobar")
	unchecked(prs[0], GateRules, "la protección clásica de «release» solo deja leer sus revisiones requeridas a un administrador")
	if d := gateOf(prs[0], GateRules).Details; !reflect.DeepEqual(d, []string{"check «go»"}) {
		t.Errorf("lo que sí se leyó se muestra igual: %v", d)
	}

	// A tag stage has no branch or Environment to read rules from, and no
	// readers at all (gh missing) leaves GitHub gates unchecked.
	tagged := stages(Stage{Name: "dev", Signal: "branch", Branch: "develop"}, Stage{Name: "prod", Signal: "tag", Tag: "v*"})
	p = placed(tagged, "dev")
	AddGates(context.Background(), &p, tagged, nil, GateReaders{})
	unchecked(p.PullRequests[0], GateRules, "la etapa «prod» se sigue por tag: no hay rama ni Environment cuyas reglas leer")
	unchecked(p.PullRequests[0], GateCI, "GitHub no devolvió los checks de este PR")
}

// v3.1 Corte 2 REQ-005: every difference between the environments file and
// the remote is a problem or a warning with its cause and what to review.
// The file wins: declared stages stay in the pipeline as written.
func TestPipelineReportsDriftAndKeepsTheFile(t *testing.T) {
	repo, c := stagedRepo(t)
	gitIn(t, repo, "tag", "v1", c[1])
	env := stages(
		Stage{Name: "dev", Signal: "branch", Branch: "develop"},
		Stage{Name: "qa", Signal: "branch", Branch: "no-existe"},
		Stage{Name: "rc", Signal: "tag", Tag: "v*"},
		Stage{Name: "hot", Signal: "tag", Tag: "hotfix-*"},
		Stage{Name: "preprod", Signal: "branch", Branch: "release"},
		Stage{Name: "prod", Signal: "deployment", Deployment: "production", Branch: "main"},
		Stage{Name: "dr", Signal: "deployment", Deployment: "recuperación"},
	)
	p := BuildPipeline(context.Background(), repo, env, []GitHubPR{mergedPR(1, c[1], "develop", "")}, noDeployments)

	var names []string
	for _, h := range p.Stages {
		names = append(names, h.Name+"="+h.Ref)
	}
	if got := strings.Join(names, " "); got != "dev=develop qa=no-existe rc=v1 hot=hotfix-* preprod=release prod=production dr=recuperación" {
		t.Errorf("etapas = %s: el archivo manda y no se corrige", got)
	}
	if len(p.Problems) != 0 {
		t.Errorf("las diferencias no son problemas de PRs: %+v", p.Problems)
	}

	var reads []string
	rules := MemoRules(func(_ context.Context, branch, environment string) StageRules {
		reads = append(reads, branch+"|"+environment)
		switch branch + "|" + environment {
		case "develop|":
			return StageRules{Unguarded: true}
		case "no-existe|":
			return StageRules{BranchMissing: true, Unread: []string{"la rama «no-existe» no existe en GitHub"}}
		case "release|":
			// Nothing required is not the same as unprotected.
			return StageRules{}
		case "main|production":
			return StageRules{EnvironmentMissing: true, Unguarded: true, Unread: []string{"el Environment «production» no existe en GitHub"}}
		}
		// Unreadable rules are not a difference: nothing is guessed.
		return StageRules{Unread: []string{"sin permiso"}}
	})
	AddDrift(context.Background(), &p, env, rules)
	AddGates(context.Background(), &p, env, nil, GateReaders{Rules: rules})

	const file = "en " + environmentsFile
	want := []PipelineDrift{
		{Kind: DriftBranchUnguarded, Level: DriftWarning, Stage: "dev", Ref: "develop"},
		{Kind: DriftBranchMissing, Level: DriftProblem, Stage: "qa", Ref: "no-existe"},
		{Kind: DriftTagUnmatched, Level: DriftProblem, Stage: "hot", Ref: "hotfix-*"},
		{Kind: DriftEnvironmentMissing, Level: DriftProblem, Stage: "prod", Ref: "production"},
		{Kind: DriftBranchUnguarded, Level: DriftWarning, Stage: "prod", Ref: "main"},
	}
	if len(p.Drift) != len(want) {
		t.Fatalf("diferencias = %+v", p.Drift)
	}
	for i, w := range want {
		d := p.Drift[i]
		if d.Kind != w.Kind || d.Level != w.Level || d.Stage != w.Stage || d.Ref != w.Ref {
			t.Errorf("diferencia %d = %+v, se espera %+v", i, d, w)
		}
		if !strings.Contains(d.Cause, "«"+w.Ref+"»") || !strings.Contains(d.Cause, "«"+w.Stage+"»") || d.Hint == "" {
			t.Errorf("diferencia %d sin causa ni qué revisar: %+v", i, d)
		}
		if d.Level == DriftProblem && !strings.Contains(d.Hint, file) {
			t.Errorf("diferencia %d: el problema tiene que decir qué revisar %s: %q", i, file, d.Hint)
		}
	}
	if !reflect.DeepEqual(reads, []string{"develop|", "no-existe|", "release|", "main|production", "|recuperación"}) {
		t.Errorf("reglas leídas = %v: una vez por etapa, compartidas con las puertas", reads)
	}

	// An unreadable remote proves nothing missing.
	gitIn(t, repo, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "no-hay-repo"))
	p = BuildPipeline(context.Background(), repo, env, nil, noDeployments)
	if len(p.Drift) != 0 || len(p.Stages) != len(env.Stages) {
		t.Errorf("sin remoto: diferencias %+v, %d etapas", p.Drift, len(p.Stages))
	}
}

// v3.1 Corte 2 REQ-009: the .chuli/environments.json and PR directive
// examples in docs/TRACEABILITY.md validate cleanly in ReadEnvironments and
// BuildPipeline with no problems.
func TestEnvironmentsDocExamplesAreValid(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "TRACEABILITY.md"))
	if err != nil {
		t.Fatal(err)
	}
	examples := map[string]string{}
	for _, m := range docExample.FindAllStringSubmatch(string(data), -1) {
		examples[m[1]] = m[2]
	}
	for _, req := range []string{environmentsFile, "pr", "pr:hotfix", "pr:promocion", "pr:back-merge"} {
		if examples[req] == "" {
			t.Fatalf("falta ejemplo %q en docs/TRACEABILITY.md", req)
		}
	}

	repo, c := stagedRepo(t)
	writeFile(t, repo, environmentsFile, examples[environmentsFile]+"\n")
	env, err := ReadEnvironments(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !env.Found || len(env.Problems) != 0 || len(env.Stages) < 2 {
		t.Fatalf("entornos del ejemplo inválidos: %+v", env)
	}

	// #2 is the hotfix on main (prod), #3 promotes #1 to release, #4 back-merges #2 to develop.
	gitIn(t, repo, "checkout", "--quiet", "main")
	h := commitAt(t, repo, "hotfix doc", 1_700_000_600)
	gitIn(t, repo, "checkout", "--quiet", "release")
	gitIn(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "merge", "--quiet", "--no-edit", "main")
	gitIn(t, repo, "checkout", "--quiet", "develop")
	pick := commitAt(t, repo, "back-merge doc", 1_700_000_700)

	prs := []GitHubPR{
		mergedPR(1, c[3], "develop", examples["pr"]),
		mergedPR(2, h, "main", examples["pr:hotfix"]),
		mergedPR(3, c[5], "release", examples["pr:promocion"]),
		mergedPR(4, pick, "develop", examples["pr:back-merge"]),
	}
	deploy := func(_ context.Context, envs []string) map[string]DeploymentHead {
		out := map[string]DeploymentHead{}
		for _, e := range envs {
			if e == "production" {
				out[e] = DeploymentHead{Commit: h}
			}
		}
		return out
	}
	p := BuildPipeline(context.Background(), repo, env, prs, deploy)
	if len(p.Problems) != 0 {
		t.Fatalf("problemas en los ejemplos de entornos: %s", fmtProblems(p.Problems))
	}
	if len(p.Gaps) != 0 {
		t.Fatalf("el ejemplo pr:back-merge debería cerrar el hueco en dev: %+v", p.Gaps)
	}
	byPR := map[int]PipelinePR{}
	for _, pr := range p.PullRequests {
		byPR[pr.Number] = pr
	}
	if byPR[2].Hotfix == nil || byPR[2].Hotfix.Stage != "prod" {
		t.Errorf("pr:hotfix no marcó #2: %+v", byPR[2])
	}
	if !reflect.DeepEqual(byPR[3].Named, []string{"Promoción: #1"}) {
		t.Errorf("pr:promocion = %+v", byPR[3].Named)
	}
	if !reflect.DeepEqual(byPR[4].Named, []string{"Back-merge: #2"}) {
		t.Errorf("pr:back-merge = %+v", byPR[4].Named)
	}
}
