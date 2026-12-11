package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakePTYChunk struct {
	data []byte
	err  error
}

type fakePTY struct {
	opts     PTYOptions
	chunks   chan fakePTYChunk
	exitCh   chan int
	mu       sync.Mutex
	writes   [][]byte
	resizes  [][2]int
	stopped  bool
	closed   bool
	exitCode int
	doneOnce sync.Once
}

func newFakePTY(opts PTYOptions) *fakePTY {
	return &fakePTY{
		opts:   opts,
		chunks: make(chan fakePTYChunk, 16),
		exitCh: make(chan int, 1),
	}
}

func (f *fakePTY) Read(p []byte) (int, error) {
	ch, ok := <-f.chunks
	if !ok {
		return 0, io.EOF
	}
	n := copy(p, ch.data)
	return n, ch.err
}

func (f *fakePTY) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return 0, errors.New("pty closed")
	}
	cp := make([]byte, len(p))
	copy(cp, p)
	f.writes = append(f.writes, cp)
	return len(p), nil
}

func (f *fakePTY) Resize(cols, rows int) error {
	if err := validatePTYSize(cols, rows); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resizes = append(f.resizes, [2]int{cols, rows})
	return nil
}

func (f *fakePTY) finish(code int) {
	f.doneOnce.Do(func() {
		f.mu.Lock()
		f.exitCode = code
		f.mu.Unlock()
		close(f.chunks)
		f.exitCh <- code
		close(f.exitCh)
	})
}

func (f *fakePTY) Wait() (int, error) {
	code, ok := <-f.exitCh
	if !ok {
		f.mu.Lock()
		code = f.exitCode
		f.mu.Unlock()
	}
	return code, nil
}

func (f *fakePTY) Stop(_ time.Duration) error {
	f.mu.Lock()
	f.stopped = true
	f.mu.Unlock()
	f.finish(0)
	return nil
}

func (f *fakePTY) Close() error {
	f.mu.Lock()
	f.closed = true
	f.mu.Unlock()
	f.finish(0)
	return nil
}

func newTestDiscovery(t *testing.T) ClientDiscovery {
	t.Helper()
	return ClientDiscovery{
		GOOS: "linux",
		LookPath: func(bin string) (string, error) {
			switch bin {
			case "codex", "claude":
				return "/usr/local/bin/" + bin, nil
			case "sh":
				return "/bin/sh", nil
			default:
				return "", errors.New("not found")
			}
		},
		Getenv: func(string) string { return "" },
	}
}

func TestDefaultSessionsPath(t *testing.T) {
	t.Setenv(SessionsPathEnv, "")
	def, err := DefaultSessionsPath()
	if err != nil {
		t.Fatalf("DefaultSessionsPath: %v", err)
	}
	if !strings.HasSuffix(def, filepath.Join("chuli-app", "sessions.json")) {
		t.Errorf("DefaultSessionsPath = %q", def)
	}

	custom := filepath.Join(t.TempDir(), "custom", "..", "sessions.json")
	t.Setenv(SessionsPathEnv, custom)
	got, err := DefaultSessionsPath()
	if err != nil {
		t.Fatalf("DefaultSessionsPath custom: %v", err)
	}
	if got != filepath.Clean(custom) {
		t.Errorf("got %q, want %q", got, filepath.Clean(custom))
	}
}

func TestSessionStorePersistenceAndAtomicReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chuli-app", "sessions.json")
	store := NewSessionStore(path)

	empty, err := store.List()
	if err != nil || len(empty) != 0 {
		t.Fatalf("initial List = %+v, %v; want empty", empty, err)
	}

	t1 := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	rec1 := SessionRecord{
		ID:           "sess-1",
		ProjectID:    "proj-a",
		Title:        "Refactor auth",
		Client:       ClientCodex,
		Branch:       "chuli/refactor-auth",
		BaseRef:      "main",
		WorktreePath: filepath.Join(dir, "wt", "proj-a", "sess-1"),
		CreatedAt:    t1,
		LastActiveAt: t1,
	}
	rec2 := SessionRecord{
		ID:           "sess-2",
		ProjectID:    "proj-b",
		Title:        "Fix docs",
		Client:       ClientClaude,
		Branch:       "chuli/fix-docs",
		BaseRef:      "main",
		WorktreePath: filepath.Join(dir, "wt", "proj-b", "sess-2"),
		CreatedAt:    t1.Add(time.Minute),
		LastActiveAt: t1.Add(time.Minute),
	}
	if err := store.Upsert(rec1); err != nil {
		t.Fatalf("Upsert rec1: %v", err)
	}
	if err := store.Upsert(rec2); err != nil {
		t.Fatalf("Upsert rec2: %v", err)
	}

	reloaded := NewSessionStore(path)
	gotA, err := reloaded.ListByProject("proj-a")
	if err != nil || len(gotA) != 1 || gotA[0].ID != "sess-1" {
		t.Fatalf("ListByProject(proj-a) = %+v, %v", gotA, err)
	}
	gotRec, err := reloaded.Get("sess-2")
	if err != nil || gotRec.Branch != "chuli/fix-docs" {
		t.Fatalf("Get(sess-2) = %+v, %v", gotRec, err)
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected files in store dir: %+v, %v", entries, err)
	}

	if err := reloaded.Delete("sess-1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := reloaded.Get("sess-1"); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Get after Delete err = %v, want ErrSessionNotFound", err)
	}

	corruptPath := filepath.Join(dir, "corrupt.json")
	if err := os.WriteFile(corruptPath, []byte("{bad json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewSessionStore(corruptPath).List(); err == nil {
		t.Fatal("expected error for corrupt sessions.json")
	}
}

