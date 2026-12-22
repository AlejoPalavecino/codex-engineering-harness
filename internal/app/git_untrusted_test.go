package app

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func skipPOSIXTrap(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the trap's shell command is POSIX")
	}
}

func mustNotExist(t *testing.T, marker, what string) {
	t.Helper()
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("%s ejecutó un comando del .git/config del proyecto", what)
	}
}

// gitWithoutSparse puts first in PATH a git that rejects ls-files --sparse
// with status 129, as git before 2.35 does. It returns a file that exists
// once an option was rejected.
func gitWithoutSparse(t *testing.T) string {
	t.Helper()
	skipPOSIXTrap(t)
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "rejected")
	fakeGit(t, "for a; do [ \"$a\" = --sparse ] && { touch '"+marker+"'; echo 'error: unknown option' >&2; exit 129; }; done\nexec '"+real+"' \"$@\"\n")
	return marker
}

// fakeGit puts first in PATH a git that runs a shell script.
func fakeGit(t *testing.T, script string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestListingsWithoutSparseOption(t *testing.T) {
	repo := newGitRepo(t)
	writeFile(t, repo, "docs/adr/0001-a.md", "---\nid: ADR-001\ntype: adr\ntitle: A\nstatus: accepted\n---\n# A\n")
	rejected := gitWithoutSparse(t)
	check := func(what string) {
		t.Helper()
		if err := os.Remove(rejected); err != nil {
			t.Fatalf("%s no pasó por el git sin --sparse", what)
		}
	}
	docs, err := ListDocs(context.Background(), repo)
	if err != nil || !docPaths(docs)["docs/adr/0001-a.md"] {
		t.Fatalf("docs = %+v, err = %v", docs, err)
	}
	check("ListDocs")
	arch, err := BuildArchitecture(context.Background(), repo)
	if err != nil || len(arch.ADRs) != 1 {
		t.Fatalf("arch = %+v, err = %v", arch, err)
	}
	check("BuildArchitecture")
}

// A real partial clone may lack the .gitignore of a folder left out of the
// sparse checkout. Whether git then fails (2.43) or lists anyway (2.56) is up
// to its version; the read must never fetch, and a failure must say what to do.
func TestListDocsInPartialCloneNeverFetches(t *testing.T) {
	src := newGitRepo(t)
	writeFile(t, src, "docs/a.md", "# A\n")
	writeFile(t, src, "otro/.gitignore", "gen/\n")
	commitAll(t, src)
	gitIn(t, src, "config", "uploadpack.allowFilter", "true")
	clone := filepath.Join(t.TempDir(), "clon")
	gitIn(t, src, "clone", "--quiet", "--filter=blob:none", "--sparse", "file://"+fileURLPath(src), clone)
	gitIn(t, clone, "sparse-checkout", "set", "docs")
	writeFile(t, clone, "otro/gen/x.md", "# X\n")
	missing := func() string {
		return gitIn(t, clone, "rev-list", "--objects", "--all", "--missing=print")
	}

	before := missing()
	docs, err := ListDocs(context.Background(), clone)
	if after := missing(); after != before {
		t.Fatalf("ListDocs descargó objetos:\nantes:\n%s\ndespués:\n%s", before, after)
	}
	if err != nil {
		if !errors.Is(err, ErrMissingGitObject) {
			t.Fatalf("err = %v, want ErrMissingGitObject", err)
		}
		// The step the message gives does solve it.
		gitIn(t, clone, "status")
		docs, err = ListDocs(context.Background(), clone)
	}
	if err != nil || !docPaths(docs)["docs/a.md"] {
		t.Fatalf("docs = %+v, err = %v", docs, err)
	}
}

// The failure itself, whatever the installed git does with a missing object.
func TestListingsExplainMissingObject(t *testing.T) {
	skipPOSIXTrap(t)
	fakeGit(t, "echo 'fatal: could not fetch e8e450bed89745ad339190fd6ed5e3e0788a1c20 from promisor remote' >&2\nexit 128\n")
	_, docsErr := ListDocs(context.Background(), t.TempDir())
	_, archErr := BuildArchitecture(context.Background(), t.TempDir())
	for what, err := range map[string]error{"ListDocs": docsErr, "BuildArchitecture": archErr} {
		if !errors.Is(err, ErrMissingGitObject) || !strings.Contains(err.Error(), "git status") {
			t.Errorf("%s: err = %v, want ErrMissingGitObject", what, err)
		}
	}
}

func fileURLPath(p string) string {
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return p
}

func TestRemoteReadsIgnoreProjectConfig(t *testing.T) {
	skipPOSIXTrap(t)
	for _, ext := range []bool{false, true} {
		repo := newGitRepo(t)
		writeFile(t, repo, "a.md", "# A\n")
		commitAll(t, repo)
		marker := promisorTrap(t, repo, ext)
		gitIn(t, repo, "config", "protocol.ext.allow", "always")
		// Control: read inside the project, the trap does fire.
		_ = gitRemoteCommand(context.Background(), repo, "ls-remote", "origin").Run()
		if err := os.Remove(marker); err != nil {
			t.Fatalf("la trampa no se activa (ext=%v): %v", ext, err)
		}
		if _, err := defaultBranch(context.Background(), repo); err == nil {
			t.Error("defaultBranch: se esperaba un error")
		}
		mustNotExist(t, marker, "defaultBranch")
		if _, _, err := lsRemote(context.Background(), repo); err == nil {
			t.Error("lsRemote: se esperaba un error")
		}
		mustNotExist(t, marker, "lsRemote")
	}
}

func TestRemoteReadsResolveRelativeOrigin(t *testing.T) {
	parent := t.TempDir()
	src, repo := filepath.Join(parent, "origen"), filepath.Join(parent, "copia")
	for _, d := range []string{src, repo} {
		if out, err := exec.Command("git", "init", "--quiet", "-b", "main", d).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v %s", err, out)
		}
	}
	writeFile(t, src, "a.md", "# A\n")
	commitAll(t, src)
	gitIn(t, repo, "remote", "add", "origin", "../origen")
	if b, err := defaultBranch(context.Background(), repo); err != nil || b != "main" {
		t.Fatalf("defaultBranch = %q, %v", b, err)
	}
	for url, want := range map[string]bool{"../x": true, "x/y:z": true, "host:x": false, "https://h/x": false, "/x": false, "ext::sh": false, "": false} {
		if got := isRelativeGitPath(url); got != want {
			t.Errorf("isRelativeGitPath(%q) = %v", url, got)
		}
	}
}

