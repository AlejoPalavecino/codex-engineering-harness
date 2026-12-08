package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// TraceItem is an epic or a story read from a document's frontmatter
// (v3.1 REQ-001). Fields keep whatever valid data the document has, even
// when it also has problems.
type TraceItem struct {
	ID           string   `json:"id"`
	Type         string   `json:"type"`
	Title        string   `json:"title"`
	Status       string   `json:"status"`
	Path         string   `json:"path"`
	Epic         string   `json:"epic,omitempty"`
	Requirements []string `json:"requirements,omitempty"`
}

// TraceProblem is one reason why an element does not follow the document
// convention, with the path where it was found.
type TraceProblem struct {
	Path    string `json:"path"`
	ID      string `json:"id"`
	Message string `json:"message"`
}

// DocIndex holds the epics and stories of a project and their problems.
type DocIndex struct {
	Epics    []TraceItem    `json:"epics"`
	Stories  []TraceItem    `json:"stories"`
	Problems []TraceProblem `json:"problems"`
	// Unclassified lists the markdown without a type, with a proposal
	// (v3.1 REQ-006).
	Unclassified []UnclassifiedDoc `json:"unclassified"`
}

// UnclassifiedDoc is a markdown file without a type and the frontmatter
// proposed for it. Block is the exact text to copy; the app never writes it.
type UnclassifiedDoc struct {
	Path  string `json:"path"`
	Type  string `json:"type"`
	ID    string `json:"id"`
	Title string `json:"title"`
	Block string `json:"block"`
}

var (
	epicID          = regexp.MustCompile(`^EP-\d{3,}$`)
	storyID         = regexp.MustCompile(`^US-\d{3,}$`)
	qualifiedReqID  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*#REQ-\d{3,}$`)
	traceStatuses   = map[string]bool{"draft": true, "ready": true, "in_progress": true, "done": true, "cancelled": true}
	statusListLabel = "draft, ready, in_progress, done o cancelled"
)

