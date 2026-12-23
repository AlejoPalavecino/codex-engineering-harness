package main

import (
	"context"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	chuliapp "github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/app"
	"github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/manager"
)

// ProjectsService exposes the project registry to the frontend.
// Bound name prefix: "main.ProjectsService".
type ProjectsService struct {
	store *chuliapp.ProjectStore
}

// List returns the registered projects.
func (s *ProjectsService) List() ([]chuliapp.Project, error) {
	return s.store.List()
}

// Add registers the Git repository at path.
func (s *ProjectsService) Add(ctx context.Context, path string) (chuliapp.Project, error) {
	return s.store.Add(ctx, path)
}

// Remove unregisters a project without touching its folder.
func (s *ProjectsService) Remove(id string) error {
	return s.store.Remove(id)
}

// PickFolder opens the native folder picker. It returns "" when cancelled.
func (s *ProjectsService) PickFolder() (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Elegí la carpeta del repositorio").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
}

// DocsService exposes read-only access to a project's markdown documents.
// Bound name prefix: "main.DocsService".
type DocsService struct {
	store *chuliapp.ProjectStore

	mu       sync.Mutex
	watching string       // project whose folder is being observed
	stop     func() error // stops that observation
}

// DocsChangedEvent is emitted to the frontend when markdown files of the
// observed project change on disk.
const DocsChangedEvent = "docs:changed"

// DocsChanged is the payload of DocsChangedEvent.
type DocsChanged struct {
	ProjectID string   `json:"projectId"`
	Paths     []string `json:"paths"`
}

// Watch observes the project's markdown files and emits DocsChangedEvent.
// Only one project is observed at a time: watching another one stops the
// previous observation, and an empty ID stops it altogether.
func (s *DocsService) Watch(projectID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if projectID == s.watching && s.stop != nil {
		return nil
	}
	s.stopLocked()
	if projectID == "" {
		return nil
	}
	root, err := s.root(projectID)
	if err != nil {
		return err
	}
	// Not the call's context: that one ends as soon as Watch returns.
	stop, err := chuliapp.WatchDocs(context.Background(), root, func(paths []string) {
		application.Get().Event.Emit(DocsChangedEvent, DocsChanged{ProjectID: projectID, Paths: paths})
	})
	if err != nil {
		return err
	}
	s.watching, s.stop = projectID, stop
	return nil
}

// ServiceShutdown stops any observation when the app quits.
func (s *DocsService) ServiceShutdown() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLocked()
	return nil
}

func (s *DocsService) stopLocked() {
	if s.stop != nil {
		_ = s.stop()
	}
	s.watching, s.stop = "", nil
}

func (s *DocsService) root(id string) (string, error) {
	p, err := s.store.Get(id)
	if err != nil {
		return "", err
	}
	if !p.Available {
		return "", fmt.Errorf("la carpeta de %s no está disponible", p.Name)
	}
	return p.Path, nil
}

// List returns the project's markdown files.
func (s *DocsService) List(ctx context.Context, projectID string) ([]chuliapp.DocEntry, error) {
	root, err := s.root(projectID)
	if err != nil {
		return nil, err
	}
	return chuliapp.ListDocs(ctx, root)
}

// Read returns one document of the project.
func (s *DocsService) Read(projectID, path string) (chuliapp.Doc, error) {
	root, err := s.root(projectID)
	if err != nil {
		return chuliapp.Doc{}, err
	}
	return chuliapp.ReadDoc(root, path)
}

// ReadImage returns an image referenced from docPath as a data: URL. src is
// resolved relative to the document and must stay inside the project.
func (s *DocsService) ReadImage(projectID, docPath, src string) (string, error) {
	root, err := s.root(projectID)
	if err != nil {
		return "", err
	}
	return chuliapp.ReadImage(root, docPath, src)
}

// OpenExternal opens an http(s) link in the system browser. It is only
// called after an explicit click in the UI.
func (s *DocsService) OpenExternal(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("solo se abren enlaces http o https")
	}
	return application.Get().Browser.OpenURL(u.String())
}