func TestSessionManagerLifecycleRestartAndReopen(t *testing.T) {
	ctx := context.Background()
	repoA := initWorktreeTestRepo(t)
	repoB := initWorktreeTestRepo(t)
	writeFile(t, repoA, "pendiente.txt", "sin tocar\n")
	wantRepoAStatus := gitIn(t, repoA, "status", "--porcelain")

	cfgDir := t.TempDir()
	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	projStore := NewProjectStore(filepath.Join(cfgDir, "projects.json"))
	sessPath := filepath.Join(cfgDir, "sessions.json")
	sessStore := NewSessionStore(sessPath)

	projA, err := projStore.Add(ctx, repoA)
	if err != nil {
		t.Fatalf("Add repoA: %v", err)
	}
	projB, err := projStore.Add(ctx, repoB)
	if err != nil {
		t.Fatalf("Add repoB: %v", err)
	}

	var ptyMu sync.Mutex
	var launched []*fakePTY
	var outMu sync.Mutex
	var events []string
	exitNotified := make(chan int, 4)

	nowVal := time.Date(2026, 12, 11, 14, 0, 0, 0, time.UTC)
	mgr, err := NewSessionManager(SessionManagerConfig{
		Projects:      projStore,
		Sessions:      sessStore,
		WorktreesRoot: wtRoot,
		Discovery:     newTestDiscovery(t),
		Now: func() time.Time {
			nowVal = nowVal.Add(time.Second)
			return nowVal
		},
		StartPTY: func(opts PTYOptions) (PTYProcess, error) {
			f := newFakePTY(opts)
			ptyMu.Lock()
			launched = append(launched, f)
			ptyMu.Unlock()
			return f, nil
		},
		Callbacks: SessionCallbacks{
			OnOutput: func(sessionID, data string) {
				outMu.Lock()
				events = append(events, sessionID+":"+data)
				outMu.Unlock()
			},
			OnExit: func(_ string, code int, _ error) {
				exitNotified <- code
			},
		},
	})
	if err != nil {
		t.Fatalf("NewSessionManager: %v", err)
	}

	view, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: projA.ID,
		Title:     "Ajuste sesión",
		Client:    ClientCodex,
		Cols:      100,
		Rows:      32,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if view.State != SessionStateRunning || view.Branch != "chuli/ajuste-sesion" || view.BaseRef != "main" {
		t.Fatalf("unexpected created view: %+v", view)
	}
	if !mgr.HasRunning() || mgr.RunningCount() != 1 {
		t.Fatalf("expected 1 running session")
	}

	// Verify sessions.json persists spec fields without environment variables/secrets.
	rawJSON, err := os.ReadFile(sessPath)
	if err != nil {
		t.Fatalf("read sessions.json: %v", err)
	}
	if strings.Contains(string(rawJSON), `"env"`) {
		t.Fatalf("sessions.json must not persist env secrets: %s", rawJSON)
	}
	var decoded struct {
		Sessions []map[string]any `json:"sessions"`
	}
	if err := json.Unmarshal(rawJSON, &decoded); err != nil || len(decoded.Sessions) != 1 {
		t.Fatalf("unexpected sessions.json: %s (%v)", rawJSON, err)
	}
	for _, key := range []string{"id", "projectID", "title", "client", "branch", "baseRef", "worktreePath", "createdAt", "lastActiveAt"} {
		if _, ok := decoded.Sessions[0][key]; !ok {
			t.Errorf("sessions.json missing key %q", key)
		}
	}

	// Stream multi-byte UTF-8 split across chunks ("árbol" + 4-byte emoji 😀 -> 0xf0 0x9f 0x98 0x80).
	ptyMu.Lock()
	firstPTY := launched[0]
	ptyMu.Unlock()
	if firstPTY.opts.Binary != "/usr/local/bin/codex" || len(firstPTY.opts.Args) != 0 || firstPTY.opts.Dir != view.WorktreePath {
		t.Fatalf("unexpected PTY options: %+v", firstPTY.opts)
	}
	firstPTY.chunks <- fakePTYChunk{data: []byte{'a', ' ', 0xc3}}
	firstPTY.chunks <- fakePTYChunk{data: []byte{0xa1, 'r', 'b', 'o', 'l', ' ', 0xf0, 0x9f, 0x98}}
	firstPTY.chunks <- fakePTYChunk{data: []byte{0x80, '\n'}}

	if err := mgr.Write(view.ID, []byte("status\n")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := mgr.Resize(view.ID, 120, 40); err != nil {
		t.Fatalf("Resize: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(mgr.History(view.ID), "a árbol 😀\n") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(mgr.History(view.ID), "a árbol 😀\n") {
		t.Fatalf("History did not assemble UTF-8 output: %q", mgr.History(view.ID))
	}

	// Work inside the session worktree: commit 1 file + leave 1 untracked change.
	writeFile(t, view.WorktreePath, "sesion.txt", "v1\n")
	gitIn(t, view.WorktreePath, "add", "sesion.txt")
	gitIn(t, view.WorktreePath, "-c", "user.name=tester", "-c", "user.email=tester@example.com", "commit", "--quiet", "-m", "trabajo en sesion")
	writeFile(t, view.WorktreePath, "sin-commit.txt", "pendiente\n")

	if got := gitIn(t, repoA, "status", "--porcelain"); got != wantRepoAStatus {
		t.Fatalf("main repo status mutated:\n got %q\n want %q", got, wantRepoAStatus)
	}

	if err := mgr.CloseAll(time.Second); err != nil {
		t.Fatalf("CloseAll: %v", err)
	}
	select {
	case <-exitNotified:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for OnExit after CloseAll")
	}
	if mgr.HasRunning() {
		t.Fatal("expected no running sessions after CloseAll")
	}

	// Simulated app restart: new manager reading the same sessions.json & worktrees root.
	mgr2, err := NewSessionManager(SessionManagerConfig{
		Projects:      projStore,
		Sessions:      NewSessionStore(sessPath),
		WorktreesRoot: wtRoot,
		Discovery:     newTestDiscovery(t),
		StartPTY: func(opts PTYOptions) (PTYProcess, error) {
			f := newFakePTY(opts)
			ptyMu.Lock()
			launched = append(launched, f)
			ptyMu.Unlock()
			return f, nil
		},
	})
	if err != nil {
		t.Fatalf("NewSessionManager restart: %v", err)
	}

	listA, err := mgr2.List(ctx, projA.ID)
	if err != nil || len(listA) != 1 {
		t.Fatalf("List(projA) = %+v, %v", listA, err)
	}
	restarted := listA[0]
	if restarted.State != SessionStateStopped {
		t.Fatalf("after restart State = %q, want %q", restarted.State, SessionStateStopped)
	}
	if !restarted.Worktree.Exists || !restarted.Worktree.Dirty || restarted.Worktree.ChangedFiles != 1 || restarted.Worktree.AheadCommits != 1 {
		t.Fatalf("restarted worktree status = %+v", restarted.Worktree)
	}

	listB, err := mgr2.List(ctx, projB.ID)
	if err != nil || len(listB) != 0 {
		t.Fatalf("List(projB) leaked projA sessions: %+v, %v", listB, err)
	}

	// Reopen stopped session in the exact same worktree and branch.
	reopened, err := mgr2.Open(ctx, view.ID, 90, 30)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if reopened.State != SessionStateRunning || reopened.WorktreePath != view.WorktreePath || reopened.Branch != view.Branch {
		t.Fatalf("unexpected reopened view: %+v", reopened)
	}
	if _, err := os.Stat(filepath.Join(reopened.WorktreePath, "sin-commit.txt")); err != nil {
		t.Fatalf("worktree file lost across reopen: %v", err)
	}
	if _, err := mgr2.Open(ctx, view.ID, 90, 30); !errors.Is(err, ErrSessionRunning) {
		t.Fatalf("duplicate Open err = %v, want ErrSessionRunning", err)
	}
	if err := mgr2.CloseAll(time.Second); err != nil {
		t.Fatalf("mgr2 CloseAll: %v", err)
	}
}

func TestSessionManagerRealPTYCreateAndReopen(t *testing.T) {
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	cfgDir := t.TempDir()
	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	projStore := NewProjectStore(filepath.Join(cfgDir, "projects.json"))
	sessPath := filepath.Join(cfgDir, "sessions.json")

	proj, err := projStore.Add(ctx, repo)
	if err != nil {
		t.Fatalf("Add repo: %v", err)
	}

	mgr, err := NewSessionManager(SessionManagerConfig{
		Projects:      projStore,
		Sessions:      NewSessionStore(sessPath),
		WorktreesRoot: wtRoot,
	})
	if err != nil {
		t.Fatalf("NewSessionManager: %v", err)
	}

	view, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Shell real",
		Client:    ClientShell,
		Cols:      80,
		Rows:      24,
	})
	if err != nil {
		t.Fatalf("Create real PTY: %v", err)
	}
	defer func() { _ = mgr.CloseAll(2 * time.Second) }()

	if !mgr.HasRunning() {
		t.Fatal("expected real shell session running")
	}
	writeFile(t, view.WorktreePath, "real.txt", "persistido\n")
	if err := mgr.Stop(view.ID, 2*time.Second); err != nil {
		t.Fatalf("Stop real PTY: %v", err)
	}

	mgr2, err := NewSessionManager(SessionManagerConfig{
		Projects:      projStore,
		Sessions:      NewSessionStore(sessPath),
		WorktreesRoot: wtRoot,
	})
	if err != nil {
		t.Fatalf("NewSessionManager restart: %v", err)
	}
	defer func() { _ = mgr2.CloseAll(2 * time.Second) }()

	got, err := mgr2.Get(ctx, view.ID)
	if err != nil || got.State != SessionStateStopped || !got.Worktree.Dirty || got.Worktree.ChangedFiles != 1 {
		t.Fatalf("Get after real stop = %+v, %v", got, err)
	}
	reopened, err := mgr2.Open(ctx, view.ID, 80, 24)
	if err != nil {
		t.Fatalf("Open real PTY: %v", err)
	}
	if reopened.State != SessionStateRunning || reopened.WorktreePath != view.WorktreePath {
		t.Fatalf("reopened real PTY = %+v", reopened)
	}
	if err := mgr2.CloseAll(2 * time.Second); err != nil {
		t.Fatalf("mgr2 CloseAll: %v", err)
	}
}

