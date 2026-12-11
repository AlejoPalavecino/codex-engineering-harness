package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The test binary doubles as a fake gh: copied into PATH as "gh", it reads
// CHULI_FAKE_GH to decide how to answer (spec §5: gh simulado en PATH).
func TestMain(m *testing.M) {
	if mode := os.Getenv("CHULI_FAKE_GH"); mode != "" {
		os.Exit(fakeGh(mode, os.Args[1:]))
	}
	os.Exit(m.Run())
}

func fakeGh(mode string, args []string) int {
	if log := os.Getenv("CHULI_FAKE_GH_LOG"); log != "" {
		wd, _ := os.Getwd()
		f, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			fmt.Fprintf(f, "%s|%s|%s\n", wd, strings.Join(args, " "), os.Getenv("GIT_CONFIG_VALUE_0"))
			f.Close()
		}
	}
	switch mode {
	case "ok":
		kind := "issue"
		if len(args) > 0 && args[0] == "pr" {
			kind = "pr"
		}
		items := []map[string]any{{
			"number": 7, "title": kind + " siete", "url": "https://github.com/acme/demo/" + kind + "/7",
			"updatedAt": "2026-12-01T10:00:00Z", "author": map[string]any{"login": "ana"},
			"labels": []map[string]any{{"name": "type:bug"}, {"name": "status:approved"}},
		}}
		if kind == "issue" {
			items = append(items, map[string]any{"number": 3, "title": "issue tres", "url": "https://github.com/acme/demo/issues/3",
				"updatedAt": "2026-11-30T09:00:00Z", "author": map[string]any{"login": "beto"}, "labels": []any{}})
		}
		_ = json.NewEncoder(os.Stdout).Encode(items)
		return 0
	case "prs":
		// Only the all-states query of the traceability tab is answered.
		if strings.Join(args, " ") != "pr list --state all --limit 200 --json number,title,state,url,body,mergedAt,mergeCommit,baseRefName" {
			fmt.Fprintln(os.Stderr, "argumentos inesperados: "+strings.Join(args, " "))
			return 1
		}
		_ = json.NewEncoder(os.Stdout).Encode([]map[string]any{
			{"number": 12, "title": "Reservas", "state": "MERGED", "url": "https://github.com/acme/demo/pull/12", "mergedAt": "2026-12-01T10:00:00Z",
				"mergeCommit": map[string]any{"oid": "0123456789abcdef0123456789abcdef01234567"}, "baseRefName": "main",
				"body": "## Trazabilidad\r\n\r\nTareas: reservas#TASK-001\r\nRequisitos: reservas#REQ-404\r\n"},
			{"number": 13, "title": "Abierto sin sección", "state": "OPEN", "url": "https://github.com/acme/demo/pull/13", "mergedAt": nil, "mergeCommit": nil, "baseRefName": "main", "body": "Sin trazabilidad"},
		})
		return 0
	case "deployments":
		// Deployments newest first, then the newest status of each one.
		answers := map[string]any{
			"api repos/acme/demo/deployments?environment=production&per_page=10":    []map[string]any{{"id": 2, "sha": "bbbb"}, {"id": 1, "sha": "aaaa"}},
			"api repos/acme/demo/deployments/2/statuses?per_page=1":                 []map[string]any{{"state": "failure"}},
			"api repos/acme/demo/deployments/1/statuses?per_page=1":                 []map[string]any{{"state": "success"}},
			"api repos/acme/demo/deployments?environment=qa+y+m%C3%A1s&per_page=10": []map[string]any{{"id": 3, "sha": "cccc"}},
			"api repos/acme/demo/deployments/3/statuses?per_page=1":                 []map[string]any{{"state": "in_progress"}},
			"api repos/acme/demo/deployments?environment=vacio&per_page=10":         []map[string]any{},
		}
		answer, ok := answers[strings.Join(args, " ")]
		if !ok {
			fmt.Fprintln(os.Stderr, "argumentos inesperados: "+strings.Join(args, " "))
			return 1
		}
		_ = json.NewEncoder(os.Stdout).Encode(answer)
		return 0
	case "checks":
		// One GraphQL query for every PR; each alias is the PR number.
		if len(args) < 2 || args[0] != "api" || args[1] != "graphql" || !strings.Contains(strings.Join(args, " "), "-f owner=acme -f name=demo") || !strings.Contains(strings.Join(args, " "), "p12: pullRequest(number: 12)") {
			fmt.Fprintln(os.Stderr, "argumentos inesperados: "+strings.Join(args, " "))
			return 1
		}
		rollup := func(nodes ...map[string]any) map[string]any {
			return map[string]any{"commits": map[string]any{"nodes": []any{map[string]any{"commit": map[string]any{
				"statusCheckRollup": map[string]any{"contexts": map[string]any{"nodes": nodes}}}}}}}
		}
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"data": map[string]any{"repository": map[string]any{
			"p12": rollup(
				map[string]any{"__typename": "CheckRun", "name": "go", "status": "COMPLETED", "conclusion": "SUCCESS"},
				map[string]any{"__typename": "CheckRun", "name": "app", "status": "IN_PROGRESS", "conclusion": nil},
				map[string]any{"__typename": "StatusContext", "context": "ci/legacy", "state": "FAILURE"}),
			"p13": map[string]any{"commits": map[string]any{"nodes": []any{map[string]any{"commit": map[string]any{"statusCheckRollup": nil}}}}},
			"p14": nil,
		}}})
		return 0
	case "rules":
		// Branch, ruleset, classic protection and Environment reads.
		answers := map[string]any{
			"api repos/acme/demo/branches/release/v2":                                    map[string]any{"protected": true, "protection": map[string]any{"required_status_checks": map[string]any{"contexts": []string{"go"}}}},
			"api repos/acme/demo/rules/branches/release/v2":                              []map[string]any{{"type": "required_status_checks", "parameters": map[string]any{"required_status_checks": []map[string]any{{"context": "go"}, {"context": "app"}}}}, {"type": "pull_request", "parameters": map[string]any{"required_approving_review_count": 2}}, {"type": "deletion"}},
			"api repos/acme/demo/branches/lock":                                          map[string]any{"protected": true, "protection": map[string]any{"required_status_checks": map[string]any{"contexts": []string{}}}},
			"api repos/acme/demo/rules/branches/lock":                                    []any{},
			"api repos/acme/demo/branches/lock/protection/required_pull_request_reviews": map[string]any{"required_approving_review_count": 1},
			"api repos/acme/demo/branches/main":                                          map[string]any{"protected": false, "protection": map[string]any{"required_status_checks": map[string]any{"contexts": []string{}}}},
			"api repos/acme/demo/rules/branches/main":                                    []any{},
			"api repos/acme/demo/branches/guard":                                         map[string]any{"protected": false},
			"api repos/acme/demo/rules/branches/guard":                                   []map[string]any{{"type": "deletion"}},
			"api repos/acme/demo/branches/bare":                                          map[string]any{"protected": true, "protection": map[string]any{"required_status_checks": map[string]any{"contexts": []string{}}}},
			"api repos/acme/demo/rules/branches/bare":                                    []any{},
			"api repos/acme/demo/branches/ruleset-only":                                  map[string]any{"protected": true, "protection": map[string]any{"enabled": false, "required_status_checks": map[string]any{"contexts": []string{}}}},
			"api repos/acme/demo/rules/branches/ruleset-only":                            []map[string]any{{"type": "pull_request", "parameters": map[string]any{"required_approving_review_count": 1}}, {"type": "required_status_checks", "parameters": map[string]any{"required_status_checks": []map[string]any{{"context": "test"}}}}},
			"api repos/acme/demo/branches/ruleset-legacy-resp":                           map[string]any{"protected": true, "protection": map[string]any{"required_status_checks": map[string]any{"contexts": []string{}}}},
			"api repos/acme/demo/rules/branches/ruleset-legacy-resp":                     []map[string]any{{"type": "required_status_checks", "parameters": map[string]any{"required_status_checks": []map[string]any{{"context": "test"}}}}},
			"api repos/acme/demo/environments/production": map[string]any{"name": "production", "protection_rules": []map[string]any{
				{"type": "required_reviewers", "reviewers": []map[string]any{{"type": "User", "reviewer": map[string]any{"login": "ana"}}, {"type": "Team", "reviewer": map[string]any{"slug": "ops", "name": "Ops"}}}},
				{"type": "wait_timer", "wait_timer": 30}, {"type": "branch_policy"}}},
		}
		failures := map[string]string{
			"api repos/acme/demo/branches/release/v2/protection/required_pull_request_reviews":          "gh: Must have admin rights to Repository. (HTTP 403)",
			"api repos/acme/demo/branches/nope":                                                         "gh: Branch not found (HTTP 404)",
			"api repos/acme/demo/environments/qa%20y%20m%C3%A1s":                                        "gh: Not Found (HTTP 404)",
			"api repos/acme/demo/branches/bare/protection/required_pull_request_reviews":                "gh: Pull request reviews not enabled. (HTTP 404)",
			"api repos/acme/demo/branches/ruleset-only/protection/required_pull_request_reviews":        "gh: Branch not protected (HTTP 404)",
			"api repos/acme/demo/branches/ruleset-legacy-resp/protection/required_pull_request_reviews": "gh: Branch not protected (HTTP 404)",
			"api repos/acme/demo/environments/secreto":                                                  "gh: Resource not accessible by integration (HTTP 403)",
		}
		key := strings.Join(args, " ")
		if msg, ok := failures[key]; ok {
			fmt.Fprintln(os.Stderr, msg)
			return 1
		}
		answer, ok := answers[key]
		if !ok {
			fmt.Fprintln(os.Stderr, "argumentos inesperados: "+key)
			return 1
		}
		_ = json.NewEncoder(os.Stdout).Encode(answer)
		return 0
	case "envs":
		joined := strings.Join(args, " ")
		if strings.HasPrefix(joined, "api graphql ") {
			if !strings.Contains(joined, "-f owner=acme -f name=demo") {
				fmt.Fprintln(os.Stderr, "argumentos inesperados: "+joined)
				return 1
			}
			rollup := func(nodes ...map[string]any) map[string]any {
				return map[string]any{"commits": map[string]any{"nodes": []any{map[string]any{"commit": map[string]any{
					"statusCheckRollup": map[string]any{"contexts": map[string]any{"nodes": nodes}}}}}}}
			}
			okCheck := rollup(map[string]any{"__typename": "CheckRun", "name": "go", "status": "COMPLETED", "conclusion": "SUCCESS"})
			_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"data": map[string]any{"repository": map[string]any{
				"p10": okCheck,
				"p20": okCheck,
			}}})
			return 0
		}
		answers := map[string]any{
			"pr list --state all --limit 200 --json number,title,state,url,body,mergedAt,mergeCommit,baseRefName": []map[string]any{
				{"number": 21, "title": "Abierto", "state": "OPEN", "url": "https://github.com/acme/demo/pull/21", "mergedAt": nil, "mergeCommit": nil, "baseRefName": "develop", "body": ""},
				{"number": 20, "title": "Hotfix pagos", "state": "MERGED", "url": "https://github.com/acme/demo/pull/20", "mergedAt": "2026-12-02T10:00:00Z",
					"mergeCommit": map[string]any{"oid": os.Getenv("CHULI_FAKE_GH_HOTFIX")}, "baseRefName": "main", "body": "## Trazabilidad\n\nHotfix: prod — caída de pagos\n"},
				{"number": 10, "title": "Reservar", "state": "MERGED", "url": "https://github.com/acme/demo/pull/10", "mergedAt": "2026-12-01T10:00:00Z",
					"mergeCommit": map[string]any{"oid": os.Getenv("CHULI_FAKE_GH_COMMIT")}, "baseRefName": "develop", "body": "## Trazabilidad\n\nTareas: evidencia#TASK-001, evidencia#TASK-002\n"},
			},
			"api repos/acme/demo/deployments?environment=production&per_page=10": []map[string]any{{"id": 1, "sha": os.Getenv("CHULI_FAKE_GH_DEPLOY")}},
			"api repos/acme/demo/deployments/1/statuses?per_page=1":              []map[string]any{{"state": "success"}},
			"api repos/acme/demo/branches/develop":                               map[string]any{"protected": false},
			"api repos/acme/demo/rules/branches/develop":                         []any{},
			"api repos/acme/demo/branches/release":                               map[string]any{"protected": false},
			"api repos/acme/demo/rules/branches/release":                         []map[string]any{{"type": "required_status_checks", "parameters": map[string]any{"required_status_checks": []map[string]any{{"context": "go"}}}}},
			"api repos/acme/demo/branches/main":                                  map[string]any{"protected": false},
			"api repos/acme/demo/rules/branches/main":                            []map[string]any{{"type": "required_status_checks", "parameters": map[string]any{"required_status_checks": []map[string]any{{"context": "go"}}}}},
			"api repos/acme/demo/environments/production": map[string]any{"name": "production", "protection_rules": []map[string]any{
				{"type": "required_reviewers", "reviewers": []map[string]any{{"type": "User", "reviewer": map[string]any{"login": "ana"}}}},
				{"type": "wait_timer", "wait_timer": 10},
			}},
		}
		answer, ok := answers[joined]
		if !ok {
			fmt.Fprintln(os.Stderr, "argumentos inesperados: "+joined)
			return 1
		}
		_ = json.NewEncoder(os.Stdout).Encode(answer)
		return 0
	case "auth":
		fmt.Fprintln(os.Stderr, "To get started with GitHub CLI, please run:  gh auth login")
		return 4
	case "network":
		fmt.Fprintln(os.Stderr, `Post "https://api.github.com/graphql": dial tcp: lookup api.github.com: no such host`)
		return 1
	case "slow":
		time.Sleep(10 * time.Second)
		return 0
	default:
		fmt.Fprintln(os.Stderr, "algo se rompió en gh")
		return 1
	}
}

