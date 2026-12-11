package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func initWorktreeTestRepo(t *testing.T) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "proyecto")
	if out, err := exec.Command("git", "init", "--initial-branch=main", "--quiet", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	writeFile(t, repo, "README.md", "# Demo\n")
	gitIn(t, repo, "add", "README.md")
	gitIn(t, repo, "-c", "user.name=tester", "-c", "user.email=tester@example.com", "commit", "--quiet", "-m", "init")
	return repo
}

func TestDefaultWorktreesRoot(t *testing.T) {
	t.Setenv(WorktreesDirEnv, "")
	def, err := DefaultWorktreesRoot()
	if err != nil {
		t.Fatalf("DefaultWorktreesRoot default: %v", err)
	}
	if !strings.HasSuffix(def, filepath.Join("chuli-app", "worktrees")) {
		t.Errorf("DefaultWorktreesRoot = %q", def)
	}

	custom := filepath.Join(t.TempDir(), "custom", "..", "wt")
	t.Setenv(WorktreesDirEnv, custom)
	got, err := DefaultWorktreesRoot()
	if err != nil {
		t.Fatalf("DefaultWorktreesRoot custom: %v", err)
	}
	if got != filepath.Clean(custom) {
		t.Errorf("got %q, want %q", got, filepath.Clean(custom))
	}
}

func TestCreateAndInspectWorktree(t *testing.T) {
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	// Dirty work in the main checkout must remain completely untouched.
	writeFile(t, repo, "notas.txt", "pendiente local\n")
	wantStatus := gitIn(t, repo, "status", "--porcelain")
	wantBranch := strings.TrimSpace(gitIn(t, repo, "rev-parse", "--abbrev-ref", "HEAD"))

	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	t.Setenv(WorktreesDirEnv, wtRoot)
	info, err := CreateWorktree(ctx, WorktreeSpec{
		RepoPath:  repo,
		ProjectID: "proj1",
		SessionID: "sess1",
		Slug:      "sesion-uno",
		BaseRef:   "main",
	})
	if err != nil {
		t.Fatalf("CreateWorktree: %v", err)
	}
	wantPath := filepath.Join(wtRoot, "proj1", "sess1")
	if filepath.Clean(info.Path) != filepath.Clean(wantPath) {
		t.Errorf("Path = %q, want %q", info.Path, wantPath)
	}
	if info.Branch != "chuli/sesion-uno" {
		t.Errorf("Branch = %q, want chuli/sesion-uno", info.Branch)
	}

	if gotStatus := gitIn(t, repo, "status", "--porcelain"); gotStatus != wantStatus {
		t.Errorf("main checkout status changed:\n got  %q\n want %q", gotStatus, wantStatus)
	}
	if gotBranch := strings.TrimSpace(gitIn(t, repo, "rev-parse", "--abbrev-ref", "HEAD")); gotBranch != wantBranch {
		t.Errorf("main checkout branch = %q, want %q", gotBranch, wantBranch)
	}

	st := InspectWorktree(ctx, wtRoot, info.Path, "main")
	if !st.Exists || st.Dirty || st.ChangedFiles != 0 || st.AheadCommits != 0 || st.Branch != "chuli/sesion-uno" {
		t.Fatalf("initial InspectWorktree = %+v", st)
	}

	writeFile(t, info.Path, "cambio.txt", "en worktree\n")
	st = InspectWorktree(ctx, wtRoot, info.Path, "main")
	if !st.Exists || !st.Dirty || st.ChangedFiles != 1 || st.AheadCommits != 0 {
		t.Fatalf("dirty InspectWorktree = %+v", st)
	}

	gitIn(t, info.Path, "add", "cambio.txt")
	gitIn(t, info.Path, "-c", "user.name=tester", "-c", "user.email=tester@example.com", "commit", "--quiet", "-m", "work")
	st = InspectWorktree(ctx, wtRoot, info.Path, "main")
	if !st.Exists || st.Dirty || st.ChangedFiles != 0 || st.AheadCommits != 1 {
		t.Fatalf("committed InspectWorktree = %+v", st)
	}

	if _, err := os.Stat(filepath.Join(repo, "cambio.txt")); !os.IsNotExist(err) {
		t.Errorf("cambio.txt leaked into main checkout: %v", err)
	}

	gitIn(t, repo, "worktree", "remove", "--force", info.Path)
	st = InspectWorktree(ctx, wtRoot, info.Path, "main")
	if st.Exists || st.Cause == "" {
		t.Fatalf("removed InspectWorktree should report missing + cause: %+v", st)
	}
}

