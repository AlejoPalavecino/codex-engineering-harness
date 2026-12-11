package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func workingTreeFingerprint(t *testing.T, repoRoot string) string {
	t.Helper()
	var entries []string
	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(repoRoot, path)
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(filepath.Separator)) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			entries = append(entries, "d:"+rel)
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		entries = append(entries, "f:"+rel+":"+hex.EncodeToString(sum[:]))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(entries)
	sum := sha256.New()
	for _, e := range entries {
		sum.Write([]byte(e + "\n"))
	}
	return hex.EncodeToString(sum.Sum(nil))
}

func setupRemoveTestManager(t *testing.T, repo string) (*SessionManager, Project, *SessionStore, string) {
	t.Helper()
	ctx := context.Background()
	cfgDir := t.TempDir()
	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	projStore := NewProjectStore(filepath.Join(cfgDir, "projects.json"))
	sessStore := NewSessionStore(filepath.Join(cfgDir, "sessions.json"))

	proj, err := projStore.Add(ctx, repo)
	if err != nil {
		t.Fatalf("Add repo: %v", err)
	}
	mgr, err := NewSessionManager(SessionManagerConfig{
		Projects:      projStore,
		Sessions:      sessStore,
		WorktreesRoot: wtRoot,
		Discovery:     newTestDiscovery(t),
		StartPTY: func(opts PTYOptions) (PTYProcess, error) {
			return newFakePTY(opts), nil
		},
	})
	if err != nil {
		t.Fatalf("NewSessionManager: %v", err)
	}
	return mgr, proj, sessStore, wtRoot
}