// TaskboardsService shows a project's TTP boards and checks them with the
// installed profile's taskboard.py. Bound name prefix: "main.TaskboardsService".
type TaskboardsService struct {
	docs *DocsService
	// slots bounds how many validator processes run at once.
	slots chan struct{}
}

// NewTaskboardsService shares the project lookup of DocsService.
func NewTaskboardsService(docs *DocsService) *TaskboardsService {
	return &TaskboardsService{docs: docs, slots: make(chan struct{}, 4)}
}

// List returns the project's boards parsed for display.
func (s *TaskboardsService) List(ctx context.Context, projectID string) ([]chuliapp.Board, error) {
	root, err := s.docs.root(projectID)
	if err != nil {
		return nil, err
	}
	return chuliapp.ListBoards(ctx, root)
}

// User returns the name Git signs with in the project, to find the person's tasks.
func (s *TaskboardsService) User(ctx context.Context, projectID string) (string, error) {
	root, err := s.docs.root(projectID)
	if err != nil {
		return "", err
	}
	return chuliapp.ProjectUser(ctx, root)
}

// Check runs the profile's validator on one board. The validator is located
// on every call, so installing a profile or Python takes effect right away.
func (s *TaskboardsService) Check(ctx context.Context, projectID, path string) (chuliapp.Validity, error) {
	root, err := s.docs.root(projectID)
	if err != nil {
		return chuliapp.Validity{}, err
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		return chuliapp.Validity{}, ctx.Err()
	}
	v := chuliapp.LocateValidator(chuliapp.DefaultProfiles(), exec.LookPath)
	return v.Check(ctx, root, path), nil
}

// GitHubService lists a project's open PRs and issues through the user's gh
// session. Bound name prefix: "main.GitHubService".
type GitHubService struct {
	docs *DocsService
}

// Open returns the open PRs and issues, or the reason they are missing.
// Wails runs each call on its own goroutine, so a slow gh never blocks the
// other views.
func (s *GitHubService) Open(ctx context.Context, projectID string) (chuliapp.GitHubView, error) {
	root, err := s.docs.root(projectID)
	if err != nil {
		return chuliapp.GitHubView{}, err
	}
	return chuliapp.GitHub{}.Open(ctx, root), nil
}

// TraceService shows how a project's epics, stories, requirements, tasks and
// PRs connect (v3.1). Both calls only read. Bound name prefix:
// "main.TraceService".
type TraceService struct {
	docs *DocsService
}

// Graph links documents and boards and gives each task its evidence state,
// checked with the installed profile's taskboard.py. The validator is located
// on every call, like TaskboardsService.Check.
func (s *TraceService) Graph(ctx context.Context, projectID string) (chuliapp.TraceGraph, error) {
	root, err := s.docs.root(projectID)
	if err != nil {
		return chuliapp.TraceGraph{}, err
	}
	v := chuliapp.LocateValidator(chuliapp.DefaultProfiles(), exec.LookPath)
	return chuliapp.BuildTrace(ctx, root, &v)
}

// PullRequests reads the project's PRs through gh and links them by their
// traceability section. It is separate from Graph so a slow gh never delays
// the tree.
func (s *TraceService) PullRequests(ctx context.Context, projectID string) (chuliapp.TracePRs, error) {
	root, err := s.docs.root(projectID)
	if err != nil {
		return chuliapp.TracePRs{}, err
	}
	return chuliapp.TracePullRequests(ctx, root, chuliapp.GitHub{})
}

// EnvironmentsService shows where each change stands across the project's
// stages, or the project's level when it has no environments file (v3.1
// Corte 2). Both calls only read. Bound name prefix:
// "main.EnvironmentsService".
type EnvironmentsService struct {
	docs *DocsService
}

// Pipeline places the project's PRs in the stages of its environments file,
// with their gates toward the next stage and the file's differences with
// GitHub. The validator is located on every call, like TraceService.Graph.
func (s *EnvironmentsService) Pipeline(ctx context.Context, projectID string) (chuliapp.EnvironmentsView, error) {
	root, err := s.docs.root(projectID)
	if err != nil {
		return chuliapp.EnvironmentsView{}, err
	}
	v := chuliapp.LocateValidator(chuliapp.DefaultProfiles(), exec.LookPath)
	return chuliapp.BuildEnvironmentsView(ctx, root, chuliapp.GitHub{}, &v)
}

