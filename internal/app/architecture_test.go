package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

const archBoard = `# Feature: Reservas

- **Spec:** docs/guia.md
- **Design:** docs/guia.md#diseno
- **Approval:** approved
- **Trace mode:** requirements-v1

## Especificacion

- **REQ-001:** Reservar un turno libre.
- **REQ-002:** Cancelar una reserva.

### TASK-001 — Reservar un turno
- **State:** PLANNED
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Acceptance:** Se reserva un turno libre.
- **Evidence:** none
- **Blocker:** none
`

func adrFile(id, title, status, extra string) string {
	return "---\ntype: adr\nid: " + id + "\ntitle: " + title + "\nstatus: " + status + "\n" + extra + "---\n# " + title + "\n\nContexto y decisión.\n"
}

func archProblems(a Architecture) []string {
	out := []string{}
	for _, p := range a.Problems {
		out = append(out, p.Path+" | "+p.ID+" | "+p.Message)
	}
	return out
}

func hasProblem(a Architecture, path, fragment string) bool {
	for _, p := range a.Problems {
		if p.Path == path && strings.Contains(p.Message, fragment) {
			return true
		}
	}
	return false
}

func findADR(t *testing.T, a Architecture, path string) ArchADR {
	t.Helper()
	for _, adr := range a.ADRs {
		if adr.Path == path {
			return adr
		}
	}
	t.Fatalf("no hay ADR en %s; hay %+v", path, a.ADRs)
	return ArchADR{}
}

func findDiagram(t *testing.T, a Architecture, path string) ArchDiagram {
	t.Helper()
	for _, d := range a.Diagrams {
		if d.Path == path {
			return d
		}
	}
	t.Fatalf("no hay diagrama en %s; hay %+v", path, a.Diagrams)
	return ArchDiagram{}
}

func linkIDs(links []ArchLink) []string {
	out := []string{}
	for _, l := range links {
		if l.Found {
			out = append(out, l.ID)
		} else {
			out = append(out, "?"+l.Ref)
		}
	}
	return out
}

func TestReadDocParsesArchitectureFields(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "inline.md", "---\ntype: adr\nid: ADR-002\ntitle: Usar SQLite\nstatus: accepted\ndate: 2026-12-01 # día de la decisión\nsupersedes: [ADR-001, \"docs/adr/0000-viejo.md\"]\nsuperseded_by: ADR-003\nrequirements: [reservas#REQ-001]\n---\ncuerpo\n")
	writeFile(t, repo, "block.md", "---\ntype: diagram\nid: DG-001\ntitle: Contexto\nkind: c4\nsupersedes:\n  - ADR-001\n  - ADR-002\nsuperseded_by:\n  - ADR-009\nrequirements:\n  - reservas#REQ-002\nstatus: draft\n---\ncuerpo\n")

	doc, err := ReadDoc(repo, "inline.md")
	if err != nil {
		t.Fatal(err)
	}
	want := &DocMeta{ID: "ADR-002", Type: "adr", Title: "Usar SQLite", Status: "accepted", Date: "2026-12-01",
		Supersedes: []string{"ADR-001", "docs/adr/0000-viejo.md"}, SupersededBy: []string{"ADR-003"}, Requirements: []string{"reservas#REQ-001"}}
	if !reflect.DeepEqual(doc.Meta, want) {
		t.Errorf("inline meta = %+v, want %+v", doc.Meta, want)
	}
	doc, err = ReadDoc(repo, "block.md")
	if err != nil {
		t.Fatal(err)
	}
	want = &DocMeta{ID: "DG-001", Type: "diagram", Title: "Contexto", Status: "draft", Kind: "c4",
		Supersedes: []string{"ADR-001", "ADR-002"}, SupersededBy: []string{"ADR-009"}, Requirements: []string{"reservas#REQ-002"}}
	if !reflect.DeepEqual(doc.Meta, want) {
		t.Errorf("block meta = %+v, want %+v", doc.Meta, want)
	}
}