// IndexDocs reads the frontmatter of every listed document and indexes its
// epics and stories. requirements is the set of qualified requirement IDs
// defined by the project's boards; nil means boards were not read, so only
// the format of a requirement is checked. A document that cannot be read or
// is invalid becomes a problem; it never makes the whole index fail.
func IndexDocs(ctx context.Context, root string, requirements map[string]bool) (DocIndex, error) {
	docs, err := ListDocs(ctx, root)
	if err != nil {
		return DocIndex{}, err
	}
	idx := DocIndex{Epics: []TraceItem{}, Stories: []TraceItem{}, Problems: []TraceProblem{}, Unclassified: []UnclassifiedDoc{}}
	var untyped []Doc
	usedIDs := map[string]int{} // id prefix → highest number in use
	for _, entry := range docs {
		doc, err := ReadDoc(root, entry.Path)
		if err != nil {
			// The error may carry an absolute path; the problem names only the
			// project-relative one.
			msg := "no se pudo leer el documento"
			if errors.Is(err, ErrPathOutsideProject) {
				msg = "el documento pasa por un enlace o sale del proyecto"
			}
			idx.Problems = append(idx.Problems, TraceProblem{Path: entry.Path, Message: msg})
			continue
		}
		if doc.Meta != nil {
			if m := proposalID.FindStringSubmatch(doc.Meta.ID); m != nil {
				n, _ := strconv.Atoi(m[2])
				usedIDs[m[1]] = max(usedIDs[m[1]], n)
			}
		}
		if doc.Meta == nil || doc.Meta.Type == "" {
			if !excludedFromProposals(doc.Path) {
				untyped = append(untyped, doc)
			}
			continue
		}
		if doc.Meta.Type != "epic" && doc.Meta.Type != "story" {
			continue // type: doc and other types stay out of the graph
		}
		m := doc.Meta
		item := TraceItem{ID: m.ID, Type: m.Type, Title: m.Title, Status: m.Status, Path: doc.Path}
		if m.Type == "story" {
			item.Epic, item.Requirements = m.Epic, m.Requirements
			idx.Stories = append(idx.Stories, item)
		} else {
			idx.Epics = append(idx.Epics, item)
		}
	}
	byID := func(items []TraceItem) {
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].ID != items[j].ID {
				return items[i].ID < items[j].ID
			}
			return items[i].Path < items[j].Path
		})
	}
	byID(idx.Epics)
	byID(idx.Stories)

	epics := map[string]bool{}
	for _, e := range idx.Epics {
		if epicID.MatchString(e.ID) {
			epics[e.ID] = true
		}
	}
	seen := map[string]string{} // id → first path, across epics and stories
	check := func(it TraceItem, idPattern *regexp.Regexp, idFormat string) {
		add := func(format string, args ...any) {
			idx.Problems = append(idx.Problems, TraceProblem{Path: it.Path, ID: it.ID, Message: fmt.Sprintf(format, args...)})
		}
		fields := []struct{ name, value string }{{"id", it.ID}, {"title", it.Title}, {"status", it.Status}}
		if it.Type == "story" {
			fields = append(fields, struct{ name, value string }{"epic", it.Epic})
		}
		for _, f := range fields {
			if f.value == "" {
				add("falta el campo %s", f.name)
			}
		}
		if it.ID != "" {
			if !idPattern.MatchString(it.ID) {
				add("id con formato inválido: %s (se espera %s)", it.ID, idFormat)
			} else if first, dup := seen[it.ID]; dup {
				add("id %s duplicado en %s y %s", it.ID, first, it.Path)
			} else {
				seen[it.ID] = it.Path
			}
		}
		if it.Status != "" && !traceStatuses[it.Status] {
			add("status desconocido: %s (se espera %s)", it.Status, statusListLabel)
		}
		if it.Epic != "" && !epics[it.Epic] {
			add("épica inexistente: %s", it.Epic)
		}
		for _, req := range it.Requirements {
			switch {
			case !qualifiedReqID.MatchString(req):
				add("requisito con formato inválido: %s (se espera <tablero>#REQ-###)", req)
			case requirements != nil && !requirements[req]:
				add("requisito inexistente: %s", req)
			}
		}
	}
	// Order by path so the first of two duplicates is the earlier path.
	all := append(append([]TraceItem{}, idx.Epics...), idx.Stories...)
	sort.SliceStable(all, func(i, j int) bool { return all[i].Path < all[j].Path })
	for _, it := range all {
		if it.Type == "epic" {
			check(it, epicID, "EP-###")
		} else {
			check(it, storyID, "US-###")
		}
	}
	sortProblems(idx.Problems)
	for _, doc := range untyped { // already in path order
		idx.Unclassified = append(idx.Unclassified, propose(doc, usedIDs))
	}
	return idx, nil
}

var (
	proposalID     = regexp.MustCompile(`^(EP|US|DOC)-(\d{3,})$`)
	proposalPrefix = map[string]string{"epic": "EP", "story": "US", "doc": "DOC"}
	excludedNames  = map[string]bool{"readme.md": true, "changelog.md": true, "agents.md": true, "claude.md": true, "contributing.md": true}
	// A plain YAML scalar the frontmatter parser reads back unchanged.
	plainTitle = regexp.MustCompile(`^[^\s\-?:,\[\]{}#&*!|>'"%@` + "`" + `][^#:]*$`)
)

// excludedFromProposals reports files REQ-006 never lists as unclassified:
// boards and the usual repository files, in any folder.
func excludedFromProposals(rel string) bool {
	name := strings.ToLower(path.Base(rel))
	return strings.HasPrefix(rel, "odd/tasks/") || excludedNames[name] || strings.HasPrefix(name, "license")
}