func TestWorktreeSecurityGuards(t *testing.T) {
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	if err := os.MkdirAll(wtRoot, 0o755); err != nil {
		t.Fatal(err)
	}

	seeded, err := CreateWorktree(ctx, WorktreeSpec{
		WorktreesRoot: wtRoot,
		RepoPath:      repo,
		ProjectID:     "proj1",
		SessionID:     "ok",
		Slug:          "existente",
		BaseRef:       "main",
	})
	if err != nil {
		t.Fatalf("seed CreateWorktree: %v", err)
	}

	// Duplicate session ID or concurrent collision must fail without wiping existing worktree.
	var wg sync.WaitGroup
	errs := make(chan error, 3)
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := CreateWorktree(ctx, WorktreeSpec{
				WorktreesRoot: wtRoot,
				RepoPath:      repo,
				ProjectID:     "proj1",
				SessionID:     "ok",
				Slug:          "otra-rama",
				BaseRef:       "main",
			})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e == nil {
			t.Fatal("duplicate SessionID succeeded unexpectedly")
		}
	}
	if _, err := os.Stat(filepath.Join(seeded.Path, "README.md")); err != nil {
		t.Fatalf("duplicate failed call damaged existing worktree: %v", err)
	}

	notGit := t.TempDir()
	missingRepo := filepath.Join(t.TempDir(), "no-existe")
	bad := []WorktreeSpec{
		{WorktreesRoot: wtRoot, RepoPath: notGit, ProjectID: "proj1", SessionID: "ng", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: missingRepo, ProjectID: "proj1", SessionID: "mr", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "../evil", SessionID: "s1", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "p/1", SessionID: "s1", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: ".", SessionID: "s1", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj.", SessionID: "s1", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "CON", SessionID: "s1", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "..", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "s\\1", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "sess.", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "NUL", Slug: "uno", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "s2", Slug: "", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "s2", Slug: "Mayus", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "s2", Slug: "-flag", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "s2", Slug: "nul", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "s2", Slug: "existente", BaseRef: "main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "s2", Slug: "nuevo", BaseRef: "-main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "s2", Slug: "nuevo", BaseRef: "^main"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "s2", Slug: "nuevo", BaseRef: "main..HEAD"},
		{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "s2", Slug: "nuevo", BaseRef: "no-existe"},
	}
	for i, tc := range bad {
		if _, err := CreateWorktree(ctx, tc); err == nil {
			t.Errorf("case %d (%+v): expected error, got nil", i, tc)
		}
	}

	// ^main rejection must happen before creating <wtRoot>/<projectID>.
	if _, err := os.Stat(filepath.Join(wtRoot, "proj1", "s2")); !os.IsNotExist(err) {
		t.Fatalf("rejected BaseRef left directory behind: %v", err)
	}

	t.Run("path-containment", func(t *testing.T) {
		outside := t.TempDir()
		if _, err := ValidateWorktreePath(wtRoot, outside); err == nil {
			t.Error("accepted path outside worktreesRoot")
		}
		if _, err := ValidateWorktreePath(wtRoot, wtRoot); err == nil {
			t.Error("accepted worktreesRoot itself (rel == .)")
		}
		if _, err := ValidateWorktreePath(wtRoot, filepath.Join(wtRoot+"2", "p", "s")); err == nil {
			t.Error("accepted sibling prefix directory")
		}
		if runtime.GOOS == "windows" {
			if _, err := ValidateWorktreePath(wtRoot, `\\server\share\wt`); err == nil {
				t.Error("accepted UNC path")
			}
			altVol := `D:\chuli-wt\p\s`
			if strings.HasPrefix(strings.ToUpper(wtRoot), "D:") {
				altVol = `C:\chuli-wt\p\s`
			}
			if _, err := ValidateWorktreePath(wtRoot, altVol); err == nil {
				t.Error("accepted different Windows drive")
			}
		}

		// worktreesRoot as a regular file must fail.
		fileRoot := filepath.Join(t.TempDir(), "not-a-dir")
		writeFile(t, filepath.Dir(fileRoot), filepath.Base(fileRoot), "x")
		if _, err := ValidateWorktreePath(fileRoot, filepath.Join(fileRoot, "p", "s")); err == nil {
			t.Error("accepted regular file as worktreesRoot")
		}

		// SessionID as a regular file must fail.
		writeFile(t, filepath.Join(wtRoot, "proj1"), "regfile", "x")
		if _, err := CreateWorktree(ctx, WorktreeSpec{
			WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "regfile", Slug: "regfile", BaseRef: "main",
		}); err == nil {
			t.Error("accepted regular file at session path")
		}

		// InspectWorktree rejects external path and malicious baseRef without calling git.
		if st := InspectWorktree(ctx, wtRoot, outside, "main"); st.Exists || st.Cause == "" {
			t.Errorf("InspectWorktree accepted outside path: %+v", st)
		}
		for _, badRef := range []string{"-main", "^main", "a..b"} {
			if st := InspectWorktree(ctx, wtRoot, seeded.Path, badRef); st.AheadCommits != 0 {
				t.Errorf("InspectWorktree processed bad baseRef %q: %+v", badRef, st)
			}
		}

		// Folder inside a parent Git repo without its own .git must NOT resolve to parent repo.
		subNoGit := filepath.Join(repo, "sub")
		if err := os.MkdirAll(subNoGit, 0o755); err != nil {
			t.Fatal(err)
		}
		// Put repo inside a local wtRoot just for this negative check.
		nestedRoot := filepath.Dir(repo)
		if st := InspectWorktree(ctx, nestedRoot, subNoGit, "main"); st.Exists {
			t.Errorf("InspectWorktree walked up to parent repo on folder without .git: %+v", st)
		}
	})

	t.Run("link-guards", func(t *testing.T) {
		outside := t.TempDir()
		projLink := filepath.Join(wtRoot, "projlink")
		if !linkDir(t, outside, projLink) {
			t.Skip("no directory links/junctions supported here")
		}
		if _, err := CreateWorktree(ctx, WorktreeSpec{
			WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "projlink", SessionID: "escaped", Slug: "link-escape", BaseRef: "main",
		}); err == nil {
			t.Fatal("CreateWorktree followed project link")
		}
		if st := InspectWorktree(ctx, wtRoot, filepath.Join(projLink, "escaped"), "main"); st.Exists {
			t.Fatalf("InspectWorktree followed project link: %+v", st)
		}

		// Root itself is a link.
		rootLink := filepath.Join(t.TempDir(), "rootlink")
		if !linkDir(t, outside, rootLink) {
			t.Skip("no directory links/junctions supported here")
		}
		if _, err := CreateWorktree(ctx, WorktreeSpec{
			WorktreesRoot: rootLink, RepoPath: repo, ProjectID: "p1", SessionID: "s1", Slug: "root-link", BaseRef: "main",
		}); err == nil {
			t.Fatal("CreateWorktree followed link root")
		}

		// Ancestor above worktreesRoot (e.g. cache/chuli-app -> outside) both when target exists and when it doesn't.
		ancBase := t.TempDir()
		ancLink := filepath.Join(ancBase, "chuli-app")
		if !linkDir(t, outside, ancLink) {
			t.Skip("no directory links/junctions supported here")
		}
		ancWtRoot := filepath.Join(ancLink, "worktrees")
		if _, err := CreateWorktree(ctx, WorktreeSpec{
			WorktreesRoot: ancWtRoot, RepoPath: repo, ProjectID: "p1", SessionID: "s1", Slug: "anc-missing", BaseRef: "main",
		}); err == nil {
			t.Fatal("CreateWorktree followed ancestor link when worktrees subdir did not exist")
		}
		if _, err := os.Stat(filepath.Join(outside, "worktrees")); !os.IsNotExist(err) {
			t.Fatalf("worktrees dir created under outside via ancestor link: %v", err)
		}
		if err := os.MkdirAll(filepath.Join(outside, "worktrees", "p1"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := CreateWorktree(ctx, WorktreeSpec{
			WorktreesRoot: ancWtRoot, RepoPath: repo, ProjectID: "p1", SessionID: "s2", Slug: "anc-exists", BaseRef: "main",
		}); err == nil {
			t.Fatal("CreateWorktree followed ancestor link when worktrees subdir existed")
		}

		// Session dir itself is a link.
		sessLink := filepath.Join(wtRoot, "proj1", "sesslink")
		if !linkDir(t, outside, sessLink) {
			t.Skip("no directory links/junctions supported here")
		}
		if _, err := CreateWorktree(ctx, WorktreeSpec{
			WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj1", SessionID: "sesslink", Slug: "sess-link", BaseRef: "main",
		}); err == nil {
			t.Fatal("CreateWorktree followed session link")
		}
	})

	t.Run("fsmonitor-and-hooks-trap", func(t *testing.T) {
		sh := findShell()
		if sh == "" {
			t.Skip("sh no disponible: no se puede armar trampa de fsmonitor y hooks")
		}
		parent := filepath.Dir(repo)
		fsmHook := filepath.Join(parent, "trap.sh")
		marker := filepath.ToSlash(filepath.Join(repo, fsmonitorMarker))
		if err := os.WriteFile(fsmHook, []byte("#!/bin/sh\necho ran > '"+marker+"'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		gitIn(t, repo, "config", "core.fsmonitor", filepath.ToSlash(fsmHook))

		hookMarker := filepath.Join(parent, "hook-ran.txt")
		postCheckout := filepath.Join(repo, ".git", "hooks", "post-checkout")
		if err := os.MkdirAll(filepath.Dir(postCheckout), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(postCheckout, []byte("#!/bin/sh\necho ran > '"+filepath.ToSlash(hookMarker)+"'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		gitIn(t, repo, "config", "core.hooksPath", filepath.ToSlash(filepath.Dir(postCheckout)))

		if shDir := filepath.Dir(sh); !strings.Contains(os.Getenv("PATH"), shDir) {
			t.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+shDir)
		}
		requireArmedTrap(t, repo)

		wt2, err := CreateWorktree(ctx, WorktreeSpec{
			WorktreesRoot: wtRoot,
			RepoPath:      repo,
			ProjectID:     "proj1",
			SessionID:     "s-trap",
			Slug:          "con-trampa",
			BaseRef:       "main",
		})
		if err != nil {
			t.Fatalf("CreateWorktree with traps: %v", err)
		}
		st := InspectWorktree(ctx, wtRoot, wt2.Path, "main")
		if !st.Exists || st.Branch != "chuli/con-trampa" {
			t.Fatalf("InspectWorktree under trap = %+v", st)
		}
		if _, err := os.Stat(filepath.Join(repo, fsmonitorMarker)); !os.IsNotExist(err) {
			t.Fatal("git executed core.fsmonitor during CreateWorktree or InspectWorktree")
		}
		if _, err := os.Stat(hookMarker); !os.IsNotExist(err) {
			t.Fatal("git executed post-checkout/core.hooksPath during CreateWorktree")
		}
	})
}
