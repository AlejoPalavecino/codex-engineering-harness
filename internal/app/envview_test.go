package app

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// fakeEnvSource stands for GitHub in the Entornos tab tests and records
// every read.
type fakeEnvSource struct {
	prs    GitHubPRs
	checks map[int]PRChecks
	rules  func(branch, environment string) StageRules
	calls  []string
}

func (f *fakeEnvSource) AllPullRequests(context.Context, string) GitHubPRs {
	f.calls = append(f.calls, "prs")
	return f.prs
}

func (f *fakeEnvSource) DeploymentHeads(_ context.Context, _ string, envs []string) map[string]DeploymentHead {
	f.calls = append(f.calls, "deployments")
	return nil
}

func (f *fakeEnvSource) PRChecks(_ context.Context, _ string, numbers []int) map[int]PRChecks {
	f.calls = append(f.calls, "checks")
	return f.checks
}

func (f *fakeEnvSource) StageRules(_ context.Context, _ string, branch, environment string) StageRules {
	f.calls = append(f.calls, "rules "+branch+"|"+environment)
	if f.rules == nil {
		return StageRules{}
	}
	return f.rules(branch, environment)
}

const envFile3 = `{"version": 1, "stages": [
  {"name": "dev", "branch": "develop"},
  {"name": "preprod", "branch": "release"},
  {"name": "prod", "branch": "main"}]}`

