package app

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func traceIDs(items []TraceItem) []string {
	var ids []string
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	return ids
}

// v3.1 REQ-001: valid epics and stories are indexed wherever they live.
func TestIndexDocsBuildsEpicsAndStories(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "docs/product/epics/EP-001.md", "---\nid: EP-001\ntype: epic\ntitle: Reservas\nstatus: in_progress\n---\n# Reservas\n")
	writeFile(t, repo, "docs/product/stories/US-001.md", "---\nid: US-001\ntype: story\ntitle: Reservar un turno\nstatus: ready\nepic: EP-001\nrequirements: [reservas#REQ-001]\n---\n")
	writeFile(t, repo, "otro/US-002.md", "---\nid: US-002\ntype: story\ntitle: Cancelar\nstatus: draft\nepic: EP-001\n---\n")
	writeFile(t, repo, "docs/guia.md", "---\nid: DOC-001\ntype: doc\ntitle: Guía\nstatus: done\n---\n")
	writeFile(t, repo, "docs/libre.md", "# Sin frontmatter\n")

	idx, err := IndexDocs(context.Background(), repo, map[string]bool{"reservas#REQ-001": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Problems) != 0 {
		t.Fatalf("problemas inesperados: %+v", idx.Problems)
	}
	wantEpic := TraceItem{ID: "EP-001", Type: "epic", Title: "Reservas", Status: "in_progress", Path: "docs/product/epics/EP-001.md"}
	if len(idx.Epics) != 1 || !reflect.DeepEqual(idx.Epics[0], wantEpic) {
		t.Fatalf("epics = %+v", idx.Epics)
	}
	if got := traceIDs(idx.Stories); !reflect.DeepEqual(got, []string{"US-001", "US-002"}) {
		t.Fatalf("stories = %v", got)
	}
	s := idx.Stories[0]
	if s.Epic != "EP-001" || !reflect.DeepEqual(s.Requirements, []string{"reservas#REQ-001"}) || s.Path != "docs/product/stories/US-001.md" {
		t.Fatalf("story = %+v", s)
	}
}