func TestBuildArchitectureIndexesADRsAndChains(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "odd/tasks/reservas.md", archBoard)
	writeFile(t, repo, "docs/adr/0001-monolito.md", adrFile("ADR-001", "Monolito modular", "superseded", "date: 2026-01-10\n"))
	writeFile(t, repo, "docs/adr/0002-servicios.md", adrFile("ADR-002", "Separar servicios", "accepted",
		"date: 2026-06-01\nsupersedes: ADR-001\nrequirements: [reservas#REQ-001, reservas#REQ-404, REQ-001]\n"))
	// Found outside the conventional folder, by its type; names its
	// predecessor by path.
	writeFile(t, repo, "notas/decision.md", adrFile("ADR-003", "Colas de mensajes", "proposed", "supersedes: [../docs/adr/0002-servicios.md]\n"))
	writeFile(t, repo, "docs/adr/0004-sin-tipo.md", "# Usar \"Postgres\": sí\n\nTexto.\n")
	writeFile(t, repo, "docs/adr/README.md", "# ADRs\n")
	writeFile(t, repo, "docs/adr/sub/anidado.md", "# Anidado\n")
	writeFile(t, repo, "docs/guia.md", "---\ntype: doc\nid: DOC-001\ntitle: Guía\nstatus: draft\n---\n# Guía\n")

	arch, err := BuildArchitecture(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(arch.ADRs) != 3 {
		t.Fatalf("ADRs = %+v, want 3", arch.ADRs)
	}
	a1 := findADR(t, arch, "docs/adr/0001-monolito.md")
	a2 := findADR(t, arch, "docs/adr/0002-servicios.md")
	a3 := findADR(t, arch, "notas/decision.md")
	if a1.ID != "ADR-001" || a1.Status != "superseded" || a1.Date != "2026-01-10" || a1.Title != "Monolito modular" {
		t.Errorf("ADR-001 = %+v", a1)
	}
	if got := linkIDs(a1.SupersededBy); !reflect.DeepEqual(got, []string{"ADR-002"}) {
		t.Errorf("ADR-001 supersededBy = %v, want [ADR-002]", got)
	}
	if got := linkIDs(a2.Supersedes); !reflect.DeepEqual(got, []string{"ADR-001"}) {
		t.Errorf("ADR-002 supersedes = %v", got)
	}
	if got := linkIDs(a2.SupersededBy); !reflect.DeepEqual(got, []string{"ADR-003"}) {
		t.Errorf("ADR-002 supersededBy = %v, want [ADR-003] (calculado desde una ruta)", got)
	}
	if l := a3.Supersedes[0]; !l.Found || l.Path != "docs/adr/0002-servicios.md" || l.Title != "Separar servicios" || l.Status != "accepted" {
		t.Errorf("ADR-003 supersedes[0] = %+v", l)
	}
	wantReqs := []ArchRequirement{
		{ID: "reservas#REQ-001", Board: "reservas", BoardPath: "odd/tasks/reservas.md", State: ArchReqKnown},
		{ID: "reservas#REQ-404", Board: "reservas", BoardPath: "odd/tasks/reservas.md", State: ArchReqMissing},
		{ID: "REQ-001", State: ArchReqInvalid},
	}
	if !reflect.DeepEqual(a2.Requirements, wantReqs) {
		t.Errorf("ADR-002 requirements = %+v, want %+v", a2.Requirements, wantReqs)
	}
	for _, want := range []struct{ path, fragment string }{
		{"docs/adr/0002-servicios.md", "requisito inexistente: reservas#REQ-404"},
		{"docs/adr/0002-servicios.md", "requisito con formato inválido: REQ-001"},
	} {
		if !hasProblem(arch, want.path, want.fragment) {
			t.Errorf("falta el problema %q en %s; hay %v", want.fragment, want.path, archProblems(arch))
		}
	}
	// ADR-002 is accepted and ADR-003, which replaces it, is only proposed:
	// that is not a contradiction yet.
	if hasProblem(arch, "docs/adr/0002-servicios.md", "figura accepted") {
		t.Errorf("no debería avisar por un reemplazo aún propuesto: %v", archProblems(arch))
	}

	wantUnclassified := []UnclassifiedArchDoc{{Path: "docs/adr/0004-sin-tipo.md", Type: "adr", ID: "ADR-004", Title: `Usar "Postgres": sí`,
		Block: "---\ntype: adr\nid: ADR-004\ntitle: 'Usar \"Postgres\": sí'\nstatus: proposed\n---"}}
	if !reflect.DeepEqual(arch.Unclassified, wantUnclassified) {
		t.Errorf("unclassified = %+v, want %+v", arch.Unclassified, wantUnclassified)
	}
	// The proposed block reads back as the proposal.
	meta, _ := splitFrontmatter(wantUnclassified[0].Block + "\ncuerpo\n")
	if meta == nil || meta.Type != "adr" || meta.ID != "ADR-004" || meta.Title != `Usar "Postgres": sí` || meta.Status != "proposed" {
		t.Errorf("el bloque propuesto se lee como %+v", meta)
	}
}