// propose builds the frontmatter for an untyped document: type by the
// nearest epics/ or stories/ folder (doc otherwise), the next free id of that
// type, the first «# » heading or the file name as title, and status draft.
func propose(doc Doc, used map[string]int) UnclassifiedDoc {
	typ := "doc"
	dirs := strings.Split(path.Dir(doc.Path), "/")
	for i := len(dirs) - 1; i >= 0; i-- {
		if d := strings.ToLower(dirs[i]); d == "epics" || d == "stories" {
			typ = map[string]string{"epics": "epic", "stories": "story"}[d]
			break
		}
	}
	prefix := proposalPrefix[typ]
	used[prefix]++
	id := fmt.Sprintf("%s-%03d", prefix, used[prefix])
	file := strings.TrimSuffix(path.Base(doc.Path), path.Ext(doc.Path))
	title := firstHeading(doc.Body)
	if title == "" {
		title = file
	}
	quoted := yamlTitle(title)
	if quoted == "" {
		title, quoted = file, yamlTitle(file)
		if quoted == "" {
			title, quoted = id, id
		}
	}
	block := fmt.Sprintf("---\ntype: %s\nid: %s\ntitle: %s\nstatus: draft\n---", typ, id, quoted)
	return UnclassifiedDoc{Path: doc.Path, Type: typ, ID: id, Title: title, Block: block}
}

// firstHeading returns the text of the first level-1 ATX heading outside
// fenced code, without closing hashes.
func firstHeading(body string) string {
	fence := ""
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:3]
			continue
		}
		if h, ok := strings.CutPrefix(line, "# "); ok {
			h = strings.TrimSpace(h)
			if trimmed := strings.TrimRight(h, "#"); trimmed != h && (trimmed == "" || strings.HasSuffix(trimmed, " ")) {
				h = strings.TrimSpace(trimmed)
			}
			if h != "" {
				return h
			}
		}
	}
	return ""
}

