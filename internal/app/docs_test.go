package app

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func docPaths(docs []DocEntry) map[string]bool {
	out := map[string]bool{}
	for _, d := range docs {
		out[d.Path] = true
	}
	return out
}

func TestListDocsRespectsGitignoreAndExcludedFolders(t *testing.T) {
	repo := newGitRepo(t) // has README.md
	writeFile(t, repo, "docs/specs/a.md", "# A\n")
	writeFile(t, repo, "docs/notes.txt", "not markdown\n")
	writeFile(t, repo, "node_modules/pkg/README.md", "# dep\n")
	writeFile(t, repo, "vendor/lib/README.md", "# vendored\n")
	writeFile(t, repo, "build/out.md", "# ignored\n")
	writeFile(t, repo, ".gitignore", "build/\n")

	docs, err := ListDocs(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	got := docPaths(docs)
	for _, want := range []string{"README.md", "docs/specs/a.md"} {
		if !got[want] {
			t.Errorf("missing %s in %v", want, got)
		}
	}
	for _, unwanted := range []string{"docs/notes.txt", "node_modules/pkg/README.md", "vendor/lib/README.md", "build/out.md"} {
		if got[unwanted] {
			t.Errorf("unexpected %s", unwanted)
		}
	}
	for _, d := range docs {
		if d.Path == "docs/specs/a.md" && (d.Dir != "docs/specs" || d.Name != "a.md") {
			t.Errorf("bad entry %+v", d)
		}
	}
}

func TestReadDocSplitsFrontmatter(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "docs/product/US-012.md", "---\nid: US-012            # comentario\ntype: story\ntitle: \"Promover un cambio\"\nepic: EP-03\nstatus: in_progress\n---\n# Cuerpo\n\nTexto.\n")

	doc, err := ReadDoc(repo, "docs/product/US-012.md")
	if err != nil {
		t.Fatal(err)
	}
	want := DocMeta{ID: "US-012", Type: "story", Title: "Promover un cambio", Status: "in_progress", Epic: "EP-03"}
	if doc.Meta == nil || !reflect.DeepEqual(*doc.Meta, want) {
		t.Fatalf("meta = %+v, want %+v", doc.Meta, want)
	}
	if doc.Body != "# Cuerpo\n\nTexto.\n" {
		t.Fatalf("body = %q", doc.Body)
	}
}

// v3.1 REQ-001: requirements accepts an inline list or a block list.
func TestReadDocParsesRequirementLists(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "inline.md", "---\ntype: story\nrequirements: [reservas#REQ-021, 'pagos#REQ-002'] # comentario\n---\n")
	writeFile(t, repo, "block.md", "---\ntype: story\nrequirements:\n  - reservas#REQ-021\n\n  - \"pagos#REQ-002\"\n- pagos#REQ-003\nstatus: ready\n---\n")
	writeFile(t, repo, "empty.md", "---\ntype: story\nrequirements: []\n---\n")
	writeFile(t, repo, "comment.md", "---\ntype: story\nrequirements: # ver tablero\n  - reservas#REQ-021 # principal\n  - \"pagos#REQ-002\" # citado\n---\n")

	cases := map[string][]string{
		"inline.md":  {"reservas#REQ-021", "pagos#REQ-002"},
		"block.md":   {"reservas#REQ-021", "pagos#REQ-002", "pagos#REQ-003"},
		"empty.md":   nil,
		"comment.md": {"reservas#REQ-021", "pagos#REQ-002"},
	}
	for rel, want := range cases {
		doc, err := ReadDoc(repo, rel)
		if err != nil {
			t.Fatal(err)
		}
		if doc.Meta == nil || !reflect.DeepEqual(doc.Meta.Requirements, want) {
			t.Errorf("%s: requirements = %#v, want %#v", rel, doc.Meta, want)
		}
	}
	doc, _ := ReadDoc(repo, "block.md")
	if doc.Meta.Status != "ready" {
		t.Errorf("la lista en bloque se comió el campo siguiente: %+v", doc.Meta)
	}
}

// Only epic or requirements, without the card fields, keeps meta nil as in
// v3.0, so the document card is not drawn empty.
func TestReadDocWithoutCardFieldsHasNoMeta(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "solo.md", "---\nepic: EP-001\nrequirements: [a#REQ-001]\n---\n# Solo\n")
	doc, err := ReadDoc(repo, "solo.md")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Meta != nil {
		t.Fatalf("meta = %+v, want nil", doc.Meta)
	}
}

func TestReadDocWithoutFrontmatter(t *testing.T) {
	repo := newGitRepo(t)
	doc, err := ReadDoc(repo, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Meta != nil || doc.Body != "# fixture\n" {
		t.Fatalf("doc = %+v", doc)
	}
}

func TestReadDocRejectsPathsOutsideProject(t *testing.T) {
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, parent, "secret.md", "# fuera\n")
	writeFile(t, repo, "ok.md", "# ok\n")

	for _, bad := range []string{"../secret.md", filepath.Join(parent, "secret.md"), "docs/../../secret.md", "ok.txt"} {
		if _, err := ReadDoc(repo, bad); !errors.Is(err, ErrPathOutsideProject) && !errors.Is(err, ErrNotMarkdown) {
			t.Errorf("ReadDoc(%q) err = %v, want rejection", bad, err)
		}
	}
}

