package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	chuliapp "github.com/AlejoPalavecino/codex-engineering-harness/v2/internal/app"
)

// REQ-010 & v3.2 REQ-007: the 7 read-only services expose no operation that
// writes in a project folder. Every exported method of those bound services is
// listed here with what it may change; a new method fails this test until it is
// reviewed and added. ServiceShutdown is a Wails lifecycle hook, not callable
// from the frontend, and is listed because it is exported.
var serviceInventory = map[string]map[string]string{
	"ProjectsService": {
		"List":       "lee la lista de la app",
		"Add":        "escribe solo la lista de la app (configuración del usuario)",
		"Remove":     "escribe solo la lista de la app; nunca la carpeta",
		"PickFolder": "abre el selector nativo; no escribe",
	},
	"DocsService": {
		"List":            "git ls-files en el proyecto; solo lectura",
		"Read":            "lee un .md contenido en el proyecto",
		"ReadImage":       "lee una imagen contenida en el proyecto como data: URL",
		"Watch":           "observa el proyecto abierto; solo lectura",
		"OpenExternal":    "abre un enlace http/https en el navegador",
		"ServiceShutdown": "hook de cierre (no expuesto): detiene el observador",
	},
	"TaskboardsService": {
		"List":  "lee odd/tasks/*.md",
		"Check": "corre el taskboard.py del perfil con python -I; solo lectura",
	},
	"GitHubService": {
		"Open": "gh pr list / gh issue list en el proyecto; solo lectura",
	},
	"TraceService": {
		"Graph":        "lee documentos y tableros, y corre taskboard.py check --current del perfil; solo lectura",
		"PullRequests": "gh pr list --state all en el proyecto; solo lectura",
	},
	"EnvironmentsService": {
		"Pipeline": "lee .chuli/environments.json, tableros y documentos; git ls-remote, cat-file y rev-list; gh pr list y gh api de solo lectura; solo lectura",
		"Levels":   "lee .github/workflows, manifiestos y .chuli/environments.json; git ls-remote; gh de solo lectura; no aplica propuestas",
	},
	"ProfileService": {
		"Clients":         "lee el estado del perfil del usuario",
		"Doctor":          "verificador de solo lectura del perfil",
		"Prepare":         "arma un plan sin tocar el perfil",
		"Apply":           "cambia el perfil del usuario (no proyectos), con plan confirmado",
		"Discard":         "descarta un plan pendiente",
		"ServiceShutdown": "hook de cierre (no expuesto): cancela lecturas, espera la operación en curso y borra los planes pendientes",
	},
}

// v3.2 REQ-007: SessionsService is the sole audited service with controlled
// mutations, strictly bounded to <UserCacheDir>/chuli-app/worktrees/ and
// <UserConfigDir>/chuli-app/sessions.json (never main project checkouts).
var sessionsServiceInventory = map[string]map[string]string{
	"SessionsService": {
		"Clients":          "descubre CLIs disponibles en PATH sin lanzarlos; solo lectura",
		"List":             "lee sessions.json e inspecciona worktrees aislados con core.fsmonitor=false",
		"Create":           "crea worktree aislado bajo UserCacheDir/chuli-app/worktrees y persiste en sessions.json",
		"Open":             "reabre un PTY dentro del worktree aislado existente y actualiza lastActiveAt en sessions.json",
		"Write":            "envía bytes por stdin al PTY de una sesión activa en memoria",
		"Resize":           "actualiza dimensiones del PTY de una sesión activa",
		"History":          "lee el buffer reciente en memoria del PTY de una sesión",
		"Stop":             "detiene el proceso PTY de una sesión activa",
		"RemoveSummary":    "inspecciona estado dirty/commits de un worktree antes de pedir confirmación de borrado",
		"Remove":           "tras confirmación explícita elimina el worktree bajo UserCacheDir/chuli-app/worktrees y su registro en sessions.json",
		"RunningCount":     "cuenta sesiones PTY activas en memoria; solo lectura",
		"LiveSnapshot":     "lee en memoria y worktree el snapshot en vivo de Plan, Archivos y decisión pendiente; solo lectura",
		"WorktreeFileDiff": "lee el diff acotado a 64 KiB de un archivo validado dentro del worktree aislado; solo lectura",
		"PendingDecisions": "lista decisiones humanas pendientes en sesiones activas; solo lectura",
		"ConfirmClose":     "detiene todas las sesiones PTY activas y ejecuta el cierre confirmado de la app",
		"ServiceShutdown":  "hook de cierre (no expuesto): detiene sesiones PTY activas, el monitor en vivo y buffers pendientes",
	},
}

