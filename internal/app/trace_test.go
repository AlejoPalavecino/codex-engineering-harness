package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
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
	g, err := BuildTrace(context.Background(), traceFixture(t), nil)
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
		{ID: "legado#TASK-001", Board: "legado", Path: "odd/tasks/legado.md", Title: "Tarea vieja", State: "DONE", Evidence: TraceEvidence{Status: "none"}},
		{ID: "reservas#TASK-001", Board: "reservas", Path: "odd/tasks/reservas.md", Title: "Reservar un turno", State: "DONE", Evidence: TraceEvidence{Status: "none"}, Requirements: []string{"reservas#REQ-001"}},
		{ID: "reservas#TASK-002", Board: "reservas", Path: "odd/tasks/reservas.md", Title: "Sin requisitos", State: "PLANNED", Evidence: TraceEvidence{Status: "none"}},
		{ID: "reservas#TASK-003", Board: "reservas", Path: "odd/tasks/reservas.md", Title: "Requisito ajeno", State: "READY", Evidence: TraceEvidence{Status: "none"}, Requirements: []string{"reservas#REQ-002"}},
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
	g, err := BuildTrace(context.Background(), traceFixture(t), nil)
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
	g, err := BuildTrace(context.Background(), traceFixture(t), nil)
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

// v3.1 REQ-004: the evidence state comes only from the validator's answer;
// quality-v1 cases show their recorded status.
func TestTaskEvidenceStates(t *testing.T) {
	quality := BoardTask{ID: "TASK-001", State: "DONE",
		Verification: `{"unit":{"kind":"test","target":"a_test.go"},"neg":{"kind":"negative","target":"x"},"rev":{"kind":"review","target":"y"},"lint":{"kind":"static","target":"z"}}`,
		Evidence:     `{"candidate":"sha256:1","runs":{"unit":{"status":"passed"},"neg":{"status":"failed"},"rev":{"status":"incomplete"}}}`}
	wantCases := []TraceCase{{Name: "lint", Kind: "static", Status: "not-run"}, {Name: "neg", Kind: "negative", Status: "failed"}, {Name: "rev", Kind: "review", Status: "incomplete"}, {Name: "unit", Kind: "test", Status: "passed"}}
	current := boardCheck{stale: map[string]bool{}}
	stale := boardCheck{stale: map[string]bool{"TASK-001": true}}
	broken := boardCheck{cause: "el tablero no pasa el validador: ERROR: falta Owner"}

	cases := []struct {
		name  string
		task  BoardTask
		mode  string
		check *boardCheck
		want  string
	}{
		{"sin evidencia", BoardTask{ID: "TASK-001", State: "PLANNED", Evidence: "none"}, "quality-v1", &current, "none"},
		{"vigente", quality, "quality-v1", &current, "current"},
		{"desactualizada", quality, "quality-v1", &stale, "stale"},
		{"tablero roto", quality, "quality-v1", &broken, "unchecked"},
		{"sin validador", quality, "quality-v1", nil, "unchecked"},
		{"sin huellas", BoardTask{ID: "TASK-001", State: "DONE", Evidence: "go test OK"}, "", &current, "unchecked"},
		{"reabierta", BoardTask{ID: "TASK-001", State: "READY", Evidence: `{"candidate":"sha256:1","runs":{}}`}, "quality-v1", &current, "stale"},
	}
	for _, c := range cases {
		got := taskEvidence(c.task, c.mode, c.check)
		if got.Status != c.want {
			t.Errorf("%s: estado = %+v, quiero %s", c.name, got, c.want)
		}
		if c.want != "none" && c.want != "current" && got.Cause == "" {
			t.Errorf("%s: falta la causa: %+v", c.name, got)
		}
	}
	if got := taskEvidence(quality, "quality-v1", &current); !reflect.DeepEqual(got.Cases, wantCases) {
		t.Errorf("casos = %+v", got.Cases)
	}
	if got := taskEvidence(quality, "quality-v1", &broken); got.Cause != broken.cause {
		t.Errorf("causa = %q", got.Cause)
	}
}

