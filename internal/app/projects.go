// Package app contains the UI-independent backend services of Chuli App.
//
// Services here never write inside a registered project folder; they only
// read from it. The project registry is local app configuration, not a
// source of truth for the project itself.
package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// ErrNotGitRepository is returned when a folder is not a Git working tree.
var ErrNotGitRepository = errors.New("no es un repositorio Git")

// ErrProjectNotFound is returned when an ID is not registered.
var ErrProjectNotFound = errors.New("el proyecto no está registrado")

// Project is a registered local repository.
type Project struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	Available bool   `json:"available"`
}

type storedProject struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

type storeFile struct {
	Version  int             `json:"version"`
	Projects []storedProject `json:"projects"`
}

// ProjectStore persists the list of projects in a JSON file.
type ProjectStore struct {
	path string
	mu   sync.Mutex
}

// StorePathEnv overrides the registry location (useful for tests and for
// running a disposable instance).
const StorePathEnv = "CHULI_APP_PROJECTS"

// DefaultStorePath returns $CHULI_APP_PROJECTS when set, otherwise
// <UserConfigDir>/chuli-app/projects.json.
func DefaultStorePath() (string, error) {
	if override := strings.TrimSpace(os.Getenv(StorePathEnv)); override != "" {
		return filepath.Clean(override), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("no se pudo ubicar la configuración del usuario: %w", err)
	}
	return filepath.Join(dir, "chuli-app", "projects.json"), nil
}

// NewProjectStore returns a store backed by the given file. The file is
// created on the first write.
func NewProjectStore(path string) *ProjectStore {
	return &ProjectStore{path: path}
}

// List returns the registered projects sorted by name, marking those whose
// folder no longer exists as unavailable.
func (s *ProjectStore) List() ([]Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	stored, err := s.load()
	if err != nil {
		return nil, err
	}
	out := make([]Project, 0, len(stored))
	for _, p := range stored {
		out = append(out, Project{ID: p.ID, Name: p.Name, Path: p.Path, Available: isDir(p.Path)})
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

// Get returns one registered project.
func (s *ProjectStore) Get(id string) (Project, error) {
	projects, err := s.List()
	if err != nil {
		return Project{}, err
	}
	for _, p := range projects {
		if p.ID == id {
			return p, nil
		}
	}
	return Project{}, ErrProjectNotFound
}

// Add registers a Git repository. Adding an already registered path returns
// the existing project without duplicating it.
func (s *ProjectStore) Add(ctx context.Context, dir string) (Project, error) {
	clean, err := normalizePath(dir)
	if err != nil {
		return Project{}, err
	}
	if !isDir(clean) {
		return Project{}, fmt.Errorf("%s: la carpeta no existe", clean)
	}
	if !isGitRepository(ctx, clean) {
		return Project{}, fmt.Errorf("%s: %w", clean, ErrNotGitRepository)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	stored, err := s.load()
	if err != nil {
		return Project{}, err
	}
	id := projectID(clean)
	for _, p := range stored {
		if p.ID == id {
			return Project{ID: p.ID, Name: p.Name, Path: p.Path, Available: true}, nil
		}
	}
	p := storedProject{ID: id, Name: filepath.Base(clean), Path: clean}
	stored = append(stored, p)
	if err := s.save(stored); err != nil {
		return Project{}, err
	}
	return Project{ID: p.ID, Name: p.Name, Path: p.Path, Available: true}, nil
}

// Remove unregisters a project. It never touches the project folder.
func (s *ProjectStore) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	stored, err := s.load()
	if err != nil {
		return err
	}
	kept := stored[:0]
	found := false
	for _, p := range stored {
		if p.ID == id {
			found = true
			continue
		}
		kept = append(kept, p)
	}
	if !found {
		return ErrProjectNotFound
	}
	return s.save(kept)
}

func (s *ProjectStore) load() ([]storedProject, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer la lista de proyectos: %w", err)
	}
	var f storeFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("la lista de proyectos está dañada (%s): %w", s.path, err)
	}
	return f.Projects, nil
}

func (s *ProjectStore) save(projects []storedProject) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("no se pudo crear la carpeta de configuración: %w", err)
	}
	if projects == nil {
		projects = []storedProject{}
	}
	data, err := json.MarshalIndent(storeFile{Version: 1, Projects: projects}, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), "projects-*.json")
	if err != nil {
		return fmt.Errorf("no se pudo guardar la lista de proyectos: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("no se pudo guardar la lista de proyectos: %w", err)
	}
	return nil
}

func normalizePath(dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", errors.New("la ruta está vacía")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("ruta inválida: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	return filepath.Clean(abs), nil
}

func projectID(cleanPath string) string {
	key := cleanPath
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		key = strings.ToLower(key)
	}
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:8])
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isGitRepository(ctx context.Context, dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		return true
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--is-inside-work-tree")
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "true"
}
