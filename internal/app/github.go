package app

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ghTimeout bounds each gh call (REQ-008).
const ghTimeout = 15 * time.Second

// ghFields are the JSON fields requested from gh pr/issue list.
const ghFields = "number,title,author,labels,updatedAt,url"

// GitHubItem is one open pull request or issue.
type GitHubItem struct {
	Number    int      `json:"number"`
	Title     string   `json:"title"`
	Author    string   `json:"author"`
	Labels    []string `json:"labels"`
	UpdatedAt string   `json:"updatedAt"`
	URL       string   `json:"url"`
}

// GitHubProblemKind says why the lists could not be obtained.
type GitHubProblemKind string

const (
	ProblemNoRemote  GitHubProblemKind = "no-remote"
	ProblemNotGitHub GitHubProblemKind = "not-github"
	ProblemGhMissing GitHubProblemKind = "gh-missing"
	ProblemAuth      GitHubProblemKind = "auth"
	ProblemNetwork   GitHubProblemKind = "network"
	ProblemError     GitHubProblemKind = "error"
)

// GitHubProblem explains the cause and how to resolve it (REQ-008).
type GitHubProblem struct {
	Kind    GitHubProblemKind `json:"kind"`
	Message string            `json:"message"`
	Hint    string            `json:"hint"`
	Detail  string            `json:"detail"`
}

// GitHubView is what the GitHub view shows for a project: either both lists
// or the problem that prevented getting them.
type GitHubView struct {
	Repo         string         `json:"repo"`
	PullRequests []GitHubItem   `json:"pullRequests"`
	Issues       []GitHubItem   `json:"issues"`
	Problem      *GitHubProblem `json:"problem"`
}

// GitHub lists open PRs and issues through the user's gh session
// (decision T5): the app never handles tokens.
type GitHub struct {
	Timeout time.Duration // per gh call; ghTimeout when zero
}

// Open runs `gh pr list` and `gh issue list` in the project folder, with the
// same default limit as the plain commands.
func (g GitHub) Open(ctx context.Context, root string) GitHubView {
	view := GitHubView{PullRequests: []GitHubItem{}, Issues: []GitHubItem{}}
	fail := func(p GitHubProblem) GitHubView {
		view.PullRequests, view.Issues = []GitHubItem{}, []GitHubItem{}
		view.Problem = &p
		return view
	}

	gh, repo, problem := ghSetup(ctx, root)
	view.Repo = repo
	if problem != nil {
		return fail(*problem)
	}
	timeout := g.timeout()
	var wg sync.WaitGroup
	var prs, issues []GitHubItem
	var prProblem, issueProblem *GitHubProblem
	wg.Add(2)
	go func() { defer wg.Done(); prs, prProblem = runGhList(ctx, gh, root, "pr", timeout) }()
	go func() { defer wg.Done(); issues, issueProblem = runGhList(ctx, gh, root, "issue", timeout) }()
	wg.Wait()
	if prProblem != nil {
		return fail(*prProblem)
	}
	if issueProblem != nil {
		return fail(*issueProblem)
	}
	view.PullRequests, view.Issues = prs, issues
	return view
}

func (g GitHub) timeout() time.Duration {
	if g.Timeout <= 0 {
		return ghTimeout
	}
	return g.Timeout
}

// ghSetup checks what every gh call needs: an origin remote on github.com
// and gh in PATH. It returns the repository even when gh is missing.
func ghSetup(ctx context.Context, root string) (gh, repo string, problem *GitHubProblem) {
	rctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	out, err := gitCommand(rctx, root, "remote", "get-url", "origin").Output()
	cancel()
	remote := strings.TrimSpace(string(out))
	if err != nil || remote == "" {
		return "", "", &GitHubProblem{Kind: ProblemNoRemote,
			Message: "El proyecto no tiene un remoto origin.",
			Hint:    "Agregalo con git remote add origin https://github.com/<dueño>/<repo>.git."}
	}
	repo = githubRepo(remote)
	if repo == "" {
		return "", "", &GitHubProblem{Kind: ProblemNotGitHub,
			Message: "El remoto origin no es un repositorio de github.com.",
			Hint:    "Esta vista solo funciona con proyectos alojados en GitHub."}
	}
	gh, err = exec.LookPath("gh")
	if err != nil {
		return "", repo, &GitHubProblem{Kind: ProblemGhMissing,
			Message: "No se encontró GitHub CLI (gh).",
			Hint:    "Instalalo desde https://cli.github.com e iniciá sesión con gh auth login."}
	}
	return gh, repo, nil
}