func TestBuildArchitectureReportsBrokenADRs(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "docs/adr/a.md", adrFile("ADR-001", "A", "accepted", "supersedes: [ADR-003, ADR-099, ADR-001, c.md]\n"))
	writeFile(t, repo, "docs/adr/b.md", adrFile("ADR-002", "B", "accepted", "supersedes: ADR-001\ndate: ayer\n"))
	writeFile(t, repo, "docs/adr/c.md", adrFile("ADR-003", "C", "aprobado", "supersedes: ADR-002\nsuperseded_by: [ADR-777]\n"))
	writeFile(t, repo, "docs/adr/d.md", adrFile("ADR-002", "D", "superseded", ""))
	writeFile(t, repo, "docs/adr/e.md", adrFile("DEC-1", "E", "deprecated", "requirements: [reservas#REQ-001]\n"))
	writeFile(t, repo, "docs/adr/f.md", "---\ntype: adr\ntitle: F\n---\ncuerpo\n")

	arch, err := BuildArchitecture(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(arch.ADRs) != 6 {
		t.Fatalf("un ADR con problemas no debe sacar a los demás del índice: %+v", arch.ADRs)
	}
	for _, want := range []struct{ path, fragment string }{
		{"docs/adr/a.md", "supersedes apunta a un ADR inexistente: ADR-099"},
		{"docs/adr/a.md", "supersedes apunta al mismo ADR: ADR-001"},
		{"docs/adr/a.md", "forma parte de un ciclo de reemplazos de 3 ADRs: ADR-001, ADR-002, ADR-003"},
		{"docs/adr/b.md", "forma parte de un ciclo de reemplazos de 3 ADRs: ADR-001, ADR-002, ADR-003"},
		{"docs/adr/c.md", "forma parte de un ciclo de reemplazos de 3 ADRs: ADR-001, ADR-002, ADR-003"},
		{"docs/adr/a.md", "figura accepted pero ADR-002, también accepted, lo reemplaza"},
		{"docs/adr/b.md", "date con formato inválido: ayer"},
		{"docs/adr/c.md", "status desconocido: aprobado"},
		{"docs/adr/c.md", "superseded_by apunta a un ADR inexistente: ADR-777"},
		{"docs/adr/d.md", "id ADR-002 duplicado en docs/adr/b.md y docs/adr/d.md"},
		{"docs/adr/d.md", "figura superseded pero ningún ADR del proyecto lo reemplaza"},
		{"docs/adr/e.md", "id con formato inválido: DEC-1"},
		{"docs/adr/f.md", "falta el campo id"},
		{"docs/adr/f.md", "falta el campo status"},
	} {
		if !hasProblem(arch, want.path, want.fragment) {
			t.Errorf("falta el problema %q en %s", want.fragment, want.path)
		}
	}
	if t.Failed() {
		t.Logf("problemas:\n%s", strings.Join(archProblems(arch), "\n"))
	}
	// Without boards a well-formed requirement is not checked, nor reported.
	e := findADR(t, arch, "docs/adr/e.md")
	if len(e.Requirements) != 1 || e.Requirements[0].State != ArchReqUnchecked {
		t.Errorf("requisito sin tableros = %+v, want unchecked", e.Requirements)
	}
	if hasProblem(arch, "docs/adr/e.md", "requisito") {
		t.Error("sin tableros no se informa un requisito inexistente")
	}
	a := findADR(t, arch, "docs/adr/a.md")
	if got := linkIDs(a.Supersedes); !reflect.DeepEqual(got, []string{"ADR-003", "?ADR-099"}) {
		t.Errorf("supersedes de a = %v", got)
	}
	c := findADR(t, arch, "docs/adr/c.md")
	if got := linkIDs(c.SupersededBy); !reflect.DeepEqual(got, []string{"ADR-001", "?ADR-777"}) {
		t.Errorf("supersededBy de c = %v", got)
	}
}

