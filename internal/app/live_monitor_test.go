package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

type controlledClock struct {
	mu  sync.Mutex
	now time.Time
}

func newControlledClock(start time.Time) *controlledClock {
	return &controlledClock{now: start}
}

func (c *controlledClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *controlledClock) Advance(d time.Duration) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	return c.now
}

func setupLiveMonitorHarness(t *testing.T, clock *controlledClock, codexDir string) (*SessionManager, *LiveMonitor, Project, *[]LiveEventPayload, *sync.Mutex) {
	t.Helper()
	ctx := context.Background()
	repo := initWorktreeTestRepo(t)
	cfgDir := t.TempDir()
	wtRoot := filepath.Join(t.TempDir(), "worktrees")

	projStore := NewProjectStore(filepath.Join(cfgDir, "projects.json"))
	sessStore := NewSessionStore(filepath.Join(cfgDir, "sessions.json"))
	proj, err := projStore.Add(ctx, repo)
	if err != nil {
		t.Fatalf("projStore.Add: %v", err)
	}

	var mu sync.Mutex
	var events []LiveEventPayload
	var mon *LiveMonitor

	mgr, err := NewSessionManager(SessionManagerConfig{
		Projects:      projStore,
		Sessions:      sessStore,
		WorktreesRoot: wtRoot,
		Discovery:     newTestDiscovery(t),
		Now:           clock.Now,
		StartPTY: func(opts PTYOptions) (PTYProcess, error) {
			return newFakePTY(opts), nil
		},
		Callbacks: SessionCallbacks{
			OnOutput: func(sessionID, data string) {
				if mon != nil {
					mon.NotifyOutput(sessionID, data)
				}
			},
			OnExit: func(sessionID string, code int, err error) {
				if mon != nil {
					mon.NotifyExit(sessionID)
				}
			},
		},
	})
	if err != nil {
		t.Fatalf("NewSessionManager: %v", err)
	}

	mon, err = NewLiveMonitor(LiveMonitorConfig{
		Manager: mgr,
		Adapters: LiveAdapterConfig{
			CodexDir:  codexDir,
			ClaudeDir: filepath.Join(cfgDir, "empty-claude"),
			AGYDir:    filepath.Join(cfgDir, "empty-agy"),
		},
		PollInterval:   30 * time.Millisecond,
		QuietThreshold: 2 * time.Second,
		Now:            clock.Now,
		OnUpdate: func(ev LiveEventPayload) {
			mu.Lock()
			events = append(events, ev)
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("NewLiveMonitor: %v", err)
	}
	t.Cleanup(func() {
		mon.Close()
		_ = mgr.CloseAll(time.Second)
	})

	return mgr, mon, proj, &events, &mu
}

func TestLiveMonitorFusionCoalescingAndClose(t *testing.T) {
	ctx := context.Background()
	clock := newControlledClock(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
	codexDir := filepath.Join(t.TempDir(), "codex")
	mgr, mon, proj, events, evMu := setupLiveMonitorHarness(t, clock, codexDir)

	sess, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Implementar monitor",
		Client:    ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create session: %v", err)
	}

	// Prepare Layer 1 inside worktree: modified/new file + TTP board.
	writeFile(t, sess.WorktreePath, "notes.txt", "borrador en worktree\n")
	writeFile(t, sess.WorktreePath, "odd/tasks/demo.md", `# Tablero Demo
- **Spec:** docs/specs/demo.md
- **Design:** docs/specs/demo.md
- **Approval:** user

### TASK-001 — Paso ya hecho
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Acceptance:** hecho
- **Evidence:** ok
- **Blocker:** none

### TASK-002 — Implementando monitor
- **State:** IN_PROGRESS
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Acceptance:** en curso
- **Evidence:** none
- **Blocker:** none
`)

	mon.NotifyStarted(sess.ID)
	if !mon.IsPolling() {
		t.Fatal("expected IsPolling() == true after NotifyStarted with active session")
	}

	mon.RefreshNow(ctx)

	snap, err := mon.LiveSnapshot(ctx, sess.ID)
	if err != nil {
		t.Fatalf("LiveSnapshot: %v", err)
	}
	if snap.PlanSource != "worktree-ttp" {
		t.Fatalf("PlanSource = %q, want worktree-ttp", snap.PlanSource)
	}
	if snap.BoardPath == "" {
		t.Fatal("expected non-empty BoardPath for worktree-ttp fallback")
	}
	if len(snap.Steps) != 2 {
		t.Fatalf("len(Steps) = %d, want 2", len(snap.Steps))
	}
	if len(snap.Files) == 0 {
		t.Fatal("expected modified files in worktree")
	}

	evMu.Lock()
	countAfterFirst := len(*events)
	evMu.Unlock()
	if countAfterFirst == 0 {
		t.Fatal("expected at least 1 OnUpdate event after initial RefreshNow")
	}

	// Repeating RefreshNow without changes must coalesce (no redundant emit).
	clock.Advance(500 * time.Millisecond)
	mon.RefreshNow(ctx)

	evMu.Lock()
	countAfterIdle := len(*events)
	evMu.Unlock()
	if countAfterIdle != countAfterFirst {
		t.Fatalf("expected coalescing without redundant emit: got %d events, want %d", countAfterIdle, countAfterFirst)
	}

	// Now create matching Codex JSONL log (Layer 2) with native plan steps.
	logPath := filepath.Join(codexDir, "sessions", "2026", "12", "11", "rollout-mon.jsonl")
	appendJSONLine(t, logPath, mustJSONString(t, map[string]any{
		"type": "session_meta",
		"payload": map[string]any{
			"cwd": sess.WorktreePath,
		},
	}))
	appendJSONLine(t, logPath, mustJSONString(t, map[string]any{
		"type": "response_item",
		"payload": map[string]any{
			"type":    "function_call",
			"name":    "update_plan",
			"call_id": "call-plan-mon-1",
			"arguments": mustJSONString(t, map[string]any{
				"explanation": "Ejecutando adaptador nativo",
				"plan": []map[string]any{
					{"step": "Leer logs Codex", "status": "completed"},
					{"step": "Emitir snapshot", "status": "in_progress"},
				},
			}),
		},
	}))

	mon.RefreshNow(ctx)
	snap2, err := mon.LiveSnapshot(ctx, sess.ID)
	if err != nil {
		t.Fatalf("LiveSnapshot after adapter: %v", err)
	}
	if snap2.PlanSource != ClientCodex {
		t.Fatalf("PlanSource = %q, want %q", snap2.PlanSource, ClientCodex)
	}
	if snap2.SourceStatus != AdapterStatusActive {
		t.Fatalf("SourceStatus = %q, want active", snap2.SourceStatus)
	}
	if snap2.Focus != "Ejecutando adaptador nativo" {
		t.Fatalf("Focus = %q", snap2.Focus)
	}
	if len(snap2.Steps) != 2 || snap2.Steps[0].Title != "Leer logs Codex" {
		t.Fatalf("expected adapter steps to override worktree-ttp, got %+v", snap2.Steps)
	}

	evMu.Lock()
	countAfterAdapter := len(*events)
	evMu.Unlock()
	if countAfterAdapter <= countAfterIdle {
		t.Fatalf("expected new OnUpdate emit after adapter change: got %d <= %d", countAfterAdapter, countAfterIdle)
	}

	// Stop the session and verify poller stops automatically when no running sessions remain.
	if err := mgr.Stop(sess.ID, time.Second); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	mon.NotifyExit(sess.ID)
	if mon.IsPolling() {
		t.Fatal("expected IsPolling() == false once last active session stopped")
	}

	// Restart polling via NotifyStarted/Close idempotency check.
	mon.Close()
	mon.Close()
	if mon.IsPolling() {
		t.Fatal("expected IsPolling() == false after Close")
	}

	evMu.Lock()
	countAtClose := len(*events)
	evMu.Unlock()
	time.Sleep(80 * time.Millisecond)
	mon.RefreshNow(ctx)
	evMu.Lock()
	countAfterClose := len(*events)
	evMu.Unlock()
	if countAfterClose != countAtClose {
		t.Fatalf("expected no emits after Close: got %d, want %d", countAfterClose, countAtClose)
	}
}

func TestLiveMonitorPendingDecisionsAndClearing(t *testing.T) {
	ctx := context.Background()
	clock := newControlledClock(time.Date(2026, 12, 11, 14, 0, 0, 0, time.UTC))
	codexDir := filepath.Join(t.TempDir(), "codex")
	mgr, mon, proj, events, evMu := setupLiveMonitorHarness(t, clock, codexDir)

	codexSess, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Sesion Codex",
		Client:    ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create codex session: %v", err)
	}
	shellSess, err := mgr.Create(ctx, CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Shell Deploy",
		Client:    ClientShell,
	})
	if err != nil {
		t.Fatalf("Create shell session: %v", err)
	}

	// 1) Structured adapter signal + clearing on NotifyWrite without premature resurrection.
	logPath := filepath.Join(codexDir, "sessions", "2026", "12", "11", "rollout-dec.jsonl")
	appendJSONLine(t, logPath, mustJSONString(t, map[string]any{
		"type": "session_meta",
		"payload": map[string]any{
			"cwd": codexSess.WorktreePath,
		},
	}))
	appendJSONLine(t, logPath, mustJSONString(t, map[string]any{
		"type": "response_item",
		"payload": map[string]any{
			"type":    "function_call",
			"name":    "ask_user_question",
			"call_id": "call-q-1",
			"arguments": mustJSONString(t, map[string]any{
				"question": "\x1b[33m¿Confirmamos aplicar la migración ahora?\x1b[0m",
			}),
		},
	}))

	mon.RefreshNow(ctx)
	decs := mon.PendingDecisions()
	if len(decs) != 1 {
		t.Fatalf("expected 1 adapter pending decision, got %+v", decs)
	}
	d1 := decs[0]
	if d1.Source != "adapter" || d1.Kind != "question" || d1.SessionID != codexSess.ID || d1.ProjectID != proj.ID || d1.ProjectName != proj.Name || d1.Branch != codexSess.Branch {
		t.Fatalf("unexpected pending decision metadata: %+v", d1)
	}
	if strings.Contains(d1.Summary, "\x1b") || utf8.RuneCountInString(d1.Summary) > 200 {
		t.Fatalf("unsanitized summary: %q", d1.Summary)
	}
	firstDetectedAt := d1.DetectedAt

	// Refreshing again keeps DetectedAt stable.
	clock.Advance(500 * time.Millisecond)
	mon.RefreshNow(ctx)
	if got := mon.PendingDecisions(); len(got) != 1 || !got[0].DetectedAt.Equal(firstDetectedAt) {
		t.Fatalf("DetectedAt should remain stable across polls, got %+v (want %v)", got, firstDetectedAt)
	}

	// NotifyWrite clears immediately and prevents resurrecting call-q-1 before output arrives.
	mon.NotifyWrite(codexSess.ID)
	if got := mon.PendingDecisions(); len(got) != 0 {
		t.Fatalf("expected empty pending decisions right after NotifyWrite, got %+v", got)
	}
	clock.Advance(300 * time.Millisecond)
	mon.RefreshNow(ctx)
	if got := mon.PendingDecisions(); len(got) != 0 {
		t.Fatalf("expected suppressed call-q-1 not to resurrect before output, got %+v", got)
	}

	// 2) PTY heuristic requires quietMs >= 2000 and strips ANSI.
	mon.NotifyOutput(shellSess.ID, "\x1b[33mApply migration? [y/N]\x1b[0m ")
	clock.Advance(1500 * time.Millisecond)
	mon.RefreshNow(ctx)
	if got := mon.PendingDecisions(); len(got) != 0 {
		t.Fatalf("expected no pty-heuristic before 2000ms quiet threshold, got %+v", got)
	}

	clock.Advance(600 * time.Millisecond) // 2100ms total
	mon.RefreshNow(ctx)
	got := mon.PendingDecisions()
	if len(got) != 1 {
		t.Fatalf("expected 1 pty-heuristic decision after >= 2000ms, got %+v", got)
	}
	if got[0].Source != "pty-heuristic" || got[0].Kind != "approval" || got[0].SessionID != shellSess.ID {
		t.Fatalf("unexpected pty-heuristic decision: %+v", got[0])
	}
	if got[0].Summary != "Apply migration? [y/N]" {
		t.Fatalf("Summary = %q, want %q", got[0].Summary, "Apply migration? [y/N]")
	}

	// Substantial new PTY output clears heuristic alert.
	mon.NotifyOutput(shellSess.ID, "Applying step 2...\n")
	if got := mon.PendingDecisions(); len(got) != 0 {
		t.Fatalf("expected pty-heuristic cleared on new output, got %+v", got)
	}

	// Question prompt cleared on NotifyWrite.
	mon.NotifyOutput(shellSess.ID, "¿Confirmamos el deploy?")
	clock.Advance(2100 * time.Millisecond)
	mon.RefreshNow(ctx)
	if got := mon.PendingDecisions(); len(got) != 1 || got[0].Kind != "question" {
		t.Fatalf("expected question pty-heuristic, got %+v", got)
	}
	mon.NotifyWrite(shellSess.ID)
	if got := mon.PendingDecisions(); len(got) != 0 {
		t.Fatalf("expected cleared on NotifyWrite, got %+v", got)
	}
	mon.RefreshNow(ctx)
	if got := mon.PendingDecisions(); len(got) != 0 {
		t.Fatalf("expected prompt not to re-trigger immediately after NotifyWrite, got %+v", got)
	}

	// 3) Precedence: adapter signal overrides quiet PTY heuristic on same session.
	appendJSONLine(t, logPath, mustJSONString(t, map[string]any{
		"type": "response_item",
		"payload": map[string]any{
			"type":    "function_call",
			"name":    "ask_user_question",
			"call_id": "call-q-2",
			"arguments": mustJSONString(t, map[string]any{
				"question": "Elegí estrategia de caché",
			}),
		},
	}))
	mon.NotifyOutput(codexSess.ID, "Continue? [y/N] ")
	clock.Advance(2200 * time.Millisecond)
	mon.RefreshNow(ctx)

	both := mon.PendingDecisions()
	if len(both) != 1 || both[0].SessionID != codexSess.ID || both[0].Source != "adapter" || both[0].ID != "call-q-2" {
		t.Fatalf("expected adapter decision to take precedence over pty-heuristic, got %+v", both)
	}

	// 4) Input prompt on shell cleared when session exits.
	mon.NotifyOutput(shellSess.ID, "Press Enter to continue")
	clock.Advance(2200 * time.Millisecond)
	mon.RefreshNow(ctx)
	if got := mon.PendingDecisions(); len(got) != 2 {
		t.Fatalf("expected 2 pending decisions (codex + shell), got %+v", got)
	}
	if err := mgr.Stop(shellSess.ID, time.Second); err != nil {
		t.Fatalf("Stop shell: %v", err)
	}
	mon.NotifyExit(shellSess.ID)
	if got := mon.PendingDecisions(); len(got) != 1 || got[0].SessionID != codexSess.ID {
		t.Fatalf("expected shell pending decision cleared on exit, got %+v", got)
	}
	stoppedSnap, err := mon.LiveSnapshot(ctx, shellSess.ID)
	if err != nil {
		t.Fatalf("LiveSnapshot stopped shell: %v", err)
	}
	if stoppedSnap.PendingDecision != nil {
		t.Fatalf("stopped session snapshot must have nil PendingDecision, got %+v", stoppedSnap.PendingDecision)
	}

	// 5) WorktreeFileDiff delegates securely and blocks escapes.
	writeFile(t, codexSess.WorktreePath, "diffed.txt", "hola mundo\n")
	diff, err := mon.WorktreeFileDiff(ctx, codexSess.ID, "diffed.txt")
	if err != nil {
		t.Fatalf("WorktreeFileDiff valid: %v", err)
	}
	if diff.Path != "diffed.txt" || !strings.Contains(diff.Diff, "+hola mundo") {
		t.Fatalf("unexpected diff: %+v", diff)
	}
	if _, err := mon.WorktreeFileDiff(ctx, codexSess.ID, "../escape.txt"); err == nil {
		t.Fatal("expected error on path traversal in WorktreeFileDiff")
	}

	// 6) NotifyRemoved deletes cached snapshot and emits RemovedSessionIDs.
	evMu.Lock()
	beforeRemove := len(*events)
	evMu.Unlock()
	mon.NotifyRemoved(codexSess.ID)
	if got := mon.PendingDecisions(); len(got) != 0 {
		t.Fatalf("expected 0 pending decisions after NotifyRemoved, got %+v", got)
	}
	evMu.Lock()
	var sawRemoved bool
	for _, ev := range (*events)[beforeRemove:] {
		for _, rid := range ev.RemovedSessionIDs {
			if rid == codexSess.ID {
				sawRemoved = true
			}
		}
	}
	evMu.Unlock()
	if !sawRemoved {
		t.Fatal("expected RemovedSessionIDs to include removed session")
	}
}