type ghItem struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Author struct {
		Login string `json:"login"`
	} `json:"author"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
	UpdatedAt string `json:"updatedAt"`
	URL       string `json:"url"`
}

func runGhList(ctx context.Context, gh, root, kind string, timeout time.Duration) ([]GitHubItem, *GitHubProblem) {
	var raw []ghItem
	if problem := runGhJSON(ctx, gh, root, timeout, &raw, kind, "list", "--json", ghFields); problem != nil {
		return nil, problem
	}
	items := make([]GitHubItem, 0, len(raw))
	for _, r := range raw {
		labels := make([]string, 0, len(r.Labels))
		for _, l := range r.Labels {
			labels = append(labels, l.Name)
		}
		items = append(items, GitHubItem{Number: r.Number, Title: r.Title, Author: r.Author.Login,
			Labels: labels, UpdatedAt: r.UpdatedAt, URL: r.URL})
	}
	return items, nil
}

// runGhJSON runs gh with args in the project folder and decodes its JSON
// output into dst.
func runGhJSON(ctx context.Context, gh, root string, timeout time.Duration, dst any, args ...string) *GitHubProblem {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, gh, args...)
	cmd.Dir = root
	cmd.WaitDelay = time.Second
	// gh calls git in the (untrusted) project folder: keep fsmonitor off
	// there too, and never prompt or check for updates.
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=core.fsmonitor", "GIT_CONFIG_VALUE_0=false",
		"GH_PROMPT_DISABLED=1", "GH_NO_UPDATE_NOTIFIER=1", "GH_SPINNER_DISABLED=1", "NO_COLOR=1")
	hideConsole(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return &GitHubProblem{Kind: ProblemNetwork,
			Message: fmt.Sprintf("GitHub no respondió en %s.", timeout),
			Hint:    "Revisá la conexión a internet y volvé a intentar."}
	}
	if err != nil {
		return classifyGhError(err, strings.TrimSpace(stderr.String()))
	}
	if err := json.Unmarshal(stdout.Bytes(), dst); err != nil {
		return &GitHubProblem{Kind: ProblemError,
			Message: "gh devolvió una respuesta que no se pudo leer.",
			Hint:    "Actualizá GitHub CLI y volvé a intentar.", Detail: err.Error()}
	}
	return nil
}

var ghNetworkError = regexp.MustCompile(`(?i)dial tcp|no such host|connectex|connection refused|network is unreachable|i/o timeout|tls handshake|error connecting to|could not resolve`)

func classifyGhError(err error, stderr string) *GitHubProblem {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 4 || strings.Contains(stderr, "gh auth login") && !strings.Contains(stderr, "none of the git remotes") {
		return &GitHubProblem{Kind: ProblemAuth,
			Message: "GitHub CLI no tiene una sesión iniciada.",
			Hint:    "Ejecutá gh auth login en una terminal y volvé a intentar.", Detail: stderr}
	}
	if ghNetworkError.MatchString(stderr) {
		return &GitHubProblem{Kind: ProblemNetwork,
			Message: "No se pudo conectar con GitHub.",
			Hint:    "Revisá la conexión a internet o el proxy y volvé a intentar.", Detail: stderr}
	}
	if strings.Contains(stderr, "none of the git remotes") {
		return &GitHubProblem{Kind: ProblemNotGitHub,
			Message: "gh no reconoce los remotos del proyecto como GitHub.",
			Hint:    "Revisá los remotos con git remote -v.", Detail: stderr}
	}
	detail := stderr
	if detail == "" {
		detail = err.Error()
	}
	return &GitHubProblem{Kind: ProblemError,
		Message: "gh no pudo listar los elementos abiertos.",
		Hint:    "Probá el mismo comando en una terminal dentro del proyecto para ver el detalle.", Detail: detail}
}

var scpRemote = regexp.MustCompile(`^[\w.-]+@([\w.-]+):(.+)$`)

// githubRepo returns "owner/repo" when remote points to github.com, or ""
// otherwise. Credentials in the remote are never kept.
func githubRepo(remote string) string {
	var host, p string
	if m := scpRemote.FindStringSubmatch(remote); m != nil && !strings.Contains(remote, "://") {
		host, p = m[1], m[2]
	} else {
		u, err := url.Parse(remote)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http" && u.Scheme != "ssh" && u.Scheme != "git") {
			return ""
		}
		host, p = u.Hostname(), u.Path
	}
	host = strings.ToLower(host)
	if host != "github.com" && host != "www.github.com" {
		return ""
	}
	parts := strings.Split(strings.Trim(strings.TrimSuffix(strings.Trim(p, "/"), ".git"), "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || parts[0] == "." || parts[0] == ".." || parts[1] == "." || parts[1] == ".." {
		return ""
	}
	return parts[0] + "/" + parts[1]
}

// prTraceLimit bounds how many PRs the traceability tab reads (v3.1 T3).
const prTraceLimit = 200

// GitHubPR is a pull request in any state, with its body, for traceability.
type GitHubPR struct {
	Number   int    `json:"number"`
	Title    string `json:"title"`
	State    string `json:"state"`
	URL      string `json:"url"`
	MergedAt string `json:"mergedAt"`
	Body     string `json:"body"`
	// MergeCommit is the commit GitHub reports for a merged PR, whatever
	// the merge method; BaseRef is the branch it targets (v3.1 Corte 2).
	MergeCommit string `json:"mergeCommit"`
	BaseRef     string `json:"baseRefName"`
}

// GitHubPRs is the outcome of reading PRs: the list or the problem that
// prevented it, with the same causes as the GitHub view.
type GitHubPRs struct {
	Repo         string         `json:"repo"`
	Limit        int            `json:"limit"`
	PullRequests []GitHubPR     `json:"pullRequests"`
	Problem      *GitHubProblem `json:"problem"`
}

// AllPullRequests runs `gh pr list --state all` for the most recent
// prTraceLimit PRs of the project, open, merged or closed (v3.1 REQ-003).
func (g GitHub) AllPullRequests(ctx context.Context, root string) GitHubPRs {
	res := GitHubPRs{Limit: prTraceLimit, PullRequests: []GitHubPR{}}
	gh, repo, problem := ghSetup(ctx, root)
	res.Repo = repo
	if problem != nil {
		res.Problem = problem
		return res
	}
	var raw []struct {
		GitHubPR
		MergedAt    *string `json:"mergedAt"`
		MergeCommit *struct {
			Oid string `json:"oid"`
		} `json:"mergeCommit"`
	}
	if problem := runGhJSON(ctx, gh, root, g.timeout(), &raw, "pr", "list", "--state", "all",
		"--limit", fmt.Sprint(prTraceLimit), "--json", "number,title,state,url,body,mergedAt,mergeCommit,baseRefName"); problem != nil {
		res.Problem = problem
		return res
	}
	for _, r := range raw {
		pr := r.GitHubPR
		if r.MergedAt != nil {
			pr.MergedAt = *r.MergedAt
		}
		if r.MergeCommit != nil {
			pr.MergeCommit = r.MergeCommit.Oid
		}
		res.PullRequests = append(res.PullRequests, pr)
	}
	return res
}

// deploymentLookback bounds how many recent deployments of an environment
// are inspected for a successful one.
const deploymentLookback = 10

// DeploymentHead is the commit an environment runs, from its last
// successful deployment, or the cause it could not be known.
type DeploymentHead struct {
	Commit string `json:"commit,omitempty"`
	Cause  string `json:"cause,omitempty"`
}

// DeploymentHeads finds, for each GitHub Environment, the commit of its
// newest deployment whose newest status is success (v3.1 Corte 2 REQ-002).
// Every failure is a cause; the commit is never guessed.
func (g GitHub) DeploymentHeads(ctx context.Context, root string, envs []string) map[string]DeploymentHead {
	out := map[string]DeploymentHead{}
	gh, repo, problem := ghSetup(ctx, root)
	cause := func(p *GitHubProblem) string { return strings.TrimSpace(p.Message + " " + p.Hint) }
	for _, env := range envs {
		if problem != nil {
			out[env] = DeploymentHead{Cause: cause(problem)}
			continue
		}
		var deployments []struct {
			ID  int64  `json:"id"`
			Sha string `json:"sha"`
		}
		query := fmt.Sprintf("repos/%s/deployments?environment=%s&per_page=%d", repo, url.QueryEscape(env), deploymentLookback)
		if p := runGhJSON(ctx, gh, root, g.timeout(), &deployments, "api", query); p != nil {
			out[env] = DeploymentHead{Cause: cause(p)}
			continue
		}
		head := DeploymentHead{Cause: fmt.Sprintf("ningún deployment exitoso en «%s» entre los %d más recientes", env, deploymentLookback)}
		for _, d := range deployments {
			var statuses []struct {
				State string `json:"state"`
			}
			q := fmt.Sprintf("repos/%s/deployments/%d/statuses?per_page=1", repo, d.ID)
			if p := runGhJSON(ctx, gh, root, g.timeout(), &statuses, "api", q); p != nil {
				head = DeploymentHead{Cause: cause(p)}
				break
			}
			if len(statuses) > 0 && statuses[0].State == "success" {
				head = DeploymentHead{Commit: d.Sha}
				break
			}
		}
		out[env] = head
	}
	return out
}

// notFound reports whether GitHub answered 404. Only that proves something
// is missing: a 403, a lost session or the network prove nothing.
func notFound(p *GitHubProblem) bool {
	return p != nil && p.Kind == ProblemError && strings.Contains(p.Detail, "(HTTP 404)")
}

// ghCause turns a gh failure into a gate cause: the session and network
// messages as the GitHub tab shows them, otherwise what gh printed.
func ghCause(p *GitHubProblem) string {
	if p.Kind == ProblemError && p.Detail != "" {
		return p.Detail
	}
	return strings.TrimSpace(p.Message + " " + p.Hint)
}

// PRChecks reads, in one GraphQL query, the checks of the last commit of
// each PR (v3.1 Corte 2 REQ-003). A check run that has not completed is
// PENDING; a commit status keeps its state.
func (g GitHub) PRChecks(ctx context.Context, root string, numbers []int) map[int]PRChecks {
	out := map[int]PRChecks{}
	gh, repo, problem := ghSetup(ctx, root)
	if problem == nil {
		var q strings.Builder
		q.WriteString("query($owner:String!,$name:String!){repository(owner:$owner,name:$name){")
		for _, n := range numbers {
			fmt.Fprintf(&q, "p%d: pullRequest(number: %d){commits(last:1){nodes{commit{statusCheckRollup{contexts(first:100){nodes{"+
				"__typename ... on CheckRun{name status conclusion} ... on StatusContext{context state}}}}}}}}", n, n)
		}
		q.WriteString("}}")
		owner, name, _ := strings.Cut(repo, "/")
		var res struct {
			Data struct {
				Repository map[string]*struct {
					Commits struct {
						Nodes []struct {
							Commit struct {
								Rollup *struct {
									Contexts struct {
										Nodes []struct {
											Name       string `json:"name"`
											Status     string `json:"status"`
											Conclusion string `json:"conclusion"`
											Context    string `json:"context"`
											State      string `json:"state"`
											Type       string `json:"__typename"`
										} `json:"nodes"`
									} `json:"contexts"`
								} `json:"statusCheckRollup"`
							} `json:"commit"`
						} `json:"nodes"`
					} `json:"commits"`
				} `json:"repository"`
			} `json:"data"`
		}
		problem = runGhJSON(ctx, gh, root, g.timeout(), &res, "api", "graphql",
			"-f", "query="+q.String(), "-f", "owner="+owner, "-f", "name="+name)
		if problem == nil {
			for _, n := range numbers {
				pr := res.Data.Repository[fmt.Sprintf("p%d", n)]
				if pr == nil {
					out[n] = PRChecks{Cause: fmt.Sprintf("GitHub no devolvió el PR #%d", n)}
					continue
				}
				c := PRChecks{Checks: []CheckResult{}}
				for _, node := range pr.Commits.Nodes {
					if node.Commit.Rollup == nil {
						continue
					}
					for _, ch := range node.Commit.Rollup.Contexts.Nodes {
						if ch.Type == "StatusContext" {
							c.Checks = append(c.Checks, CheckResult{Name: ch.Context, State: ch.State})
						} else if ch.Status != "COMPLETED" || ch.Conclusion == "" {
							c.Checks = append(c.Checks, CheckResult{Name: ch.Name, State: "PENDING"})
						} else {
							c.Checks = append(c.Checks, CheckResult{Name: ch.Name, State: ch.Conclusion})
						}
					}
				}
				out[n] = c
			}
			return out
		}
	}
	for _, n := range numbers {
		out[n] = PRChecks{Cause: ghCause(problem)}
	}
	return out
}

// branchPath escapes each segment of a branch name for a REST path.
func branchPath(branch string) string {
	parts := strings.Split(branch, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

// StageRules reads what GitHub requires to enter a stage (v3.1 Corte 2
// REQ-003, E6): required checks and reviews from the branch rulesets and
// classic protection, and from the Environment only its reviewers and wait
// timer. Whatever cannot be read is an Unread cause, never «no rules».
func (g GitHub) StageRules(ctx context.Context, root, branch, environment string) StageRules {
	var r StageRules
	gh, repo, problem := ghSetup(ctx, root)
	if problem != nil {
		r.Unread = append(r.Unread, ghCause(problem))
		return r
	}
	seen := map[string]bool{}
	require := func(s string) {
		if !seen[s] {
			seen[s] = true
			r.Requires = append(r.Requires, s)
		}
	}
	reviews := func(n int) {
		if n == 1 {
			require("1 revisión aprobada")
		} else if n > 1 {
			require(fmt.Sprintf("%d revisiones aprobadas", n))
		}
	}
	api := func(dst any, path string) *GitHubProblem {
		return runGhJSON(ctx, gh, root, g.timeout(), dst, "api", "repos/"+repo+"/"+path)
	}
	if branch != "" {
		b := branchPath(branch)
		var info struct {
			Protected  bool `json:"protected"`
			Protection struct {
				Enabled *bool `json:"enabled"`
				Checks  struct {
					Contexts []string `json:"contexts"`
				} `json:"required_status_checks"`
			} `json:"protection"`
		}
		var rules []struct {
			Type       string `json:"type"`
			Parameters struct {
				Checks []struct {
					Context string `json:"context"`
				} `json:"required_status_checks"`
				Reviews int `json:"required_approving_review_count"`
			} `json:"parameters"`
		}
		if p := api(&info, "branches/"+b); notFound(p) {
			r.BranchMissing = true
			r.Unread = append(r.Unread, fmt.Sprintf("la rama «%s» no existe en GitHub", branch))
		} else if p != nil {
			r.Unread = append(r.Unread, fmt.Sprintf("no se pudieron leer las reglas de la rama «%s»: %s", branch, ghCause(p)))
		} else if p := api(&rules, "rules/branches/"+b); p != nil {
			r.Unread = append(r.Unread, fmt.Sprintf("no se pudieron leer los rulesets de la rama «%s»: %s", branch, ghCause(p)))
		} else {
			r.Unguarded = !info.Protected && len(rules) == 0
			for _, c := range info.Protection.Checks.Contexts {
				require("check «" + c + "»")
			}
			for _, rule := range rules {
				switch rule.Type {
				case "required_status_checks":
					for _, c := range rule.Parameters.Checks {
						require("check «" + c.Context + "»")
					}
				case "pull_request":
					reviews(rule.Parameters.Reviews)
				}
			}
			if info.Protected && (info.Protection.Enabled == nil || *info.Protection.Enabled) {
				var classic struct {
					Reviews int `json:"required_approving_review_count"`
				}
				if p := api(&classic, "branches/"+b+"/protection/required_pull_request_reviews"); p == nil {
					reviews(classic.Reviews)
				} else if !strings.Contains(p.Detail, "not enabled") && !strings.Contains(p.Detail, "Branch not protected") {
					r.Unread = append(r.Unread, fmt.Sprintf("la protección clásica de «%s» solo deja leer sus revisiones requeridas a un administrador", branch))
				}
			}
		}
	}
	if environment != "" {
		// Only reviewers and the wait timer are decoded: secrets and
		// variables are never read (spec §3).
		var env struct {
			Rules []struct {
				Type      string `json:"type"`
				WaitTimer int    `json:"wait_timer"`
				Reviewers []struct {
					Reviewer struct {
						Login string `json:"login"`
						Slug  string `json:"slug"`
					} `json:"reviewer"`
				} `json:"reviewers"`
			} `json:"protection_rules"`
		}
		if p := api(&env, "environments/"+url.PathEscape(environment)); notFound(p) {
			r.EnvironmentMissing = true
			r.Unread = append(r.Unread, fmt.Sprintf("el Environment «%s» no existe en GitHub", environment))
		} else if p != nil {
			r.Unread = append(r.Unread, fmt.Sprintf("no se pudo leer el Environment «%s»: %s", environment, ghCause(p)))
		} else {
			for _, rule := range env.Rules {
				switch rule.Type {
				case "required_reviewers":
					var names []string
					for _, rv := range rule.Reviewers {
						names = append(names, cmp.Or(rv.Reviewer.Login, rv.Reviewer.Slug))
					}
					require(fmt.Sprintf("revisores del Environment «%s»: %s", environment, strings.Join(names, ", ")))
				case "wait_timer":
					if rule.WaitTimer > 0 {
						require(fmt.Sprintf("espera de %d min", rule.WaitTimer))
					}
				}
			}
		}
	}
	return r
}