// Levels places the project on the guided levels and proposes the next
// step. Proposals are text to copy; nothing is applied.
func (s *EnvironmentsService) Levels(ctx context.Context, projectID string) (chuliapp.ProjectLevels, error) {
	root, err := s.docs.root(projectID)
	if err != nil {
		return chuliapp.ProjectLevels{}, err
	}
	return chuliapp.BuildLevels(ctx, root, chuliapp.GitHub{}), nil
}

// ArchitectureService shows a project's ADRs and diagrams (v3.4). Both calls
// only read. Bound name prefix: "main.ArchitectureService".
type ArchitectureService struct {
	docs *DocsService
}

// Index lists the project's ADRs with their supersedes chain, its diagrams,
// what does not follow the convention and the frontmatter proposed for
// unclassified documents. Proposals are text to copy; nothing is applied.
func (s *ArchitectureService) Index(ctx context.Context, projectID string) (chuliapp.Architecture, error) {
	if err := ctx.Err(); err != nil {
		return chuliapp.Architecture{}, err
	}
	if s.docs == nil {
		return chuliapp.Architecture{}, fmt.Errorf("el servicio de arquitectura no está disponible")
	}
	root, err := s.docs.root(projectID)
	if err != nil {
		return chuliapp.Architecture{}, err
	}
	return chuliapp.BuildArchitecture(ctx, root)
}

// ReadDiagram returns a .mmd file of the project as text, or an image as a
// data: URL. The path must stay inside the project.
func (s *ArchitectureService) ReadDiagram(projectID, path string) (chuliapp.DiagramAsset, error) {
	if s.docs == nil {
		return chuliapp.DiagramAsset{}, fmt.Errorf("el servicio de arquitectura no está disponible")
	}
	root, err := s.docs.root(projectID)
	if err != nil {
		return chuliapp.DiagramAsset{}, err
	}
	return chuliapp.ReadDiagramAsset(root, path)
}

// ProfileService manages the Chuli profile of each client with the same
// Manager functions and steps as the CLI. Bound name prefix:
// "main.ProfileService".
type ProfileService struct {
	profiles *chuliapp.Profiles
	updates  *chuliapp.Updates
}

// ProfileProgressEvent is emitted at each stage of a running Apply.
const ProfileProgressEvent = "profile:progress"

// NewProfileService wires the progress of Apply to the frontend.
func NewProfileService() *ProfileService {
	profiles := chuliapp.NewProfiles()
	profiles.OnProgress = func(p chuliapp.ProfileProgress) { defaultEmitEvent(ProfileProgressEvent, p) }
	return &ProfileService{profiles: profiles, updates: chuliapp.NewUpdates(version, profiles.Clients)}
}

// Clients lists every client with its profile folder and installed version.
func (s *ProfileService) Clients() []chuliapp.ProfileClient { return s.profiles.Clients() }

// Doctor runs the read-only verifier.
func (s *ProfileService) Doctor(ctx context.Context, client string) chuliapp.DoctorReport {
	return s.profiles.Doctor(ctx, client)
}

// Prepare returns the plan for install, update or rollback without changing
// the profile.
func (s *ProfileService) Prepare(ctx context.Context, req chuliapp.ProfileRequest) (chuliapp.ProfilePlan, error) {
	return s.profiles.Prepare(ctx, req)
}

// Apply runs a prepared plan. The UI calls it only after the person
// confirms that plan.
func (s *ProfileService) Apply(ctx context.Context, token string) (string, error) {
	return s.profiles.Apply(ctx, token)
}

// Roles lists the roles a team assigns a model to.
func (s *ProfileService) Roles() []manager.RoleSpec { return s.profiles.Roles() }