// v3.1 REQ-001: every invalid document is listed with its path and the exact
// reason, and its valid data stays in the index.
func TestIndexDocsReportsProblems(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "e/EP-001.md", "---\nid: EP-001\ntype: epic\ntitle: Base\nstatus: done\n---\n")
	writeFile(t, repo, "e/sin-titulo.md", "---\nid: EP-002\ntype: epic\nstatus: done\n---\n")
	writeFile(t, repo, "e/mal-id.md", "---\nid: EPIC-3\ntype: epic\ntitle: Mal id\nstatus: done\n---\n")
	writeFile(t, repo, "e/dup.md", "---\nid: EP-001\ntype: epic\ntitle: Duplicada\nstatus: done\n---\n")
	writeFile(t, repo, "s/estado.md", "---\nid: US-001\ntype: story\ntitle: Estado raro\nstatus: wip\nepic: EP-001\n---\n")
	writeFile(t, repo, "s/sin-epica.md", "---\nid: US-002\ntype: story\ntitle: Sin épica\nstatus: draft\n---\n")
	writeFile(t, repo, "s/epica-falsa.md", "---\nid: US-003\ntype: story\ntitle: Épica falsa\nstatus: draft\nepic: EP-099\n---\n")
	writeFile(t, repo, "s/req.md", "---\nid: US-004\ntype: story\ntitle: Requisitos\nstatus: draft\nepic: EP-001\nrequirements:\n  - reservas#REQ-001\n  - reservas#REQ-404\n  - REQ-001\n---\n")
	writeFile(t, repo, "s/historia-id.md", "---\nid: EP-005\ntype: story\ntitle: Id de épica\nstatus: draft\nepic: EP-001\n---\n")

	idx, err := IndexDocs(context.Background(), repo, map[string]bool{"reservas#REQ-001": true})
	if err != nil {
		t.Fatal(err)
	}
	want := []TraceProblem{
		{Path: "e/dup.md", ID: "EP-001", Message: "id EP-001 duplicado en e/EP-001.md y e/dup.md"},
		{Path: "e/mal-id.md", ID: "EPIC-3", Message: "id con formato inválido: EPIC-3 (se espera EP-###)"},
		{Path: "e/sin-titulo.md", ID: "EP-002", Message: "falta el campo title"},
		{Path: "s/epica-falsa.md", ID: "US-003", Message: "épica inexistente: EP-099"},
		{Path: "s/estado.md", ID: "US-001", Message: "status desconocido: wip (se espera draft, ready, in_progress, done o cancelled)"},
		{Path: "s/historia-id.md", ID: "EP-005", Message: "id con formato inválido: EP-005 (se espera US-###)"},
		{Path: "s/req.md", ID: "US-004", Message: "requisito con formato inválido: REQ-001 (se espera <tablero>#REQ-###)"},
		{Path: "s/req.md", ID: "US-004", Message: "requisito inexistente: reservas#REQ-404"},
		{Path: "s/sin-epica.md", ID: "US-002", Message: "falta el campo epic"},
	}
	if !reflect.DeepEqual(idx.Problems, want) {
		t.Fatalf("problemas:\n got %s\nwant %s", fmtProblems(idx.Problems), fmtProblems(want))
	}
	// Documents with problems keep their valid data in the index.
	if got := traceIDs(idx.Epics); !reflect.DeepEqual(got, []string{"EP-001", "EP-001", "EP-002", "EPIC-3"}) {
		t.Errorf("epics = %v", got)
	}
	if got := traceIDs(idx.Stories); !reflect.DeepEqual(got, []string{"EP-005", "US-001", "US-002", "US-003", "US-004"}) {
		t.Errorf("stories = %v", got)
	}
	for _, s := range idx.Stories {
		if s.ID == "US-001" && (s.Title != "Estado raro" || s.Status != "wip" || s.Epic != "EP-001") {
			t.Errorf("la historia con status desconocido perdió datos: %+v", s)
		}
	}
}

// Without the board index (nil), requirement existence is not judged yet,
// but the qualified format still is.
func TestIndexDocsSkipsRequirementExistenceWithoutBoards(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "EP-001.md", "---\nid: EP-001\ntype: epic\ntitle: Base\nstatus: done\n---\n")
	writeFile(t, repo, "US-001.md", "---\nid: US-001\ntype: story\ntitle: H\nstatus: done\nepic: EP-001\nrequirements: [x#REQ-001]\n---\n")
	idx, err := IndexDocs(context.Background(), repo, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Problems) != 0 {
		t.Fatalf("problemas = %+v", idx.Problems)
	}
}

func fmtProblems(ps []TraceProblem) string {
	var b strings.Builder
	for _, p := range ps {
		b.WriteString("\n  " + p.Path + " | " + p.ID + " | " + p.Message)
	}
	return b.String()
}

const legacyBoard = "# Legado\n\n- **Approval:** approved\n\n### TASK-001 — Tarea vieja\n- **State:** DONE\n- **Depends on:** none\n- **Owner:** chuli_worker\n- **Requirements:** REQ-001\n- **Acceptance:** x\n- **Evidence:** none\n- **Blocker:** none\n"

func traceFixture(t *testing.T) string {
	t.Helper()
	repo := newGitRepo(t)
	board := strings.Replace(tracedBoard, "- **Requirements:** REQ-001, REQ-002", "- **Requirements:** REQ-001", 1)
	board += "\n### TASK-003 — Requisito ajeno\n- **State:** READY\n- **Depends on:** none\n- **Owner:** chuli_worker\n- **Requirements:** REQ-002, REQ-009\n- **Acceptance:** x\n- **Evidence:** none\n- **Blocker:** none\n"
	writeFile(t, repo, "odd/tasks/reservas.md", board)
	writeFile(t, repo, "odd/tasks/legado.md", legacyBoard)
	writeFile(t, repo, "docs/EP-001.md", "---\nid: EP-001\ntype: epic\ntitle: Reservas\nstatus: in_progress\n---\n")
	writeFile(t, repo, "docs/US-001.md", "---\nid: US-001\ntype: story\ntitle: Reservar\nstatus: ready\nepic: EP-001\nrequirements: [reservas#REQ-001, reservas#REQ-404, legado#REQ-001]\n---\n")
	return repo
}