// v3.1 Corte 2 REQ-007: the Entornos tab gets the pipeline with gates and
// drift in one call, plus the tasks each PR names. Rules are read once per
// stage for drift and gates together.
func TestEnvironmentsViewCombinesPipelineGatesAndDrift(t *testing.T) {
	repo, c := stagedRepo(t)
	writeFile(t, repo, environmentsFile, envFile3)
	writeFile(t, repo, "odd/tasks/legado.md", legacyBoard)
	src := &fakeEnvSource{
		prs: GitHubPRs{Repo: "acme/demo", Limit: prTraceLimit, PullRequests: []GitHubPR{
			mergedPR(1, c[1], "develop", ""),
			mergedPR(3, c[3], "develop", "## Trazabilidad\n\nTareas: legado#TASK-001\n"),
			{Number: 9, State: "OPEN", Title: "abierto"},
		}},
		checks: map[int]PRChecks{3: {Checks: []CheckResult{{"go", "SUCCESS"}}}},
		rules: func(branch, _ string) StageRules {
			if branch == "develop" {
				return StageRules{Unguarded: true}
			}
			return StageRules{Requires: []string{"check «go»"}}
		},
	}
	view, err := BuildEnvironmentsView(context.Background(), repo, src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !view.File.Found || view.Pipeline == nil || view.Problem != nil || view.Repo != "acme/demo" {
		t.Fatalf("vista = %+v", view)
	}
	p := *view.Pipeline
	byNumber := map[int]PipelinePR{}
	for _, pr := range p.PullRequests {
		byNumber[pr.Number] = pr
	}
	if pr := byNumber[1]; pr.Current != "prod" || len(pr.Gates) != 0 {
		t.Errorf("#1 = %+v", pr)
	}
	pr := byNumber[3]
	if pr.Current != "dev" || pr.Next != "preprod" {
		t.Errorf("#3 en %q hacia %q", pr.Current, pr.Next)
	}
	if g := gateOf(pr, GateEvidence); g.Status != GatePending || !reflect.DeepEqual(g.Details, []string{"legado#TASK-001: none"}) {
		t.Errorf("evidencia de #3 = %+v", g)
	}
	if g := gateOf(pr, GateCI); g.Status != GateMet {
		t.Errorf("CI de #3 = %+v", g)
	}
	if !reflect.DeepEqual(view.Linked, map[int][]string{3: {"legado#TASK-001"}}) {
		t.Errorf("tareas por PR = %v", view.Linked)
	}
	if len(view.Tasks) != 1 || view.Tasks[0].ID != "legado#TASK-001" || view.Tasks[0].Title != "Tarea vieja" {
		t.Errorf("tareas = %+v", view.Tasks)
	}
	if len(p.Drift) != 1 || p.Drift[0].Kind != DriftBranchUnguarded || p.Drift[0].Stage != "dev" {
		t.Errorf("diferencias = %+v", p.Drift)
	}
	rules := map[string]int{}
	for _, call := range src.calls {
		if strings.HasPrefix(call, "rules ") {
			rules[call]++
		}
	}
	for call, n := range rules {
		if n != 1 {
			t.Errorf("%s leído %d veces", call, n)
		}
	}
	if slices.Index(src.calls, "checks") < 0 {
		t.Errorf("no se leyeron los checks: %v", src.calls)
	}
}

// Without gh, a session or a remote, every stage is unchecked with the cause
// and fix of the GitHub tab (v3.0 REQ-008) and GitHub is not asked again.
// What ls-remote proves still shows.
func TestEnvironmentsViewWithoutGitHubLeavesStagesUnchecked(t *testing.T) {
	repo, _ := stagedRepo(t)
	writeFile(t, repo, environmentsFile, strings.Replace(envFile3, `"release"`, `"no-existe"`, 1))
	problem := &GitHubProblem{Kind: ProblemGhMissing, Message: "GitHub CLI (gh) no está instalado.", Hint: "Instalalo desde https://cli.github.com y volvé a intentar."}
	src := &fakeEnvSource{prs: GitHubPRs{Limit: prTraceLimit, PullRequests: []GitHubPR{}, Problem: problem}}
	view, err := BuildEnvironmentsView(context.Background(), repo, src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if view.Problem != problem || view.Pipeline == nil || len(view.Pipeline.PullRequests) != 0 {
		t.Fatalf("vista = %+v", view)
	}
	for _, h := range view.Pipeline.Stages {
		if h.Checked || h.Cause != problem.Message || h.Hint != problem.Hint {
			t.Errorf("etapa %s = %+v", h.Name, h)
		}
	}
	if !reflect.DeepEqual(src.calls, []string{"prs"}) {
		t.Errorf("lecturas a GitHub = %v: sin gh no se insiste", src.calls)
	}
	if d := view.Pipeline.Drift; len(d) != 1 || d[0].Kind != DriftBranchMissing || d[0].Stage != "preprod" {
		t.Errorf("diferencias = %+v", d)
	}
}

// Without a usable file there is no pipeline and GitHub is not read: the tab
// shows the levels and the file's problems instead.
func TestEnvironmentsViewWithoutAFile(t *testing.T) {
	repo, _ := stagedRepo(t)
	src := &fakeEnvSource{}
	view, err := BuildEnvironmentsView(context.Background(), repo, src, nil)
	if err != nil || view.File.Found || view.Pipeline != nil || len(src.calls) != 0 {
		t.Errorf("sin archivo: %+v %v (%v)", view, src.calls, err)
	}
	writeFile(t, repo, environmentsFile, `{"version": 1, "stages": [{"name": "dev", "branch": "develop"}]}`)
	view, err = BuildEnvironmentsView(context.Background(), repo, src, nil)
	if err != nil || !view.File.Found || view.Pipeline != nil || len(view.File.Problems) == 0 || len(src.calls) != 0 {
		t.Errorf("archivo con una etapa: %+v %v (%v)", view, src.calls, err)
	}
}

// The levels read the rules and the checks of the newest merged PR through
// the same source.
func TestBuildLevelsReadsThroughTheSource(t *testing.T) {
	root := levelRepo(t, map[string]string{".github/workflows/ci.yml": prWorkflow})
	src := &fakeEnvSource{
		prs:    GitHubPRs{PullRequests: []GitHubPR{{Number: 7, State: "MERGED", MergedAt: "2026-12-01T10:00:00Z"}}},
		checks: map[int]PRChecks{7: {Checks: []CheckResult{{"go", "SUCCESS"}}}},
		rules:  func(string, string) StageRules { return StageRules{Unguarded: true} },
	}
	got := BuildLevels(context.Background(), root, src)
	if got.Level != 1 || got.Next == nil || !strings.Contains(got.Next.Files[0].Content, `"context": "go"`) {
		t.Errorf("niveles = %+v", got)
	}
}