// v3.1 REQ-004: a validator answer is read per task. Only candidate errors
// (stale fingerprints) keep the other tasks current; any other error makes
// every task unchecked.
func TestReadBoardCheck(t *testing.T) {
	ok := readBoardCheck(Validity{Status: Valid, Output: "OK: 3 tareas válidas"})
	if ok.cause != "" || len(ok.stale) != 0 {
		t.Fatalf("válido = %+v", ok)
	}
	staleOut := "ERROR: TASK-002: candidato o criterio cambió; repetir verificación antes de DONE; TASK-010: candidato cambió; repetir verificación antes de DONE"
	st := readBoardCheck(Validity{Status: Invalid, Output: staleOut})
	if st.cause != "" || !reflect.DeepEqual(st.stale, map[string]bool{"TASK-002": true, "TASK-010": true}) {
		t.Fatalf("desactualizado = %+v", st)
	}
	broken := readBoardCheck(Validity{Status: Invalid, Output: "ERROR: TASK-001: DONE requiere evidencia; TASK-002: candidato cambió; repetir verificación antes de DONE"})
	if broken.cause == "" || !strings.Contains(broken.cause, "DONE requiere evidencia") {
		t.Fatalf("estructural = %+v", broken)
	}
	unchecked := readBoardCheck(Validity{Status: Unchecked, Cause: "no se encontró Python"})
	if unchecked.cause != "no se encontró Python" {
		t.Fatalf("sin comprobar = %+v", unchecked)
	}
}

// qualityBoard is a quality-v1 board whose evidence placeholders are filled
// with real fingerprints by evidenceFixture.
const qualityBoard = `# Evidencia

- **Spec:** docs/spec.md
- **Design:** docs/spec.md
- **Approval:** approved
- **Evidence mode:** quality-v1
- **Trace mode:** requirements-v1
- **REQ-001:** Reservar un turno.

### TASK-001 — Uno
- **State:** VERIFYING
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Acceptance:** Uno funciona.
- **Scope:** ["a.go"]
- **Risk:** standard
- **Verification:** {"unit":{"kind":"test","target":"a_test.go"}}
- **Evidence:** none
- **Blocker:** none

### TASK-002 — Dos
- **State:** VERIFYING
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Acceptance:** Dos funciona.
- **Scope:** ["b.go"]
- **Risk:** standard
- **Verification:** {"unit":{"kind":"test","target":"b_test.go"}}
- **Evidence:** none
- **Blocker:** none

### TASK-003 — Tres
- **State:** PLANNED
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Acceptance:** Tres funciona.
- **Scope:** ["c.go"]
- **Risk:** standard
- **Verification:** {"unit":{"kind":"test","target":"c_test.go"}}
- **Evidence:** none
- **Blocker:** none
`

// evidenceFixture writes qualityBoard with TASK-001 and TASK-002 DONE and
// fingerprinted by the repository's taskboard.py, then changes b.go so
// that TASK-002's evidence is stale.
func evidenceFixture(t *testing.T) (string, Validator) {
	t.Helper()
	python := realPython(t)
	root := newGitRepo(t)
	v := Validator{Command: python, Script: repoScript(t), Profile: "repo"}
	writeEvidenceBoard(t, root, v)
	return root, v
}

func repoScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "taskboard.py"))
	if err != nil {
		t.Fatal(err)
	}
	return script
}

// writeEvidenceBoard writes odd/tasks/evidencia.md with TASK-001 DONE and
// current, TASK-002 DONE but stale (b.go changed after its fingerprint) and
// TASK-003 without evidence, fingerprinted with the real validator.
func writeEvidenceBoard(t *testing.T, root string, v Validator) {
	t.Helper()
	for _, f := range []string{"docs/spec.md", "a.go", "b.go", "c.go"} {
		writeFile(t, root, f, "uno\n")
	}
	board := filepath.Join(root, "odd", "tasks", "evidencia.md")
	writeFile(t, root, "odd/tasks/evidencia.md", qualityBoard)
	text := qualityBoard
	for _, id := range []string{"TASK-001", "TASK-002"} {
		out, err := exec.Command(v.Command[0], append(v.Command[1:], "-I", "-X", "utf8", v.Script, "fingerprint", board, id, "--root", root)...).CombinedOutput()
		if err != nil {
			t.Fatalf("fingerprint %s: %v %s", id, err, out)
		}
		ev := `{"candidate":"` + strings.TrimSpace(string(out)) + `","runs":{"unit":{"status":"passed","command":"go test","result":"ok","version":"go","observed_at":"2026-12-07T10:00:00Z"}}}`
		i := strings.Index(text, "### "+id)
		block := text[i:]
		block = strings.Replace(block, "- **State:** VERIFYING", "- **State:** DONE", 1)
		block = strings.Replace(block, "- **Evidence:** none", "- **Evidence:** "+ev, 1)
		text = text[:i] + block
	}
	writeFile(t, root, "odd/tasks/evidencia.md", text)
	writeFile(t, root, "b.go", "dos\n")
}

