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
