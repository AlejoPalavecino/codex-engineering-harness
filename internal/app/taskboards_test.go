package app

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sampleBoard = `# Feature: Reservas

- **Spec:** docs/spec.md
- **Design:** docs/spec.md#diseno
- **Approval:** approved

Notas libres.

### TASK-001 — Reservar un turno
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Acceptance:** Se reserva un turno libre.
- **Evidence:** go test OK
- **Blocker:** none

### TASK-002 - Cancelar
- **State:** IN_PROGRESS
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Acceptance:** Se cancela una reserva propia.
- **Evidence:** none
- **Blocker:** none

### TASK-003 — Pagos
- **State:** CANCELLED
- **Depends on:** none
- **Owner:** chuli_worker
- **Acceptance:** Fuera de alcance.
- **Evidence:** none
- **Blocker:** none
`

func TestParseBoardReadsTasksAndCounts(t *testing.T) {
	b := ParseBoard("odd/tasks/reservas.md", strings.ReplaceAll(sampleBoard, "\n", "\r\n"))
	if b.Title != "Feature: Reservas" || b.Approval != "approved" || b.Path != "odd/tasks/reservas.md" {
		t.Fatalf("cabecera = %+v", b)
	}
	if len(b.Tasks) != 3 {
		t.Fatalf("tareas = %d, quiero 3", len(b.Tasks))
	}
	want := BoardTask{ID: "TASK-002", Title: "Cancelar", State: "IN_PROGRESS", DependsOn: "TASK-001", Owner: "chuli_worker", Acceptance: "Se cancela una reserva propia.", Evidence: "none", Blocker: "none"}
	if b.Tasks[1] != want {
		t.Fatalf("TASK-002 = %+v\nquiero %+v", b.Tasks[1], want)
	}
	// CANCELLED does not count as active.
	if b.Done != 1 || b.Active != 2 {
		t.Fatalf("conteo = %d/%d, quiero 1/2", b.Done, b.Active)
	}
}

func TestListBoardsOnlyReadsOddTasks(t *testing.T) {
	root := newGitRepo(t)
	writeFile(t, root, "odd/tasks/reservas.md", sampleBoard)
	writeFile(t, root, "odd/tasks/viejo/otro.md", sampleBoard)
	writeFile(t, root, "docs/reservas.md", sampleBoard)
	boards, err := ListBoards(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(boards) != 1 || boards[0].Path != "odd/tasks/reservas.md" || len(boards[0].Tasks) != 3 {
		t.Fatalf("tableros = %+v", boards)
	}
}

func TestClassifyCheck(t *testing.T) {
	cases := []struct {
		name   string
		exit   int
		out    string
		runErr error
		want   ValidityStatus
	}{
		{"válido", 0, "OK: 3 tareas válidas\n", nil, Valid},
		{"inválido", 2, "ERROR: TASK-001: DONE requiere Evidence\n", nil, Invalid},
		{"uso incorrecto", 2, "usage: taskboard.py\ntaskboard.py: error: argumentos\n", nil, Unchecked},
		{"traceback", 1, "Traceback (most recent call last):\nERROR: x\n", nil, Unchecked},
		{"stub de Windows", 9009, "Python was not found", nil, Unchecked},
		{"sin OK", 0, "algo raro\n", nil, Unchecked},
		{"no arrancó", -1, "", errors.New("exec: not found"), Unchecked},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := classifyCheck(c.exit, c.out, c.runErr)
			if v.Status != c.want {
				t.Fatalf("estado = %s, quiero %s (%+v)", v.Status, c.want, v)
			}
			if c.want == Invalid && !strings.Contains(v.Output, "ERROR: TASK-001") {
				t.Fatalf("falta la salida del validador: %+v", v)
			}
			if c.want == Unchecked && v.Cause == "" {
				t.Fatalf("no comprobado sin causa: %+v", v)
			}
		})
	}
}

func profileWithValidator(t *testing.T, name string) Profile {
	t.Helper()
	home := t.TempDir()
	writeFile(t, home, "harness/bin/taskboard.py", "print('OK')\n")
	return Profile{Name: name, Home: home}
}

func TestLocateValidatorWithoutPythonIsUnchecked(t *testing.T) {
	noPython := func(string) (string, error) { return "", exec.ErrNotFound }
	v := LocateValidator([]Profile{profileWithValidator(t, "Claude Code")}, noPython)
	if v.Problem == "" || !strings.Contains(v.Problem, "Python") {
		t.Fatalf("problema = %q", v.Problem)
	}
	got := v.Check(context.Background(), t.TempDir(), "odd/tasks/a.md")
	if got.Status != Unchecked || !strings.Contains(got.Cause, "Python") {
		t.Fatalf("sin Python = %+v", got)
	}
}

