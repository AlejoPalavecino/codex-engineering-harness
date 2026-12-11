package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

// REQ-010: going through every view of v3.0 over a project leaves it exactly
// as it was. These tests exercise the whole read surface the app's services
// call (projects, docs, watcher, boards, validator, GitHub) on a fixture that
// would show any write: a dirty worktree, ignored files, links out of the
// project and a core.fsmonitor command that writes inside it.

const fixtureBoard = `# Feature: Reservas

- **Spec:** docs/guia.md
- **Design:** docs/guia.md#diseno
- **Approval:** approved

### TASK-001 — Reservar un turno
- **State:** PLANNED
- **Depends on:** none
- **Owner:** chuli_worker
- **Acceptance:** Se reserva un turno libre.
- **Evidence:** none
- **Blocker:** none
`

// fsmonitorMarker is the file the fixture's core.fsmonitor command writes
// inside the project if git ever runs it.
const fsmonitorMarker = "fsmonitor-ran.txt"

func gitIn(t *testing.T, repo string, args ...string) string {
	t.Helper()
	// The fixture carries a hostile core.fsmonitor: the test's own git calls
	// must not run it either.
	full := append([]string{"-c", "core.fsmonitor=false", "-C", repo}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// readOnlyFixture builds a repository in the state a real project is usually
// in, plus the traps that would reveal a write. It returns the project root
// and a folder outside it that a link inside the project points to.
func readOnlyFixture(t *testing.T) (repo, outside string) {
	t.Helper()
	parent := t.TempDir()
	repo = filepath.Join(parent, "proyecto")
	outside = filepath.Join(parent, "fuera")
	if out, err := exec.Command("git", "init", "--quiet", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	writeFile(t, repo, "README.md", "# Demo\n\nVer [la guía](docs/guia.md).\n\n```mermaid\ngraph TD; A-->B\n```\n")
	writeFile(t, repo, "docs/guia.md", "---\ntitle: Guía\nstatus: draft\n---\n# Guía\n\n## Diseño\n\nTexto.\n")
	writeFile(t, repo, "odd/tasks/bien.md", fixtureBoard)
	writeFile(t, repo, "odd/tasks/mal.md", strings.Replace(fixtureBoard, "- **Owner:** chuli_worker\n", "", 1))
	writeFile(t, repo, ".gitignore", "secreto/\n")
	writeBytes(t, repo, "assets/logo.png", pngBytes)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "-c", "user.name=fixture", "-c", "user.email=fixture@example.com", "commit", "--quiet", "-m", "fixture")

	// A worktree with pending work: modified, untracked and ignored files.
	writeFile(t, repo, "README.md", "# Demo\n\nCambio sin commit.\n")
	writeFile(t, repo, "notas.md", "# Notas sin seguimiento\n")
	writeFile(t, repo, "secreto/clave.md", "# Ignorado\n")
	gitIn(t, repo, "remote", "add", "origin", "https://github.com/acme/demo.git")

	// A command git would run on status-like calls; it writes inside the
	// project, so running it changes the fingerprint.
	hook := filepath.Join(parent, "hook.sh")
	marker := filepath.ToSlash(filepath.Join(repo, fsmonitorMarker))
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho ran > '"+marker+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "config", "core.fsmonitor", filepath.ToSlash(hook))

	// A folder inside the project that points outside it.
	writeFile(t, outside, "robado.md", "# Fuera del proyecto\n")
	writeBytes(t, outside, "robado.png", pngBytes)
	writeFile(t, outside, "tablero.md", fixtureBoard)
	if !linkDir(t, outside, filepath.Join(repo, "enlace")) {
		t.Log("sin enlaces de carpeta en este sistema: se omiten los casos de enlace")
	}
	// A file link as the last component (needs privileges on Windows).
	if err := os.Symlink(filepath.Join(outside, "robado.md"), filepath.Join(repo, "directo.md")); err != nil {
		t.Log("sin enlaces de archivo en este sistema: se omite ese caso")
	}

	// A tracked file whose stat info is older in the index than on disk, with
	// the same content: any git call that refreshes the index rewrites
	// .git/index, as a plain `git status` does.
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(repo, "docs", "guia.md"), later, later); err != nil {
		t.Fatal(err)
	}
	return repo, outside
}

// requireArmedTrap shows that, with the current PATH, git runs the fixture's
// core.fsmonitor when nothing disables it, so its absence later means
// something. It uses ls-files, which does not refresh the index.
func requireArmedTrap(t *testing.T, repo string) {
	t.Helper()
	if out, err := exec.Command("git", "-C", repo, "ls-files").CombinedOutput(); err != nil {
		t.Fatalf("git ls-files: %v\n%s", err, out)
	}
	marker := filepath.Join(repo, fsmonitorMarker)
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("la trampa de core.fsmonitor no se dispara: la prueba no vería que git la ejecute")
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
}

// findPython returns a usable Python command, or nil; only the validator
// part of these tests needs it.
func findPython() []string {
	for _, c := range [][]string{{"python"}, {"python3"}, {"py", "-3"}} {
		p, err := exec.LookPath(c[0])
		if err != nil {
			continue
		}
		cmd := append([]string{p}, c[1:]...)
		if exec.Command(cmd[0], append(cmd[1:], "-c", "pass")...).Run() == nil {
			return cmd
		}
	}
	return nil
}

func repoValidator(t *testing.T, python []string) Validator {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "taskboard.py"))
	if err != nil {
		t.Fatal(err)
	}
	return Validator{Command: python, Script: script, Profile: "repo"}
}

