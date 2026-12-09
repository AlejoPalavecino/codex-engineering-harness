package main

import (
	"context"
	"fmt"
	"net/url"
	"os/exec"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	chuliapp "github.com/AlejoPalavecino/codex-engineering-harness/v2/internal/app"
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

// ProfileService manages the Chuli profile of each client with the same
// Manager functions and steps as the CLI. Bound name prefix:
// "main.ProfileService".
type ProfileService struct {
	profiles *chuliapp.Profiles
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

// Discard drops a plan the person cancelled.
func (s *ProfileService) Discard(token string) { s.profiles.Discard(token) }

// ServiceShutdown removes the packages of plans left unconfirmed.
func (s *ProfileService) ServiceShutdown() error {
	s.profiles.Close()
	return nil
}