// Models lists the models a client accepts and where the list came from.
func (s *ProfileService) Models(ctx context.Context, client string) (chuliapp.ModelCatalog, error) {
	return s.profiles.Models(ctx, client)
}

// Preflight checks the installer's requirements.
func (s *ProfileService) Preflight(ctx context.Context) chuliapp.ProfilePreflight {
	return s.profiles.Preflight(ctx)
}

// Saved lists the person's named teams for a client.
func (s *ProfileService) Saved(client string) ([]chuliapp.SavedTeam, error) {
	return s.profiles.Saved(client)
}

// SaveTeam stores a named team in the user's Chuli configuration.
func (s *ProfileService) SaveTeam(client, name string, roles map[string]manager.RoleModel, replace bool) error {
	return s.profiles.SaveTeam(client, name, roles, replace)
}

// DeleteTeam removes a named team the person confirmed.
func (s *ProfileService) DeleteTeam(client, name string) error {
	return s.profiles.DeleteTeam(client, name)
}

// Discard drops a plan the person cancelled.
func (s *ProfileService) Discard(token string) { s.profiles.Discard(token) }

// Tools lists the client's MCP connections and skills, without their secrets.
func (s *ProfileService) Tools(ctx context.Context, client string) (chuliapp.ToolsView, error) {
	return s.profiles.Tools(ctx, client)
}

// PrepareConnection plans adding or removing a connection of the catalog.
func (s *ProfileService) PrepareConnection(ctx context.Context, client, id, action string) (chuliapp.ToolPlan, error) {
	return s.profiles.PrepareConnection(ctx, client, id, action)
}

// PickSkill asks for a skill folder and plans adding it. The plan has no
// token when the person cancels.
func (s *ProfileService) PickSkill(ctx context.Context, client string) (chuliapp.ToolPlan, error) {
	folder, err := application.Get().Dialog.OpenFile().
		SetTitle("Elegí la carpeta de la skill").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
	if err != nil || folder == "" {
		return chuliapp.ToolPlan{}, err
	}
	return s.profiles.PrepareSkill(ctx, client, folder)
}

// ApplyTool runs a plan of PrepareConnection or PickSkill.
func (s *ProfileService) ApplyTool(ctx context.Context, token string) (string, error) {
	return s.profiles.ApplyTool(ctx, token)
}

// Updates compares the installed versions with the last published one. It
// only reads; force skips the remembered answer.
func (s *ProfileService) Updates(ctx context.Context, force bool) (chuliapp.UpdateNotice, error) {
	return s.updates.Check(ctx, force)
}

// ServiceShutdown removes the packages of plans left unconfirmed.
func (s *ProfileService) ServiceShutdown() error {
	s.profiles.Close()
	return nil
}

const (
	// SessionOutputEvent is emitted with coalesced UTF-8 output chunks for a session.
	SessionOutputEvent = "sessions:output"
	// SessionExitEvent is emitted when a session PTY process exits.
	SessionExitEvent = "sessions:exit"
	// SessionLiveEvent is emitted when live Plan, worktree files, or pending decisions change.
	SessionLiveEvent = "sessions:live"
	// SessionCloseRequestedEvent is emitted when closing the window is intercepted because sessions are still running.
	SessionCloseRequestedEvent = "sessions:close-requested"

	sessionCoalesceWindow = 16 * time.Millisecond
	sessionCoalesceBytes  = 16 * 1024
)

// SessionOutput is the payload of SessionOutputEvent.
type SessionOutput struct {
	SessionID string `json:"sessionID"`
	Data      string `json:"data"`
}

// SessionExit is the payload of SessionExitEvent.
type SessionExit struct {
	SessionID string `json:"sessionID"`
	ExitCode  int    `json:"exitCode"`
	Error     string `json:"error,omitempty"`
}

// SessionCloseRequested is the payload of SessionCloseRequestedEvent.
type SessionCloseRequested struct {
	RunningCount int `json:"runningCount"`
}

type pendingSessionOutput struct {
	buf   strings.Builder
	timer *time.Timer
}