func TestReadDocRejectsSymlinkEscapingProject(t *testing.T) {
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, parent, "secret.md", "# fuera\n")
	if err := os.Symlink(filepath.Join(parent, "secret.md"), filepath.Join(repo, "link.md")); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks need developer mode or admin on Windows:", err)
		}
		t.Fatal(err)
	}
	if _, err := ReadDoc(repo, "link.md"); !errors.Is(err, ErrPathOutsideProject) {
		t.Fatalf("err = %v, want ErrPathOutsideProject", err)
	}
}

func TestReadDocDoesNotModifyProject(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "docs/a.md", "---\nid: X\n---\nbody\n")
	before := treeFingerprint(t, repo)
	if _, err := ListDocs(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDoc(repo, "docs/a.md"); err != nil {
		t.Fatal(err)
	}
	if after := treeFingerprint(t, repo); after != before {
		t.Fatal("project changed while listing/reading docs")
	}
}

// On Windows, directory junctions need no privileges and are the usual way
// a folder inside a project can point elsewhere.
func TestReadDocRejectsJunctionEscapingProjectOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("junctions are Windows-only")
	}
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	outside := filepath.Join(parent, "outside")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, outside, "secret.md", "# fuera\n")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(repo, "out"), outside).CombinedOutput(); err != nil {
		t.Skip("mklink /J unavailable:", err, string(out))
	}
	if _, err := ReadDoc(repo, "out/secret.md"); !errors.Is(err, ErrPathOutsideProject) {
		t.Fatalf("err = %v, want ErrPathOutsideProject", err)
	}
}

// A project folder that ships its own .git/config (unzipped or copied, not
// cloned) must not be able to run commands through git when Chuli lists it.
func TestListDocsDoesNotRunRepositoryFsmonitor(t *testing.T) {
	repo := newGitRepo(t)
	marker := filepath.Join(t.TempDir(), "fsmonitor-ran")
	script := filepath.Join(t.TempDir(), "hook.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho ran > '"+filepath.ToSlash(marker)+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", repo, "config", "core.fsmonitor", filepath.ToSlash(script)).CombinedOutput(); err != nil {
		t.Fatalf("git config: %v %s", err, out)
	}
	if _, err := ListDocs(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("git executed the repository's core.fsmonitor command")
	}
	// A subfolder has no .git entry, so isGitRepository must ask git itself.
	sub := filepath.Join(repo, "docs")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if !isGitRepository(context.Background(), sub) {
		t.Fatal("repository check failed for a subfolder")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("repository check executed core.fsmonitor")
	}
}

func TestReadDocRejectsOversizedDocument(t *testing.T) {
	repo := newGitRepo(t)
	big := make([]byte, maxDocBytes+1)
	for i := range big {
		big[i] = 'a'
	}
	writeFile(t, repo, "big.md", string(big))
	if _, err := ReadDoc(repo, "big.md"); err == nil {
		t.Fatal("expected size error")
	}
}

// promisorTrap configures repo as a partial clone whose promisor remote runs
// a command that creates marker whenever git tries to fetch from it. A copied
// or unzipped project keeps such a .git/config; reading the project must never
// reach that remote. It returns marker.
func promisorTrap(t *testing.T, repo string, extURL bool) string {
	t.Helper()
	// go test exports GIT_SSH_COMMAND, which would hide core.sshCommand.
	if v, ok := os.LookupEnv("GIT_SSH_COMMAND"); ok {
		os.Unsetenv("GIT_SSH_COMMAND")
		t.Cleanup(func() { os.Setenv("GIT_SSH_COMMAND", v) })
	}
	marker := filepath.Join(t.TempDir(), "fetched")
	url := "ssh://example.invalid/x"
	if extURL {
		url = "ext::sh -c touch% '" + marker + "'"
	}
	for _, kv := range [][2]string{
		{"core.repositoryformatversion", "1"},
		{"extensions.partialClone", "origin"},
		{"remote.origin.url", url},
		{"remote.origin.promisor", "true"},
		{"protocol.allow", "always"},
		{"protocol.ssh.allow", "always"},
		{"core.sshCommand", "touch '" + marker + "'; false"},
	} {
		gitIn(t, repo, "config", kv[0], kv[1])
	}
	return marker
}

func removeObject(t *testing.T, repo, rev string) {
	t.Helper()
	sha := strings.TrimSpace(gitIn(t, repo, "rev-parse", rev))
	if err := os.Remove(filepath.Join(repo, ".git", "objects", sha[:2], sha[2:])); err != nil {
		t.Fatal(err)
	}
}

func commitAll(t *testing.T, repo string) {
	t.Helper()
	gitIn(t, repo, "add", ".")
	gitIn(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "--quiet", "-m", "init")
}

