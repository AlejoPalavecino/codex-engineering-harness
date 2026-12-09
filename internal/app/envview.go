package app

import (
	"context"
	"slices"
)

// EnvironmentsSource is what the Entornos tab reads from GitHub: GitHub in
// the app, a stub in tests. Every method only reads.
type EnvironmentsSource interface {
	AllPullRequests(ctx context.Context, root string) GitHubPRs
	DeploymentHeads(ctx context.Context, root string, envs []string) map[string]DeploymentHead
	PRChecks(ctx context.Context, root string, numbers []int) map[int]PRChecks
	StageRules(ctx context.Context, root, branch, environment string) StageRules
}

// EnvironmentsView is what the Entornos tab shows (v3.1 Corte 2 REQ-007):
// the file as read and, when it has at least two valid stages, the pipeline
// with its gates and drift. Linked holds the tasks each PR names and Tasks
// those tasks with their evidence. Problem is why GitHub could not be read,
// with the same cause and fix as the GitHub tab.
type EnvironmentsView struct {
	File     Environments     `json:"file"`
	Pipeline *Pipeline        `json:"pipeline"`
	Repo     string           `json:"repo"`
	Read     int              `json:"read"`
	Limit    int              `json:"limit"`
	Linked   map[int][]string `json:"linked"`
	Tasks    []TraceTask      `json:"tasks"`
	Problem  *GitHubProblem   `json:"problem"`
}

// BuildEnvironmentsView reads the environments file and, if it is usable,
// places the project's PRs in its stages with their gates and drift. v
// checks the boards for the evidence gate; nil leaves it unchecked.
func BuildEnvironmentsView(ctx context.Context, root string, src EnvironmentsSource, v *Validator) (EnvironmentsView, error) {
	env, err := ReadEnvironments(root)
	view := EnvironmentsView{File: env, Linked: map[int][]string{}, Tasks: []TraceTask{}}
	if err != nil || !env.Found || len(env.Stages) < 2 {
		return view, err
	}
	g, err := BuildTrace(ctx, root, v)
	if err != nil {
		return view, err
	}

	list := src.AllPullRequests(ctx, root)
	view.Repo, view.Read, view.Limit, view.Problem = list.Repo, len(list.PullRequests), list.Limit, list.Problem
	if list.Problem != nil {
		// Nothing else is asked of GitHub: it would fail the same way.
		none := func(context.Context, []string) map[string]DeploymentHead { return nil }
		p := BuildPipeline(ctx, root, env, nil, none)
		for i := range p.Stages {
			p.Stages[i].Commit, p.Stages[i].Checked = "", false
			p.Stages[i].Cause, p.Stages[i].Hint = list.Problem.Message, list.Problem.Hint
		}
		view.Pipeline = &p
		return view, nil
	}

	deploy := func(ctx context.Context, envs []string) map[string]DeploymentHead {
		return src.DeploymentHeads(ctx, root, envs)
	}
	p := BuildPipeline(ctx, root, env, list.PullRequests, deploy)

	tasks := map[string]TraceTask{}
	for _, t := range g.Tasks {
		tasks[t.ID] = t
	}
	links, _ := LinkPullRequests(g, list.PullRequests)
	linked := map[int][]TraceTask{}
	for _, l := range links {
		for _, id := range l.Tasks {
			linked[l.Number] = append(linked[l.Number], tasks[id])
			view.Linked[l.Number] = append(view.Linked[l.Number], id)
			if !slices.ContainsFunc(view.Tasks, func(t TraceTask) bool { return t.ID == id }) {
				view.Tasks = append(view.Tasks, tasks[id])
			}
		}
	}

	rules := MemoRules(func(ctx context.Context, branch, environment string) StageRules {
		return src.StageRules(ctx, root, branch, environment)
	})
	AddDrift(ctx, &p, env, rules)
	AddGates(ctx, &p, env, linked, GateReaders{
		Checks: func(ctx context.Context, numbers []int) map[int]PRChecks { return src.PRChecks(ctx, root, numbers) },
		Rules:  rules,
	})
	view.Pipeline = &p
	return view, nil
}

// BuildLevels places the project on the staircase of REQ-006, reading the
// rules and the checks of the newest merged PRs through src.
func BuildLevels(ctx context.Context, root string, src EnvironmentsSource) ProjectLevels {
	return DetectLevels(ctx, root, LevelReaders{
		Rules: func(ctx context.Context, branch, environment string) StageRules {
			return src.StageRules(ctx, root, branch, environment)
		},
		Checks: func(ctx context.Context) ([]string, string) {
			list := src.AllPullRequests(ctx, root)
			if list.Problem != nil {
				return nil, ghCause(list.Problem)
			}
			return RecentChecks(ctx, list.PullRequests, func(ctx context.Context, numbers []int) map[int]PRChecks {
				return src.PRChecks(ctx, root, numbers)
			})
		},
	})
}