// installFakeGh puts a copy of the test binary named gh first in PATH.
func installFakeGh(t *testing.T, mode string) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	name := "gh"
	if runtime.GOOS == "windows" {
		name = "gh.exe"
	}
	src, err := os.Open(self)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	dst, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_WRONLY, 0o755)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		t.Fatal(err)
	}
	dst.Close()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git no está disponible")
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+filepath.Dir(git))
	t.Setenv("CHULI_FAKE_GH", mode)
	log := filepath.Join(t.TempDir(), "gh.log")
	t.Setenv("CHULI_FAKE_GH_LOG", log)
	return log
}

func repoWithOrigin(t *testing.T, url string) string {
	t.Helper()
	root := newGitRepo(t)
	if url != "" {
		if out, err := exec.Command("git", "-C", root, "remote", "add", "origin", url).CombinedOutput(); err != nil {
			t.Fatalf("git remote add: %v %s", err, out)
		}
	}
	return root
}

func TestGitHubListsOpenPullRequestsAndIssues(t *testing.T) {
	log := installFakeGh(t, "ok")
	root := repoWithOrigin(t, "https://x-access-token:secreto@github.com/acme/demo.git")
	view := GitHub{}.Open(context.Background(), root)
	if view.Problem != nil {
		t.Fatalf("problema inesperado: %+v", view.Problem)
	}
	if view.Repo != "acme/demo" {
		t.Fatalf("repo = %q (no debe incluir credenciales)", view.Repo)
	}
	if len(view.PullRequests) != 1 || len(view.Issues) != 2 {
		t.Fatalf("PRs %d, issues %d", len(view.PullRequests), len(view.Issues))
	}
	pr := view.PullRequests[0]
	want := GitHubItem{Number: 7, Title: "pr siete", Author: "ana", Labels: []string{"type:bug", "status:approved"}, UpdatedAt: "2026-12-01T10:00:00Z", URL: "https://github.com/acme/demo/pr/7"}
	if fmt.Sprint(pr) != fmt.Sprint(want) {
		t.Fatalf("PR = %+v\nquiero %+v", pr, want)
	}
	if view.Issues[1].Labels == nil {
		t.Fatal("las etiquetas vacías deben ser una lista, no null")
	}

	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	calls := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(calls) != 2 {
		t.Fatalf("llamadas a gh = %q", calls)
	}
	for _, c := range calls {
		parts := strings.Split(c, "|")
		wd, _ := filepath.EvalSymlinks(parts[0])
		rootReal, _ := filepath.EvalSymlinks(root)
		if !strings.EqualFold(wd, rootReal) {
			t.Errorf("gh corrió en %s, no en el proyecto %s", parts[0], root)
		}
		// Same default limit as the plain command: no --limit, no -R.
		if strings.Contains(parts[1], "--limit") || strings.Contains(parts[1], "-R") || !strings.Contains(parts[1], "list --json") {
			t.Errorf("argumentos = %q", parts[1])
		}
		if parts[2] != "false" {
			t.Errorf("gh debe heredar core.fsmonitor=false para sus llamadas a git: %q", parts[2])
		}
	}
}

