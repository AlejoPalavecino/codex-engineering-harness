package app

import (
	"bytes"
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

	rctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	out, err := gitCommand(rctx, root, "remote", "get-url", "origin").Output()
	cancel()
	remote := strings.TrimSpace(string(out))
	if err != nil || remote == "" {
		return fail(GitHubProblem{Kind: ProblemNoRemote,
			Message: "El proyecto no tiene un remoto origin.",
			Hint:    "Agregalo con git remote add origin https://github.com/<dueño>/<repo>.git."})
	}
	view.Repo = githubRepo(remote)
	if view.Repo == "" {
		return fail(GitHubProblem{Kind: ProblemNotGitHub,
			Message: "El remoto origin no es un repositorio de github.com.",
			Hint:    "Esta vista solo funciona con proyectos alojados en GitHub."})
	}
	gh, err := exec.LookPath("gh")
	if err != nil {
		return fail(GitHubProblem{Kind: ProblemGhMissing,
			Message: "No se encontró GitHub CLI (gh).",
			Hint:    "Instalalo desde https://cli.github.com e iniciá sesión con gh auth login."})
	}

	timeout := g.Timeout
	if timeout <= 0 {
		timeout = ghTimeout
	}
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
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, gh, kind, "list", "--json", ghFields)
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
		return nil, &GitHubProblem{Kind: ProblemNetwork,
			Message: fmt.Sprintf("GitHub no respondió en %s.", timeout),
			Hint:    "Revisá la conexión a internet y volvé a intentar."}
	}
	if err != nil {
		return nil, classifyGhError(err, strings.TrimSpace(stderr.String()))
	}
	var raw []ghItem
	if err := json.Unmarshal(stdout.Bytes(), &raw); err != nil {
		return nil, &GitHubProblem{Kind: ProblemError,
			Message: "gh devolvió una respuesta que no se pudo leer.",
			Hint:    "Actualizá GitHub CLI y volvé a intentar.", Detail: err.Error()}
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
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return ""
	}
	return parts[0] + "/" + parts[1]
}
