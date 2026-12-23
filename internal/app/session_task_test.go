package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func taskSessionManager(t *testing.T) (*SessionManager, Project, string) {
	t.Helper()
	dir := t.TempDir()
	projects := NewProjectStore(filepath.Join(dir, "projects.json"))
	proj, err := projects.Add(context.Background(), initWorktreeTestRepo(t))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "sessions.json")
	m, err := NewSessionManager(SessionManagerConfig{
		Projects:      projects,
		Sessions:      NewSessionStore(path),
		WorktreesRoot: filepath.Join(dir, "worktrees"),
		Discovery:     newTestDiscovery(t),
		StartPTY:      func(o PTYOptions) (PTYProcess, error) { return newFakePTY(o), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if views, err := m.List(context.Background(), ""); err == nil {
			for _, v := range views {
				_ = m.Stop(v.ID, 0)
			}
		}
	})
	return m, proj, path
}

func TestSessionRemembersItsTask(t *testing.T) {
	m, proj, path := taskSessionManager(t)
	v, err := m.Create(context.Background(), CreateSessionRequest{ProjectID: proj.ID, Title: "TASK-001 Reservar", Client: ClientCodex, BoardPath: "odd/tasks/turnos.md", TaskID: "TASK-001"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := NewSessionStore(path).Get(v.ID)
	if err != nil || got.BoardPath != "odd/tasks/turnos.md" || got.TaskID != "TASK-001" {
		t.Fatalf("no se guardó la tarea: %+v, %v", got, err)
	}
}

func TestATaskMayHaveSeveralSessions(t *testing.T) {
	m, proj, _ := taskSessionManager(t)
	long := "TASK-001 " + strings.Repeat("reserva ", 12)
	seen := map[string]bool{}
	for range 3 {
		v, err := m.Create(context.Background(), CreateSessionRequest{ProjectID: proj.ID, Title: long, Client: ClientCodex, BoardPath: "odd/tasks/a.md", TaskID: "TASK-001"})
		if err != nil {
			t.Fatal(err)
		}
		seen[v.Branch] = true
	}
	if len(seen) != 3 {
		t.Fatalf("ramas repetidas: %v", seen)
	}
}

func TestSessionRejectsAnIncompleteOrForeignTask(t *testing.T) {
	m, proj, path := taskSessionManager(t)
	for _, c := range [][2]string{{"odd/tasks/a.md", ""}, {"", "TASK-001"}, {"../a.md", "TASK-001"}, {"odd/tasks/x/a.md", "TASK-001"}, {"odd/tasks/a.md", "TASK-001\r"}, {"odd/tasks/a.md", "TASK-001; rm"}} {
		if _, err := m.Create(context.Background(), CreateSessionRequest{ProjectID: proj.ID, Title: "x", Client: ClientCodex, BoardPath: c[0], TaskID: c[1]}); err == nil {
			t.Errorf("se aceptó %q", c)
		}
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("un pedido rechazado no debe guardar nada: %v", err)
	}
}

func TestSessionsSavedByEarlierVersionsStillOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions.json")
	old := `{"version":1,"sessions":[{"id":"s1","projectID":"p","title":"Vieja","client":"codex","branch":"b","baseRef":"main","worktreePath":"w","createdAt":"2026-12-01T10:00:00Z","lastActiveAt":"2026-12-01T10:00:00Z"}]}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := NewSessionStore(path).Get("s1")
	if err != nil || got.Title != "Vieja" || got.TaskID != "" {
		t.Fatalf("%+v, %v", got, err)
	}
}

func TestProjectUserReadsGitName(t *testing.T) {
	repo := initWorktreeTestRepo(t)
	gitIn(t, repo, "config", "user.name", "Ana Pérez")
	if got, err := ProjectUser(context.Background(), repo); err != nil || got != "Ana Pérez" {
		t.Fatalf("%q, %v", got, err)
	}
	gitIn(t, repo, "config", "--unset-all", "user.name")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "none"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	if got, err := ProjectUser(context.Background(), repo); err != nil || got != "" {
		t.Fatalf("sin nombre: %q, %v", got, err)
	}
}