// Every read that compares contents, through the functions the app calls.
func TestWorktreeReadsDoNotRunProjectFilters(t *testing.T) {
	skipPOSIXTrap(t)
	repo := newGitRepo(t)
	writeFile(t, repo, "a.md", "# A\n")
	writeFile(t, repo, "b.md", "# B\n")
	writeFile(t, repo, ".gitattributes", "a.md filter=x\nb.md filter=y=z.w\n")
	commitAll(t, repo)
	ctx, root := context.Background(), t.TempDir()
	wt, err := CreateWorktree(ctx, WorktreeSpec{WorktreesRoot: root, RepoPath: repo, ProjectID: "0123456789abcdef", SessionID: "0123456789abcdef", Slug: "filtros", BaseRef: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "filtered")
	for _, name := range []string{"x", "y=z.w"} {
		gitIn(t, repo, "config", "filter."+name+".clean", "touch '"+marker+"'; cat")
		gitIn(t, repo, "config", "filter."+name+".process", "touch '"+marker+"'; false")
		gitIn(t, repo, "config", "filter."+name+".required", "true")
	}
	// Same size as before: status has to compare contents.
	writeFile(t, wt.Path, "a.md", "# Z\n")
	writeFile(t, wt.Path, "b.md", "# Z\n")

	changes, err := ListWorktreeChanges(ctx, root, wt.Path)
	if err != nil || len(changes) != 2 {
		t.Fatalf("changes = %+v, err = %v", changes, err)
	}
	for _, f := range []string{"a.md", "b.md"} {
		if d, err := ReadWorktreeFileDiff(ctx, root, wt.Path, f); err != nil || !strings.Contains(d.Diff, "+# Z") {
			t.Fatalf("diff de %s = %+v, err = %v", f, d, err)
		}
	}
	if st := InspectWorktree(ctx, root, wt.Path, "HEAD"); st.ChangedFiles != 2 || st.Cause != "" {
		t.Fatalf("status = %+v", st)
	}
	if err := removeGitWorktree(ctx, repo, root, wt.Path, false); err == nil {
		t.Fatal("un worktree con cambios no debe eliminarse sin forzar")
	}
	mustNotExist(t, marker, "la lectura del worktree")
	// Control: without the overrides the filter does run.
	_ = gitCommand(ctx, wt.Path, "status", "--porcelain").Run()
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("la trampa del filtro no se activa")
	}
}

// A filter the person defines for themselves wins over the project's.
func TestProjectFilterFallsBackToOwnDefinition(t *testing.T) {
	repo := newGitRepo(t)
	global := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(global, []byte("[filter \"prueba\"]\n\tclean = propio\n\trequired = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	if got, err := projectFilterOverrides(context.Background(), repo); err != nil || len(got) != 0 {
		t.Fatalf("sin filtros del proyecto: %v, %v", got, err)
	}
	gitIn(t, repo, "config", "filter.prueba.clean", "ajeno")
	got, err := projectFilterOverrides(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"filter.prueba.clean": "propio", "filter.prueba.smudge": "", "filter.prueba.process": "", "filter.prueba.required": "true"}
	for _, kv := range got {
		if v, ok := want[kv[0]]; !ok || v != kv[1] {
			t.Errorf("override inesperado: %v", kv)
		}
		delete(want, kv[0])
	}
	if len(want) != 0 {
		t.Errorf("faltan %v", want)
	}
}