func TestGitHubExplainsWhyItCannotList(t *testing.T) {
	cases := []struct {
		name, mode, origin string
		kind               GitHubProblemKind
	}{
		{"sin remoto", "ok", "", ProblemNoRemote},
		{"remoto no GitHub", "ok", "https://gitlab.com/acme/demo.git", ProblemNotGitHub},
		{"sin sesión", "auth", "git@github.com:acme/demo.git", ProblemAuth},
		{"sin red", "network", "ssh://git@github.com/acme/demo", ProblemNetwork},
		{"otro error", "other", "https://github.com/acme/demo", ProblemError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			installFakeGh(t, c.mode)
			view := GitHub{}.Open(context.Background(), repoWithOrigin(t, c.origin))
			if view.Problem == nil || view.Problem.Kind != c.kind {
				t.Fatalf("problema = %+v, quiero %s", view.Problem, c.kind)
			}
			if view.Problem.Message == "" || view.Problem.Hint == "" {
				t.Fatalf("falta explicar la causa o cómo resolverla: %+v", view.Problem)
			}
			if len(view.PullRequests)+len(view.Issues) != 0 {
				t.Fatalf("no debe mostrar listas a medias: %+v", view)
			}
		})
	}
}

// gitOnlyPath returns a PATH where git is found and gh is not. On Linux and
// macOS gh usually sits next to git (/usr/bin, Homebrew), so git's own
// folder is not enough there: link git alone into an empty folder.
func gitOnlyPath(t *testing.T) string {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git no está disponible")
	}
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(filepath.Join(filepath.Dir(git), "gh.exe")); err == nil {
			t.Skip("gh está en la misma carpeta que git")
		}
		return filepath.Dir(git)
	}
	dir := t.TempDir()
	if err := os.Symlink(git, filepath.Join(dir, "git")); err != nil {
		t.Skipf("no se pudo enlazar git: %v", err)
	}
	return dir
}