// A failed read must not look like a worktree without changes.
func TestLiveMonitorReportsUnreadableFiles(t *testing.T) {
	ctx := context.Background()
	clock := newControlledClock(time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC))
	mgr, mon, proj, events, evMu := setupLiveMonitorHarness(t, clock, filepath.Join(t.TempDir(), "codex"))
	sess, err := mgr.Create(ctx, CreateSessionRequest{ProjectID: proj.ID, Title: "Lectura", Client: ClientCodex})
	if err != nil {
		t.Fatalf("Create session: %v", err)
	}
	snapshot := func() LiveSnapshot {
		t.Helper()
		snap, err := mon.LiveSnapshot(ctx, sess.ID)
		if err != nil {
			t.Fatalf("LiveSnapshot: %v", err)
		}
		return snap
	}

	if snap := snapshot(); snap.FilesError != "" || len(snap.Files) != 0 {
		t.Fatalf("clean worktree: files=%+v error=%q, want neither", snap.Files, snap.FilesError)
	}

	marker := filepath.Join(sess.WorktreePath, ".git")
	hidden := filepath.Join(t.TempDir(), "git-marker")
	content, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(marker, hidden); err != nil {
		t.Fatal(err)
	}
	mon.RefreshNow(ctx)
	evMu.Lock()
	reported := false
	for _, ev := range *events {
		for _, s := range ev.Snapshots {
			reported = reported || s.FilesError != ""
		}
	}
	evMu.Unlock()
	if !reported {
		t.Fatal("the failed read was not sent to the interface")
	}
	if snap := snapshot(); snap.FilesError == "" || len(snap.Files) != 0 {
		t.Fatalf("unreadable worktree: files=%+v error=%q, want only an error", snap.Files, snap.FilesError)
	}

	if err := os.WriteFile(marker, content, 0o644); err != nil {
		t.Fatal(err)
	}
	writeFile(t, sess.WorktreePath, "notes.txt", "hola\n")
	good := snapshot()
	if good.FilesError != "" || len(good.Files) != 1 {
		t.Fatalf("recovered worktree: files=%+v error=%q, want one file", good.Files, good.FilesError)
	}

	// A read cancelled by the app says nothing about the worktree: keep the last result.
	mon.Close()
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	snap, err := mon.LiveSnapshot(canceled, sess.ID)
	if err != nil {
		t.Fatalf("LiveSnapshot canceled: %v", err)
	}
	if snap.FilesError != "" || len(snap.Files) != 1 {
		t.Fatalf("cancelled read: files=%+v error=%q, want the previous file", snap.Files, snap.FilesError)
	}
}
