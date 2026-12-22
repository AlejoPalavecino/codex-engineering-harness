package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func createTestWorktreeForLive(t *testing.T, repo string) (wtRoot string, info WorktreeInfo) {
	t.Helper()
	ctx := context.Background()
	wtRoot = filepath.Join(t.TempDir(), "worktrees")
	info, err := CreateWorktree(ctx, WorktreeSpec{
		WorktreesRoot: wtRoot,
		RepoPath:      repo,
		ProjectID:     "proj-live",
		SessionID:     "sess-live",
		Slug:          "live-uno",
		BaseRef:       "main",
	})
	if err != nil {
		t.Fatalf("CreateWorktree: %v", err)
	}
	return wtRoot, info
}

func TestLiveWorktreeListChangesAndDiff(t *testing.T) {
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	writeFile(t, repo, "borrar.txt", "linea uno\nlinea dos\n")
	writeFile(t, repo, "binario.dat", "v1\n")
	if err := os.WriteFile(filepath.Join(repo, "bin_del.dat"), []byte{0x89, 'P', 'N', 'G', 0x00, 0x01}, 0o644); err != nil {
		t.Fatal(err)
	}
	writeFile(t, repo, "texto_con_frase.txt", "inicio\n")
	writeFile(t, repo, "grande_tracked.txt", "base\n")
	gitIn(t, repo, "add", "borrar.txt", "binario.dat", "bin_del.dat", "texto_con_frase.txt", "grande_tracked.txt")
	gitIn(t, repo, "-c", "user.name=tester", "-c", "user.email=tester@example.com", "commit", "--quiet", "-m", "add fixtures")
	wantStatus := gitIn(t, repo, "status", "--porcelain")
	wantFP := workingTreeFingerprint(t, repo)

	wtRoot, wt := createTestWorktreeForLive(t, repo)

	emptyChanges, err := ListWorktreeChanges(ctx, wtRoot, wt.Path)
	if err != nil {
		t.Fatalf("ListWorktreeChanges clean: %v", err)
	}
	if len(emptyChanges) != 0 {
		t.Fatalf("expected empty changes on clean worktree, got: %+v", emptyChanges)
	}

	// Modify tracked file, stage a new file, delete a tracked file, add untracked file with spaces.
	writeFile(t, wt.Path, "README.md", "# Demo\nlinea agregada\n")
	writeFile(t, wt.Path, "staged.go", "package main\nfunc ok() {}\n")
	gitIn(t, wt.Path, "add", "staged.go")
	if err := os.Remove(filepath.Join(wt.Path, "borrar.txt")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, wt.Path, "notas con espacios.txt", "hola\nmundo\n")

	// Large untracked and tracked files (>64 KiB) with multi-byte UTF-8 emojis right across the 64 KiB boundary.
	largeLine := strings.Repeat("a", 63) + "\n"
	largeHeader := strings.Repeat(largeLine, 1023) // 1023 * 64 = 65472 bytes
	largeBody := largeHeader + strings.Repeat("😀", 40) + "\n"
	writeFile(t, wt.Path, "grande.txt", largeBody)
	writeFile(t, wt.Path, "grande_tracked.txt", largeBody)
	writeFile(t, wt.Path, "texto_con_frase.txt", "inicio\nBinary files are preserved inside hunk diff\nGIT binary patch literal line\n")
	if err := os.Remove(filepath.Join(wt.Path, "bin_del.dat")); err != nil {
		t.Fatal(err)
	}

	// Untracked binary (both early NUL and NUL past 8 KiB) and tracked binary with NUL bytes.
	if err := os.WriteFile(filepath.Join(wt.Path, "nuevo.bin"), []byte{0x01, 0x00, 0x02, 0x03}, 0o644); err != nil {
		t.Fatal(err)
	}
	lateNul := make([]byte, 10000)
	for i := range lateNul {
		lateNul[i] = 'x'
	}
	lateNul[9000] = 0x00
	if err := os.WriteFile(filepath.Join(wt.Path, "nul_tardio.bin"), lateNul, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt.Path, "binario.dat"), []byte{'P', 'N', 'G', 0x00, 0x0d, 0x0a}, 0o644); err != nil {
		t.Fatal(err)
	}

	changes, err := ListWorktreeChanges(ctx, wtRoot, wt.Path)
	if err != nil {
		t.Fatalf("ListWorktreeChanges dirty: %v", err)
	}
	byPath := make(map[string]WorktreeFileChange, len(changes))
	for _, ch := range changes {
		byPath[ch.Path] = ch
	}
	if ch, ok := byPath["README.md"]; !ok || ch.Status != "M" || ch.Additions != 1 {
		t.Fatalf("README.md change = %+v (found=%v)", ch, ok)
	}
	if ch, ok := byPath["staged.go"]; !ok || ch.Status != "A" || ch.Additions != 2 {
		t.Fatalf("staged.go change = %+v (found=%v)", ch, ok)
	}
	if ch, ok := byPath["borrar.txt"]; !ok || ch.Status != "D" || ch.Deletions != 2 {
		t.Fatalf("borrar.txt change = %+v (found=%v)", ch, ok)
	}
	if ch, ok := byPath["notas con espacios.txt"]; !ok || ch.Status != "?" {
		t.Fatalf("untracked spaced change = %+v (found=%v)", ch, ok)
	}

	diffMod, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "README.md")
	if err != nil {
		t.Fatalf("ReadWorktreeFileDiff README.md: %v", err)
	}
	if diffMod.Binary || diffMod.Truncated || !strings.Contains(diffMod.Diff, "+linea agregada") {
		t.Fatalf("unexpected diff README.md: %+v", diffMod)
	}

	diffStaged, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "staged.go")
	if err != nil {
		t.Fatalf("ReadWorktreeFileDiff staged.go: %v", err)
	}
	if diffStaged.Binary || !strings.Contains(diffStaged.Diff, "+func ok() {}") {
		t.Fatalf("unexpected diff staged.go: %+v", diffStaged)
	}

	diffUntracked, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "notas con espacios.txt")
	if err != nil {
		t.Fatalf("ReadWorktreeFileDiff untracked: %v", err)
	}
	if diffUntracked.Binary || !strings.Contains(diffUntracked.Diff, "+hola") {
		t.Fatalf("unexpected diff untracked: %+v", diffUntracked)
	}

	diffLarge, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "grande.txt")
	if err != nil {
		t.Fatalf("ReadWorktreeFileDiff grande.txt: %v", err)
	}
	if !diffLarge.Truncated || diffLarge.Binary || len(diffLarge.Diff) > MaxWorktreeDiffBytes || !utf8.ValidString(diffLarge.Diff) {
		t.Fatalf("invalid truncated large diff: trunc=%v bin=%v len=%d validUTF8=%v", diffLarge.Truncated, diffLarge.Binary, len(diffLarge.Diff), utf8.ValidString(diffLarge.Diff))
	}

	diffTrackedLarge, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "grande_tracked.txt")
	if err != nil {
		t.Fatalf("ReadWorktreeFileDiff grande_tracked.txt: %v", err)
	}
	if !diffTrackedLarge.Truncated || diffTrackedLarge.Binary || len(diffTrackedLarge.Diff) > MaxWorktreeDiffBytes || !utf8.ValidString(diffTrackedLarge.Diff) {
		t.Fatalf("invalid tracked large diff: trunc=%v bin=%v len=%d validUTF8=%v", diffTrackedLarge.Truncated, diffTrackedLarge.Binary, len(diffTrackedLarge.Diff), utf8.ValidString(diffTrackedLarge.Diff))
	}

	diffLiteralPhrase, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "texto_con_frase.txt")
	if err != nil {
		t.Fatalf("ReadWorktreeFileDiff texto_con_frase.txt: %v", err)
	}
	if diffLiteralPhrase.Binary || !strings.Contains(diffLiteralPhrase.Diff, "+Binary files are preserved inside hunk diff") {
		t.Fatalf("text diff misclassified as binary: %+v", diffLiteralPhrase)
	}

	diffBinUntracked, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "nuevo.bin")
	if err != nil {
		t.Fatalf("ReadWorktreeFileDiff nuevo.bin: %v", err)
	}
	if !diffBinUntracked.Binary || diffBinUntracked.Diff != "" {
		t.Fatalf("expected binary untracked guard, got: %+v", diffBinUntracked)
	}

	diffLateNul, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "nul_tardio.bin")
	if err != nil {
		t.Fatalf("ReadWorktreeFileDiff nul_tardio.bin: %v", err)
	}
	if !diffLateNul.Binary || diffLateNul.Diff != "" {
		t.Fatalf("expected binary guard for late NUL, got: %+v", diffLateNul)
	}

	diffBinTracked, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "binario.dat")
	if err != nil {
		t.Fatalf("ReadWorktreeFileDiff binario.dat: %v", err)
	}
	if !diffBinTracked.Binary || diffBinTracked.Diff != "" {
		t.Fatalf("expected binary tracked guard, got: %+v", diffBinTracked)
	}

	diffBinDeleted, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "bin_del.dat")
	if err != nil {
		t.Fatalf("ReadWorktreeFileDiff bin_del.dat: %v", err)
	}
	if !diffBinDeleted.Binary || diffBinDeleted.Diff != "" {
		t.Fatalf("expected binary diff header guard on deleted binary, got: %+v", diffBinDeleted)
	}

	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := ReadWorktreeFileDiff(canceledCtx, wtRoot, wt.Path, "README.md"); err == nil {
		t.Fatal("expected error for canceled context in ReadWorktreeFileDiff")
	}

	if got := gitIn(t, repo, "status", "--porcelain"); got != wantStatus {
		t.Fatalf("main checkout status mutated:\n got %q\n want %q", got, wantStatus)
	}
	if gotFP := workingTreeFingerprint(t, repo); gotFP != wantFP {
		t.Fatalf("main checkout files altered")
	}
}