func TestBuildArchitectureIndexesDiagrams(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "odd/tasks/reservas.md", archBoard)
	writeFile(t, repo, "docs/product/contexto.md", "---\ntype: diagram\nid: DG-001\ntitle: Contexto del sistema\nstatus: done\nkind: c4\nrequirements: [reservas#REQ-002]\n---\n# Contexto\n\n```mermaid\n%% comentario\nflowchart LR\n  A --> B\n```\n\nTexto.\n\n~~~mermaid\nsequenceDiagram\n  A->>B: hola\n~~~\n\n```go\nfmt.Println(\"```mermaid\")\n```\n")
	writeFile(t, repo, "docs/architecture/datos/modelo.md", "# Modelo de datos\n\n```mermaid\n---\ntitle: Modelo\n---\nerDiagram\n  A ||--o{ B : tiene\n```\n")
	writeFile(t, repo, "docs/architecture/vision.md", "# Visión\n\nSin diagramas.\n\n```mermaid\n\n```\n")
	writeFile(t, repo, "docs/diagrams/tipado.md", "---\ntype: doc\nid: DOC-001\ntitle: Notas\nstatus: draft\n---\n```mermaid\npie title Uso\n```\n")
	writeFile(t, repo, "docs/diagrams/dup.md", "---\ntype: diagram\nid: DG-001\ntitle: Otro\n---\n")
	writeFile(t, repo, "docs/diagrams/malo.md", "---\ntype: diagram\nid: DIAG-1\ntitle: Malo\n---\n")
	writeFile(t, repo, "docs/diagrams/flujo.mmd", "flowchart TD\n  A --> B\n")
	writeFile(t, repo, "docs/diagrams/c4/contexto.SVG", `<svg xmlns="http://www.w3.org/2000/svg"/>`)
	writeBytes(t, repo, "docs/diagrams/foto.png", pngBytes)
	writeBytes(t, repo, "docs/diagrams/anim.gif", []byte("GIF89a"))
	writeFile(t, repo, "docs/diagrams/notas.txt", "no es un diagrama")
	writeFile(t, repo, "assets/suelto.mmd", "flowchart TD\n")
	writeFile(t, repo, "docs/guia.md", "# Guía\n\n```mermaid\nflowchart LR\n```\n")

	arch, err := BuildArchitecture(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, d := range arch.Diagrams {
		paths = append(paths, d.Path)
	}
	wantPaths := []string{
		"docs/architecture/datos/modelo.md", "docs/diagrams/c4/contexto.SVG", "docs/diagrams/dup.md", "docs/diagrams/flujo.mmd",
		"docs/diagrams/foto.png", "docs/diagrams/malo.md", "docs/diagrams/tipado.md", "docs/product/contexto.md",
	}
	if !reflect.DeepEqual(paths, wantPaths) {
		t.Fatalf("diagramas = %v\nwant %v", paths, wantPaths)
	}

	ctx := findDiagram(t, arch, "docs/product/contexto.md")
	wantBlocks := []MermaidBlock{
		{Index: 0, Kind: "flowchart", Code: "%% comentario\nflowchart LR\n  A --> B"},
		{Index: 1, Kind: "sequenceDiagram", Code: "sequenceDiagram\n  A->>B: hola"},
	}
	if ctx.ID != "DG-001" || ctx.Title != "Contexto del sistema" || ctx.Kind != "c4" || ctx.Source != DiagramSourceMarkdown || !reflect.DeepEqual(ctx.Blocks, wantBlocks) {
		t.Errorf("DG-001 = %+v", ctx)
	}
	if len(ctx.Requirements) != 1 || ctx.Requirements[0].State != ArchReqKnown {
		t.Errorf("requisitos de DG-001 = %+v", ctx.Requirements)
	}
	model := findDiagram(t, arch, "docs/architecture/datos/modelo.md")
	if model.ID != "" || model.Title != "Modelo de datos" || model.Kind != "erDiagram" || len(model.Blocks) != 1 {
		t.Errorf("modelo = %+v", model)
	}
	if d := findDiagram(t, arch, "docs/diagrams/flujo.mmd"); d.Source != DiagramSourceMermaid || d.Kind != "mermaid" || d.Title != "flujo.mmd" {
		t.Errorf("flujo.mmd = %+v", d)
	}
	if d := findDiagram(t, arch, "docs/diagrams/c4/contexto.SVG"); d.Source != DiagramSourceImage || d.Kind != "svg" {
		t.Errorf("contexto.SVG = %+v", d)
	}
	if d := findDiagram(t, arch, "docs/diagrams/tipado.md"); d.ID != "" || d.Kind != "pie" {
		t.Errorf("tipado.md = %+v", d)
	}
	for _, want := range []struct{ path, fragment string }{
		{"docs/product/contexto.md", "id DG-001 duplicado en docs/diagrams/dup.md y docs/product/contexto.md"},
		{"docs/diagrams/malo.md", "id con formato inválido: DIAG-1 (se espera DG-###)"},
	} {
		if !hasProblem(arch, want.path, want.fragment) {
			t.Errorf("falta el problema %q en %s; hay %v", want.fragment, want.path, archProblems(arch))
		}
	}
	// Only the untyped markdown with mermaid gets a proposal; DG-001 is taken.
	wantUnclassified := []UnclassifiedArchDoc{{Path: "docs/architecture/datos/modelo.md", Type: "diagram", ID: "DG-002", Title: "Modelo de datos",
		Block: "---\ntype: diagram\nid: DG-002\ntitle: Modelo de datos\nstatus: draft\n---"}}
	if !reflect.DeepEqual(arch.Unclassified, wantUnclassified) {
		t.Errorf("unclassified = %+v, want %+v", arch.Unclassified, wantUnclassified)
	}
}