func TestSessionRemoveSummaryAndConfirmedDeletion(t *testing.T) {
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	writeFile(t, repo, "pendiente.txt", "sin tocar\n")
	wantStatus := gitIn(t, repo, "status", "--porcelain")
	wantFP := workingTreeFingerprint(t, repo)

	mgr, proj, sessStore, _ := setupRemoveTestManager(t, repo)

	dirtySess, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Sesion sucia",
		Client:    ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create dirtySess: %v", err)
	}
	writeFile(t, dirtySess.WorktreePath, "commit.txt", "v1\n")
	gitIn(t, dirtySess.WorktreePath, "add", "commit.txt")
	gitIn(t, dirtySess.WorktreePath, "-c", "user.name=tester", "-c", "user.email=tester@example.com", "commit", "--quiet", "-m", "commit en sesion")
	writeFile(t, dirtySess.WorktreePath, "dirty.txt", "sin guardar\n")

	sum, err := mgr.RemoveSummary(ctx, dirtySess.ID)
	if err != nil {
		t.Fatalf("RemoveSummary: %v", err)
	}
	if !sum.Running || !sum.Dirty || sum.ChangedFiles != 1 || sum.AheadCommits != 1 || !sum.RequiresForce {
		t.Fatalf("unexpected RemoveSummary: %+v", sum)
	}

	// Reject without explicit confirmation.
	err = mgr.Remove(ctx, dirtySess.ID, RemoveSessionOptions{Confirm: false, Force: true, DeleteBranch: true})
	if !errors.Is(err, ErrRemoveConfirmationRequired) {
		t.Fatalf("Remove(Confirm:false) err = %v, want ErrRemoveConfirmationRequired", err)
	}
	if !mgr.HasRunning() || !isDir(dirtySess.WorktreePath) {
		t.Fatalf("session must stay alive and intact when Confirm is false")
	}
	if _, err := sessStore.Get(dirtySess.ID); err != nil {
		t.Fatalf("sessions.json entry dropped on unconfirmed Remove: %v", err)
	}

	// Reject dirty worktree when Force is false.
	err = mgr.Remove(ctx, dirtySess.ID, RemoveSessionOptions{Confirm: true, Force: false, DeleteBranch: true})
	if !errors.Is(err, ErrRemoveDirtyRequiresForce) {
		t.Fatalf("Remove(Force:false on dirty) err = %v, want ErrRemoveDirtyRequiresForce", err)
	}
	if !mgr.HasRunning() || !isDir(dirtySess.WorktreePath) {
		t.Fatalf("dirty session must remain untouched when Force is false")
	}

	// Confirmed + forced deletion stops process, removes worktree, deletes chuli/<slug> branch and clears store.
	err = mgr.Remove(ctx, dirtySess.ID, RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true, Grace: time.Second})
	if err != nil {
		t.Fatalf("Remove dirty confirmed+forced: %v", err)
	}
	if mgr.HasRunning() {
		t.Fatal("process still running after confirmed Remove")
	}
	if _, statErr := os.Stat(dirtySess.WorktreePath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("worktree dir still exists: %v", statErr)
	}
	if _, err := sessStore.Get(dirtySess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("sessions.json still holds deleted session: %v", err)
	}
	if _, err := gitOutput(ctx, repo, "", "show-ref", "--verify", "--quiet", "refs/heads/"+dirtySess.Branch); err == nil {
		t.Fatalf("branch %s should have been deleted", dirtySess.Branch)
	}

	// Clean session: Force=false and DeleteBranch=false keeps branch intact.
	cleanSess, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Sesion limpia",
		Client:    ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create cleanSess: %v", err)
	}
	cleanSum, err := mgr.RemoveSummary(ctx, cleanSess.ID)
	if err != nil {
		t.Fatalf("RemoveSummary clean: %v", err)
	}
	if !cleanSum.Running || cleanSum.Dirty || cleanSum.RequiresForce {
		t.Fatalf("unexpected clean RemoveSummary: %+v", cleanSum)
	}
	if err := mgr.Remove(ctx, cleanSess.ID, RemoveSessionOptions{Confirm: true, Force: false, DeleteBranch: false, Grace: time.Second}); err != nil {
		t.Fatalf("Remove clean confirmed: %v", err)
	}
	if _, statErr := os.Stat(cleanSess.WorktreePath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("clean worktree dir still exists: %v", statErr)
	}
	if _, err := gitOutput(ctx, repo, "", "show-ref", "--verify", "--quiet", "refs/heads/"+cleanSess.Branch); err != nil {
		t.Fatalf("branch %s should have been kept when DeleteBranch=false: %v", cleanSess.Branch, err)
	}

	if gotStatus := gitIn(t, repo, "status", "--porcelain"); gotStatus != wantStatus {
		t.Fatalf("main checkout status changed:\n got %q\n want %q", gotStatus, wantStatus)
	}
	if gotFP := workingTreeFingerprint(t, repo); gotFP != wantFP {
		t.Fatalf("main checkout working files changed")
	}
}