// v3.1 REQ-004 with the real validator: one current, one stale, one
// without evidence, and the quality-v1 cases of each.
func TestBuildTraceEvidenceWithTheValidator(t *testing.T) {
	root, v := evidenceFixture(t)
	g, err := BuildTrace(context.Background(), root, &v)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]TraceEvidence{}
	for _, task := range g.Tasks {
		got[task.ID] = task.Evidence
	}
	if e := got["evidencia#TASK-001"]; e.Status != "current" || !reflect.DeepEqual(e.Cases, []TraceCase{{Name: "unit", Kind: "test", Status: "passed"}}) {
		t.Errorf("TASK-001 = %+v", e)
	}
	if e := got["evidencia#TASK-002"]; e.Status != "stale" || e.Cause == "" {
		t.Errorf("TASK-002 = %+v", e)
	}
	if e := got["evidencia#TASK-003"]; e.Status != "none" || !reflect.DeepEqual(e.Cases, []TraceCase{{Name: "unit", Kind: "test", Status: "not-run"}}) {
		t.Errorf("TASK-003 = %+v", e)
	}
}

// v3.1 REQ-004: without Python or taskboard.py nothing is ever current.
func TestBuildTraceEvidenceWithoutValidatorIsNeverCurrent(t *testing.T) {
	root, _ := evidenceFixture(t)
	noPython := LocateValidator([]Profile{{Name: "Codex", Home: t.TempDir()}}, func(string) (string, error) { return "", exec.ErrNotFound })
	for _, v := range []*Validator{&noPython, nil} {
		g, err := BuildTrace(context.Background(), root, v)
		if err != nil {
			t.Fatal(err)
		}
		for _, task := range g.Tasks {
			if task.Evidence.Status == "current" {
				t.Fatalf("%s vigente sin validador: %+v", task.ID, task.Evidence)
			}
			if task.ID != "evidencia#TASK-003" && (task.Evidence.Status != "unchecked" || task.Evidence.Cause == "") {
				t.Fatalf("%s = %+v", task.ID, task.Evidence)
			}
		}
	}
}

