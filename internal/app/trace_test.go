package app

import (
	"context"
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