func checkServiceInventory(services []any, inventory map[string]map[string]string) []string {
	var errs []string
	seen := map[string]bool{}
	for _, svc := range services {
		typ := reflect.TypeOf(svc)
		name := typ.Elem().Name()
		seen[name] = true
		known, ok := inventory[name]
		if !ok {
			errs = append(errs, "servicio sin inventario: "+name)
			continue
		}
		var methods []string
		for i := 0; i < typ.NumMethod(); i++ {
			methods = append(methods, typ.Method(i).Name)
		}
		sort.Strings(methods)
		for _, m := range methods {
			if _, ok := known[m]; !ok {
				errs = append(errs, name+"."+m+" no está revisado: decidí si escribe en un proyecto y sumalo al inventario")
			}
		}
		for m := range known {
			if _, ok := typ.MethodByName(m); !ok {
				errs = append(errs, name+"."+m+" ya no existe: quitalo del inventario")
			}
		}
	}
	for name := range inventory {
		if !seen[name] {
			errs = append(errs, "el inventario nombra "+name+", que la prueba no revisa")
		}
	}
	return errs
}

func TestServicesExposeNoProjectWrites(t *testing.T) {
	readonlyServices := []any{&ProjectsService{}, &DocsService{}, &TaskboardsService{}, &GitHubService{}, &TraceService{}, &EnvironmentsService{}, &ProfileService{}}
	for _, msg := range checkServiceInventory(readonlyServices, serviceInventory) {
		t.Error(msg)
	}
	sessionServices := []any{&SessionsService{}}
	for _, msg := range checkServiceInventory(sessionServices, sessionsServiceInventory) {
		t.Error(msg)
	}

	// A service registered in main.go but missing above would go unchecked.
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	totalRegistered := len(readonlyServices) + len(sessionServices)
	if n := strings.Count(string(src), "application.NewService("); n != totalRegistered {
		t.Errorf("main.go registra %d servicios y la prueba revisa %d", n, totalRegistered)
	}
	for _, wantSnippet := range []string{
		"events.Common.WindowClosing",
		"sessions.shouldInterceptClose()",
		"e.Cancel()",
		"sessions.notifyCloseRequested()",
	} {
		if !strings.Contains(string(src), wantSnippet) {
			t.Errorf("main.go no incluye el hook de cierre esperado: %q", wantSnippet)
		}
	}
}

type unreviewedDummyService struct{}

func (*unreviewedDummyService) ApprovedMethod() {}
func (*unreviewedDummyService) UnlistedWrite()  {}

func TestServiceInventoryRejectsUnreviewedMethod(t *testing.T) {
	inv := map[string]map[string]string{
		"unreviewedDummyService": {"ApprovedMethod": "ok"},
	}
	errs := checkServiceInventory([]any{&unreviewedDummyService{}}, inv)
	if len(errs) != 1 || !strings.Contains(errs[0], "unreviewedDummyService.UnlistedWrite") {
		t.Fatalf("expected error flagging unreviewed method, got: %v", errs)
	}
}

type stubServicePTY struct {
	chunks   chan []byte
	exitCh   chan int
	mu       sync.Mutex
	writes   []string
	resizes  [][2]int
	doneOnce sync.Once
	code     int
}

func newStubServicePTY() *stubServicePTY {
	return &stubServicePTY{
		chunks: make(chan []byte, 16),
		exitCh: make(chan int, 1),
	}
}