// v3.1 REQ-006: markdown without a type gets a frontmatter proposal (type by
// folder, next free id of that type, title from the first heading or the file
// name, status draft); excluded files and type: doc are not listed.
func TestIndexDocsProposesFrontmatterForUnclassified(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "docs/epics/EP-001.md", "---\nid: EP-001\ntype: epic\ntitle: Base\nstatus: done\n---\n")
	writeFile(t, repo, "docs/epics/nueva.md", "# Nueva épica #\n\nTexto.\n")
	writeFile(t, repo, "docs/epics/otra.md", "Sin título.\n")
	writeFile(t, repo, "producto/stories/reservar.md", "```sh\n# no es un título\n```\n\n# Reservar un turno\n")
	writeFile(t, repo, "producto/stories/solo-titulo.md", "---\ntitle: Tiene frontmatter sin type\n---\n# Cancelar\n")
	writeFile(t, repo, "docs/guia.md", "---\nid: DOC-004\ntype: doc\ntitle: Guía\nstatus: done\n---\n")
	writeFile(t, repo, "docs/manual.md", "# Manual: uso #2\n")
	for _, excluded := range []string{"README.md", "sub/README.md", "CHANGELOG.md", "AGENTS.md", "CLAUDE.md",
		"LICENSE.md", "LICENSE-docs.md", "CONTRIBUTING.md", "odd/tasks/notas.md"} {
		writeFile(t, repo, excluded, "# Excluido\n")
	}

	idx, err := IndexDocs(context.Background(), repo, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Problems) != 0 {
		t.Fatalf("problemas inesperados: %s", fmtProblems(idx.Problems))
	}
	want := []UnclassifiedDoc{
		{Path: "docs/epics/nueva.md", Type: "epic", ID: "EP-002", Title: "Nueva épica"},
		{Path: "docs/epics/otra.md", Type: "epic", ID: "EP-003", Title: "otra"},
		{Path: "docs/manual.md", Type: "doc", ID: "DOC-005", Title: "Manual: uso #2"},
		{Path: "producto/stories/reservar.md", Type: "story", ID: "US-001", Title: "Reservar un turno"},
		{Path: "producto/stories/solo-titulo.md", Type: "story", ID: "US-002", Title: "Cancelar"},
	}
	if len(idx.Unclassified) != len(want) {
		t.Fatalf("sin clasificar = %+v", idx.Unclassified)
	}
	for i, w := range want {
		got := idx.Unclassified[i]
		if got.Path != w.Path || got.Type != w.Type || got.ID != w.ID || got.Title != w.Title {
			t.Errorf("sin clasificar[%d] = %+v, quiero %+v", i, got, w)
		}
		// The block must read back as the proposal it shows.
		meta, body := splitFrontmatter(got.Block + "\n")
		if meta == nil || body != "" || !reflect.DeepEqual(*meta, DocMeta{ID: w.ID, Type: w.Type, Title: w.Title, Status: "draft"}) {
			t.Errorf("%s: el bloque %q se lee como %+v", w.Path, got.Block, meta)
		}
	}
	if b := idx.Unclassified[0].Block; b != "---\ntype: epic\nid: EP-002\ntitle: Nueva épica\nstatus: draft\n---" {
		t.Errorf("bloque = %q", b)
	}
	// type: doc is reference material: neither unclassified nor in the graph.
	for _, it := range append(append([]TraceItem{}, idx.Epics...), idx.Stories...) {
		if it.Path == "docs/guia.md" {
			t.Errorf("type: doc entró al grafo: %+v", it)
		}
	}
}

// v3.1 REQ-006: a proposed title reads back unchanged, or is refused so the
// proposal falls back to the file name.
func TestYAMLTitleRoundTrips(t *testing.T) {
	for _, title := range []string{"Plano", "Con: dos puntos", "Con #numeral", "- guion", `Dice "hola" y 'chau'`, `"citado"`, `Barra \ invertida`, "'citado'", " espacio"} {
		q := yamlTitle(title)
		meta, _ := splitFrontmatter("---\ntitle: " + q + "\n---\n")
		if q == "" || meta == nil || meta.Title != title {
			t.Errorf("%q → %q se lee como %+v", title, q, meta)
		}
	}
	if q := yamlTitle(`"Dice" y 'chau'`); q != "" {
		t.Errorf("si empieza con comilla y tiene ambas, debería rechazarse, dio %q", q)
	}
}

// docExample matches a fenced example of docs/TRACEABILITY.md preceded by a
// marker comment that names where the example lives: a project path, or
// «pr» for a pull request body.
var docExample = regexp.MustCompile("(?s)<!-- ejemplo: (\\S+) -->\\s*```[a-z]*\\r?\\n(.*?)\\r?\\n```")