func assertNoFetch(t *testing.T, marker string, docs []DocEntry, err error, want string) {
	t.Helper()
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("git contactó el remoto promisor del proyecto y ejecutó su comando")
	}
	if err != nil {
		t.Fatal(err)
	}
	if !docPaths(docs)[want] {
		t.Errorf("docs = %+v, want %s", docs, want)
	}
}

// Security review: a sparse index whose sparse folder tree is missing made
// ls-files expand the index and lazily fetch the tree from the promisor
// remote, running core.sshCommand (variant 1) or an ext:: transport
// (variant 2).
func TestListDocsDoesNotFetchMissingSparseTree(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the trap's shell command is POSIX")
	}
	for _, tc := range []struct {
		name   string
		extURL bool
	}{{"ssh", false}, {"ext", true}} {
		t.Run(tc.name, func(t *testing.T) {
			repo := newGitRepo(t)
			writeFile(t, repo, "docs/a.md", "# A\n")
			writeFile(t, repo, "otro/b.md", "# B\n")
			commitAll(t, repo)
			gitIn(t, repo, "sparse-checkout", "init", "--cone", "--sparse-index")
			gitIn(t, repo, "sparse-checkout", "set", "docs")
			removeObject(t, repo, "HEAD:otro")
			marker := promisorTrap(t, repo, tc.extURL)
			docs, err := ListDocs(context.Background(), repo)
			assertNoFetch(t, marker, docs, err, "docs/a.md")
			// ListDocs passes --sparse, so the index is not expanded. Any
			// other read that expands it must still not fetch; git 2.56
			// crashes there instead, so only the marker is checked.
			_, _ = gitOutput(context.Background(), repo, "", "ls-files", "-z", "--cached")
			if _, err := os.Stat(marker); err == nil {
				t.Fatal("expandir el índice disperso contactó el remoto promisor")
			}
		})
	}
}

// Security review, variant 3: without a sparse index, a skip-worktree
// .gitignore that is not on disk is read from the index while ls-files walks
// the untracked files of its folder; a missing blob is fetched lazily from the
// promisor remote. --sparse alone does not stop it.
func TestListDocsDoesNotFetchMissingSkipWorktreeBlob(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the trap's shell command is POSIX")
	}
	repo := newGitRepo(t)
	writeFile(t, repo, "docs/a.md", "# A\n")
	writeFile(t, repo, "otro/.gitignore", "*.tmp\n")
	commitAll(t, repo)
	gitIn(t, repo, "update-index", "--skip-worktree", "otro/.gitignore")
	if err := os.Remove(filepath.Join(repo, "otro", ".gitignore")); err != nil {
		t.Fatal(err)
	}
	removeObject(t, repo, "HEAD:otro/.gitignore")
	writeFile(t, repo, "otro/nuevo.md", "# Nuevo\n")
	marker := promisorTrap(t, repo, false)
	docs, err := ListDocs(context.Background(), repo)
	assertNoFetch(t, marker, docs, err, "docs/a.md")
	if !docPaths(docs)["otro/nuevo.md"] {
		t.Errorf("docs = %+v, want otro/nuevo.md", docs)
	}
}

// The same trap through status, the read the live worktree view and
// InspectWorktree use: every read goes through gitCommand.
func TestGitStatusDoesNotFetchMissingSkipWorktreeBlob(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the trap's shell command is POSIX")
	}
	repo := newGitRepo(t)
	writeFile(t, repo, "otro/.gitignore", "*.tmp\n")
	commitAll(t, repo)
	gitIn(t, repo, "update-index", "--skip-worktree", "otro/.gitignore")
	if err := os.Remove(filepath.Join(repo, "otro", ".gitignore")); err != nil {
		t.Fatal(err)
	}
	removeObject(t, repo, "HEAD:otro/.gitignore")
	writeFile(t, repo, "otro/nuevo.md", "# Nuevo\n")
	marker := promisorTrap(t, repo, false)
	_, _ = gitOutput(context.Background(), repo, "", "--no-optional-locks", "status", "--porcelain=v1", "-z", "-uall")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("git status contactó el remoto promisor del proyecto")
	}
}

// Only gitRemoteCommand may reach a transport: lsRemoteOrigin and worktree add
// need it, every other call must not.
func TestGitCommandEnvironments(t *testing.T) {
	has := func(env []string, kv string) bool {
		for _, e := range env {
			if e == kv {
				return true
			}
		}
		return false
	}
	local := gitCommand(context.Background(), t.TempDir(), "status")
	for _, kv := range gitLocalOnlyEnv {
		if !has(local.Env, kv) {
			t.Errorf("gitCommand env sin %s", kv)
		}
	}
	remote := gitRemoteCommand(context.Background(), t.TempDir(), "ls-remote")
	if has(remote.Env, "GIT_ALLOW_PROTOCOL=none") || has(remote.Env, "GIT_NO_LAZY_FETCH=1") {
		t.Error("gitRemoteCommand no debe bloquear los transportes")
	}
	if !has(remote.Env, "GIT_TERMINAL_PROMPT=0") {
		t.Error("gitRemoteCommand debe evitar pedir credenciales")
	}
}