// SessionsService manages isolated agent sessions, PTY streaming, and explicit
// worktree cleanup inside <UserCacheDir>/chuli-app/worktrees/ and sessions.json
// without mutating main project checkouts (v3.2 REQ-003..REQ-007).
// Bound name prefix: "main.SessionsService".
type SessionsService struct {
	manager *chuliapp.SessionManager
	live    *chuliapp.LiveMonitor
	emit    func(event string, payload any)
	quit    func()

	closeMu        sync.Mutex
	closeConfirmed bool

	emitMu       sync.Mutex
	outMu        sync.Mutex
	shuttingDown bool
	pending      map[string]*pendingSessionOutput
}

// NewSessionsService builds SessionsService backed by default user config and cache paths.
func NewSessionsService(store *chuliapp.ProjectStore) (*SessionsService, error) {
	return newSessionsServiceWithConfig(chuliapp.SessionManagerConfig{Projects: store}, nil, nil)
}

func newSessionsServiceWithConfig(cfg chuliapp.SessionManagerConfig, emit func(string, any), quit func()) (*SessionsService, error) {
	return newSessionsServiceWithLiveConfig(cfg, chuliapp.LiveMonitorConfig{}, emit, quit)
}

func newSessionsServiceWithLiveConfig(cfg chuliapp.SessionManagerConfig, liveCfg chuliapp.LiveMonitorConfig, emit func(string, any), quit func()) (*SessionsService, error) {
	if emit == nil {
		emit = defaultEmitEvent
	}
	if quit == nil {
		quit = defaultQuitApp
	}
	svc := &SessionsService{
		emit:    emit,
		quit:    quit,
		pending: make(map[string]*pendingSessionOutput),
	}
	userCallbacks := cfg.Callbacks
	cfg.Callbacks = chuliapp.SessionCallbacks{
		OnOutput: func(sessionID, data string) {
			if userCallbacks.OnOutput != nil {
				userCallbacks.OnOutput(sessionID, data)
			}
			svc.enqueueOutput(sessionID, data)
			if svc.live != nil {
				svc.live.NotifyOutput(sessionID, data)
			}
		},
		OnExit: func(sessionID string, code int, err error) {
			svc.emitExit(sessionID, code, err)
			if svc.live != nil {
				svc.live.NotifyExit(sessionID)
			}
			if userCallbacks.OnExit != nil {
				userCallbacks.OnExit(sessionID, code, err)
			}
		},
	}
	mgr, err := chuliapp.NewSessionManager(cfg)
	if err != nil {
		return nil, err
	}
	svc.manager = mgr

	userOnLive := liveCfg.OnUpdate
	liveCfg.Manager = mgr
	liveCfg.OnUpdate = func(payload chuliapp.LiveEventPayload) {
		if userOnLive != nil {
			userOnLive(payload)
		}
		svc.emitLive(payload)
	}
	mon, err := chuliapp.NewLiveMonitor(liveCfg)
	if err != nil {
		_ = mgr.CloseAll(time.Second)
		return nil, err
	}
	svc.live = mon
	return svc, nil
}

func defaultEmitEvent(name string, payload any) {
	if a := application.Get(); a != nil && a.Event != nil {
		a.Event.Emit(name, payload)
	}
}

func defaultQuitApp() {
	if a := application.Get(); a != nil {
		a.Quit()
	}
}

// Clients lists available agent CLIs and the system interactive shell.
func (s *SessionsService) Clients() []chuliapp.AgentClient {
	return s.manager.DiscoverClients()
}

// List returns sessions for projectID (or all projects when empty) with live worktree status.
func (s *SessionsService) List(ctx context.Context, projectID string) ([]chuliapp.SessionView, error) {
	return s.manager.List(ctx, projectID)
}

// Create provisions an isolated worktree under UserCacheDir and launches the session PTY.
func (s *SessionsService) Create(ctx context.Context, req chuliapp.CreateSessionRequest) (chuliapp.SessionView, error) {
	view, err := s.manager.Create(ctx, req)
	if err == nil && s.live != nil {
		s.live.NotifyStarted(view.ID)
	}
	return view, err
}