// v3.1 REQ-008: every example of the convention document is valid for the
// app: written into a project, the graph and the PR links have no problems,
// nothing is left unclassified, and each kind of link is present.
func TestTraceabilityDocExamplesAreValid(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "TRACEABILITY.md"))
	if err != nil {
		t.Fatal(err)
	}
	repo := newGitRepo(t)
	var bodies []string
	var prTargets []string
	for _, m := range docExample.FindAllStringSubmatch(string(data), -1) {
		if m[1] == "pr" || strings.HasPrefix(m[1], "pr:") {
			prTargets = append(prTargets, m[1])
			bodies = append(bodies, m[2])
			continue
		}
		writeFile(t, repo, m[1], m[2]+"\n")
	}
	g, err := BuildTrace(context.Background(), repo, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Problems) != 0 || len(g.Unclassified) != 0 {
		t.Fatalf("problemas: %s; sin clasificar: %+v", fmtProblems(g.Problems), g.Unclassified)
	}
	if len(g.Epics) == 0 || len(g.Stories) == 0 || len(g.Requirements) == 0 || len(g.Tasks) == 0 || len(bodies) == 0 {
		t.Fatalf("faltan ejemplos: %d épicas, %d historias, %d requisitos, %d tareas, %d PRs", len(g.Epics), len(g.Stories), len(g.Requirements), len(g.Tasks), len(bodies))
	}
	// The example boards also pass the TTP validator, which checks what the
	// app does not: that every requirement has a task and every traced task
	// declares its Verification.
	if python := findPython(); python != nil {
		v := repoValidator(t, python)
		for _, b := range g.Boards {
			if r := v.Check(context.Background(), repo, b.Path); r.Status != Valid {
				t.Errorf("%s no pasa taskboard.py check: %s %s", b.Path, r.Cause, r.Output)
			}
		}
	} else {
		t.Log("sin Python: los tableros de ejemplo no se pasaron por taskboard.py check")
	}
	linked := func(items []TraceItem) bool {
		for _, it := range items {
			if len(it.Requirements) > 0 {
				return true
			}
		}
		return false
	}
	if !linked(g.Stories) {
		t.Errorf("ninguna historia nombra un requisito: %+v", g.Stories)
	}
	tasksLinked := false
	for _, task := range g.Tasks {
		tasksLinked = tasksLinked || len(task.Requirements) > 0
	}
	if !tasksLinked {
		t.Errorf("ninguna tarea nombra un requisito: %+v", g.Tasks)
	}
	var prs []GitHubPR
	for i, body := range bodies {
		prs = append(prs, GitHubPR{Number: i + 1, Title: "ejemplo", State: "OPEN", URL: "https://example.invalid/pr", Body: body})
	}
	links, problems := LinkPullRequests(g, prs)
	if len(problems) != 0 || len(links) != len(bodies) {
		t.Fatalf("PRs: vínculos %+v, problemas %s", links, fmtProblems(problems))
	}
	var hasHotfix, hasPromo, hasBackMerge bool
	for i, l := range links {
		if prTargets[i] == "pr" && (len(l.Tasks) == 0 || len(l.Requirements) == 0) {
			t.Errorf("el ejemplo de PR debería vincular tareas y requisitos: %+v", l)
		}
		d := parseTraceDirectives(bodies[i])
		if len(d.Hotfixes) > 0 {
			hasHotfix = true
		}
		for _, n := range d.Named {
			if strings.HasPrefix(n, "Promoción:") {
				hasPromo = true
			}
			if strings.HasPrefix(n, "Back-merge:") {
				hasBackMerge = true
			}
		}
	}
	if !hasHotfix || !hasPromo || !hasBackMerge {
		t.Errorf("faltan ejemplos en docs/TRACEABILITY.md: hotfix=%v promocion=%v back-merge=%v", hasHotfix, hasPromo, hasBackMerge)
	}
}

// v3.1 Corte 2 REQ-004 and REQ-002: the trace section also carries
// «Hotfix: <etapa> — <motivo>», «Promoción: #N» and «Back-merge: #N» lines,
// with the same decorations as Tareas and Requisitos; comments and other
// sections are ignored.
func TestParseTraceDirectives(t *testing.T) {
	body := "## Resultado\n\nHotfix: prod — fuera de la sección\n\n" +
		"## Trazabilidad\r\n\r\nTareas: a#TASK-001\r\n" +
		"- **Hotfix:** `prod` — Caída del login en producción\r\n" +
		"Hotfix: preprod - guion simple\r\n" +
		"Hotfix: qa\r\n" +
		"- Promocion: #12, #13\r\n" +
		"**Back-merge:** #7\r\n" +
		"<!-- Back-merge: #99 -->\r\n" +
		"Back-merge: sin número\r\n\r\n## Riesgos\n\nPromoción: #5\n"
	got := parseTraceDirectives(body)
	want := TraceDirectives{
		Hotfixes: []HotfixLine{
			{Stage: "prod", Reason: "Caída del login en producción"},
			{Stage: "preprod", Reason: "guion simple"},
			{Stage: "qa"},
		},
		Named:        []string{"Promoción: #12", "Promoción: #13", "Back-merge: #7"},
		NamedNumbers: []int{12, 13, 7},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	if got := parseTraceDirectives("Hotfix: prod — sin sección\n"); len(got.Hotfixes)+len(got.Named) != 0 {
		t.Errorf("sin sección: %+v", got)
	}
}