func TestSessionRemovePruneMissingAndPathGuards(t *testing.T) {
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	wantFP := workingTreeFingerprint(t, repo)

	mgr, proj, sessStore, wtRoot := setupRemoveTestManager(t, repo)

	// 1. Externally deleted worktree is pruned cleanly on confirmed removal.
	missingSess, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Borrado afuera",
		Client:    ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create missingSess: %v", err)
	}
	if err := mgr.Stop(missingSess.ID, time.Second); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if err := os.RemoveAll(missingSess.WorktreePath); err != nil {
		t.Fatalf("RemoveAll worktree externally: %v", err)
	}
	if err := mgr.Remove(ctx, missingSess.ID, RemoveSessionOptions{Confirm: true, DeleteBranch: true}); err != nil {
		t.Fatalf("Remove missing worktree: %v", err)
	}
	if _, err := sessStore.Get(missingSess.ID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("missing session still in store: %v", err)
	}
	wtList := gitIn(t, repo, "worktree", "list", "--porcelain")
	if strings.Contains(wtList, missingSess.ID) {
		t.Fatalf("git worktree list still contains pruned session: %s", wtList)
	}

	// 2. Tampered sessions.json pointing to main repo or external directory is blocked.
	externalDir := filepath.Join(t.TempDir(), "no-tocar")
	writeFile(t, externalDir, "secreto.txt", "intacto\n")
	for _, bad := range []struct {
		id   string
		path string
	}{
		{"tamper-repo", repo},
		{"tamper-ext", externalDir},
	} {
		rec := SessionRecord{
			ID:           bad.id,
			ProjectID:    proj.ID,
			Title:        "Tamper",
			Client:       ClientCodex,
			Branch:       "chuli/tamper",
			BaseRef:      "main",
			WorktreePath: bad.path,
			CreatedAt:    time.Now().UTC(),
			LastActiveAt: time.Now().UTC(),
		}
		if err := sessStore.Upsert(rec); err != nil {
			t.Fatalf("Upsert %s: %v", bad.id, err)
		}
		err := mgr.Remove(ctx, bad.id, RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true})
		if !errors.Is(err, ErrPathOutsideProject) {
			t.Fatalf("Remove(%s) err = %v, want ErrPathOutsideProject", bad.id, err)
		}
	}
	if _, err := os.Stat(filepath.Join(externalDir, "secreto.txt")); err != nil {
		t.Fatalf("external dir modified despite path guard: %v", err)
	}

	// 3. Symlink/junction inside WorktreesRoot pointing outside must be rejected without deleting target.
	linkPath := filepath.Join(wtRoot, proj.ID, "tamper-link")
	if err := os.MkdirAll(filepath.Dir(linkPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if !linkDir(t, externalDir, linkPath) {
		t.Skip("no directory links/junctions supported here")
	}
	{
		rec := SessionRecord{
			ID:           "tamper-link",
			ProjectID:    proj.ID,
			Title:        "Link",
			Client:       ClientCodex,
			Branch:       "chuli/tamper-link",
			BaseRef:      "main",
			WorktreePath: linkPath,
			CreatedAt:    time.Now().UTC(),
			LastActiveAt: time.Now().UTC(),
		}
		if err := sessStore.Upsert(rec); err != nil {
			t.Fatal(err)
		}
		err := mgr.Remove(ctx, rec.ID, RemoveSessionOptions{Confirm: true, Force: true})
		if !errors.Is(err, ErrPathOutsideProject) {
			t.Fatalf("Remove(symlink/junction) err = %v, want ErrPathOutsideProject", err)
		}
		if _, err := os.Stat(filepath.Join(externalDir, "secreto.txt")); err != nil {
			t.Fatalf("link target deleted: %v", err)
		}
		_ = sessStore.Delete(rec.ID)
	}

	// 4. Non-Git folder inside WorktreesRoot must be rejected without deleting files.
	nonGitDir := filepath.Join(wtRoot, proj.ID, "no-es-git")
	writeFile(t, nonGitDir, "archivo-usuario.txt", "conservar\n")
	nonGitRec := SessionRecord{
		ID:           "no-es-git",
		ProjectID:    proj.ID,
		Title:        "No git",
		Client:       ClientCodex,
		Branch:       "chuli/no-es-git",
		BaseRef:      "main",
		WorktreePath: nonGitDir,
		CreatedAt:    time.Now().UTC(),
		LastActiveAt: time.Now().UTC(),
	}
	if err := sessStore.Upsert(nonGitRec); err != nil {
		t.Fatal(err)
	}
	if err := mgr.Remove(ctx, nonGitRec.ID, RemoveSessionOptions{Confirm: true, Force: true}); err == nil {
		t.Fatal("expected error refusing to delete non-git directory inside worktreesRoot")
	}
	if _, err := os.Stat(filepath.Join(nonGitDir, "archivo-usuario.txt")); err != nil {
		t.Fatalf("non-git directory file was deleted: %v", err)
	}
	_ = sessStore.Delete(nonGitRec.ID)

	// 5. Clean worktree with unmerged ahead commit rejects DeleteBranch without Force BEFORE stopping PTY or deleting worktree.
	unmergedSess, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Rama sin mergear",
		Client:    ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create unmergedSess: %v", err)
	}
	writeFile(t, unmergedSess.WorktreePath, "ahead.txt", "commit pendiente\n")
	gitIn(t, unmergedSess.WorktreePath, "add", "ahead.txt")
	gitIn(t, unmergedSess.WorktreePath, "-c", "user.name=tester", "-c", "user.email=tester@example.com", "commit", "--quiet", "-m", "ahead commit")
	err = mgr.Remove(ctx, unmergedSess.ID, RemoveSessionOptions{Confirm: true, Force: false, DeleteBranch: true})
	if !errors.Is(err, ErrRemoveUnmergedBranchRequiresForce) {
		t.Fatalf("Remove unmerged branch without Force err = %v, want ErrRemoveUnmergedBranchRequiresForce", err)
	}
	if !mgr.HasRunning() || !isDir(unmergedSess.WorktreePath) {
		t.Fatal("rejected unmerged branch Remove must keep PTY running and worktree intact")
	}
	if err := mgr.Remove(ctx, unmergedSess.ID, RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true, Grace: time.Second}); err != nil {
		t.Fatalf("cleanup unmergedSess: %v", err)
	}

	// 6. Tampered branch "main" must never be deleted when DeleteBranch=true.
	branchSess, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Rama protegida",
		Client:    ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create branchSess: %v", err)
	}
	if err := mgr.Stop(branchSess.ID, time.Second); err != nil {
		t.Fatal(err)
	}
	tampered := branchSess.SessionRecord
	tampered.Branch = "main"
	if err := sessStore.Upsert(tampered); err != nil {
		t.Fatal(err)
	}
	if err := mgr.Remove(ctx, tampered.ID, RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true}); err == nil {
		t.Fatal("expected error refusing to delete non-chuli branch main")
	}
	if _, err := gitOutput(ctx, repo, "", "show-ref", "--verify", "--quiet", "refs/heads/main"); err != nil {
		t.Fatalf("protected main branch was deleted: %v", err)
	}

	// 7. Unknown session returns ErrSessionNotFound.
	if err := mgr.Remove(ctx, "no-existe", RemoveSessionOptions{Confirm: true}); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Remove(unknown) err = %v, want ErrSessionNotFound", err)
	}

	if gotFP := workingTreeFingerprint(t, repo); gotFP != wantFP {
		t.Fatalf("main checkout working files altered by guarded removals")
	}
}