func TestGitHubWithoutGhIsExplained(t *testing.T) {
	root := repoWithOrigin(t, "https://github.com/acme/demo.git")
	t.Setenv("PATH", gitOnlyPath(t))
	view := GitHub{}.Open(context.Background(), root)
	if view.Problem == nil || view.Problem.Kind != ProblemGhMissing || !strings.Contains(view.Problem.Hint, "cli.github.com") {
		t.Fatalf("sin gh = %+v", view.Problem)
	}
}

func TestGitHubTimesOut(t *testing.T) {
	installFakeGh(t, "slow")
	root := repoWithOrigin(t, "https://github.com/acme/demo.git")
	start := time.Now()
	view := GitHub{Timeout: 300 * time.Millisecond}.Open(context.Background(), root)
	if view.Problem == nil || view.Problem.Kind != ProblemNetwork || !strings.Contains(view.Problem.Message, "no respondió") {
		t.Fatalf("lento = %+v", view.Problem)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("no respetó el límite: %s", time.Since(start))
	}
}

func TestGitHubRepoFromRemote(t *testing.T) {
	cases := map[string]string{
		"https://github.com/acme/demo.git":          "acme/demo",
		"https://user:tok@github.com/acme/demo":     "acme/demo",
		"git@github.com:acme/demo.git":              "acme/demo",
		"ssh://git@github.com/acme/demo.git":        "acme/demo",
		"https://www.github.com/acme/demo/":         "acme/demo",
		"https://gitlab.com/acme/demo.git":          "",
		"https://github.com.evil.example/acme/demo": "",
		"https://github.com/acme":                   "",
		"https://github.com/../users":               "",
		"https://github.com/acme/..":                "",
		"https://github.com/./demo":                 "",
		"https://github.com/acme/.":                 "",
		"file:///C:/repos/demo":                     "",
	}
	for remote, want := range cases {
		if got := githubRepo(remote); got != want {
			t.Errorf("%s → %q, quiero %q", remote, got, want)
		}
	}
}