// Open starts a fresh PTY process for a stopped session inside its existing worktree.
func (s *SessionsService) Open(ctx context.Context, sessionID string, cols, rows int) (chuliapp.SessionView, error) {
	view, err := s.manager.Open(ctx, sessionID, cols, rows)
	if err == nil && s.live != nil {
		s.live.NotifyStarted(view.ID)
	}
	return view, err
}

// Write forwards user terminal input to a running session PTY.
func (s *SessionsService) Write(sessionID, data string) error {
	if err := s.manager.Write(sessionID, []byte(data)); err != nil {
		return err
	}
	if s.live != nil {
		s.live.NotifyWrite(sessionID)
	}
	return nil
}

// Resize updates PTY dimensions for a running session.
func (s *SessionsService) Resize(sessionID string, cols, rows int) error {
	return s.manager.Resize(sessionID, cols, rows)
}

// History returns the bounded recent UTF-8 output buffer for sessionID.
func (s *SessionsService) History(sessionID string) string {
	return s.manager.History(sessionID)
}

// Stop terminates a running session cleanly and waits for its output loop to exit.
func (s *SessionsService) Stop(sessionID string) error {
	err := s.manager.Stop(sessionID, 3*time.Second)
	if err == nil && s.live != nil {
		s.live.NotifyExit(sessionID)
	}
	return err
}

// RemoveSummary inspects uncommitted changes and ahead commits before deletion confirmation.
func (s *SessionsService) RemoveSummary(ctx context.Context, sessionID string) (chuliapp.SessionRemoveSummary, error) {
	return s.manager.RemoveSummary(ctx, sessionID)
}

// Remove deletes a session worktree under UserCacheDir and removes its sessions.json entry.
func (s *SessionsService) Remove(ctx context.Context, sessionID string, opts chuliapp.RemoveSessionOptions) error {
	if err := s.manager.Remove(ctx, sessionID, opts); err != nil {
		return err
	}
	if s.live != nil {
		s.live.NotifyRemoved(sessionID)
	}
	return nil
}

// RunningCount returns the number of active PTY sessions across all projects.
func (s *SessionsService) RunningCount() int {
	return s.manager.RunningCount()
}

// LiveSnapshot reads the current Plan, changed worktree files, and pending decision for sessionID.
func (s *SessionsService) LiveSnapshot(ctx context.Context, sessionID string) (chuliapp.LiveSnapshot, error) {
	if ctx != nil && ctx.Err() != nil {
		return chuliapp.LiveSnapshot{}, ctx.Err()
	}
	if s.live == nil {
		return chuliapp.LiveSnapshot{}, fmt.Errorf("monitor en vivo no inicializado")
	}
	return s.live.LiveSnapshot(ctx, sessionID)
}

// WorktreeFileDiff reads a bounded read-only diff (max 64 KiB) for a validated path inside sessionID's worktree.
func (s *SessionsService) WorktreeFileDiff(ctx context.Context, sessionID, relPath string) (chuliapp.WorktreeFileDiff, error) {
	if ctx != nil && ctx.Err() != nil {
		return chuliapp.WorktreeFileDiff{}, ctx.Err()
	}
	if s.live == nil {
		return chuliapp.WorktreeFileDiff{}, fmt.Errorf("monitor en vivo no inicializado")
	}
	return s.live.WorktreeFileDiff(ctx, sessionID, relPath)
}

// PendingDecisions lists all active sessions currently awaiting user confirmation or input.
func (s *SessionsService) PendingDecisions(ctx context.Context) []chuliapp.PendingDecision {
	if (ctx != nil && ctx.Err() != nil) || s.live == nil {
		return []chuliapp.PendingDecision{}
	}
	return s.live.PendingDecisions()
}

// ConfirmClose marks app shutdown as confirmed, stops active sessions, and quits the app.
func (s *SessionsService) ConfirmClose() error {
	s.closeMu.Lock()
	s.closeConfirmed = true
	s.closeMu.Unlock()

	err := s.shutdownSessions()
	if s.quit != nil {
		s.quit()
	}
	return err
}

