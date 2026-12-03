package main

import (
	"context"
	"fmt"
	"net/url"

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

// OpenExternal opens an http(s) link in the system browser. It is only
// called after an explicit click in the UI.
func (s *DocsService) OpenExternal(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("solo se abren enlaces http o https")
	}
	return application.Get().Browser.OpenURL(u.String())
}