func TestBuildArchitectureOnAnEmptyProject(t *testing.T) {
	arch, err := BuildArchitecture(context.Background(), newGitRepo(t))
	if err != nil {
		t.Fatal(err)
	}
	// Empty lists, never nil: the frontend receives [] and not null.
	if arch.ADRs == nil || arch.Diagrams == nil || arch.Problems == nil || arch.Unclassified == nil ||
		len(arch.ADRs)+len(arch.Diagrams)+len(arch.Problems)+len(arch.Unclassified) != 0 {
		t.Errorf("arch = %+v, want listas vacías", arch)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := BuildArchitecture(ctx, newGitRepo(t)); err == nil {
		t.Error("un contexto cancelado debe cortar el índice")
	}
}

func TestReadDiagramAssetReadsMermaidAndImages(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, "docs/diagrams/flujo.mmd", "flowchart TD\r\n  A --> B\r\n")
	writeFile(t, repo, "docs/diagrams/logo.svg", `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	writeBytes(t, repo, "docs/diagrams/foto.png", pngBytes)

	got, err := ReadDiagramAsset(repo, "docs/diagrams/flujo.mmd")
	want := DiagramAsset{Path: "docs/diagrams/flujo.mmd", Source: DiagramSourceMermaid, Text: "flowchart TD\n  A --> B\n"}
	if err != nil || got != want {
		t.Errorf("mmd = %+v, %v; want %+v", got, err, want)
	}
	got, err = ReadDiagramAsset(repo, "docs/diagrams/./foto.png")
	if err != nil || got.Path != "docs/diagrams/foto.png" || got.Source != DiagramSourceImage || got.Text != "" {
		t.Fatalf("png = %+v, %v", got, err)
	}
	raw, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(got.DataURL, "data:image/png;base64,"))
	if string(raw) != string(pngBytes) {
		t.Errorf("png data URL = %.40q", got.DataURL)
	}
	// An SVG travels as an opaque data: URL for <img>, never as markup.
	got, err = ReadDiagramAsset(repo, "docs/diagrams/logo.svg")
	if err != nil || !strings.HasPrefix(got.DataURL, "data:image/svg+xml;base64,") || got.Text != "" {
		t.Errorf("svg = %+v, %v", got, err)
	}
}

func TestReadDiagramAssetRejectsWhatIsNotADiagramInTheProject(t *testing.T) {
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	writeFile(t, parent, "secret.mmd", "flowchart TD\n")
	writeBytes(t, parent, "secret.png", pngBytes)
	writeFile(t, repo, "docs/diagrams/ok.mmd", "flowchart TD\n")
	writeFile(t, repo, "docs/guia.md", "# Guía\n")
	writeFile(t, repo, "config.toml", "token = 1\n")
	writeFile(t, repo, ".git/x.mmd", "flowchart TD\n")
	writeFile(t, repo, "node_modules/pkg/x.mmd", "flowchart TD\n")
	writeBytes(t, repo, "vendor/x.png", pngBytes)
	writeBytes(t, repo, "docs/diagrams/binario.mmd", []byte{0xff, 0xfe, 0x00})
	if err := os.MkdirAll(filepath.Join(repo, "docs/diagrams/carpeta.mmd"), 0o755); err != nil {
		t.Fatal(err)
	}

	outside := []string{
		"../secret.mmd",
		"docs/../../secret.png",
		`..\secret.mmd`,
		`docs\..\..\secret.png`,
		filepath.Join(parent, "secret.mmd"),
		"/secret.mmd",
		`\secret.mmd`,
		".git/x.mmd",
		"node_modules/pkg/x.mmd",
		"vendor/x.png",
		"docs/../.git/x.mmd",
	}
	for _, rel := range outside {
		if _, err := ReadDiagramAsset(repo, rel); !errors.Is(err, ErrPathOutsideProject) {
			t.Errorf("ReadDiagramAsset(%q) err = %v, want ErrPathOutsideProject", rel, err)
		}
	}
	for _, rel := range []string{"docs/guia.md", "config.toml", "docs/diagrams/ok", "", "docs/diagrams/ok.mmd.txt"} {
		if _, err := ReadDiagramAsset(repo, rel); !errors.Is(err, ErrNotDiagramAsset) {
			t.Errorf("ReadDiagramAsset(%q) err = %v, want ErrNotDiagramAsset", rel, err)
		}
	}
	for _, rel := range []string{"docs/diagrams/falta.mmd", "docs/diagrams/binario.mmd", "docs/diagrams/carpeta.mmd"} {
		if got, err := ReadDiagramAsset(repo, rel); err == nil {
			t.Errorf("ReadDiagramAsset(%q) = %+v, want error", rel, got)
		} else if strings.Contains(err.Error(), parent) {
			t.Errorf("ReadDiagramAsset(%q) expone una ruta absoluta: %v", rel, err)
		}
	}
	if runtime.GOOS == "windows" {
		// Same folder under names NTFS accepts for it.
		for _, rel := range []string{".GIT/x.mmd", ".git./x.mmd", "GIT~1/x.mmd"} {
			if got, err := ReadDiagramAsset(repo, rel); err == nil {
				t.Errorf("ReadDiagramAsset(%q) = %+v, want error", rel, got)
			}
		}
	}
}

func TestReadDiagramAssetRejectsOversizedFiles(t *testing.T) {
	repo := t.TempDir()
	writeBytes(t, repo, "docs/diagrams/justo.mmd", []byte(strings.Repeat("a", maxMermaidFileBytes)))
	writeBytes(t, repo, "docs/diagrams/grande.mmd", []byte(strings.Repeat("a", maxMermaidFileBytes+1)))
	writeBytes(t, repo, "docs/diagrams/grande.png", make([]byte, maxImageBytes+1))
	if _, err := ReadDiagramAsset(repo, "docs/diagrams/justo.mmd"); err != nil {
		t.Errorf("un .mmd en el límite se lee: %v", err)
	}
	if _, err := ReadDiagramAsset(repo, "docs/diagrams/grande.mmd"); !errors.Is(err, ErrDiagramTooLarge) {
		t.Errorf("mmd err = %v, want ErrDiagramTooLarge", err)
	}
	if _, err := ReadDiagramAsset(repo, "docs/diagrams/grande.png"); !errors.Is(err, ErrImageTooLarge) {
		t.Errorf("png err = %v, want ErrImageTooLarge", err)
	}
}

func TestArchitectureRejectsLinksLeavingTheProject(t *testing.T) {
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	outside := filepath.Join(parent, "outside")
	writeFile(t, outside, "secret.mmd", "flowchart TD\n  SECRETO --> B\n")
	writeFile(t, outside, "adr.md", adrFile("ADR-900", "Secreto", "accepted", ""))
	writeFile(t, repo, "docs/diagrams/ok.mmd", "flowchart TD\n")
	if out, err := exec.Command("git", "init", "--quiet", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	if err := os.MkdirAll(filepath.Join(repo, "docs/adr"), 0o755); err != nil {
		t.Fatal(err)
	}
	linkDir := filepath.Join(repo, "docs", "diagrams", "out")
	if runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", linkDir, outside).CombinedOutput(); err != nil {
			t.Skip("mklink /J unavailable:", err, string(out))
		}
	} else {
		if err := os.Symlink(outside, linkDir); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(outside, "secret.mmd"), filepath.Join(repo, "docs/diagrams/link.mmd")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(outside, "adr.md"), filepath.Join(repo, "docs/adr/link.md")); err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range []string{"docs/diagrams/out/secret.mmd", "docs/diagrams/link.mmd"} {
		if runtime.GOOS == "windows" && strings.HasSuffix(rel, "link.mmd") {
			continue
		}
		if got, err := ReadDiagramAsset(repo, rel); !errors.Is(err, ErrPathOutsideProject) {
			t.Errorf("ReadDiagramAsset(%q) = %+v, %v; want ErrPathOutsideProject", rel, got, err)
		}
	}
	arch, err := BuildArchitecture(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(arch.ADRs) != 0 {
		t.Errorf("un ADR enlazado desde afuera entró al índice: %+v", arch.ADRs)
	}
	for _, d := range arch.Diagrams {
		if d.Path != "docs/diagrams/ok.mmd" {
			t.Errorf("un diagrama enlazado desde afuera entró al índice: %+v", d)
		}
	}
}

func TestArchitectureLeavesTheProjectUnchanged(t *testing.T) {
	repo, _ := readOnlyFixture(t)
	writeFile(t, repo, "docs/adr/0001-a.md", adrFile("ADR-001", "A", "superseded", ""))
	writeFile(t, repo, "docs/adr/0002-b.md", adrFile("ADR-002", "B", "accepted", "supersedes: ADR-001\n"))
	writeFile(t, repo, "docs/adr/0003-sin-tipo.md", "# Sin tipo\n")
	writeFile(t, repo, "docs/architecture/flujo.md", "# Flujo\n\n```mermaid\nflowchart LR\n```\n")
	writeFile(t, repo, "docs/diagrams/flujo.mmd", "flowchart TD\n")
	writeFile(t, repo, "docs/diagrams/logo.svg", `<svg xmlns="http://www.w3.org/2000/svg"/>`)
	before := snapshot(t, repo)

	arch, err := BuildArchitecture(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(arch.ADRs) != 2 || len(arch.Unclassified) != 2 {
		t.Errorf("el índice no leyó el proyecto: %d ADRs, %d sin clasificar", len(arch.ADRs), len(arch.Unclassified))
	}
	for _, rel := range []string{"docs/diagrams/flujo.mmd", "docs/diagrams/logo.svg", "../afuera.mmd", "docs/diagrams/falta.png"} {
		_, _ = ReadDiagramAsset(repo, rel)
	}
	requireUnchanged(t, before, snapshot(t, repo))
}

// Review finding: every ADR replacing every other one used to produce one
// problem per back edge, each naming the whole cycle, until the app ran out
// of memory. Now each ADR gets one bounded problem and the list is capped.
func TestBuildArchitectureBoundsTangledSupersedes(t *testing.T) {
	repo := newGitRepo(t)
	const n = 150
	ids := make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf("ADR-%03d", i+1)
	}
	for i, id := range ids {
		writeFile(t, repo, fmt.Sprintf("docs/adr/%03d.md", i+1), adrFile(id, "T"+id, "accepted", "supersedes: ["+strings.Join(ids, ", ")+"]\n"))
	}
	arch, err := BuildArchitecture(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(arch.Problems) != maxArchProblems+1 {
		t.Fatalf("avisos = %d, want %d (tope + resumen)", len(arch.Problems), maxArchProblems+1)
	}
	last := arch.Problems[maxArchProblems]
	if last.Path != "" || !strings.HasPrefix(last.Message, "se omitieron ") {
		t.Errorf("último aviso = %+v, want el resumen de omitidos", last)
	}
	total := 0
	for _, p := range arch.Problems {
		total += len(p.Message)
		if strings.Contains(p.Message, "ciclo") && !strings.Contains(p.Message, "ADR-001, ADR-002, ADR-003, ADR-004, ADR-005 y 45 más") {
			t.Fatalf("aviso de ciclo sin acotar: %q", p.Message)
		}
	}
	if total > 100<<10 {
		t.Errorf("los avisos suman %d bytes, want < 100 KiB", total)
	}
}

func TestBuildArchitectureIgnoresAbsurdProposalNumbers(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "notas/x.md", "---\ntype: adr\nid: ADR-99999999999999999999\ntitle: X\nstatus: accepted\n---\n")
	writeFile(t, repo, "docs/adr/0002-sin.md", "# Sin tipo\n")
	arch, err := BuildArchitecture(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(arch.Unclassified) != 1 || arch.Unclassified[0].ID != "ADR-001" {
		t.Errorf("propuesta = %+v, want ADR-001", arch.Unclassified)
	}
}

// Review finding: a path tracked through a folder that is a link out of the
// project must not enter the index, or its listing reveals what exists outside.
func TestBuildArchitectureSkipsTrackedPathsThroughLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need developer mode or admin on Windows")
	}
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	outside := filepath.Join(parent, "outside")
	writeFile(t, outside, "s.mmd", "flowchart TD\n")
	writeFile(t, outside, "s.md", adrFile("ADR-900", "Secreto", "accepted", ""))
	writeFile(t, repo, "docs/diagrams/ok.mmd", "flowchart TD\n")
	gitIn(t, filepath.Dir(repo), "init", "--quiet", repo)
	if err := os.Symlink(outside, filepath.Join(repo, "docs/diagrams/out")); err != nil {
		t.Fatal(err)
	}
	blob := strings.TrimSpace(gitIn(t, repo, "hash-object", "-w", "docs/diagrams/ok.mmd"))
	for _, rel := range []string{"docs/diagrams/out/s.mmd", "docs/diagrams/out/s.md", "docs/diagrams/out/nope.png"} {
		gitIn(t, repo, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+rel)
	}
	arch, err := BuildArchitecture(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(arch.Diagrams) != 1 || arch.Diagrams[0].Path != "docs/diagrams/ok.mmd" || len(arch.ADRs) != 0 {
		t.Errorf("el índice siguió un enlace: diagramas %+v, ADRs %+v", arch.Diagrams, arch.ADRs)
	}
}

// Review finding: a hostile .git can make ls-files fetch from a promisor
// remote it names (here, by expanding a sparse index whose tree is missing),
// which runs the repository's core.sshCommand. The listing must not.
func TestBuildArchitectureDoesNotFetchFromTheRepositoryRemote(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the trap's shell command is POSIX")
	}
	// go test exports GIT_SSH_COMMAND, which would hide core.sshCommand.
	if v, ok := os.LookupEnv("GIT_SSH_COMMAND"); ok {
		os.Unsetenv("GIT_SSH_COMMAND")
		t.Cleanup(func() { os.Setenv("GIT_SSH_COMMAND", v) })
	}
	repo := newGitRepo(t)
	writeFile(t, repo, "docs/adr/0001-a.md", adrFile("ADR-001", "A", "accepted", ""))
	writeFile(t, repo, "otro/b.md", "# B\n")
	gitIn(t, repo, "add", ".")
	gitIn(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "--quiet", "-m", "init")
	tree := strings.TrimSpace(gitIn(t, repo, "rev-parse", "HEAD:otro"))
	gitIn(t, repo, "sparse-checkout", "init", "--cone", "--sparse-index")
	gitIn(t, repo, "sparse-checkout", "set", "docs")
	if err := os.Remove(filepath.Join(repo, ".git", "objects", tree[:2], tree[2:])); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "fetched")
	for _, kv := range [][2]string{
		{"core.repositoryformatversion", "1"},
		{"extensions.partialClone", "origin"},
		{"remote.origin.url", "ssh://example.invalid/x"},
		{"remote.origin.promisor", "true"},
		{"protocol.ssh.allow", "always"},
		{"core.sshCommand", "touch '" + marker + "'; false"},
	} {
		gitIn(t, repo, "config", kv[0], kv[1])
	}
	arch, err := BuildArchitecture(context.Background(), repo)
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("git ejecutó el core.sshCommand del proyecto")
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(arch.ADRs) != 1 {
		t.Errorf("ADRs = %+v, want el de docs/adr", arch.ADRs)
	}
}

// Review finding: a long untrusted value used to be copied into every
// problem and link, so a 0.5 MB file produced a payload of hundreds of MB.
func TestBuildArchitectureBoundsLongFrontmatterValues(t *testing.T) {
	repo := newGitRepo(t)
	long := strings.Repeat("x", 500_000)
	reqs := make([]string, 600)
	for i := range reqs {
		reqs[i] = "REQ-" + long[:1000]
	}
	writeFile(t, repo, "docs/adr/0099-sin-tipo.md", "# "+strings.Repeat("é", 100_000)+"\n")
	writeFile(t, repo, "docs/adr/0001.md", "---\ntype: adr\nid: ADR-"+long+"\ntitle: "+long+"\nstatus: "+long+"\nrequirements: ["+strings.Join(reqs, ", ")+"]\nsupersedes: [nope, nope, ADR-002]\n---\n")
	var ids []string
	for i := 2; i <= 40; i++ {
		ids = append(ids, fmt.Sprintf("ADR-%03d", i))
	}
	for _, id := range ids {
		writeFile(t, repo, "docs/adr/"+id+".md", adrFile(id, long[:20_000], "proposed", "supersedes: ["+strings.Join(ids, ", ")+"]\n"))
	}
	arch, err := BuildArchitecture(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(arch)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) > 8<<20 {
		t.Errorf("el índice serializado ocupa %d bytes, want < 8 MiB", len(payload))
	}
	first := findADR(t, arch, "docs/adr/0001.md")
	if n := len([]rune(first.ID)); n > maxArchField || len([]rune(first.Title)) > maxArchField {
		t.Errorf("id/título sin acotar: %d runas", n)
	}
	if len(arch.Unclassified) != 1 || len([]rune(arch.Unclassified[0].Title)) > maxArchField || len(arch.Unclassified[0].Block) > 1024 {
		t.Errorf("propuesta sin acotar: %d propuestas", len(arch.Unclassified))
	}
	if len(first.Requirements) > maxArchList {
		t.Errorf("requisitos = %d, want <= %d", len(first.Requirements), maxArchList)
	}
	if !hasProblem(arch, "docs/adr/0001.md", "requirements tiene 600 entradas; se leen solo las primeras 50") {
		t.Error("falta el aviso de la lista recortada")
	}
	if got := linkIDs(first.Supersedes); !reflect.DeepEqual(got, []string{"?nope", "ADR-002"}) {
		t.Errorf("supersedes = %v, want una sola referencia rota repetida", got)
	}
}