func TestLiveWorktreeSecurityGuards(t *testing.T) {
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	wtRoot, wt := createTestWorktreeForLive(t, repo)

	outside := t.TempDir()
	writeFile(t, outside, "secreto.txt", "no leer\n")

	if _, err := ListWorktreeChanges(ctx, wtRoot, repo); !errors.Is(err, ErrPathOutsideProject) {
		t.Fatalf("ListWorktreeChanges(main repo) err = %v, want ErrPathOutsideProject", err)
	}
	if _, err := ListWorktreeChanges(ctx, wtRoot, outside); !errors.Is(err, ErrPathOutsideProject) {
		t.Fatalf("ListWorktreeChanges(outside) err = %v, want ErrPathOutsideProject", err)
	}

	absTarget := filepath.Join(outside, "secreto.txt")
	for _, badRel := range []string{
		"",
		"../secreto.txt",
		"sub/../../secreto.txt",
		absTarget,
		".git/config",
		".git",
		".GIT",
		".Git/config",
		".git.",
		"sub/.git/config",
		"-p",
		"--output=foo",
		"malo\x00.txt",
	} {
		if _, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, badRel); err == nil {
			t.Errorf("ReadWorktreeFileDiff(%q) expected error, got nil", badRel)
		}
	}

	linkPath := filepath.Join(wt.Path, "externo")
	if linkDir(t, outside, linkPath) {
		changes, err := ListWorktreeChanges(ctx, wtRoot, wt.Path)
		if err != nil {
			t.Fatalf("ListWorktreeChanges with junction: %v", err)
		}
		for _, ch := range changes {
			if strings.HasPrefix(ch.Path, "externo") {
				t.Fatalf("ListWorktreeChanges leaked external link path: %+v", ch)
			}
		}
		if _, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "externo/secreto.txt"); !errors.Is(err, ErrPathOutsideProject) {
			t.Fatalf("ReadWorktreeFileDiff(junction/symlink) err = %v, want ErrPathOutsideProject", err)
		}
	}

	// Planted .git link inside worktreesRoot must be rejected by verifiedWorktreeDir.
	fakeWT := filepath.Join(wtRoot, "proj-live", "fake-git-link")
	if err := os.MkdirAll(fakeWT, 0o755); err != nil {
		t.Fatal(err)
	}
	if linkDir(t, filepath.Join(repo, ".git"), filepath.Join(fakeWT, ".git")) {
		if _, err := ListWorktreeChanges(ctx, wtRoot, fakeWT); !errors.Is(err, ErrPathOutsideProject) {
			t.Fatalf("ListWorktreeChanges(.git link) err = %v, want ErrPathOutsideProject", err)
		}
	}

	sh := findShell()
	if sh == "" {
		return
	}
	parent := filepath.Dir(repo)
	fsmHook := filepath.Join(parent, "trap.sh")
	marker := filepath.Join(repo, fsmonitorMarker)
	if err := os.WriteFile(fsmHook, []byte("#!/bin/sh\necho ran > '"+filepath.ToSlash(marker)+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "config", "core.fsmonitor", filepath.ToSlash(fsmHook))

	diffTrapMarker := filepath.Join(parent, "diff-trap.txt")
	diffTrapScript := filepath.Join(parent, "diff-trap.sh")
	if err := os.WriteFile(diffTrapScript, []byte("#!/bin/sh\necho ran > '"+filepath.ToSlash(diffTrapMarker)+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "config", "diff.external", filepath.ToSlash(diffTrapScript))
	gitIn(t, repo, "config", "diff.custom.textconv", filepath.ToSlash(diffTrapScript))
	writeFile(t, wt.Path, ".gitattributes", "*.md diff=custom\n")

	if shDir := filepath.Dir(sh); !strings.Contains(os.Getenv("PATH"), shDir) {
		t.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+shDir)
	}
	requireArmedTrap(t, repo)

	writeFile(t, wt.Path, "README.md", "trampa\n")
	if _, err := ListWorktreeChanges(ctx, wtRoot, wt.Path); err != nil {
		t.Fatalf("ListWorktreeChanges under trap: %v", err)
	}
	if _, err := ReadWorktreeFileDiff(ctx, wtRoot, wt.Path, "README.md"); err != nil {
		t.Fatalf("ReadWorktreeFileDiff under trap: %v", err)
	}
	if _, err := ReadWorktreeTTPPlan(ctx, wtRoot, wt.Path); err != nil {
		t.Fatalf("ReadWorktreeTTPPlan under trap: %v", err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("git executed core.fsmonitor during live worktree inspection")
	}
	if _, err := os.Stat(diffTrapMarker); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("git executed diff.external or diff.*.textconv during live worktree diff")
	}
}