func TestSessionRemoveFSMonitorAndHooksTrap(t *testing.T) {
	sh := findShell()
	if sh == "" {
		t.Skip("sh no disponible: no se puede armar trampa de fsmonitor y hooks")
	}
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	mgr, proj, _, _ := setupRemoveTestManager(t, repo)

	sess1, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Trampa remove",
		Client:    ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create sess1: %v", err)
	}
	sess2, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Trampa prune",
		Client:    ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create sess2: %v", err)
	}
	if err := mgr.Stop(sess2.ID, time.Second); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(sess2.WorktreePath); err != nil {
		t.Fatal(err)
	}

	parent := filepath.Dir(repo)
	fsmHook := filepath.Join(parent, "trap.sh")
	fsmMarker := filepath.Join(repo, fsmonitorMarker)
	if err := os.WriteFile(fsmHook, []byte("#!/bin/sh\necho ran > '"+filepath.ToSlash(fsmMarker)+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "config", "core.fsmonitor", filepath.ToSlash(fsmHook))

	hookMarker := filepath.Join(parent, "hook-ran.txt")
	hooksDir := filepath.Join(repo, ".git", "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, hookName := range []string{"post-checkout", "pre-auto-gc", "reference-transaction"} {
		hp := filepath.Join(hooksDir, hookName)
		if err := os.WriteFile(hp, []byte("#!/bin/sh\necho ran > '"+filepath.ToSlash(hookMarker)+"'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, repo, "config", "core.hooksPath", filepath.ToSlash(hooksDir))
	if shDir := filepath.Dir(sh); !strings.Contains(os.Getenv("PATH"), shDir) {
		t.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+shDir)
	}
	requireArmedTrap(t, repo)

	if err := mgr.Remove(ctx, sess1.ID, RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true, Grace: time.Second}); err != nil {
		t.Fatalf("Remove sess1 under trap: %v", err)
	}
	if err := mgr.Remove(ctx, sess2.ID, RemoveSessionOptions{Confirm: true, DeleteBranch: true}); err != nil {
		t.Fatalf("Remove/prune sess2 under trap: %v", err)
	}
	if _, err := os.Stat(fsmMarker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("git executed core.fsmonitor during Remove/prune/branch-delete")
	}
	if _, err := os.Stat(hookMarker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("git executed core.hooksPath during Remove/prune/branch-delete")
	}
}

func TestSessionRemoveConcurrencyWithOpenAndCloseAll(t *testing.T) {
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	cfgDir := t.TempDir()
	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	projStore := NewProjectStore(filepath.Join(cfgDir, "projects.json"))
	sessStore := NewSessionStore(filepath.Join(cfgDir, "sessions.json"))

	proj, err := projStore.Add(ctx, repo)
	if err != nil {
		t.Fatal(err)
	}
	mgr, err := NewSessionManager(SessionManagerConfig{
		Projects:      projStore,
		Sessions:      sessStore,
		WorktreesRoot: wtRoot,
		Discovery:     newTestDiscovery(t),
		StartPTY: func(opts PTYOptions) (PTYProcess, error) {
			time.Sleep(15 * time.Millisecond)
			return newFakePTY(opts), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Race Open vs Remove multiple rounds: Remove must never be resurrected in sessions.json.
	for i := 0; i < 6; i++ {
		s, err := mgr.Create(ctx, CreateSessionRequest{
			ProjectID: proj.ID,
			Title:     "Race Open Remove",
			Client:    ClientCodex,
		})
		if err != nil {
			t.Fatalf("Create %d: %v", i, err)
		}
		if err := mgr.Stop(s.ID, time.Second); err != nil {
			t.Fatalf("Stop %d: %v", i, err)
		}
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, _ = mgr.Open(ctx, s.ID, 80, 24)
		}()
		var removeErr error
		go func() {
			defer wg.Done()
			removeErr = mgr.Remove(ctx, s.ID, RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true, Grace: time.Second})
		}()
		wg.Wait()

		if removeErr == nil {
			if _, err := sessStore.Get(s.ID); !errors.Is(err, ErrSessionNotFound) {
				t.Fatalf("round %d: deleted session resurrected in sessions.json: %v", i, err)
			}
			if mgr.HasRunning() {
				t.Fatalf("round %d: orphaned running PTY remained after successful Remove", i)
			}
		} else {
			if err := mgr.Remove(ctx, s.ID, RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true, Grace: time.Second}); err != nil {
				t.Fatalf("round %d: follow-up cleanup Remove failed: %v", i, err)
			}
		}
	}

	// Race CloseAll vs Remove: CloseAll must never return ErrSessionNotFound.
	sA, err := mgr.Create(ctx, CreateSessionRequest{ProjectID: proj.ID, Title: "Race A", Client: ClientCodex})
	if err != nil {
		t.Fatal(err)
	}
	sB, err := mgr.Create(ctx, CreateSessionRequest{ProjectID: proj.ID, Title: "Race B", Client: ClientCodex})
	if err != nil {
		t.Fatal(err)
	}
	var closeErr, rmErr error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		closeErr = mgr.CloseAll(time.Second)
	}()
	go func() {
		defer wg.Done()
		rmErr = mgr.Remove(ctx, sB.ID, RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true, Grace: time.Second})
	}()
	wg.Wait()
	if closeErr != nil {
		t.Fatalf("CloseAll returned error while Remove ran concurrently: %v", closeErr)
	}
	if rmErr != nil {
		t.Fatalf("concurrent Remove failed: %v", rmErr)
	}
	if mgr.HasRunning() {
		t.Fatal("expected zero running sessions after CloseAll + Remove")
	}
	_ = mgr.Remove(ctx, sA.ID, RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true, Grace: time.Second})
}