func (s *stubServicePTY) Read(p []byte) (int, error) {
	chunk, ok := <-s.chunks
	if !ok {
		return 0, io.EOF
	}
	return copy(p, chunk), nil
}

func (s *stubServicePTY) Write(p []byte) (int, error) {
	s.mu.Lock()
	s.writes = append(s.writes, string(p))
	s.mu.Unlock()
	return len(p), nil
}

func (s *stubServicePTY) Resize(cols, rows int) error {
	s.mu.Lock()
	s.resizes = append(s.resizes, [2]int{cols, rows})
	s.mu.Unlock()
	return nil
}

func (s *stubServicePTY) finish(code int) {
	s.doneOnce.Do(func() {
		s.mu.Lock()
		s.code = code
		s.mu.Unlock()
		close(s.chunks)
		s.exitCh <- code
		close(s.exitCh)
	})
}

func (s *stubServicePTY) Wait() (int, error) {
	c, ok := <-s.exitCh
	if !ok {
		s.mu.Lock()
		c = s.code
		s.mu.Unlock()
	}
	return c, nil
}

func (s *stubServicePTY) Stop(_ time.Duration) error {
	s.finish(0)
	return nil
}

func (s *stubServicePTY) Close() error {
	s.finish(0)
	return nil
}

func initTestRepoForService(t *testing.T) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "repo")
	if out, err := exec.Command("git", "init", "--initial-branch=main", "--quiet", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"-C", repo, "add", "README.md"},
		{"-C", repo, "-c", "user.name=tester", "-c", "user.email=tester@example.com", "commit", "--quiet", "-m", "init"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	return repo
}