// v3.1 REQ-003: the traceability tab reads PRs in every state, up to 200,
// with their bodies, and keeps the GitHub view's problems.
func TestGitHubListsAllPullRequestsForTrace(t *testing.T) {
	installFakeGh(t, "prs")
	root := repoWithOrigin(t, "https://github.com/acme/demo.git")
	got := GitHub{}.AllPullRequests(context.Background(), root)
	if got.Problem != nil {
		t.Fatalf("problema inesperado: %+v", got.Problem)
	}
	if got.Repo != "acme/demo" || got.Limit != 200 || len(got.PullRequests) != 2 {
		t.Fatalf("respuesta = %+v", got)
	}
	want := GitHubPR{Number: 12, Title: "Reservas", State: "MERGED", URL: "https://github.com/acme/demo/pull/12", MergedAt: "2026-12-01T10:00:00Z",
		MergeCommit: "0123456789abcdef0123456789abcdef01234567", BaseRef: "main",
		Body: "## Trazabilidad\r\n\r\nTareas: reservas#TASK-001\r\nRequisitos: reservas#REQ-404\r\n"}
	if got.PullRequests[0] != want || got.PullRequests[1].MergedAt != "" || got.PullRequests[1].MergeCommit != "" {
		t.Fatalf("PRs = %+v", got.PullRequests)
	}

	for mode, kind := range map[string]GitHubProblemKind{"auth": ProblemAuth, "network": ProblemNetwork} {
		installFakeGh(t, mode)
		got := GitHub{}.AllPullRequests(context.Background(), root)
		if got.Problem == nil || got.Problem.Kind != kind || got.Problem.Hint == "" || len(got.PullRequests) != 0 {
			t.Errorf("%s: %+v", mode, got)
		}
	}
	t.Setenv("PATH", gitOnlyPath(t))
	if got := (GitHub{}).AllPullRequests(context.Background(), root); got.Problem == nil || got.Problem.Kind != ProblemGhMissing {
		t.Errorf("sin gh: %+v", got.Problem)
	}
	if got := (GitHub{}).AllPullRequests(context.Background(), repoWithOrigin(t, "")); got.Problem == nil || got.Problem.Kind != ProblemNoRemote {
		t.Errorf("sin remoto: %+v", got.Problem)
	}
}