// yamlTitle writes title as a scalar that both YAML and the frontmatter
// parser read back as title, or "" if it cannot (both quote kinds inside).
func yamlTitle(title string) string {
	switch {
	case plainTitle.MatchString(title) && strings.TrimSpace(title) == title:
		return title
	case !strings.ContainsAny(title, `"\`):
		return `"` + title + `"`
	case !strings.Contains(title, "'"):
		return "'" + title + "'"
	}
	return ""
}

// sortProblems orders problems by path, then ID, then message.
func sortProblems(ps []TraceProblem) {
	sort.SliceStable(ps, func(i, j int) bool {
		if ps[i].Path != ps[j].Path {
			return ps[i].Path < ps[j].Path
		}
		if ps[i].ID != ps[j].ID {
			return ps[i].ID < ps[j].ID
		}
		return ps[i].Message < ps[j].Message
	})
}

// TraceBoard is one board of odd/tasks. Traced is false for a board without
// Trace mode, which contributes tasks but no requirements.
type TraceBoard struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Title  string `json:"title"`
	Traced bool   `json:"traced"`
}

// TraceRequirement is a board requirement with its qualified ID
// (<tablero>#REQ-###) and the text or link of its definition.
type TraceRequirement struct {
	ID    string `json:"id"`
	Board string `json:"board"`
	Text  string `json:"text"`
}

// TraceTask is a board task with its qualified ID and the qualified IDs of
// the requirements it links.
type TraceTask struct {
	ID           string        `json:"id"`
	Board        string        `json:"board"`
	Path         string        `json:"path"`
	Title        string        `json:"title"`
	State        string        `json:"state"`
	Requirements []string      `json:"requirements,omitempty"`
	Evidence     TraceEvidence `json:"evidence"`
}

// TraceGraph is the traceability of a project: epics and stories from the
// documents, requirements and tasks from the boards, and every problem.
type TraceGraph struct {
	DocIndex
	Boards       []TraceBoard       `json:"boards"`
	Requirements []TraceRequirement `json:"requirements"`
	Tasks        []TraceTask        `json:"tasks"`
}

// traceCheckers bounds how many validator processes BuildTrace runs at once.
// Each check is mostly Python starting up. With 50 boards and 500 documents
// (the size the v3.1 spec sets for under 2 s), 4 at a time took 2.1-2.4 s and
// 8 took 1.7-1.9 s on a 20-thread machine.
const traceCheckers = 8

// checkBoards runs the validator once per readable board, a few at a time.
// The result is indexed like boards; without a validator every entry is nil.
func checkBoards(ctx context.Context, root string, v *Validator, boards []Board) []*boardCheck {
	checks := make([]*boardCheck, len(boards))
	if v == nil {
		return checks
	}
	var wg sync.WaitGroup
	slots := make(chan struct{}, traceCheckers)
	for i, b := range boards {
		if b.Error != "" {
			continue
		}
		wg.Add(1)
		go func(i int, rel string) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			c := readBoardCheck(v.CheckCurrent(ctx, root, rel))
			checks[i] = &c
		}(i, b.Path)
	}
	wg.Wait()
	return checks
}

// BuildTrace reads the project's boards and documents and links them by
// qualified ID. Only reads; a board that cannot be read is a problem. With
// a validator, each board is checked once with --current to give every
// task its evidence state; with nil, no evidence is ever current.
func BuildTrace(ctx context.Context, root string, v *Validator) (TraceGraph, error) {
	boards, err := ListBoards(ctx, root)
	if err != nil {
		return TraceGraph{}, err
	}
	g := TraceGraph{Boards: []TraceBoard{}, Requirements: []TraceRequirement{}, Tasks: []TraceTask{}}
	checks := checkBoards(ctx, root, v, boards)
	var problems []TraceProblem
	known := map[string]bool{}
	for i, b := range boards {
		name := strings.TrimSuffix(path.Base(b.Path), path.Ext(b.Path))
		traced := b.TraceMode != ""
		g.Boards = append(g.Boards, TraceBoard{Name: name, Path: b.Path, Title: b.Title, Traced: traced})
		if b.Error != "" {
			problems = append(problems, TraceProblem{Path: b.Path, Message: "no se pudo leer el tablero"})
			continue
		}
		check := checks[i]
		local := map[string]bool{}
		if traced {
			for _, r := range b.Requirements {
				id := name + "#" + r.ID
				local[r.ID], known[id] = true, true
				g.Requirements = append(g.Requirements, TraceRequirement{ID: id, Board: name, Text: r.Text})
			}
		}
		for _, t := range b.Tasks {
			task := TraceTask{ID: name + "#" + t.ID, Board: name, Path: b.Path, Title: t.Title, State: t.State,
				Evidence: taskEvidence(t, b.EvidenceMode, check)}
			if traced {
				for _, req := range t.Requirements {
					if !local[req] {
						problems = append(problems, TraceProblem{Path: b.Path, ID: task.ID, Message: "requisito no definido en el tablero: " + req})
						continue
					}
					task.Requirements = append(task.Requirements, name+"#"+req)
				}
			}
			g.Tasks = append(g.Tasks, task)
		}
	}
	idx, err := IndexDocs(ctx, root, known)
	if err != nil {
		return TraceGraph{}, err
	}
	g.DocIndex = idx
	g.Problems = append(g.Problems, problems...)
	sortProblems(g.Problems)
	return g, nil
}

// TracePullRequest is a PR whose body has a «## Trazabilidad» section, with
// the existing qualified IDs it names (v3.1 REQ-003).
type TracePullRequest struct {
	Number       int      `json:"number"`
	Title        string   `json:"title"`
	State        string   `json:"state"`
	URL          string   `json:"url"`
	MergedAt     string   `json:"mergedAt,omitempty"`
	Tasks        []string `json:"tasks,omitempty"`
	Requirements []string `json:"requirements,omitempty"`
}

// TracePRs is what the traceability tab shows about PRs: how many were read
// out of the limit, the linked ones, their problems, or why there are none.
type TracePRs struct {
	Repo         string             `json:"repo"`
	Read         int                `json:"read"`
	Limit        int                `json:"limit"`
	PullRequests []TracePullRequest `json:"pullRequests"`
	Problems     []TraceProblem     `json:"problems"`
	Problem      *GitHubProblem     `json:"problem"`
}

var (
	htmlComment    = regexp.MustCompile(`(?s)<!--.*?-->`)
	traceHeading   = regexp.MustCompile(`^##\s+Trazabilidad\s*$`)
	traceLine      = regexp.MustCompile(`^(?:[-*]\s+)?(?:\*\*)?(Tareas|Requisitos):(?:\*\*)?(.*)$`)
	qualifiedTrace = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*#(?:TASK|REQ)-\d{3,}$`)
	traceNone      = map[string]bool{"none": true, "ninguna": true, "ninguno": true, "-": true}
)

// parseTraceSection returns the IDs listed in the «Tareas:» and
// «Requisitos:» lines of a PR body's «## Trazabilidad» section, in order and
// without repeats. found is false when the body has no such section. HTML
// comments, such as the template's hints, are ignored.
func parseTraceSection(body string) (ids []string, found bool) {
	lines, found := traceSectionLines(body)
	seen := map[string]bool{}
	for _, line := range lines {
		m := traceLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		for _, tok := range strings.FieldsFunc(m[2], func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
			tok = strings.Trim(tok, "`*")
			if tok == "" || traceNone[strings.ToLower(tok)] || seen[tok] {
				continue
			}
			seen[tok] = true
			ids = append(ids, tok)
		}
	}
	return ids, found
}

// LinkPullRequests links each PR with a trace section to the tasks and
// requirements of g. Unknown or malformed IDs become problems of the PR; a
// PR without the section is left out without a problem.
func LinkPullRequests(g TraceGraph, prs []GitHubPR) ([]TracePullRequest, []TraceProblem) {
	tasks, reqs := map[string]bool{}, map[string]bool{}
	for _, t := range g.Tasks {
		tasks[t.ID] = true
	}
	for _, r := range g.Requirements {
		reqs[r.ID] = true
	}
	links, problems := []TracePullRequest{}, []TraceProblem{}
	for _, pr := range prs {
		ids, found := parseTraceSection(pr.Body)
		if !found {
			continue
		}
		link := TracePullRequest{Number: pr.Number, Title: pr.Title, State: pr.State, URL: pr.URL, MergedAt: pr.MergedAt}
		problem := func(format string, args ...any) {
			problems = append(problems, TraceProblem{Path: pr.URL, ID: fmt.Sprintf("#%d", pr.Number), Message: fmt.Sprintf(format, args...)})
		}
		for _, id := range ids {
			switch {
			case !qualifiedTrace.MatchString(id):
				problem("ID con formato inválido: %s (se espera <tablero>#TASK-### o <tablero>#REQ-###)", id)
			case tasks[id]:
				link.Tasks = append(link.Tasks, id)
			case reqs[id]:
				link.Requirements = append(link.Requirements, id)
			default:
				problem("ID inexistente: %s", id)
			}
		}
		links = append(links, link)
	}
	sortProblems(problems)
	return links, problems
}

// TracePullRequests reads the project's PRs with gh and links them to its
// graph. Without gh, a session or a remote, the result carries the cause
// and no PRs; the graph itself never depends on gh.
func TracePullRequests(ctx context.Context, root string, gh GitHub) (TracePRs, error) {
	g, err := BuildTrace(ctx, root, nil)
	if err != nil {
		return TracePRs{}, err
	}
	list := gh.AllPullRequests(ctx, root)
	res := TracePRs{Repo: list.Repo, Read: len(list.PullRequests), Limit: list.Limit,
		PullRequests: []TracePullRequest{}, Problems: []TraceProblem{}, Problem: list.Problem}
	if list.Problem != nil {
		return res, nil
	}
	res.PullRequests, res.Problems = LinkPullRequests(g, list.PullRequests)
	return res, nil
}

// Evidence states of a task (v3.1 REQ-004).
const (
	EvidenceNone      = "none"
	EvidenceCurrent   = "current"
	EvidenceStale     = "stale"
	EvidenceUnchecked = "unchecked"
)

// TraceEvidence is the evidence state of a task, why it is not current, and
// for quality-v1 boards the declared cases with their recorded status.
type TraceEvidence struct {
	Status string      `json:"status"`
	Cause  string      `json:"cause,omitempty"`
	Cases  []TraceCase `json:"cases,omitempty"`
}

// TraceCase is one Verification case of a quality-v1 task.
type TraceCase struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}

// boardCheck is what one `check --current` run says about a board: either a
// cause that leaves every task unchecked, or the tasks with stale evidence.
type boardCheck struct {
	stale map[string]bool
	cause string
}

// candidateItem is one stale-fingerprint error of taskboard.py; it only
// reports them once the board passed every structural check.
var (
	candidateItem = regexp.MustCompile(`([A-Z][A-Z0-9]*-\d{3,}): candidato(?: o criterio)? cambió; repetir verificación antes de DONE`)
	candidateOnly = regexp.MustCompile(`^ERROR: (?:[A-Z][A-Z0-9]*-\d{3,}: candidato(?: o criterio)? cambió; repetir verificación antes de DONE(?:; |$))+$`)
)

// readBoardCheck turns a validator answer into per-task facts. Anything but
// a clean OK or an answer made only of stale fingerprints leaves the whole
// board unchecked, so a task is never current by default.
func readBoardCheck(v Validity) boardCheck {
	out := strings.TrimSpace(v.Output)
	switch {
	case v.Status == Valid:
		return boardCheck{stale: map[string]bool{}}
	case v.Status == Invalid && candidateOnly.MatchString(out):
		c := boardCheck{stale: map[string]bool{}}
		for _, m := range candidateItem.FindAllStringSubmatch(out, -1) {
			c.stale[m[1]] = true
		}
		return c
	case v.Status == Invalid:
		line, _, _ := strings.Cut(out, "\n")
		return boardCheck{cause: "el tablero no pasa el validador: " + line}
	default:
		cause := v.Cause
		if cause == "" {
			cause = "no se pudo comprobar el tablero"
		}
		return boardCheck{cause: cause}
	}
}

// taskEvidence decides a task's evidence state. c is nil when no validator
// ran. Current needs evidence, a DONE task, a fingerprinting evidence mode
// and a validator answer that does not flag the task.
func taskEvidence(t BoardTask, mode string, c *boardCheck) TraceEvidence {
	var e TraceEvidence
	if mode == "quality-v1" {
		e.Cases = qualityCases(t)
	}
	ev := strings.TrimSpace(t.Evidence)
	switch {
	case ev == "" || strings.EqualFold(ev, "none"):
		e.Status = EvidenceNone
	case t.State != "DONE":
		e.Status, e.Cause = EvidenceStale, "la tarea está en "+t.State+": la evidencia registrada es anterior a su reapertura"
	case mode != "candidate-v1" && mode != "quality-v1":
		e.Status, e.Cause = EvidenceUnchecked, "el tablero no registra huellas (Evidence mode candidate-v1 o quality-v1), así que no hay nada que comparar"
	case c == nil:
		e.Status, e.Cause = EvidenceUnchecked, "no se comprobó con el validador"
	case c.cause != "":
		e.Status, e.Cause = EvidenceUnchecked, c.cause
	case c.stale[t.ID]:
		e.Status, e.Cause = EvidenceStale, "la huella cambió: hay que repetir la verificación"
	default:
		e.Status = EvidenceCurrent
	}
	return e
}

// qualityCases lists a task's Verification cases, sorted by name, with the
// status recorded in its Evidence or not-run. Unreadable JSON gives none.
func qualityCases(t BoardTask) []TraceCase {
	var declared map[string]struct {
		Kind string `json:"kind"`
	}
	if json.Unmarshal([]byte(t.Verification), &declared) != nil || len(declared) == 0 {
		return nil
	}
	var recorded struct {
		Runs map[string]struct {
			Status string `json:"status"`
		} `json:"runs"`
	}
	_ = json.Unmarshal([]byte(t.Evidence), &recorded)
	cases := make([]TraceCase, 0, len(declared))
	for name, d := range declared {
		status := "not-run"
		switch r := recorded.Runs[name].Status; r {
		case "passed", "failed", "incomplete":
			status = r
		}
		cases = append(cases, TraceCase{Name: name, Kind: d.Kind, Status: status})
	}
	sort.Slice(cases, func(i, j int) bool { return cases[i].Name < cases[j].Name })
	return cases
}

// HotfixLine is a «Hotfix: <etapa> — <motivo>» line of a PR's trace
// section (v3.1 Corte 2 REQ-004). Reason is empty when the line has none.
type HotfixLine struct {
	Stage  string `json:"stage"`
	Reason string `json:"reason"`
}

// TraceDirectives are the environment lines of a PR's trace section:
// hotfixes, and the PRs named by «Promoción: #N» and «Back-merge: #N»
// (v3.1 Corte 2 E5), as normalised lines and numbers.
type TraceDirectives struct {
	Hotfixes     []HotfixLine
	Named        []string
	NamedNumbers []int
}

var (
	directiveLine = regexp.MustCompile(`(?i)^(?:[-*]\s+)?(?:\*\*)?(hotfix|promoci[oó]n|back-merge):(?:\*\*)?(.*)$`)
	prNumber      = regexp.MustCompile(`#(\d+)`)
	// The reason follows an em dash, an en dash or a spaced hyphen.
	hotfixSeparator = regexp.MustCompile(`\s*[—–]\s*|\s+-\s+`)
)

// traceSectionLines returns the trimmed lines of body's «## Trazabilidad»
// section without HTML comments, and whether the section exists.
func traceSectionLines(body string) (lines []string, found bool) {
	body = htmlComment.ReplaceAllString(strings.ReplaceAll(body, "\r\n", "\n"), "")
	in := false
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if traceHeading.MatchString(line) {
			in, found = true, true
			continue
		}
		if strings.HasPrefix(line, "#") {
			in = false
			continue
		}
		if in {
			lines = append(lines, line)
		}
	}
	return lines, found
}

// parseTraceDirectives reads the Hotfix, Promoción and Back-merge lines of
// body's trace section.
func parseTraceDirectives(body string) TraceDirectives {
	var d TraceDirectives
	lines, _ := traceSectionLines(body)
	for _, line := range lines {
		m := directiveLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		rest := strings.TrimSpace(m[2])
		switch kind := strings.ToLower(m[1]); kind {
		case "hotfix":
			parts := hotfixSeparator.Split(rest, 2)
			h := HotfixLine{Stage: strings.Trim(strings.TrimSpace(parts[0]), "`*")}
			if len(parts) == 2 {
				h.Reason = strings.TrimSpace(parts[1])
			}
			d.Hotfixes = append(d.Hotfixes, h)
		default:
			label := "Promoción"
			if kind == "back-merge" {
				label = "Back-merge"
			}
			for _, n := range prNumber.FindAllStringSubmatch(rest, -1) {
				num, err := strconv.Atoi(n[1])
				if err != nil {
					continue
				}
				d.Named = append(d.Named, label+": #"+n[1])
				d.NamedNumbers = append(d.NamedNumbers, num)
			}
		}
	}
	return d
}