func TestSessionsServiceLifecycleEventsAndShutdown(t *testing.T) {
	ctx := context.Background()
	repo := initTestRepoForService(t)
	cfgDir := t.TempDir()
	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	projStore := chuliapp.NewProjectStore(filepath.Join(cfgDir, "projects.json"))
	sessStore := chuliapp.NewSessionStore(filepath.Join(cfgDir, "sessions.json"))

	proj, err := projStore.Add(ctx, repo)
	if err != nil {
		t.Fatalf("Add repo: %v", err)
	}

	var eventMu sync.Mutex
	type emittedEvent struct {
		name    string
		payload any
	}
	var emitted []emittedEvent
	quitCalls := 0
	var ptyMu sync.Mutex
	var ptys []*stubServicePTY

	svc, err := newSessionsServiceWithConfig(
		chuliapp.SessionManagerConfig{
			Projects:      projStore,
			Sessions:      sessStore,
			WorktreesRoot: wtRoot,
			Discovery: chuliapp.ClientDiscovery{
				GOOS: "linux",
				LookPath: func(bin string) (string, error) {
					if bin == "codex" || bin == "sh" {
						return "/usr/bin/" + bin, nil
					}
					return "", errors.New("missing")
				},
				Getenv: func(string) string { return "" },
			},
			StartPTY: func(chuliapp.PTYOptions) (chuliapp.PTYProcess, error) {
				p := newStubServicePTY()
				ptyMu.Lock()
				ptys = append(ptys, p)
				ptyMu.Unlock()
				return p, nil
			},
		},
		func(name string, payload any) {
			eventMu.Lock()
			emitted = append(emitted, emittedEvent{name: name, payload: payload})
			eventMu.Unlock()
		},
		func() {
			eventMu.Lock()
			quitCalls++
			eventMu.Unlock()
		},
	)
	if err != nil {
		t.Fatalf("newSessionsServiceWithConfig: %v", err)
	}

	clients := svc.Clients()
	if len(clients) != 4 || !clients[0].Available {
		t.Fatalf("unexpected Clients: %+v", clients)
	}

	view, err := svc.Create(ctx, chuliapp.CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Bridge test",
		Client:    chuliapp.ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if svc.RunningCount() != 1 || !svc.shouldInterceptClose() {
		t.Fatalf("expected RunningCount=1 and shouldInterceptClose=true")
	}

	svc.notifyCloseRequested()

	if err := svc.Write(view.ID, "pwd\n"); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := svc.Resize(view.ID, 110, 35); err != nil {
		t.Fatalf("Resize: %v", err)
	}

	ptyMu.Lock()
	firstPTY := ptys[0]
	ptyMu.Unlock()
	firstPTY.chunks <- []byte("linea-1\n")
	time.Sleep(5 * time.Millisecond)
	firstPTY.chunks <- []byte("linea-2\n")
	firstPTY.finish(3)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		eventMu.Lock()
		hasExit := false
		for _, ev := range emitted {
			if ev.name == SessionExitEvent {
				hasExit = true
			}
		}
		eventMu.Unlock()
		if hasExit {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	eventMu.Lock()
	snapshotEvents := append([]emittedEvent(nil), emitted...)
	eventMu.Unlock()

	closeReqIdx, outIdx, exitIdx := -1, -1, -1
	var combinedOut strings.Builder
	for i, ev := range snapshotEvents {
		switch ev.name {
		case SessionCloseRequestedEvent:
			closeReqIdx = i
		case SessionOutputEvent:
			if outIdx == -1 {
				outIdx = i
			}
			combinedOut.WriteString(ev.payload.(SessionOutput).Data)
		case SessionExitEvent:
			exitIdx = i
			exitPayload := ev.payload.(SessionExit)
			if exitPayload.ExitCode != 3 {
				t.Fatalf("ExitCode = %d, want 3", exitPayload.ExitCode)
			}
		}
	}
	if closeReqIdx == -1 || outIdx == -1 || exitIdx == -1 || outIdx > exitIdx {
		t.Fatalf("unexpected event order: close=%d out=%d exit=%d events=%+v", closeReqIdx, outIdx, exitIdx, snapshotEvents)
	}
	if !strings.Contains(combinedOut.String(), "linea-1\nlinea-2\n") {
		t.Fatalf("missing coalesced output: %q", combinedOut.String())
	}
	if !strings.Contains(svc.History(view.ID), "linea-1\nlinea-2\n") {
		t.Fatalf("History missing data: %q", svc.History(view.ID))
	}

	// Reopen and confirm ConfirmClose stops active sessions and invokes quit.
	if _, err := svc.Open(ctx, view.ID, 80, 24); err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := os.WriteFile(filepath.Join(view.WorktreePath, "dirty.txt"), []byte("sin guardar\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sum, err := svc.RemoveSummary(ctx, view.ID)
	if err != nil || !sum.Dirty || !sum.Running || !sum.RequiresForce {
		t.Fatalf("RemoveSummary = %+v, %v", sum, err)
	}
	if err := svc.Remove(ctx, view.ID, chuliapp.RemoveSessionOptions{Confirm: false}); !errors.Is(err, chuliapp.ErrRemoveConfirmationRequired) {
		t.Fatalf("Remove unconfirmed err = %v", err)
	}
	if err := svc.ConfirmClose(); err != nil {
		t.Fatalf("ConfirmClose: %v", err)
	}
	if svc.RunningCount() != 0 || svc.shouldInterceptClose() {
		t.Fatalf("after ConfirmClose expected RunningCount=0 and shouldInterceptClose=false")
	}
	eventMu.Lock()
	if quitCalls != 1 {
		eventMu.Unlock()
		t.Fatalf("quitCalls = %d, want 1", quitCalls)
	}
	eventMu.Unlock()

	if err := svc.Remove(ctx, view.ID, chuliapp.RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true}); err != nil {
		t.Fatalf("Remove confirmed: %v", err)
	}
	if err := svc.ServiceShutdown(); err != nil {
		t.Fatalf("ServiceShutdown: %v", err)
	}
}

func TestSessionsServiceLiveEndpointsAndEvents(t *testing.T) {
	ctx := context.Background()
	repo := initTestRepoForService(t)
	cfgDir := t.TempDir()
	wtRoot := filepath.Join(t.TempDir(), "worktrees")
	codexDir := filepath.Join(t.TempDir(), "codex")
	projStore := chuliapp.NewProjectStore(filepath.Join(cfgDir, "projects.json"))
	sessStore := chuliapp.NewSessionStore(filepath.Join(cfgDir, "sessions.json"))

	proj, err := projStore.Add(ctx, repo)
	if err != nil {
		t.Fatalf("Add repo: %v", err)
	}

	var eventMu sync.Mutex
	type emittedEvent struct {
		name    string
		payload any
	}
	var emitted []emittedEvent
	var ptysMu sync.Mutex
	var ptys []*stubServicePTY

	svc, err := newSessionsServiceWithLiveConfig(
		chuliapp.SessionManagerConfig{
			Projects:      projStore,
			Sessions:      sessStore,
			WorktreesRoot: wtRoot,
			Discovery: chuliapp.ClientDiscovery{
				GOOS: "linux",
				LookPath: func(bin string) (string, error) {
					if bin == "codex" || bin == "sh" {
						return "/usr/bin/" + bin, nil
					}
					return "", errors.New("missing")
				},
				Getenv: func(string) string { return "" },
			},
			StartPTY: func(chuliapp.PTYOptions) (chuliapp.PTYProcess, error) {
				p := newStubServicePTY()
				ptysMu.Lock()
				ptys = append(ptys, p)
				ptysMu.Unlock()
				return p, nil
			},
		},
		chuliapp.LiveMonitorConfig{
			Adapters: chuliapp.LiveAdapterConfig{
				CodexDir:  codexDir,
				ClaudeDir: filepath.Join(cfgDir, "empty-claude"),
				AGYDir:    filepath.Join(cfgDir, "empty-agy"),
			},
			PollInterval:   25 * time.Millisecond,
			QuietThreshold: 50 * time.Millisecond,
		},
		func(name string, payload any) {
			eventMu.Lock()
			emitted = append(emitted, emittedEvent{name: name, payload: payload})
			eventMu.Unlock()
		},
		func() {},
	)
	if err != nil {
		t.Fatalf("newSessionsServiceWithLiveConfig: %v", err)
	}
	t.Cleanup(func() {
		_ = svc.ServiceShutdown()
	})

	view, err := svc.Create(ctx, chuliapp.CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Live bridge test",
		Client:    chuliapp.ClientCodex,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if svc.live == nil || !svc.live.IsPolling() {
		t.Fatalf("expected live monitor polling to start on Create")
	}

	// Write changed file and fallback TTP board strictly inside session worktree.
	if err := os.WriteFile(filepath.Join(view.WorktreePath, "changed.txt"), []byte("cambio en vivo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(view.WorktreePath, "odd", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(view.WorktreePath, "odd", "tasks", "demo.md"), []byte(`# Demo
- **Spec:** docs/specs/demo.md
- **Design:** docs/specs/demo.md
- **Approval:** user

### TASK-001 — Revisar live bridge
- **State:** IN_PROGRESS
- **Depends on:** none
- **Owner:** chuli_worker
- **Acceptance:** funciona
- **Evidence:** none
- **Blocker:** none
`), 0o644); err != nil {
		t.Fatal(err)
	}

	snap, err := svc.LiveSnapshot(ctx, view.ID)
	if err != nil {
		t.Fatalf("LiveSnapshot: %v", err)
	}
	if snap.PlanSource != chuliapp.PlanSourceWorktreeTTP {
		t.Fatalf("PlanSource = %q, want %q", snap.PlanSource, chuliapp.PlanSourceWorktreeTTP)
	}
	if len(snap.Files) == 0 || snap.Files[0].Path != "changed.txt" {
		t.Fatalf("expected changed.txt in snap.Files, got %+v", snap.Files)
	}

	diff, err := svc.WorktreeFileDiff(ctx, view.ID, "changed.txt")
	if err != nil {
		t.Fatalf("WorktreeFileDiff valid: %v", err)
	}
	if !strings.Contains(diff.Diff, "+cambio en vivo") {
		t.Fatalf("unexpected diff: %+v", diff)
	}
	if _, err := svc.WorktreeFileDiff(ctx, view.ID, "../escape.txt"); err == nil {
		t.Fatal("expected WorktreeFileDiff to reject path escape")
	}

	// Main checkout must remain completely clean (REQ-001 / REQ-007).
	mainSt, err := exec.Command("git", "-C", repo, "status", "--porcelain").CombinedOutput()
	if err != nil || strings.TrimSpace(string(mainSt)) != "" {
		t.Fatalf("main repo modified unexpectedly: err=%v status=%q", err, string(mainSt))
	}

	// Uninitialized (&SessionsService{}) must reject read endpoints cleanly instead of panicking.
	zeroSvc := &SessionsService{}
	if _, err := zeroSvc.LiveSnapshot(ctx, view.ID); err == nil {
		t.Fatal("expected error calling LiveSnapshot on zero SessionsService")
	}
	if _, err := zeroSvc.WorktreeFileDiff(ctx, view.ID, "changed.txt"); err == nil {
		t.Fatal("expected error calling WorktreeFileDiff on zero SessionsService")
	}
	if got := zeroSvc.PendingDecisions(ctx); len(got) != 0 {
		t.Fatalf("expected empty PendingDecisions on zero SessionsService, got %+v", got)
	}

	// Cancelled context must fail early on LiveSnapshot / WorktreeFileDiff and return empty on PendingDecisions.
	canceledCtx, cancelFn := context.WithCancel(ctx)
	cancelFn()
	if _, err := svc.LiveSnapshot(canceledCtx, view.ID); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from LiveSnapshot, got %v", err)
	}
	if _, err := svc.WorktreeFileDiff(canceledCtx, view.ID, "changed.txt"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from WorktreeFileDiff, got %v", err)
	}
	if got := svc.PendingDecisions(canceledCtx); len(got) != 0 {
		t.Fatalf("expected empty PendingDecisions on canceled ctx, got %+v", got)
	}

	// Emit Codex JSONL session log with structured question and wait for SessionLiveEvent.
	logPath := filepath.Join(codexDir, "sessions", "2026", "12", "11", "rollout-svc.jsonl")
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		t.Fatal(err)
	}
	logLines := strings.Join([]string{
		`{"type":"session_meta","payload":{"cwd":` + `"` + filepath.ToSlash(view.WorktreePath) + `"` + `,"token":"SECRET-TOKEN-DO-NOT-PERSIST"}}`,
		`{"type":"response_item","payload":{"type":"function_call","name":"ask_user_question","call_id":"call-svc-1","arguments":"{\"question\":\"¿Continuamos con el build?\"}"}}`,
	}, "\n") + "\n"
	if err := os.WriteFile(logPath, []byte(logLines), 0o644); err != nil {
		t.Fatal(err)
	}

	var gotPending bool
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		decs := svc.PendingDecisions(ctx)
		if len(decs) == 1 && decs[0].Source == chuliapp.PendingDecisionSourceAdapter && decs[0].SessionID == view.ID {
			eventMu.Lock()
			for _, ev := range emitted {
				if ev.name == SessionLiveEvent {
					payload, ok := ev.payload.(chuliapp.LiveEventPayload)
					if ok && len(payload.PendingDecisions) == 1 && payload.PendingDecisions[0].SessionID == view.ID {
						gotPending = true
						break
					}
				}
			}
			eventMu.Unlock()
			if gotPending {
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !gotPending {
		t.Fatalf("timed out waiting for %s event and adapter pending decision", SessionLiveEvent)
	}

	// Verify sessions.json never persists chat prompts, log tokens, steps, or diff payloads (REQ-003 / REQ-007).
	sessBytes, err := os.ReadFile(filepath.Join(cfgDir, "sessions.json"))
	if err != nil {
		t.Fatalf("read sessions.json: %v", err)
	}
	sessText := string(sessBytes)
	for _, forbidden := range []string{"¿Continuamos con el build?", "SECRET-TOKEN-DO-NOT-PERSIST", "cambio en vivo", "ask_user_question"} {
		if strings.Contains(sessText, forbidden) {
			t.Fatalf("sessions.json leaked forbidden live data %q", forbidden)
		}
	}

	// Writing to the PTY clears PendingDecisions immediately.
	if err := svc.Write(view.ID, "si\n"); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if decs := svc.PendingDecisions(ctx); len(decs) != 0 {
		t.Fatalf("expected 0 pending decisions immediately after Write, got %+v", decs)
	}

	// Exercise Stop -> Open -> Remove lifecycle hooks on LiveMonitor (including RemovedSessionIDs).
	if err := svc.Stop(view.ID); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if _, err := svc.Open(ctx, view.ID, 80, 24); err != nil {
		t.Fatalf("Open: %v", err)
	}
	sess2, err := svc.Create(ctx, chuliapp.CreateSessionRequest{
		ProjectID: proj.ID,
		Title:     "Para remover",
		Client:    chuliapp.ClientShell,
	})
	if err != nil {
		t.Fatalf("Create sess2: %v", err)
	}
	if _, err := svc.LiveSnapshot(ctx, sess2.ID); err != nil {
		t.Fatalf("LiveSnapshot sess2: %v", err)
	}
	if err := svc.Remove(ctx, sess2.ID, chuliapp.RemoveSessionOptions{Confirm: true, Force: true, DeleteBranch: true}); err != nil {
		t.Fatalf("Remove sess2: %v", err)
	}
	eventMu.Lock()
	var sawRemoved bool
	for _, ev := range emitted {
		if ev.name == SessionLiveEvent {
			if payload, ok := ev.payload.(chuliapp.LiveEventPayload); ok {
				for _, rid := range payload.RemovedSessionIDs {
					if rid == sess2.ID {
						sawRemoved = true
					}
				}
			}
		}
	}
	eventMu.Unlock()
	if !sawRemoved {
		t.Fatalf("expected %s RemovedSessionIDs to contain %q", SessionLiveEvent, sess2.ID)
	}

	// Re-trigger an active PendingDecision right before ServiceShutdown to test CloseAll suppression.
	appendF, err := os.OpenFile(logPath, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := appendF.WriteString(`{"type":"response_item","payload":{"type":"function_call","name":"ask_user_question","call_id":"call-svc-2","arguments":"{\"question\":\"¿Cerramos en medio de pregunta?\"}"}}` + "\n"); err != nil {
		_ = appendF.Close()
		t.Fatal(err)
	}
	_ = appendF.Close()

	var sawSecondPending bool
	deadline2 := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline2) {
		decs := svc.PendingDecisions(ctx)
		if len(decs) == 1 && decs[0].ID == "call-svc-2" {
			sawSecondPending = true
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !sawSecondPending {
		t.Fatalf("timed out waiting for second pending decision call-svc-2 before shutdown")
	}

	// ServiceShutdown closes live monitor, stops active PTYs with active pending decision, and prevents post-shutdown live emits.
	if err := svc.ServiceShutdown(); err != nil {
		t.Fatalf("ServiceShutdown: %v", err)
	}
	if svc.live.IsPolling() {
		t.Fatal("expected live monitor to stop polling on ServiceShutdown")
	}

	eventMu.Lock()
	liveCountAtShutdown := 0
	for _, ev := range emitted {
		if ev.name == SessionLiveEvent {
			liveCountAtShutdown++
		}
	}
	eventMu.Unlock()

	// Post-shutdown NotifyOutput and RefreshNow must not emit any further SessionLiveEvent.
	svc.live.NotifyOutput(view.ID, "post-shutdown output\n")
	svc.live.RefreshNow(ctx)
	time.Sleep(80 * time.Millisecond)

	eventMu.Lock()
	liveCountAfterShutdown := 0
	for _, ev := range emitted {
		if ev.name == SessionLiveEvent {
			liveCountAfterShutdown++
		}
	}
	eventMu.Unlock()
	if liveCountAfterShutdown != liveCountAtShutdown {
		t.Fatalf("unexpected %s emission after shutdown: %d -> %d", SessionLiveEvent, liveCountAtShutdown, liveCountAfterShutdown)
	}
}