func TestLiveWorktreeTTPPlanFallback(t *testing.T) {
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	wtRoot, wt := createTestWorktreeForLive(t, repo)

	emptyPlan, err := ReadWorktreeTTPPlan(ctx, wtRoot, wt.Path)
	if err != nil {
		t.Fatalf("ReadWorktreeTTPPlan empty: %v", err)
	}
	if emptyPlan.Found || len(emptyPlan.Steps) != 0 {
		t.Fatalf("expected empty plan without odd/tasks, got: %+v", emptyPlan)
	}

	writeFile(t, repo, "odd/tasks/alpha.md", `# Feature: Alpha
- **Spec:** docs/a.md
- **Design:** docs/a.md
- **Approval:** approved

### TASK-001 — Primera cerrada
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Acceptance:** ok
- **Evidence:** ok
- **Blocker:** none
`)
	gitIn(t, repo, "add", "odd/tasks/alpha.md")
	gitIn(t, repo, "-c", "user.name=tester", "-c", "user.email=tester@example.com", "commit", "--quiet", "-m", "board")

	// Finished boards belong to past work: they are not the plan of a new session.
	closedOnly, err := CreateWorktree(ctx, WorktreeSpec{WorktreesRoot: wtRoot, RepoPath: repo, ProjectID: "proj-live", SessionID: "sess-live-closed", Slug: "live-cerrado", BaseRef: "main"})
	if err != nil {
		t.Fatal(err)
	}
	closedPlan, err := ReadWorktreeTTPPlan(ctx, wtRoot, closedOnly.Path)
	if err != nil {
		t.Fatalf("ReadWorktreeTTPPlan closed: %v", err)
	}
	if closedPlan.Found || len(closedPlan.Steps) != 0 {
		t.Fatalf("expected no plan from an untouched finished board, got: %+v", closedPlan)
	}

	// A committed board that has not started yet is preferred over a finished one.
	planned := "# Feature: Omega\n\n### TASK-001 — Por empezar\n- **State:** PLANNED\n"
	writeFile(t, closedOnly.Path, "odd/tasks/omega.md", planned)
	gitIn(t, closedOnly.Path, "add", "odd/tasks/omega.md")
	gitIn(t, closedOnly.Path, "-c", "user.name=tester", "-c", "user.email=tester@example.com", "commit", "--quiet", "-m", "planned board")
	plannedPlan, err := ReadWorktreeTTPPlan(ctx, wtRoot, closedOnly.Path)
	if err != nil {
		t.Fatalf("ReadWorktreeTTPPlan planned: %v", err)
	}
	if plannedPlan.BoardPath != "odd/tasks/omega.md" {
		t.Fatalf("BoardPath = %q, want the planned board", plannedPlan.BoardPath)
	}

	// A finished board edited in this worktree is this session's own plan.
	alpha, err := os.ReadFile(filepath.Join(closedOnly.Path, "odd", "tasks", "alpha.md"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, closedOnly.Path, "odd/tasks/alpha.md", string(alpha)+"\nNota de cierre.\n")
	editedPlan, err := ReadWorktreeTTPPlan(ctx, wtRoot, closedOnly.Path)
	if err != nil {
		t.Fatalf("ReadWorktreeTTPPlan edited: %v", err)
	}
	if editedPlan.BoardPath != "odd/tasks/alpha.md" {
		t.Fatalf("BoardPath = %q, want the board edited in the worktree", editedPlan.BoardPath)
	}

	// Also create a new modified/active board in the worktree to verify active selection.
	_, wt2 := func() (string, WorktreeInfo) {
		info, err := CreateWorktree(ctx, WorktreeSpec{
			WorktreesRoot: wtRoot,
			RepoPath:      repo,
			ProjectID:     "proj-live",
			SessionID:     "sess-live-2",
			Slug:          "live-dos",
			BaseRef:       "main",
		})
		if err != nil {
			t.Fatal(err)
		}
		return wtRoot, info
	}()

	writeFile(t, wt2.Path, "odd/tasks/beta.md", `# Feature: Beta
- **Spec:** docs/b.md
- **Design:** docs/b.md
- **Approval:** approved

### TASK-001 — Terminada
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Acceptance:** ok
- **Evidence:** ok
- **Blocker:** none

### TASK-002 — En ejecucion
- **State:** IN_PROGRESS
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Acceptance:** ok
- **Evidence:** none
- **Blocker:** none

### TASK-003 — Bloqueada por decision
- **State:** BLOCKED
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Acceptance:** ok
- **Evidence:** none
- **Blocker:** falta aprobar P1

### TASK-004 — Pendiente
- **State:** PLANNED
- **Depends on:** TASK-003
- **Owner:** chuli_worker
- **Acceptance:** ok
- **Evidence:** none
- **Blocker:** none

### TASK-005 — Descartada
- **State:** CANCELLED
- **Depends on:** none
- **Owner:** chuli_worker
- **Acceptance:** ok
- **Evidence:** none
- **Blocker:** none
`)

	plan, err := ReadWorktreeTTPPlan(ctx, wtRoot, wt2.Path)
	if err != nil {
		t.Fatalf("ReadWorktreeTTPPlan: %v", err)
	}
	if !plan.Found || plan.BoardPath != "odd/tasks/beta.md" || plan.Title != "Feature: Beta" {
		t.Fatalf("unexpected plan header: %+v", plan)
	}
	if plan.Focus != "En ejecucion" {
		t.Fatalf("Focus = %q, want %q", plan.Focus, "En ejecucion")
	}
	if len(plan.Steps) != 5 {
		t.Fatalf("len(Steps) = %d, want 5", len(plan.Steps))
	}
	wantStatuses := []string{"done", "in_progress", "blocked", "pending", "skipped"}
	for i, want := range wantStatuses {
		if plan.Steps[i].Status != want {
			t.Errorf("step %d status = %q, want %q", i, plan.Steps[i].Status, want)
		}
	}
}
