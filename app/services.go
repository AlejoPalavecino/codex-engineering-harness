package main

import (
	"context"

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