func TestSessionManagerWorktreeStatusMissingAndGuards(t *testing.T) {
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	cfgDir := t.TempDir()
	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	projStore := NewProjectStore(filepath.Join(cfgDir, "projects.json"))
	sessStore := NewSessionStore(filepath.Join(cfgDir, "sessions.json"))

	proj, err := projStore.Add(ctx, repo)
	if err != nil {
		t.Fatalf("Add: %v", err)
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

	if _, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: "missing-proj",
		Title:     "Algo",
		Client:    ClientCodex,
	}); !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("unknown project err = %v, want ErrProjectNotFound", err)
	}
	if _, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Sin agy",
		Client:    ClientAGY,
	}); err == nil {
		t.Fatal("expected error for missing agy CLI")
	}
	if _, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Malo",
		Client:    ClientCodex,
		Cols:      -1,
		Rows:      24,
	}); err == nil {
		t.Fatal("expected error for negative cols")
	}
	if entries, err := os.ReadDir(wtRoot); err == nil && len(entries) != 0 {
		t.Fatalf("no worktree should be created on rejected Create, found: %+v", entries)
	}

	view, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Borrado externo",
		Client:    ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := mgr.CloseAll(time.Second); err != nil {
		t.Fatalf("CloseAll: %v", err)
	}

	// Remove worktree directory externally.
	if err := os.RemoveAll(view.WorktreePath); err != nil {
		t.Fatalf("RemoveAll worktree: %v", err)
	}

	got, err := mgr.Get(ctx, view.ID)
	if err != nil {
		t.Fatalf("Get missing worktree: %v", err)
	}
	if got.State != SessionStateMissing || got.Worktree.Exists {
		t.Fatalf("got = %+v, want State=missing and Worktree.Exists=false", got)
	}
	if _, err := mgr.Open(ctx, view.ID, 80, 24); !errors.Is(err, ErrSessionWorktreeMissing) {
		t.Fatalf("Open missing worktree err = %v, want ErrSessionWorktreeMissing", err)
	}
	if err := mgr.Write("nope", []byte("x")); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Write unknown err = %v, want ErrSessionNotFound", err)
	}
}