// ServiceShutdown stops all running session processes cleanly when Wails shuts down.
func (s *SessionsService) ServiceShutdown() error {
	return s.shutdownSessions()
}

func (s *SessionsService) shutdownSessions() error {
	s.outMu.Lock()
	s.shuttingDown = true
	s.outMu.Unlock()

	if s.live != nil {
		s.live.Close()
	}
	err := s.manager.CloseAll(3 * time.Second)
	s.flushAllPending()
	return err
}

func (s *SessionsService) emitLive(payload chuliapp.LiveEventPayload) {
	s.emitMu.Lock()
	defer s.emitMu.Unlock()

	s.outMu.Lock()
	shutting := s.shuttingDown
	s.outMu.Unlock()
	if shutting || s.emit == nil {
		return
	}
	s.emit(SessionLiveEvent, payload)
}

func (s *SessionsService) shouldInterceptClose() bool {
	s.closeMu.Lock()
	confirmed := s.closeConfirmed
	s.closeMu.Unlock()
	return !confirmed && s.manager.HasRunning()
}

func (s *SessionsService) notifyCloseRequested() {
	if s.emit != nil {
		s.emit(SessionCloseRequestedEvent, SessionCloseRequested{RunningCount: s.manager.RunningCount()})
	}
}

func (s *SessionsService) enqueueOutput(sessionID, data string) {
	if data == "" {
		return
	}
	s.outMu.Lock()
	if s.shuttingDown {
		s.outMu.Unlock()
		return
	}
	entry, ok := s.pending[sessionID]
	if !ok {
		entry = &pendingSessionOutput{}
		s.pending[sessionID] = entry
	}
	entry.buf.WriteString(data)
	shouldFlushNow := entry.buf.Len() >= sessionCoalesceBytes
	if !shouldFlushNow && entry.timer == nil {
		entry.timer = time.AfterFunc(sessionCoalesceWindow, func() {
			s.flushOutput(sessionID)
		})
	}
	s.outMu.Unlock()

	if shouldFlushNow {
		s.flushOutput(sessionID)
	}
}

func (s *SessionsService) popPendingLocked(sessionID string) string {
	entry, ok := s.pending[sessionID]
	if !ok {
		return ""
	}
	if entry.timer != nil {
		entry.timer.Stop()
		entry.timer = nil
	}
	chunk := entry.buf.String()
	delete(s.pending, sessionID)
	return chunk
}

func (s *SessionsService) flushOutput(sessionID string) {
	s.emitMu.Lock()
	defer s.emitMu.Unlock()

	s.outMu.Lock()
	chunk := s.popPendingLocked(sessionID)
	s.outMu.Unlock()

	if chunk != "" && s.emit != nil {
		s.emit(SessionOutputEvent, SessionOutput{SessionID: sessionID, Data: chunk})
	}
}

func (s *SessionsService) emitExit(sessionID string, code int, exitErr error) {
	s.emitMu.Lock()
	defer s.emitMu.Unlock()

	s.outMu.Lock()
	chunk := s.popPendingLocked(sessionID)
	s.outMu.Unlock()

	if chunk != "" && s.emit != nil {
		s.emit(SessionOutputEvent, SessionOutput{SessionID: sessionID, Data: chunk})
	}
	if s.emit != nil {
		payload := SessionExit{SessionID: sessionID, ExitCode: code}
		if exitErr != nil {
			payload.Error = exitErr.Error()
		}
		s.emit(SessionExitEvent, payload)
	}
}

func (s *SessionsService) flushAllPending() {
	s.emitMu.Lock()
	defer s.emitMu.Unlock()

	s.outMu.Lock()
	chunks := make(map[string]string, len(s.pending))
	for id := range s.pending {
		if chunk := s.popPendingLocked(id); chunk != "" {
			chunks[id] = chunk
		}
	}
	s.outMu.Unlock()

	if s.emit == nil {
		return
	}
	for id, chunk := range chunks {
		s.emit(SessionOutputEvent, SessionOutput{SessionID: id, Data: chunk})
	}
}