// v3.1 REQ-002: boards with Trace mode contribute qualified requirements
// and tasks linked to them; a board without it contributes tasks only.
func TestBuildTraceQualifiesBoardIDs(t *testing.T) {
	g, err := BuildTrace(context.Background(), traceFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	wantBoards := []TraceBoard{{Name: "legado", Path: "odd/tasks/legado.md", Title: "Legado", Traced: false}, {Name: "reservas", Path: "odd/tasks/reservas.md", Title: "Feature: Reservas", Traced: true}}
	if !reflect.DeepEqual(g.Boards, wantBoards) {
		t.Fatalf("tableros = %+v", g.Boards)
	}
	wantReqs := []TraceRequirement{
		{ID: "reservas#REQ-001", Board: "reservas", Text: "docs/spec.md#req-001--reservar"},
		{ID: "reservas#REQ-002", Board: "reservas", Text: "Cancelar una reserva propia"},
	}
	if !reflect.DeepEqual(g.Requirements, wantReqs) {
		t.Fatalf("requisitos = %+v", g.Requirements)
	}
	wantTasks := []TraceTask{
		{ID: "legado#TASK-001", Board: "legado", Path: "odd/tasks/legado.md", Title: "Tarea vieja", State: "DONE"},
		{ID: "reservas#TASK-001", Board: "reservas", Path: "odd/tasks/reservas.md", Title: "Reservar un turno", State: "DONE", Requirements: []string{"reservas#REQ-001"}},
		{ID: "reservas#TASK-002", Board: "reservas", Path: "odd/tasks/reservas.md", Title: "Sin requisitos", State: "PLANNED"},
		{ID: "reservas#TASK-003", Board: "reservas", Path: "odd/tasks/reservas.md", Title: "Requisito ajeno", State: "READY", Requirements: []string{"reservas#REQ-002"}},
	}
	if !reflect.DeepEqual(g.Tasks, wantTasks) {
		t.Fatalf("tareas:\n got %+v\nwant %+v", g.Tasks, wantTasks)
	}
	if len(g.Stories) != 1 || len(g.Epics) != 1 {
		t.Fatalf("documentos = %+v %+v", g.Epics, g.Stories)
	}
}

// v3.1 REQ-001 and REQ-002: a task naming a requirement its board does not
// define, and a story naming a requirement no board defines, are problems.
func TestBuildTraceReportsUnknownRequirements(t *testing.T) {
	g, err := BuildTrace(context.Background(), traceFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []TraceProblem{
		{Path: "docs/US-001.md", ID: "US-001", Message: "requisito inexistente: legado#REQ-001"},
		{Path: "docs/US-001.md", ID: "US-001", Message: "requisito inexistente: reservas#REQ-404"},
		{Path: "odd/tasks/reservas.md", ID: "reservas#TASK-003", Message: "requisito no definido en el tablero: REQ-009"},
	}
	if !reflect.DeepEqual(g.Problems, want) {
		t.Fatalf("problemas:\n got %s\nwant %s", fmtProblems(g.Problems), fmtProblems(want))
	}
}

// v3.1 REQ-003: the PR body section lists qualified IDs; HTML comments,
// other sections and decorations are ignored.
func TestParseTraceSection(t *testing.T) {
	cases := []struct {
		name, body string
		want       []string
		found      bool
	}{
		{"válida", "## Resultado\n\nTareas: x#TASK-009\n\n## Trazabilidad\n\nTareas: a#TASK-001, b#TASK-002\nRequisitos: a#REQ-001\n\n## Riesgos\n\nTareas: c#TASK-003\n", []string{"a#TASK-001", "b#TASK-002", "a#REQ-001"}, true},
		{"decorada y CRLF", "## Trazabilidad\r\n\r\n- **Tareas:** `a#TASK-001` `a#TASK-002`\r\n- Requisitos: none\r\n", []string{"a#TASK-001", "a#TASK-002"}, true},
		{"comentario de la plantilla", "## Trazabilidad\n\n<!-- Ejemplo:\nTareas: ejemplo#TASK-001\n-->\nTareas: a#TASK-001\n", []string{"a#TASK-001"}, true},
		{"sin sección", "## Resultado\n\nTareas: a#TASK-001\n", nil, false},
	}
	for _, c := range cases {
		ids, found := parseTraceSection(c.body)
		if found != c.found || !reflect.DeepEqual(ids, c.want) {
			t.Errorf("%s: ids = %#v, found = %v; want %#v, %v", c.name, ids, found, c.want, c.found)
		}
	}
}

// v3.1 REQ-003: each existing ID is linked to the PR; an unknown or
// malformed ID is a problem of the PR; a PR without the section is left out.
func TestLinkPullRequests(t *testing.T) {
	g, err := BuildTrace(context.Background(), traceFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	prs := []GitHubPR{
		{Number: 12, Title: "Reservas", State: "MERGED", URL: "https://github.com/acme/demo/pull/12", MergedAt: "2026-12-01T10:00:00Z",
			Body: "## Trazabilidad\n\nTareas: reservas#TASK-001, reservas#TASK-099, TASK-002\nRequisitos: reservas#REQ-001, reservas#REQ-001\n"},
		{Number: 13, Title: "Sin sección", State: "OPEN", URL: "https://github.com/acme/demo/pull/13", Body: "## Resultado\n\nTareas: reservas#TASK-001\n"},
		{Number: 14, Title: "Legado", State: "CLOSED", URL: "https://github.com/acme/demo/pull/14", Body: "## Trazabilidad\nTareas: legado#TASK-001\n"},
	}
	links, problems := LinkPullRequests(g, prs)
	want := []TracePullRequest{
		{Number: 12, Title: "Reservas", State: "MERGED", URL: "https://github.com/acme/demo/pull/12", MergedAt: "2026-12-01T10:00:00Z", Tasks: []string{"reservas#TASK-001"}, Requirements: []string{"reservas#REQ-001"}},
		{Number: 14, Title: "Legado", State: "CLOSED", URL: "https://github.com/acme/demo/pull/14", Tasks: []string{"legado#TASK-001"}},
	}
	if !reflect.DeepEqual(links, want) {
		t.Fatalf("vínculos:\n got %+v\nwant %+v", links, want)
	}
	wantProblems := []TraceProblem{
		{Path: "https://github.com/acme/demo/pull/12", ID: "#12", Message: "ID con formato inválido: TASK-002 (se espera <tablero>#TASK-### o <tablero>#REQ-###)"},
		{Path: "https://github.com/acme/demo/pull/12", ID: "#12", Message: "ID inexistente: reservas#TASK-099"},
	}
	if !reflect.DeepEqual(problems, wantProblems) {
		t.Fatalf("problemas:\n got %s\nwant %s", fmtProblems(problems), fmtProblems(wantProblems))
	}
}

// v3.1 REQ-003: this repository's PR template has the section, and its
// commented example never becomes a link.
func TestPullRequestTemplateHasTraceSection(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", "PULL_REQUEST_TEMPLATE.md"))
	if err != nil {
		t.Fatal(err)
	}
	ids, found := parseTraceSection(string(data))
	if !found || len(ids) != 0 {
		t.Fatalf("plantilla: found = %v, ids = %v", found, ids)
	}
}
