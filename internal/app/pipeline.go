package app

import (
	"context"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

// StageHead is the commit that represents a stage, resolved from its signal
// (v3.1 Corte 2 REQ-002). Ref is the branch, the matching tag or the
// Environment. Checked is false when the stage could not be compared with
// the PRs; Cause and Hint then say why and how to fix it.
type StageHead struct {
	Name    string `json:"name"`
	Signal  string `json:"signal"`
	Ref     string `json:"ref"`
	Commit  string `json:"commit,omitempty"`
	Checked bool   `json:"checked"`
	Cause   string `json:"cause,omitempty"`
	Hint    string `json:"hint,omitempty"`
}

// Stage presence of a PR: in it, not in it, or not known.
const (
	StagePresent   = "present"
	StageAbsent    = "absent"
	StageUnchecked = "unchecked"
)

// StageMark says whether a PR is in one stage.
type StageMark struct {
	Stage  string `json:"stage"`
	Status string `json:"status"`
}

// PipelinePR is a merged PR with its presence in every stage, in pipeline
// order. Current is the most advanced stage it is in, or empty. Named lists
// the «Promoción: #N» and «Back-merge: #N» lines of its trace section.
type PipelinePR struct {
	Number      int         `json:"number"`
	Title       string      `json:"title"`
	URL         string      `json:"url"`
	MergedAt    string      `json:"mergedAt"`
	MergeCommit string      `json:"mergeCommit"`
	Base        string      `json:"base"`
	Stages      []StageMark `json:"stages"`
	Current     string      `json:"current"`
	Named       []string    `json:"named,omitempty"`
	Hotfix      *HotfixLine `json:"hotfix,omitempty"`
	// Next is the stage after Current, and Gates what the PR needs to get
	// there (REQ-003). A PR in the last stage has neither.
	Next  string `json:"next,omitempty"`
	Gates []Gate `json:"gates,omitempty"`
}

// PipelineGap is something the pipeline lacks (v3.1 Corte 2 REQ-004): a
// hotfix that has not come back to an earlier stage. Task is the back-merge
// task proposed for the board, ready to copy.
type PipelineGap struct {
	Kind  string `json:"kind"`
	PR    int    `json:"pr"`
	Stage string `json:"stage"`
	Task  string `json:"task"`
}

// GapHotfixBackMerge is a hotfix missing from a stage before the one it
// declares.
const GapHotfixBackMerge = "hotfix-sin-back-merge"

// PipelineDrift is a difference between the environments file and the
// remote (v3.1 Corte 2 REQ-005). The file wins: the app shows the
// difference and corrects nothing. Hint says what to review.
type PipelineDrift struct {
	Kind  string `json:"kind"`
	Level string `json:"level"`
	Stage string `json:"stage"`
	Ref   string `json:"ref"`
	Cause string `json:"cause"`
	Hint  string `json:"hint"`
}

// Drift kinds and levels.
const (
	DriftBranchMissing      = "rama-inexistente"
	DriftEnvironmentMissing = "environment-inexistente"
	DriftTagUnmatched       = "tag-sin-coincidencias"
	DriftBranchUnguarded    = "rama-sin-reglas"

	DriftProblem = "problem"
	DriftWarning = "warning"
)

// Pipeline is where every merged PR stands across the project's stages.
type Pipeline struct {
	Stages       []StageHead     `json:"stages"`
	PullRequests []PipelinePR    `json:"pullRequests"`
	Gaps         []PipelineGap   `json:"gaps"`
	Problems     []TraceProblem  `json:"problems"`
	Drift        []PipelineDrift `json:"drift"`
}

// DeploymentLookup resolves the commit of each GitHub Environment; it is
// GitHub.DeploymentHeads in the app and a stub in tests.
type DeploymentLookup func(ctx context.Context, envs []string) map[string]DeploymentHead

const fetchHint = "Traé los cambios del remoto con git fetch origin y actualizá. La app no lo hace sola porque escribiría en .git."

// BuildPipeline places each merged PR in the stages of env. It only reads
// Git (ls-remote, cat-file, show, rev-list) and asks deploy for deployment
// stages; it never fetches. A stage it cannot compare stays unchecked, and
// every PR is unchecked there: presence is never guessed.
func BuildPipeline(ctx context.Context, root string, env Environments, prs []GitHubPR, deploy DeploymentLookup) Pipeline {
	p := Pipeline{Stages: make([]StageHead, len(env.Stages)), PullRequests: []PipelinePR{}, Gaps: []PipelineGap{}, Problems: []TraceProblem{}, Drift: []PipelineDrift{}}
	for i, s := range env.Stages {
		ref := s.Branch
		switch s.Signal {
		case "tag":
			ref = s.Tag
		case "deployment":
			ref = s.Deployment
		}
		p.Stages[i] = StageHead{Name: s.Name, Signal: s.Signal, Ref: ref}
	}
	uncheckAll := func(cause, hint string) {
		for i := range p.Stages {
			p.Stages[i].Commit, p.Stages[i].Checked, p.Stages[i].Cause, p.Stages[i].Hint = "", false, cause, hint
		}
	}
	reach := make([]map[string]bool, len(p.Stages))

	switch branches, tags, err := lsRemote(ctx, root); {
	case isShallow(ctx, root):
		uncheckAll("el clon es superficial: no tiene toda la historia para comparar",
			"Completá la historia con git fetch --unshallow origin y actualizá.")
	case err != nil:
		uncheckAll("no se pudo leer el remoto origin",
			"Revisá que el proyecto tenga un remoto origin accesible (git ls-remote origin) y actualizá.")
	default:
		p.Drift = remoteDrift(env, branches, tags)
		resolveHeads(ctx, root, p.Stages, branches, tags, deploy)
		for i := range p.Stages {
			if !p.Stages[i].Checked {
				continue
			}
			set, err := reachable(ctx, root, p.Stages[i].Commit)
			if err != nil {
				p.Stages[i].Checked, p.Stages[i].Cause, p.Stages[i].Hint = false, "no se pudo recorrer la historia de la etapa", fetchHint
				continue
			}
			reach[i] = set
		}
	}
	p.PullRequests = placePRs(p.Stages, reach, prs)
	p.Gaps, p.Problems = hotfixes(p.Stages, p.PullRequests, prs)
	return p
}

func branchMissing(stage, branch, where string) PipelineDrift {
	return PipelineDrift{Kind: DriftBranchMissing, Level: DriftProblem, Stage: stage, Ref: branch,
		Cause: fmt.Sprintf("la rama «%s» de la etapa «%s» no existe en %s", branch, stage, where),
		Hint:  "Corregí el nombre en " + environmentsFile + " o creá la rama. La app no cambia ninguno de los dos."}
}

// remoteDrift lists the branches and tag patterns of the file that the
// remote, as ls-remote read it, does not have.
func remoteDrift(env Environments, branches, tags map[string]string) []PipelineDrift {
	out := []PipelineDrift{}
	for _, s := range env.Stages {
		if _, ok := branches[s.Branch]; s.Branch != "" && !ok {
			out = append(out, branchMissing(s.Name, s.Branch, "el remoto origin"))
		}
		if s.Signal != "tag" {
			continue
		}
		matched := false
		for name := range tags {
			if ok, _ := path.Match(s.Tag, name); ok {
				matched = true
				break
			}
		}
		if !matched {
			out = append(out, PipelineDrift{Kind: DriftTagUnmatched, Level: DriftProblem, Stage: s.Name, Ref: s.Tag,
				Cause: fmt.Sprintf("ningún tag del remoto coincide con «%s» de la etapa «%s»", s.Tag, s.Name),
				Hint:  "Corregí el patrón en " + environmentsFile + " o creá el primer tag de la etapa. La app no cambia ninguno de los dos."})
		}
	}
	return out
}

// AddDrift adds what GitHub says differs from the file (REQ-005): a missing
// branch or Environment is a problem and a branch with neither protection
// nor rulesets is a warning. Rules that could not be read add nothing:
// a difference is never guessed. Drift ends up in stage order.
func AddDrift(ctx context.Context, p *Pipeline, env Environments, rules func(ctx context.Context, branch, environment string) StageRules) {
	if rules == nil {
		return
	}
	has := map[[2]string]bool{}
	for _, d := range p.Drift {
		has[[2]string{d.Kind, d.Stage}] = true
	}
	for _, s := range env.Stages {
		if s.Branch == "" && s.Deployment == "" {
			continue
		}
		r := rules(ctx, s.Branch, s.Deployment)
		if r.BranchMissing && !has[[2]string{DriftBranchMissing, s.Name}] {
			p.Drift = append(p.Drift, branchMissing(s.Name, s.Branch, "GitHub"))
		}
		if r.EnvironmentMissing {
			p.Drift = append(p.Drift, PipelineDrift{Kind: DriftEnvironmentMissing, Level: DriftProblem, Stage: s.Name, Ref: s.Deployment,
				Cause: fmt.Sprintf("el Environment «%s» de la etapa «%s» no existe en GitHub", s.Deployment, s.Name),
				Hint:  "Corregí el nombre en " + environmentsFile + " o crealo en Settings → Environments del repositorio. La app no cambia ninguno de los dos."})
		}
		if r.Unguarded {
			p.Drift = append(p.Drift, PipelineDrift{Kind: DriftBranchUnguarded, Level: DriftWarning, Stage: s.Name, Ref: s.Branch,
				Cause: fmt.Sprintf("la rama «%s» de la etapa «%s» no tiene protección ni rulesets: se puede empujar sin pasar por un PR", s.Branch, s.Name),
				Hint:  "Si la etapa lo necesita, agregá un ruleset que exija PR y los checks del CI. Es un aviso: el pipeline funciona igual."})
		}
	}
	order := map[string]int{}
	for i, s := range env.Stages {
		order[s.Name] = i
	}
	slices.SortStableFunc(p.Drift, func(a, b PipelineDrift) int { return order[a.Stage] - order[b.Stage] })
}

// resolveHeads sets the commit of each stage and checks it is in the clone.
func resolveHeads(ctx context.Context, root string, heads []StageHead, branches, tags map[string]string, deploy DeploymentLookup) {
	var envs []string
	for _, h := range heads {
		if h.Signal == "deployment" {
			envs = append(envs, h.Ref)
		}
	}
	var deployed map[string]DeploymentHead
	if len(envs) > 0 && deploy != nil {
		deployed = deploy(ctx, envs)
	}

	// Tag candidates need their commit dates, so collect every commit to
	// look up in one pass.
	var wanted []string
	for i := range heads {
		h := &heads[i]
		switch h.Signal {
		case "branch":
			if sha, ok := branches[h.Ref]; ok {
				h.Commit = sha
			} else {
				h.Cause, h.Hint = fmt.Sprintf("la rama %s no existe en el remoto origin", h.Ref), "Revisá el nombre de la rama en "+environmentsFile+"."
			}
		case "deployment":
			d, ok := deployed[h.Ref]
			switch {
			case !ok:
				h.Cause = "no se pudo consultar el Environment en GitHub"
			case d.Commit == "":
				h.Cause = d.Cause
			default:
				h.Commit = d.Commit
			}
		case "tag":
			for name, sha := range tags {
				if ok, _ := path.Match(h.Ref, name); ok {
					wanted = append(wanted, sha)
				}
			}
		}
		if h.Commit != "" {
			wanted = append(wanted, h.Commit)
		}
	}
	local, err := localCommits(ctx, root, wanted)
	if err != nil {
		for i := range heads {
			heads[i].Commit, heads[i].Checked, heads[i].Cause, heads[i].Hint = "", false, "no se pudo leer la historia local", fetchHint
		}
		return
	}

	for i := range heads {
		h := &heads[i]
		if h.Signal == "tag" {
			pickTag(h, tags, local)
			continue
		}
		if h.Commit == "" {
			continue
		}
		if _, ok := local[h.Commit]; !ok {
			h.Cause, h.Hint = fmt.Sprintf("el commit de %s (%s) no está en este clon", h.Ref, short(h.Commit)), fetchHint
			h.Commit = ""
			continue
		}
		h.Checked = true
	}
}

// pickTag resolves a tag stage to the matching tag whose commit is newest,
// breaking ties by tag name. If any candidate is missing locally its date
// is unknown, so the stage stays unchecked rather than picking an older tag.
func pickTag(h *StageHead, tags map[string]string, local map[string]int64) {
	pattern := h.Ref
	var best string
	var bestTime int64
	for name, sha := range tags {
		if ok, _ := path.Match(pattern, name); !ok {
			continue
		}
		t, ok := local[sha]
		if !ok {
			h.Cause, h.Hint = fmt.Sprintf("el tag %s (%s) no está en este clon", name, short(sha)), "Traé los tags con git fetch --tags origin y actualizá. La app no lo hace sola porque escribiría en .git."
			return
		}
		if best == "" || t > bestTime || (t == bestTime && name > best) {
			best, bestTime = name, t
		}
	}
	if best == "" {
		h.Cause, h.Hint = fmt.Sprintf("ningún tag del remoto coincide con %s", pattern), "Revisá el patrón en "+environmentsFile+"."
		return
	}
	h.Ref, h.Commit, h.Checked = best, tags[best], true
}

func short(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

// placePRs marks every merged PR in every stage. A PR is in a stage when
// its merge commit is reachable from the stage, or when a PR that is in the
// stage names it (E5); the second rule is applied until nothing changes, so
// chains of cherry-picks are followed.
func placePRs(stages []StageHead, reach []map[string]bool, prs []GitHubPR) []PipelinePR {
	out := []PipelinePR{}
	index := map[int]int{}
	var names [][]int
	for _, pr := range prs {
		if pr.MergeCommit == "" {
			continue // open, closed unmerged, or unknown commit
		}
		d := parseTraceDirectives(pr.Body)
		pp := PipelinePR{Number: pr.Number, Title: pr.Title, URL: pr.URL, MergedAt: pr.MergedAt,
			MergeCommit: pr.MergeCommit, Base: pr.BaseRef, Named: d.Named, Stages: make([]StageMark, len(stages))}
		for i, s := range stages {
			status := StageUnchecked
			if s.Checked && reach[i] != nil {
				status = StageAbsent
				if reach[i][pr.MergeCommit] {
					status = StagePresent
				}
			}
			pp.Stages[i] = StageMark{Stage: s.Name, Status: status}
		}
		index[pr.Number] = len(out)
		out = append(out, pp)
		names = append(names, d.NamedNumbers)
	}
	for changed := true; changed; {
		changed = false
		for i := range out {
			for _, n := range names[i] {
				j, ok := index[n]
				if !ok {
					continue
				}
				for s := range stages {
					if out[i].Stages[s].Status == StagePresent && out[j].Stages[s].Status == StageAbsent {
						out[j].Stages[s].Status = StagePresent
						changed = true
					}
				}
			}
		}
	}
	for i := range out {
		for _, m := range out[i].Stages {
			if m.Status == StagePresent {
				out[i].Current = m.Stage
			}
		}
	}
	return out
}

// StageOfAll returns the most advanced stage that every listed PR is in:
// where a story or a task stands (v3.1 Corte 2 REQ-002). It is empty when
// the list is empty, names an unknown PR, or no stage holds them all.
func (p Pipeline) StageOfAll(numbers []int) string {
	if len(numbers) == 0 {
		return ""
	}
	byNumber := map[int]PipelinePR{}
	for _, pr := range p.PullRequests {
		byNumber[pr.Number] = pr
	}
	best := ""
	for s := range p.Stages {
		all := true
		for _, n := range numbers {
			pr, ok := byNumber[n]
			if !ok || pr.Stages[s].Status != StagePresent {
				all = false
				break
			}
		}
		if all {
			best = p.Stages[s].Name
		}
	}
	return best
}

// hotfixes marks each merged PR's valid hotfix line and lists a back-merge
// gap for every earlier stage it is known to be missing from. A stage that
// could not be checked is never a gap: it is already shown as unchecked.
// Invalid lines, and Promoción or Back-merge lines naming a PR that was not
// read, are problems of the PR.
func hotfixes(stages []StageHead, placed []PipelinePR, prs []GitHubPR) ([]PipelineGap, []TraceProblem) {
	gaps, problems := []PipelineGap{}, []TraceProblem{}
	stageIndex := map[string]int{}
	for i, s := range stages {
		stageIndex[s.Name] = i
	}
	read := map[int]bool{}
	for _, pr := range prs {
		read[pr.Number] = true
	}
	byNumber := map[int]int{}
	for i, pp := range placed {
		byNumber[pp.Number] = i
	}
	for _, pr := range prs {
		problem := func(msg string) {
			problems = append(problems, TraceProblem{Path: pr.URL, ID: fmt.Sprintf("#%d", pr.Number), Message: msg})
		}
		d := parseTraceDirectives(pr.Body)
		var valid *HotfixLine
		for _, h := range d.Hotfixes {
			_, known := stageIndex[h.Stage]
			switch {
			case h.Reason == "":
				problem("Hotfix sin motivo: se espera «Hotfix: <etapa> — <motivo>»")
			case !known:
				problem("Hotfix con una etapa que no existe: " + h.Stage)
			case valid == nil:
				h := h
				valid = &h
			}
		}
		for i, n := range d.NamedNumbers {
			if !read[n] {
				problem(d.Named[i] + " nombra un PR que no está entre los PRs leídos")
			}
		}
		j, merged := byNumber[pr.Number]
		if valid == nil || !merged {
			continue
		}
		placed[j].Hotfix = valid
		for s := 0; s < stageIndex[valid.Stage]; s++ {
			if placed[j].Stages[s].Status == StageAbsent {
				gaps = append(gaps, PipelineGap{Kind: GapHotfixBackMerge, PR: pr.Number, Stage: stages[s].Name,
					Task: backMergeTask(pr, stages[s].Name)})
			}
		}
	}
	return gaps, problems
}

// backMergeTask proposes the TTP task that brings a hotfix back to a stage.
// The PR title is untrusted: it is flattened to one line so it can never
// open a heading or a field of its own.
func backMergeTask(pr GitHubPR, stage string) string {
	title := strings.Join(strings.Fields(pr.Title), " ")
	if r := []rune(title); len(r) > 120 {
		title = string(r[:120]) + "…"
	}
	return fmt.Sprintf(`### TASK-XXX — Back-merge del hotfix #%[1]d a %[2]s
- **State:** READY
- **Depends on:** none
- **Owner:** chuli_worker
- **Verification:** {"back-merge":{"kind":"review","target":"pestaña Entornos de Chuli App: el hotfix #%[1]d figura en %[2]s"}}
- **Acceptance:** El cambio del hotfix #%[1]d (%[3]s) está en la etapa %[2]s.
- **Evidence:** none
- **Blocker:** none
`, pr.Number, stage, title)
}

// Gate states (v3.1 Corte 2 REQ-003). A gate is met only when checked.
const (
	GateMet       = "met"
	GatePending   = "pending"
	GateFailed    = "failed"
	GateUnchecked = "unchecked"
)

// Gate kinds: the PR's CI, the evidence of its tasks and the rules of the
// next stage.
const (
	GateCI       = "ci"
	GateEvidence = "evidence"
	GateRules    = "rules"
)

// Gate is one thing a PR needs to move to its next stage. Source says where
// it is read: "github" or "tablero". Details lists what is missing or what
// GitHub will require; Cause says why it is not met.
type Gate struct {
	Kind    string   `json:"kind"`
	Source  string   `json:"source"`
	Status  string   `json:"status"`
	Details []string `json:"details,omitempty"`
	Cause   string   `json:"cause,omitempty"`
}

// CheckResult is one check of a PR's last commit, with GitHub's conclusion
// or state, or PENDING while it runs.
type CheckResult struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

// PRChecks are the checks of a PR, or the cause they could not be read.
type PRChecks struct {
	Checks []CheckResult `json:"checks"`
	Cause  string        `json:"cause,omitempty"`
}

// StageRules is what GitHub requires to enter a stage, and the causes of
// whatever could not be read. BranchMissing and EnvironmentMissing mean
// GitHub answered 404 for them; Unguarded means it answered that the branch
// has neither classic protection nor rulesets (REQ-005). None is ever set
// from a failed read.
type StageRules struct {
	Requires           []string `json:"requires,omitempty"`
	Unread             []string `json:"unread,omitempty"`
	BranchMissing      bool     `json:"branchMissing,omitempty"`
	EnvironmentMissing bool     `json:"environmentMissing,omitempty"`
	Unguarded          bool     `json:"unguarded,omitempty"`
}

// MemoRules reads the rules of each branch and Environment pair once, so
// AddDrift and AddGates share them within a refresh.
func MemoRules(read func(ctx context.Context, branch, environment string) StageRules) func(context.Context, string, string) StageRules {
	seen := map[[2]string]StageRules{}
	return func(ctx context.Context, branch, environment string) StageRules {
		key := [2]string{branch, environment}
		if r, ok := seen[key]; ok {
			return r
		}
		r := read(ctx, branch, environment)
		seen[key] = r
		return r
	}
}

// GateReaders read GitHub for the gates: GitHub.PRChecks and
// GitHub.StageRules in the app, stubs in tests. A nil reader leaves its
// gates unchecked.
type GateReaders struct {
	Checks func(ctx context.Context, numbers []int) map[int]PRChecks
	Rules  func(ctx context.Context, branch, environment string) StageRules
}

// gateChecksLimit bounds how many PRs get their checks read per refresh.
const gateChecksLimit = 50

var (
	checkFailed = map[string]bool{"FAILURE": true, "ERROR": true, "CANCELLED": true, "TIMED_OUT": true, "ACTION_REQUIRED": true, "STARTUP_FAILURE": true}
	checkPassed = map[string]bool{"SUCCESS": true, "NEUTRAL": true, "SKIPPED": true}
)

// AddGates sets, for each PR that is not in the last stage, its next stage
// and its gates toward it (v3.1 Corte 2 REQ-003). linked holds the tasks
// each PR names, with their evidence. Rules are read once per stage.
func AddGates(ctx context.Context, p *Pipeline, env Environments, linked map[int][]TraceTask, r GateReaders) {
	index := map[string]int{}
	for i, s := range env.Stages {
		index[s.Name] = i
	}
	var numbers []int
	for i := range p.PullRequests {
		pr := &p.PullRequests[i]
		next := 0
		if pr.Current != "" {
			next = index[pr.Current] + 1
		}
		if next >= len(env.Stages) {
			continue
		}
		pr.Next = env.Stages[next].Name
		if len(numbers) < gateChecksLimit {
			numbers = append(numbers, pr.Number)
		}
	}
	checks := map[int]PRChecks{}
	if r.Checks != nil && len(numbers) > 0 {
		checks = r.Checks(ctx, numbers)
	}
	asked := map[int]bool{}
	for _, n := range numbers {
		asked[n] = true
	}
	rules := map[string]Gate{}
	for i := range p.PullRequests {
		pr := &p.PullRequests[i]
		if pr.Next == "" {
			continue
		}
		ci := Gate{Kind: GateCI, Source: "github", Status: GateUnchecked, Cause: "GitHub no devolvió los checks de este PR"}
		if !asked[pr.Number] {
			ci.Cause = fmt.Sprintf("se leen los checks de los %d PRs más recientes que pueden avanzar", gateChecksLimit)
		} else if c, ok := checks[pr.Number]; ok {
			ci = ciGate(c)
		}
		rg, ok := rules[pr.Next]
		if !ok {
			rg = rulesGate(ctx, env.Stages[index[pr.Next]], r.Rules)
			rules[pr.Next] = rg
		}
		pr.Gates = []Gate{ci, evidenceGate(linked[pr.Number]), rg}
	}
}

func ciGate(c PRChecks) Gate {
	g := Gate{Kind: GateCI, Source: "github", Status: GateUnchecked}
	switch {
	case c.Cause != "":
		g.Cause = c.Cause
		return g
	case len(c.Checks) == 0:
		g.Cause = "el PR no tiene checks"
		return g
	}
	failed, pending := map[string]bool{}, map[string]bool{}
	for _, ch := range c.Checks {
		switch {
		case checkFailed[ch.State]:
			failed[ch.Name] = true
		case !checkPassed[ch.State]:
			pending[ch.Name] = true
		}
	}
	g.Status = GateMet
	for _, name := range slices.Sorted(maps.Keys(failed)) {
		g.Details = append(g.Details, "falló: "+name)
	}
	for _, name := range slices.Sorted(maps.Keys(pending)) {
		if !failed[name] {
			g.Details = append(g.Details, "sin terminar: "+name)
		}
	}
	switch {
	case len(failed) > 0:
		g.Status = GateFailed
	case len(pending) > 0:
		g.Status = GatePending
	}
	return g
}

// evidenceGate combines the evidence of a PR's tasks: the worst state wins,
// and it is met only when every task is current.
func evidenceGate(tasks []TraceTask) Gate {
	g := Gate{Kind: GateEvidence, Source: "tablero", Status: GateMet}
	if len(tasks) == 0 {
		g.Status, g.Cause = GateUnchecked, "el PR no nombra tareas en su sección ## Trazabilidad"
		return g
	}
	worst := map[string]int{EvidenceCurrent: 0, EvidenceNone: 1, EvidenceUnchecked: 2, EvidenceStale: 3}
	rank := 0
	for _, t := range tasks {
		s := t.Evidence.Status
		if s != EvidenceCurrent {
			g.Details = append(g.Details, t.ID+": "+s)
		}
		if w, ok := worst[s]; !ok {
			rank = max(rank, 2)
		} else {
			rank = max(rank, w)
		}
	}
	switch rank {
	case 1:
		g.Status = GatePending
	case 2:
		g.Status, g.Cause = GateUnchecked, "alguna tarea tiene la evidencia sin comprobar"
	case 3:
		g.Status = GateFailed
	}
	return g
}

// rulesGate reads what GitHub requires to enter stage s. Rules apply to the
// promotion, so they are pending until there are none; anything unread
// leaves the gate unchecked.
func rulesGate(ctx context.Context, s Stage, read func(context.Context, string, string) StageRules) Gate {
	g := Gate{Kind: GateRules, Source: "github", Status: GateUnchecked}
	switch {
	case s.Signal == "tag":
		g.Cause = fmt.Sprintf("la etapa «%s» se sigue por tag: no hay rama ni Environment cuyas reglas leer", s.Name)
		return g
	case read == nil:
		g.Cause = "no se pudo consultar GitHub"
		return g
	}
	rules := read(ctx, s.Branch, s.Deployment)
	g.Details = rules.Requires
	switch {
	case len(rules.Unread) > 0:
		g.Cause = strings.Join(rules.Unread, "; ")
	case len(rules.Requires) > 0:
		g.Status, g.Cause = GatePending, fmt.Sprintf("GitHub lo va a exigir al promover a «%s»", s.Name)
	default:
		g.Status = GateMet
	}
	return g
}