// linkDir makes link point to target: a junction on Windows (no privileges
// needed), a symlink elsewhere.
func linkDir(t *testing.T, target, link string) bool {
	t.Helper()
	if runtime.GOOS == "windows" {
		return exec.Command("cmd", "/c", "mklink", "/J", link, target).Run() == nil
	}
	return os.Symlink(target, link) == nil
}

// projectSnapshot is the SHA-256 fingerprint of everything under root,
// .git included, without following links, plus git status.
type projectSnapshot struct {
	tree   map[string]string
	status string
}

func snapshot(t *testing.T, root string) projectSnapshot {
	t.Helper()
	tree := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		switch {
		case d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0:
			target, _ := os.Readlink(p)
			tree[rel] = "link:" + target
			if d.IsDir() {
				return fs.SkipDir
			}
		case d.IsDir():
			tree[rel] = "dir"
		default:
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			tree[rel] = hex.EncodeToString(sum[:])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// --no-optional-locks: git status must not refresh the index itself.
	status := gitIn(t, root, "--no-optional-locks", "status", "--porcelain=v1", "-uall", "--ignored")
	return projectSnapshot{tree: tree, status: status}
}

func requireUnchanged(t *testing.T, before, after projectSnapshot) {
	t.Helper()
	if _, ok := after.tree[fsmonitorMarker]; ok {
		t.Error("git ejecutó el core.fsmonitor del proyecto")
	}
	for k, v := range before.tree {
		if w, ok := after.tree[k]; !ok {
			t.Errorf("se borró %s", k)
		} else if v != w {
			t.Errorf("cambió %s", k)
		}
	}
	for k := range after.tree {
		if _, ok := before.tree[k]; !ok {
			t.Errorf("se creó %s", k)
		}
	}
	if before.status != after.status {
		t.Errorf("git status cambió\nantes:\n%s\ndespués:\n%s", before.status, after.status)
	}
}

// findShell locates sh on PATH, or inside Git for Windows' usr/bin or bin
// folders so standard Windows shells and CI still arm the core.fsmonitor trap.
func findShell() string {
	if sh, err := exec.LookPath("sh"); err == nil {
		return sh
	}
	if runtime.GOOS == "windows" {
		if git, err := exec.LookPath("git"); err == nil {
			base := filepath.Dir(filepath.Dir(git))
			for _, rel := range []string{filepath.Join("usr", "bin", "sh.exe"), filepath.Join("bin", "sh.exe")} {
				candidate := filepath.Join(base, rel)
				if _, err := os.Stat(candidate); err == nil {
					return candidate
				}
			}
		}
	}
	return ""
}

// installFakeGhKeepingShell installs the fake gh but keeps sh reachable, so
// the fixture's core.fsmonitor trap can still fire under the narrowed PATH.
func installFakeGhKeepingShell(t *testing.T, mode string) {
	t.Helper()
	sh := findShell()
	if sh == "" {
		t.Skip("sh no está disponible: la trampa de core.fsmonitor no podría dispararse")
	}
	installFakeGh(t, mode)
	t.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+filepath.Dir(sh))
}