func TestLocateValidatorWithoutScriptIsUnchecked(t *testing.T) {
	python := func(name string) (string, error) { return `C:\python\` + name + ".exe", nil }
	v := LocateValidator([]Profile{{Name: "Codex", Home: t.TempDir()}, {Name: "Claude Code", Home: ""}}, python)
	if !strings.Contains(v.Problem, "taskboard.py") {
		t.Fatalf("problema = %q", v.Problem)
	}
	if got := v.Check(context.Background(), t.TempDir(), "odd/tasks/a.md"); got.Status != Unchecked {
		t.Fatalf("sin validador = %+v", got)
	}
}

func TestLocateValidatorUsesFirstProfileWithScript(t *testing.T) {
	python := func(name string) (string, error) {
		if name == "python" {
			return "", exec.ErrNotFound
		}
		return "/usr/bin/" + name, nil
	}
	claude := profileWithValidator(t, "Claude Code")
	v := LocateValidator([]Profile{{Name: "Codex", Home: t.TempDir()}, claude}, python)
	if v.Problem != "" || v.Profile != "Claude Code" {
		t.Fatalf("validador = %+v", v)
	}
	if v.Script != filepath.Join(claude.Home, "harness", "bin", "taskboard.py") || v.Command[0] != "/usr/bin/python3" {
		t.Fatalf("comando = %v %s", v.Command, v.Script)
	}
}

func TestCheckRejectsPathsOutsideBoards(t *testing.T) {
	v := Validator{Command: []string{"python"}, Script: "x.py", Profile: "Codex"}
	for _, rel := range []string{"../a.md", "docs/a.md", "odd/tasks/../../x.md", "-h", "odd/tasks/a.txt"} {
		if got := v.Check(context.Background(), t.TempDir(), rel); got.Status != Unchecked {
			t.Fatalf("%s = %+v", rel, got)
		}
	}
}

// realPython returns a usable Python command or skips the test.
func realPython(t *testing.T) []string {
	t.Helper()
	for _, c := range [][]string{{"python"}, {"python3"}, {"py", "-3"}} {
		p, err := exec.LookPath(c[0])
		if err != nil {
			continue
		}
		cmd := append([]string{p}, c[1:]...)
		if exec.Command(cmd[0], append(cmd[1:], "-c", "pass")...).Run() == nil {
			return cmd
		}
	}
	t.Skip("Python no está disponible")
	return nil
}

func TestCheckRunsTheProfileValidator(t *testing.T) {
	python := realPython(t)
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "taskboard.py"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	planned := strings.NewReplacer("- **State:** DONE", "- **State:** PLANNED", "- **State:** IN_PROGRESS", "- **State:** PLANNED").Replace(sampleBoard)
	writeFile(t, root, "odd/tasks/bien.md", planned)
	writeFile(t, root, "odd/tasks/mal.md", strings.ReplaceAll(planned, "- **Owner:** chuli_worker\n- **Acceptance:** Se reserva", "- **Acceptance:** Se reserva"))
	v := Validator{Command: python, Script: script, Profile: "repo"}

	ok := v.Check(context.Background(), root, "odd/tasks/bien.md")
	if ok.Status != Valid || ok.Profile != "repo" {
		t.Fatalf("bien.md = %+v", ok)
	}
	bad := v.Check(context.Background(), root, "odd/tasks/mal.md")
	if bad.Status != Invalid || !strings.Contains(bad.Output, "ERROR") {
		t.Fatalf("mal.md = %+v", bad)
	}
}

func TestCheckTimesOutAsUnchecked(t *testing.T) {
	python := realPython(t)
	home := t.TempDir()
	writeFile(t, home, "slow.py", "import time\ntime.sleep(10)\n")
	root := t.TempDir()
	writeFile(t, root, "odd/tasks/a.md", sampleBoard)
	v := Validator{Command: python, Script: filepath.Join(home, "slow.py"), Profile: "x", Timeout: 300 * time.Millisecond}
	start := time.Now()
	got := v.Check(context.Background(), root, "odd/tasks/a.md")
	if got.Status != Unchecked || !strings.Contains(got.Cause, "tardó") {
		t.Fatalf("lento = %+v", got)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("no respetó el límite: %s", time.Since(start))
	}
}

func TestDefaultProfilesFollowCatalog(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	for _, p := range DefaultProfiles() {
		if p.Name == "" {
			t.Fatalf("perfil sin nombre: %+v", p)
		}
		if strings.Contains(p.Name, "Claude") && p.Home != home {
			t.Fatalf("Claude Code no respeta CLAUDE_CONFIG_DIR: %+v", p)
		}
	}
	if _, err := os.Stat(home); err != nil {
		t.Fatal(err)
	}
}