// v3.1 REQ-003: the PRs of the project are linked against its graph.
func TestTracePullRequestsLinksAgainstTheProject(t *testing.T) {
	installFakeGh(t, "prs")
	root := traceFixture(t)
	if out, err := exec.Command("git", "-C", root, "remote", "add", "origin", "https://github.com/acme/demo.git").CombinedOutput(); err != nil {
		t.Fatalf("git remote add: %v %s", err, out)
	}
	got, err := TracePullRequests(context.Background(), root, GitHub{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Problem != nil || got.Read != 2 || got.Limit != 200 || len(got.PullRequests) != 1 {
		t.Fatalf("resultado = %+v", got)
	}
	if pr := got.PullRequests[0]; pr.Number != 12 || !reflect.DeepEqual(pr.Tasks, []string{"reservas#TASK-001"}) || pr.Requirements != nil {
		t.Fatalf("PR = %+v", pr)
	}
	if len(got.Problems) != 1 || got.Problems[0].Message != "ID inexistente: reservas#REQ-404" {
		t.Fatalf("problemas = %+v", got.Problems)
	}

	// Without gh the result carries the cause and no PRs, never an error.
	t.Setenv("PATH", gitOnlyPath(t))
	got, err = TracePullRequests(context.Background(), root, GitHub{})
	if err != nil || got.Problem == nil || got.Problem.Kind != ProblemGhMissing || len(got.PullRequests) != 0 {
		t.Fatalf("sin gh = %+v, %v", got, err)
	}
}

// v3.1 Corte 2 REQ-002: a deployment stage is the commit of the newest
// deployment whose newest status is success; the environment name is
// escaped in the query, and no success is a cause, not a guess.
func TestGitHubDeploymentHeads(t *testing.T) {
	installFakeGh(t, "deployments")
	root := repoWithOrigin(t, "https://github.com/acme/demo.git")
	got := GitHub{}.DeploymentHeads(context.Background(), root, []string{"production", "qa y más", "vacio"})
	want := map[string]DeploymentHead{
		"production": {Commit: "aaaa"},
		"qa y más":   {Cause: "ningún deployment exitoso en «qa y más» entre los 10 más recientes"},
		"vacio":      {Cause: "ningún deployment exitoso en «vacio» entre los 10 más recientes"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}

	installFakeGh(t, "auth")
	for env, head := range (GitHub{}).DeploymentHeads(context.Background(), root, []string{"production"}) {
		if head.Commit != "" || !strings.Contains(head.Cause, "gh auth login") {
			t.Errorf("%s sin sesión: %+v", env, head)
		}
	}
}

// v3.1 Corte 2 REQ-003: the checks of each PR's last commit come from one
// GraphQL query; a check still running is PENDING, and a PR without checks
// or missing from the answer is told apart.
func TestGitHubPRChecks(t *testing.T) {
	installFakeGh(t, "checks")
	root := repoWithOrigin(t, "https://github.com/acme/demo.git")
	got := GitHub{}.PRChecks(context.Background(), root, []int{12, 13, 14})
	want := map[int]PRChecks{
		12: {Checks: []CheckResult{{"go", "SUCCESS"}, {"app", "PENDING"}, {"ci/legacy", "FAILURE"}}},
		13: {Checks: []CheckResult{}},
		14: {Cause: "GitHub no devolvió el PR #14"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	installFakeGh(t, "auth")
	for n, c := range (GitHub{}).PRChecks(context.Background(), root, []int{12}) {
		if len(c.Checks) != 0 || !strings.Contains(c.Cause, "gh auth login") {
			t.Errorf("#%d sin sesión: %+v", n, c)
		}
	}
}

// v3.1 Corte 2 REQ-003 and E6: the rules of a destination are read from its
// branch (rulesets and classic protection) and Environment (reviewers and
// wait timer only). Whatever cannot be read is a cause, never «no rules».
func TestGitHubStageRules(t *testing.T) {
	installFakeGh(t, "rules")
	root := repoWithOrigin(t, "https://github.com/acme/demo.git")
	g := GitHub{}
	cases := []struct {
		branch, env string
		want        StageRules
	}{
		{"release/v2", "", StageRules{Requires: []string{"check «go»", "check «app»", "2 revisiones aprobadas"},
			Unread: []string{"la protección clásica de «release/v2» solo deja leer sus revisiones requeridas a un administrador"}}},
		{"lock", "", StageRules{Requires: []string{"1 revisión aprobada"}}},
		{"main", "production", StageRules{Requires: []string{"revisores del Environment «production»: ana, ops", "espera de 30 min"}, Unguarded: true}},
		{"main", "", StageRules{Unguarded: true}},
		// A ruleset or a protection that requires nothing still guards the branch.
		{"guard", "", StageRules{}},
		{"bare", "", StageRules{}},
		{"ruleset-only", "", StageRules{Requires: []string{"1 revisión aprobada", "check «test»"}}},
		{"ruleset-legacy-resp", "", StageRules{Requires: []string{"check «test»"}}},
		// Only a 404 means missing; a 404 branch is not also unguarded.
		{"nope", "", StageRules{BranchMissing: true, Unread: []string{"la rama «nope» no existe en GitHub"}}},
		{"", "qa y más", StageRules{EnvironmentMissing: true, Unread: []string{"el Environment «qa y más» no existe en GitHub"}}},
		{"", "secreto", StageRules{Unread: []string{"no se pudo leer el Environment «secreto»: gh: Resource not accessible by integration (HTTP 403)"}}},
	}
	for _, c := range cases {
		if got := g.StageRules(context.Background(), root, c.branch, c.env); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s|%s:\n got  %+v\n want %+v", c.branch, c.env, got, c.want)
		}
	}
	installFakeGh(t, "auth")
	if got := g.StageRules(context.Background(), root, "main", "production"); len(got.Requires) != 0 || got.Unguarded || got.BranchMissing || got.EnvironmentMissing || len(got.Unread) != 2 || !strings.Contains(got.Unread[0], "«main»: GitHub CLI no tiene una sesión") || !strings.Contains(got.Unread[1], "«production»: GitHub CLI no tiene una sesión") {
		t.Errorf("sin sesión: %+v", got)
	}
}