func TestEveryReadViewLeavesTheProjectUnchanged(t *testing.T) {
	python := findPython() // before installFakeGh narrows PATH
	repo, _ := readOnlyFixture(t)
	installFakeGhKeepingShell(t, "ok")
	requireArmedTrap(t, repo)
	before := snapshot(t, repo)
	ctx := context.Background()

	// Projects: adding, listing and removing a project only touches the
	// app's own list, which lives outside the project.
	store := NewProjectStore(filepath.Join(t.TempDir(), "projects.json"))
	p, err := store.Add(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.List(); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(p.ID); err != nil {
		t.Fatal(err)
	}

	// Documents: list and read every one, as the Documentos tab does.
	docs, err := ListDocs(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}
	listed := docPaths(docs)
	for _, want := range []string{"README.md", "docs/guia.md", "notas.md", "odd/tasks/bien.md", "odd/tasks/mal.md"} {
		if !listed[want] {
			t.Errorf("no listó %s: %v", want, listed)
		}
	}
	for _, d := range docs {
		doc, err := ReadDoc(repo, d.Path)
		switch {
		case d.Path == "directo.md" || strings.HasPrefix(d.Path, "enlace/"):
			if !errors.Is(err, ErrPathOutsideProject) {
				t.Errorf("%s: err = %v, quiero ErrPathOutsideProject", d.Path, err)
			}
		case err != nil:
			t.Errorf("leer %s: %v", d.Path, err)
		case doc.Body == "":
			t.Errorf("%s: cuerpo vacío", d.Path)
		}
	}

	// Images referenced from a document, as the reader shows them.
	if img, err := ReadImage(repo, "docs/guia.md", "../assets/logo.png"); err != nil || !strings.HasPrefix(img, "data:image/png;base64,") {
		t.Errorf("imagen del proyecto: %.40q, %v", img, err)
	}

	// Watcher: observing the open project, as live reload does.
	stop, err := WatchDocs(ctx, repo, func([]string) {})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	if err := stop(); err != nil {
		t.Fatal(err)
	}

	// Boards: list them, and check each one with the real validator when
	// Python is available (the rest of the test does not need it).
	boards, err := ListBoards(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(boards) != 2 {
		t.Fatalf("tableros = %d", len(boards))
	}
	if python == nil {
		t.Log("Python no está disponible: se omite la comprobación de tableros")
	} else {
		v := repoValidator(t, python)
		got := map[string]ValidityStatus{}
		for _, b := range boards {
			got[b.Path] = v.Check(ctx, repo, b.Path).Status
		}
		if got["odd/tasks/bien.md"] != Valid || got["odd/tasks/mal.md"] != Invalid {
			t.Fatalf("validez = %v", got)
		}
	}

	// GitHub: open PRs and issues through gh, in the project folder.
	if view := (GitHub{}).Open(ctx, repo); view.Problem != nil || len(view.PullRequests) == 0 {
		t.Fatalf("github = %+v", view)
	}

	if err := store.Remove(p.ID); err != nil {
		t.Fatal(err)
	}
	requireUnchanged(t, before, snapshot(t, repo))
}

// Paths that leave the project are rejected by every view, and trying them
// changes nothing either.
func TestPathsOutsideTheProjectAreRejected(t *testing.T) {
	repo, outside := readOnlyFixture(t)
	_, hasLink := os.Lstat(filepath.Join(repo, "enlace"))
	_, hasFileLink := os.Lstat(filepath.Join(repo, "directo.md"))
	before := snapshot(t, repo)

	escapes := []string{
		"../fuera/robado.md",
		"docs/../../fuera/robado.md",
		filepath.Join(outside, "robado.md"),
		filepath.ToSlash(filepath.Join(outside, "robado.md")),
	}
	if hasLink == nil {
		escapes = append(escapes, "enlace/robado.md", "enlace/./robado.md")
	}
	if hasFileLink == nil {
		escapes = append(escapes, "directo.md")
	}
	for _, rel := range escapes {
		if doc, err := ReadDoc(repo, rel); !errors.Is(err, ErrPathOutsideProject) {
			t.Errorf("%q: err = %v, quiero ErrPathOutsideProject (cuerpo %q)", rel, err, doc.Body)
		}
	}

	imageEscapes := []string{"../../fuera/robado.png", "../%2e%2e/fuera/robado.png", filepath.Join(outside, "robado.png"), filepath.ToSlash(filepath.Join(outside, "robado.png"))}
	if hasLink == nil {
		imageEscapes = append(imageEscapes, "../enlace/robado.png")
	}
	for _, src := range imageEscapes {
		if img, err := ReadImage(repo, "docs/guia.md", src); !errors.Is(err, ErrPathOutsideProject) {
			t.Errorf("imagen %q: err = %v, quiero ErrPathOutsideProject (%.30q)", src, err, img)
		}
	}

	// The path is rejected before anything runs: with a validator that cannot
	// start, reaching it would show up as a launch failure instead.
	v := Validator{Command: []string{"no-existe-python"}, Script: "taskboard.py", Profile: "repo"}
	for _, rel := range []string{"../fuera/tablero.md", "odd/tasks/../../../fuera/tablero.md", "odd/tasks/../../fuera/tablero.md", filepath.Join(outside, "tablero.md")} {
		got := v.Check(context.Background(), repo, rel)
		if got.Status != Unchecked || got.Cause == "" || strings.Contains(got.Cause, "ejecutar") {
			t.Errorf("comprobó %q fuera del proyecto: %+v", rel, got)
		}
	}

	if hasLink == nil {
		// Whatever git reports under the link, no view exposes its content.
		docs, err := ListDocs(context.Background(), repo)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range docs {
			if !strings.HasPrefix(d.Path, "enlace/") {
				continue
			}
			if _, err := ReadDoc(repo, d.Path); !errors.Is(err, ErrPathOutsideProject) {
				t.Errorf("%s: err = %v, quiero ErrPathOutsideProject", d.Path, err)
			}
		}
		boards, err := ListBoards(context.Background(), repo)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range boards {
			if strings.Contains(b.Path, "enlace") || b.Title == "Fuera del proyecto" {
				t.Errorf("tablero de fuera del proyecto: %+v", b)
			}
		}
	}
	requireUnchanged(t, before, snapshot(t, repo))
}

// A board folder that is itself a link out of the project is not followed.
func TestBoardsFolderLinkedOutsideIsNotRead(t *testing.T) {
	parent := t.TempDir()
	repo := filepath.Join(parent, "proyecto")
	outside := filepath.Join(parent, "fuera")
	if out, err := exec.Command("git", "init", "--quiet", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	writeFile(t, outside, "tasks/robado.md", fixtureBoard)
	if err := os.MkdirAll(filepath.Join(repo, "odd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !linkDir(t, filepath.Join(outside, "tasks"), filepath.Join(repo, "odd", "tasks")) {
		t.Skip("sin enlaces de carpeta en este sistema")
	}
	before := snapshot(t, repo)
	boards, err := ListBoards(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range boards {
		if b.Error == "" {
			t.Errorf("leyó un tablero a través del enlace: %+v", b)
		}
	}
	v := Validator{Command: []string{"no-existe-python"}, Script: "taskboard.py", Profile: "repo"}
	if got := v.Check(context.Background(), repo, "odd/tasks/robado.md"); got.Status != Unchecked || !strings.Contains(got.Cause, ErrPathOutsideProject.Error()) {
		t.Errorf("comprobó un tablero a través del enlace: %+v", got)
	}
	requireUnchanged(t, before, snapshot(t, repo))
}

// The fingerprint and status would see a write: a sanity check that the
// comparison is not vacuous.
func TestSnapshotSeesWrites(t *testing.T) {
	repo, _ := readOnlyFixture(t)
	before := snapshot(t, repo)
	for _, change := range []func(){
		// A plain status refreshes the index's stale stat info and rewrites
		// .git/index without changing any tracked content.
		func() { gitIn(t, repo, "status", "--porcelain") },
		func() { writeFile(t, repo, "docs/guia.md", "# otra\n") },
		func() { writeFile(t, repo, "nuevo.md", "# nuevo\n") },
		func() { writeFile(t, repo, ".git/info/exclude", "*.tmp\n") },
	} {
		change()
		after := snapshot(t, repo)
		same := len(before.tree) == len(after.tree) && before.status == after.status
		if same {
			for k, v := range before.tree {
				if after.tree[k] != v {
					same = false
					break
				}
			}
		}
		if same {
			t.Fatal("la huella no vio un cambio")
		}
		before = after
	}
	keys := make([]string, 0, len(before.tree))
	for k := range before.tree {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) == 0 || before.tree[".git"] != "dir" {
		t.Fatalf("la huella no incluye .git: %v", keys[:min(5, len(keys))])
	}
}

// v3.1 REQ-007: going through the Trazabilidad tab (graph with the real
// validator, PRs through gh, unclassified proposals) leaves the project
// exactly as it was, on the same fixture and traps as REQ-010.
func TestTraceTabLeavesTheProjectUnchanged(t *testing.T) {
	python := findPython() // before installFakeGh narrows PATH
	repo, _ := readOnlyFixture(t)
	// Traceability content: a traced board, a legacy one, an epic and a
	// story, all uncommitted like work in progress. docs/guia.md and
	// notas.md have no type, so they get a proposal.
	writeFile(t, repo, "odd/tasks/reservas.md", tracedBoard)
	writeFile(t, repo, "odd/tasks/legado.md", legacyBoard)
	writeFile(t, repo, "docs/epics/EP-001.md", "---\nid: EP-001\ntype: epic\ntitle: Reservas\nstatus: in_progress\n---\n# Reservas\n")
	writeFile(t, repo, "docs/stories/US-001.md", "---\nid: US-001\ntype: story\ntitle: Reservar\nstatus: ready\nepic: EP-001\nrequirements: [reservas#REQ-001]\n---\n")
	// A board with fingerprinted evidence, so check --current really
	// recomputes fingerprints over the project: one task current, one stale.
	var v *Validator
	if python == nil {
		t.Log("Python no está disponible: el grafo se arma sin validar evidencia")
	} else {
		rv := repoValidator(t, python)
		v = &rv
		writeEvidenceBoard(t, repo, rv)
	}
	installFakeGhKeepingShell(t, "prs")
	requireArmedTrap(t, repo)
	before := snapshot(t, repo)
	ctx := context.Background()

	g, err := BuildTrace(ctx, repo, v)
	if err != nil {
		t.Fatal(err)
	}
	// The graph really read everything, so the comparison below means something.
	if len(g.Epics) != 1 || len(g.Stories) != 1 || len(g.Requirements) == 0 {
		t.Fatalf("grafo incompleto: %+v", g)
	}
	tasks := map[string]TraceEvidence{}
	for _, task := range g.Tasks {
		tasks[task.ID] = task.Evidence
	}
	if _, ok := tasks["reservas#TASK-001"]; !ok {
		t.Fatalf("tareas = %v", tasks)
	}
	if _, ok := tasks["legado#TASK-001"]; !ok {
		t.Fatalf("tareas = %v", tasks)
	}
	if python != nil {
		if e := tasks["evidencia#TASK-001"]; e.Status != "current" {
			t.Errorf("evidencia#TASK-001 = %+v: el validador no confirmó la huella", e)
		}
		if e := tasks["evidencia#TASK-002"]; e.Status != "stale" {
			t.Errorf("evidencia#TASK-002 = %+v: el validador no vio el cambio de b.go", e)
		}
	}
	unclassified := map[string]bool{}
	for _, u := range g.Unclassified {
		unclassified[u.Path] = true
	}
	if !unclassified["docs/guia.md"] || !unclassified["notas.md"] {
		t.Fatalf("sin clasificar = %+v", g.Unclassified)
	}
	prs, err := TracePullRequests(ctx, repo, GitHub{})
	if err != nil {
		t.Fatal(err)
	}
	if prs.Problem != nil || len(prs.PullRequests) != 1 || prs.PullRequests[0].Number != 12 {
		t.Fatalf("PRs = %+v", prs)
	}

	requireUnchanged(t, before, snapshot(t, repo))
}

func readOnlyEnvFixture(t *testing.T) (repo, ghRepo, outside, remote, cDev, cHotfix string) {
	t.Helper()
	repo, outside = readOnlyFixture(t)
	gitIn(t, repo, "branch", "-M", "main")
	gitIn(t, repo, "branch", "release")
	gitIn(t, repo, "checkout", "--quiet", "-b", "develop")
	cDev = commitAt(t, repo, "dev change", 1_700_000_200)
	gitIn(t, repo, "checkout", "--quiet", "main")
	cHotfix = commitAt(t, repo, "hotfix change", 1_700_000_300)
	gitIn(t, repo, "checkout", "--quiet", "develop")

	remote = filepath.Join(filepath.Dir(repo), "origin")
	gitIn(t, repo, "clone", "--quiet", repo, remote)
	gitIn(t, remote, "branch", "main", "origin/main")
	gitIn(t, remote, "branch", "release", "origin/release")
	gitIn(t, remote, "checkout", "--quiet", "main")
	gitIn(t, repo, "remote", "set-url", "origin", remote)

	ghRepo, _ = readOnlyFixture(t)
	return repo, ghRepo, outside, remote, cDev, cHotfix
}

// forwardedGitHub runs real GitHub{} calls (real ghSetup + runGhJSON + fake gh)
// against ghRepo (which keeps the https://github.com/acme/demo.git origin) while
// BuildEnvironmentsView / BuildLevels runs real git against the local origin.
type forwardedGitHub struct {
	target string
}

func (f forwardedGitHub) AllPullRequests(ctx context.Context, _ string) GitHubPRs {
	return GitHub{}.AllPullRequests(ctx, f.target)
}

func (f forwardedGitHub) DeploymentHeads(ctx context.Context, _ string, envs []string) map[string]DeploymentHead {
	return GitHub{}.DeploymentHeads(ctx, f.target, envs)
}

func (f forwardedGitHub) PRChecks(ctx context.Context, _ string, numbers []int) map[int]PRChecks {
	return GitHub{}.PRChecks(ctx, f.target, numbers)
}

func (f forwardedGitHub) StageRules(ctx context.Context, _ string, branch, environment string) StageRules {
	return GitHub{}.StageRules(ctx, f.target, branch, environment)
}

// v3.1 Corte 2 REQ-008: going through the Entornos tab (pipeline with gates,
// hotfix and drift, levels with proposals, and the file watcher) leaves the
// project and .git completely unchanged on the hostile fixture.
func TestEnvironmentsTabLeavesTheProjectUnchanged(t *testing.T) {
	python := findPython() // before installFakeGh narrows PATH
	repo, ghRepo, outside, _, cDev, cHotfix := readOnlyEnvFixture(t)
	writeFile(t, repo, environmentsFile, `{
  "version": 1,
  "stages": [
    { "name": "dev", "branch": "develop" },
    { "name": "preprod", "branch": "release" },
    { "name": "prod", "deployment": "production", "branch": "main" }
  ]
}`)
	writeFile(t, repo, "go.mod", "module acme.invalid/demo\n\ngo 1.23\n")
	writeFile(t, repo, ".github/workflows/ci.yml", "name: CI\non:\n  pull_request:\njobs:\n  go:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./...\n")

	var v *Validator
	if python == nil {
		t.Log("Python no está disponible: el pipeline se arma sin validar evidencia")
	} else {
		rv := repoValidator(t, python)
		v = &rv
		writeEvidenceBoard(t, repo, rv)
	}

	// Build secondary fixtures before installFakeGhKeepingShell narrows PATH so
	// Windows junctions (cmd /c mklink /J) still find cmd.exe.
	repoNoFile, ghRepoNoFile, _, _, _, _ := readOnlyEnvFixture(t)
	writeFile(t, repoNoFile, "go.mod", "module acme.invalid/demo\n\ngo 1.23\n")
	writeFile(t, repoNoFile, ".github/workflows/ci.yml", "name: CI\non:\n  pull_request:\njobs:\n  go:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./...\n")

	repoLink, _, outsideLink, _, _, _ := readOnlyEnvFixture(t)
	writeFile(t, outsideLink, "environments.json", `{"version":1,"stages":[{"name":"dev","branch":"develop"},{"name":"prod","branch":"main"}]}`)
	hasChuliLink := linkDir(t, outsideLink, filepath.Join(repoLink, ".chuli"))

	repoLevel0, ghRepoLevel0, _, _, _, _ := readOnlyEnvFixture(t)
	writeFile(t, repoLevel0, "go.mod", "module acme.invalid/demo\n\ngo 1.23\n")

	installFakeGhKeepingShell(t, "envs")
	t.Setenv("CHULI_FAKE_GH_COMMIT", cDev)
	t.Setenv("CHULI_FAKE_GH_HOTFIX", cHotfix)
	t.Setenv("CHULI_FAKE_GH_DEPLOY", cHotfix)
	requireArmedTrap(t, repo)
	requireArmedTrap(t, ghRepo)
	before := snapshot(t, repo)
	beforeGh := snapshot(t, ghRepo)
	ctx := context.Background()
	src := forwardedGitHub{target: ghRepo}

	view, err := BuildEnvironmentsView(ctx, repo, src, v)
	if err != nil {
		t.Fatal(err)
	}
	if view.Problem != nil || view.Pipeline == nil {
		t.Fatalf("vista incompleta: %+v", view)
	}
	for _, s := range view.Pipeline.Stages {
		if !s.Checked {
			t.Errorf("etapa sin comprobar: %+v", s)
		}
	}
	byPR := map[int]PipelinePR{}
	for _, pr := range view.Pipeline.PullRequests {
		byPR[pr.Number] = pr
	}
	if pr := byPR[10]; pr.Current != "dev" || pr.Next != "preprod" || len(pr.Gates) != 3 {
		t.Fatalf("PR #10 = %+v", pr)
	}
	if g := gateOf(byPR[10], GateCI); g.Status != GateMet {
		t.Errorf("CI de #10 = %+v", g)
	}
	if python != nil {
		if g := gateOf(byPR[10], GateEvidence); g.Status != GateFailed {
			t.Errorf("evidencia de #10 = %+v (esperado failed por b.go modificado)", g)
		}
	}
	if g := gateOf(byPR[10], GateRules); g.Status != GatePending {
		t.Errorf("reglas de #10 = %+v", g)
	}
	if pr := byPR[20]; pr.Current != "prod" || pr.Hotfix == nil || len(view.Pipeline.Gaps) != 2 {
		t.Fatalf("hotfix #20 = %+v, gaps = %+v", pr, view.Pipeline.Gaps)
	}
	if len(view.Pipeline.Drift) == 0 {
		t.Errorf("esperaba aviso de rama sin reglas en dev")
	}

	levels := BuildLevels(ctx, repo, src)
	if levels.Level != 3 {
		t.Fatalf("nivel = %+v, quiero 3", levels)
	}

	stop, err := WatchDocs(ctx, repo, func([]string) {})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond)
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	requireUnchanged(t, before, snapshot(t, repo))
	requireUnchanged(t, beforeGh, snapshot(t, ghRepo))

	// Without .chuli/environments.json, Levels builds proposals (2->3)
	// and still writes nothing to the project.
	requireArmedTrap(t, repoNoFile)
	requireArmedTrap(t, ghRepoNoFile)
	beforeNoFile := snapshot(t, repoNoFile)
	beforeGhNoFile := snapshot(t, ghRepoNoFile)

	noFileView, err := BuildEnvironmentsView(ctx, repoNoFile, forwardedGitHub{target: ghRepoNoFile}, nil)
	if err != nil || noFileView.Pipeline != nil || noFileView.File.Found {
		t.Fatalf("sin archivo = %+v, %v", noFileView, err)
	}
	levelsNoFile := BuildLevels(ctx, repoNoFile, forwardedGitHub{target: ghRepoNoFile})
	if levelsNoFile.Level != 2 || levelsNoFile.Next == nil || len(levelsNoFile.Next.Files) == 0 {
		t.Fatalf("propuesta 2->3 = %+v", levelsNoFile)
	}
	requireUnchanged(t, beforeNoFile, snapshot(t, repoNoFile))
	requireUnchanged(t, beforeGhNoFile, snapshot(t, ghRepoNoFile))

	// Level 0 (0->1 workflowProposal) and Level 1 (1->2 rulesetProposal calling
	// git config --get remote.origin.url) also leave the project unchanged.
	requireArmedTrap(t, repoLevel0)
	requireArmedTrap(t, ghRepoLevel0)
	beforeLevel0 := snapshot(t, repoLevel0)
	beforeGhLevel0 := snapshot(t, ghRepoLevel0)
	levels0 := BuildLevels(ctx, repoLevel0, forwardedGitHub{target: ghRepoLevel0})
	if levels0.Level != 0 || levels0.Next == nil || levels0.Next.To != 1 || len(levels0.Next.Files) == 0 {
		t.Fatalf("propuesta 0->1 = %+v", levels0)
	}
	// Unguarded default branch gives level 1 -> 2 with ruleset.json and gh command.
	levels1 := DetectLevels(ctx, repoNoFile, LevelReaders{
		Rules:  func(context.Context, string, string) StageRules { return StageRules{Unguarded: true} },
		Checks: func(context.Context) ([]string, string) { return []string{"go"}, "" },
	})
	if levels1.Level != 1 || levels1.Next == nil || levels1.Next.To != 2 || levels1.Next.Command == "" {
		t.Fatalf("propuesta 1->2 = %+v", levels1)
	}
	requireUnchanged(t, beforeLevel0, snapshot(t, repoLevel0))
	requireUnchanged(t, beforeGhLevel0, snapshot(t, ghRepoLevel0))
	requireUnchanged(t, beforeNoFile, snapshot(t, repoNoFile))

	// A .chuli folder linked outside the project is rejected without reading or writing outside.
	_ = outside
	if hasChuliLink {
		beforeLink := snapshot(t, repoLink)
		outsideEnv := filepath.Join(outsideLink, "environments.json")
		beforeOutside, err := os.ReadFile(outsideEnv)
		if err != nil {
			t.Fatal(err)
		}
		linkView, err := BuildEnvironmentsView(ctx, repoLink, GitHub{}, nil)
		if err != nil || linkView.Pipeline != nil || len(linkView.File.Problems) == 0 {
			t.Fatalf("enlace .chuli = %+v, %v", linkView, err)
		}
		requireUnchanged(t, beforeLink, snapshot(t, repoLink))
		afterOutside, err := os.ReadFile(outsideEnv)
		if err != nil || string(afterOutside) != string(beforeOutside) {
			t.Fatalf("cambió el archivo fuera del proyecto: %v", err)
		}
	}
}

// v3.1 Corte 2 REQ-008: when a stage's remote branch or tag commit is missing
// from the local clone, BuildEnvironmentsView never runs git fetch/pull or
// modifies .git/refs.
func TestMissingStageCommitDoesNotFetch(t *testing.T) {
	repo, ghRepo, _, remote, cDev, cHotfix := readOnlyEnvFixture(t)
	// Advance release and create a tag ONLY in origin; never fetch into repo.
	gitIn(t, remote, "checkout", "--quiet", "release")
	missingBranchSHA := commitAt(t, remote, "remote release ahead", 1_700_000_900)
	missingTagSHA := commitAt(t, remote, "remote tagged release", 1_700_000_950)
	gitIn(t, remote, "tag", "v9.9.9", missingTagSHA)

	writeFile(t, repo, environmentsFile, `{
  "version": 1,
  "stages": [
    { "name": "dev", "branch": "develop" },
    { "name": "preprod", "branch": "release" },
    { "name": "prod", "tag": "v*" }
  ]
}`)
	installFakeGhKeepingShell(t, "envs")
	t.Setenv("CHULI_FAKE_GH_COMMIT", cDev)
	t.Setenv("CHULI_FAKE_GH_HOTFIX", cHotfix)
	t.Setenv("CHULI_FAKE_GH_DEPLOY", cHotfix)
	requireArmedTrap(t, repo)
	requireArmedTrap(t, ghRepo)

	for _, sha := range []string{missingBranchSHA, missingTagSHA} {
		cmd := exec.Command("git", "-c", "core.fsmonitor=false", "-C", repo, "cat-file", "-e", sha+"^{commit}")
		if cmd.Run() == nil {
			t.Fatalf("el commit %s ya estaba en el clon local antes de la prueba", sha)
		}
	}

	before := snapshot(t, repo)
	beforeGh := snapshot(t, ghRepo)
	beforeRefs := gitIn(t, repo, "show-ref")

	view, err := BuildEnvironmentsView(context.Background(), repo, forwardedGitHub{target: ghRepo}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if view.Pipeline == nil || len(view.Pipeline.Stages) != 3 {
		t.Fatalf("pipeline = %+v", view)
	}
	byStage := map[string]StageHead{}
	for _, s := range view.Pipeline.Stages {
		byStage[s.Name] = s
	}
	if !byStage["dev"].Checked {
		t.Errorf("dev debería estar comprobada: %+v", byStage["dev"])
	}
	for _, name := range []string{"preprod", "prod"} {
		s := byStage[name]
		if s.Checked || !strings.Contains(s.Cause, "no está en este clon") || !strings.Contains(s.Hint, "git fetch") {
			t.Errorf("%s debería quedar sin comprobar por falta en clon: %+v", name, s)
		}
	}

	requireUnchanged(t, before, snapshot(t, repo))
	requireUnchanged(t, beforeGh, snapshot(t, ghRepo))
	if afterRefs := gitIn(t, repo, "show-ref"); afterRefs != beforeRefs {
		t.Errorf("show-ref cambió:\nantes:\n%s\ndespués:\n%s", beforeRefs, afterRefs)
	}
	if _, err := os.Stat(filepath.Join(repo, ".git", "FETCH_HEAD")); !os.IsNotExist(err) {
		t.Errorf(".git/FETCH_HEAD apareció tras BuildEnvironmentsView")
	}
	for _, sha := range []string{missingBranchSHA, missingTagSHA} {
		cmd := exec.Command("git", "-c", "core.fsmonitor=false", "-C", repo, "cat-file", "-e", sha+"^{commit}")
		if cmd.Run() == nil {
			t.Errorf("el commit remoto %s apareció en el clon local (se disparó fetch)", sha)
		}
	}
}
