package app

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"strconv"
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
}

// Pipeline is where every merged PR stands across the project's stages.
type Pipeline struct {
	Stages       []StageHead    `json:"stages"`
	PullRequests []PipelinePR   `json:"pullRequests"`
	Problems     []TraceProblem `json:"problems"`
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
	p := Pipeline{Stages: make([]StageHead, len(env.Stages)), PullRequests: []PipelinePR{}, Problems: []TraceProblem{}}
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
	return p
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

// namedLine matches «Promoción: #N» and «Back-merge: #N» lines of a trace
// section, with the same decorations parseTraceSection accepts.
var namedLine = regexp.MustCompile(`(?i)^[-*\s]*\**\s*(promoci[oó]n|back-merge)\s*:?\**\s*:?\s*(.*)$`)
var prNumber = regexp.MustCompile(`#(\d+)`)

// namedPRs returns the PRs named by «Promoción:» and «Back-merge:» lines
// inside the «## Trazabilidad» section of body, as normalised lines and
// numbers. HTML comments and other sections are ignored.
func namedPRs(body string) (lines []string, numbers []int) {
	body = htmlComment.ReplaceAllString(strings.ReplaceAll(body, "\r\n", "\n"), "")
	in := false
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if traceHeading.MatchString(line) {
			in = true
			continue
		}
		if strings.HasPrefix(line, "#") {
			in = false
			continue
		}
		m := namedLine.FindStringSubmatch(line)
		if !in || m == nil {
			continue
		}
		kind := "Promoción"
		if strings.EqualFold(m[1], "back-merge") {
			kind = "Back-merge"
		}
		for _, n := range prNumber.FindAllStringSubmatch(m[2], -1) {
			num, err := strconv.Atoi(n[1])
			if err != nil {
				continue
			}
			lines = append(lines, kind+": #"+n[1])
			numbers = append(numbers, num)
		}
	}
	return lines, numbers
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
		lines, nums := namedPRs(pr.Body)
		pp := PipelinePR{Number: pr.Number, Title: pr.Title, URL: pr.URL, MergedAt: pr.MergedAt,
			MergeCommit: pr.MergeCommit, Base: pr.BaseRef, Named: lines, Stages: make([]StageMark, len(stages))}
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
		names = append(names, nums)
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
