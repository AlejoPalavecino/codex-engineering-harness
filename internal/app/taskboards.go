package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/manager"
)

// boardsDir holds a project's TTP boards (odd/tasks/*.md).
const boardsDir = "odd/tasks/"

const (
	// checkTimeout bounds one run of the validator.
	checkTimeout = 20 * time.Second
	// maxCheckOutput bounds how much validator output is kept.
	maxCheckOutput = 64 << 10
)

// BoardTask is one task of a TTP board, as written in the board.
type BoardTask struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	State      string `json:"state"`
	DependsOn  string `json:"dependsOn"`
	Owner      string `json:"owner"`
	Acceptance string `json:"acceptance"`
	Evidence   string `json:"evidence"`
	Blocker    string `json:"blocker"`
	// Requirements are the board-local REQ IDs the task lists (v3.1 REQ-002).
	Requirements []string `json:"requirements,omitempty"`
	Verification string   `json:"verification,omitempty"`
}

// BoardRequirement is a REQ-### defined by a board with Trace mode.
type BoardRequirement struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Board is a TTP board parsed for display. Parsing never decides validity:
// that comes only from the profile's taskboard.py (decision T4).
type Board struct {
	Path     string `json:"path"`
	Title    string `json:"title"`
	Approval string `json:"approval"`
	// TraceMode and Requirements are set only for boards with Trace mode.
	TraceMode    string             `json:"traceMode,omitempty"`
	EvidenceMode string             `json:"evidenceMode,omitempty"`
	Requirements []BoardRequirement `json:"requirements,omitempty"`
	Tasks        []BoardTask        `json:"tasks"`
	// Done counts DONE tasks; Active counts every task except CANCELLED.
	Done   int    `json:"done"`
	Active int    `json:"active"`
	Error  string `json:"error,omitempty"`
}

var (
	boardTitle  = regexp.MustCompile(`(?m)^# +(.+?)\s*$`)
	boardHeader = regexp.MustCompile(`(?m)^### ([A-Z][A-Z0-9]*-\d{3,}) [—-] (.+?)\s*$`)
	boardTaskID = regexp.MustCompile(`^[A-Z][A-Z0-9]*-\d{3,}$`)
	boardMeta   = regexp.MustCompile(`(?m)^- \*\*Approval:\*\* (.*?)\s*$`)
	boardField  = regexp.MustCompile(`(?m)^- \*\*(State|Depends on|Owner|Acceptance|Evidence|Blocker|Requirements|Verification):\*\* (.*?)\s*$`)
	boardMode   = regexp.MustCompile(`(?m)^- \*\*Evidence mode:\*\* (.*?)\s*$`)
	boardTrace  = regexp.MustCompile(`(?m)^- \*\*Trace mode:\*\* (.*?)\s*$`)
	boardReq    = regexp.MustCompile(`(?m)^- \*\*(REQ-\d{3,}):\*\*[ 	]*(.*?)\s*$`)
)

// ParseBoard reads the title, approval and tasks of a board. It mirrors the
// layout taskboard.py expects but is only used for display.
func ParseBoard(path, text string) Board {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	b := Board{Path: path, Tasks: []BoardTask{}}
	headers := boardHeader.FindAllStringSubmatchIndex(text, -1)
	head := text
	if len(headers) > 0 {
		head = text[:headers[0][0]]
	}
	if m := boardTitle.FindStringSubmatch(head); m != nil {
		b.Title = m[1]
	}
	if m := boardMeta.FindStringSubmatch(head); m != nil {
		b.Approval = m[1]
	}
	if m := boardMode.FindStringSubmatch(head); m != nil {
		b.EvidenceMode = m[1]
	}
	if m := boardTrace.FindStringSubmatch(head); m != nil {
		b.TraceMode = m[1]
		for _, r := range boardReq.FindAllStringSubmatch(head, -1) {
			b.Requirements = append(b.Requirements, BoardRequirement{ID: r[1], Text: r[2]})
		}
	}
	for i, h := range headers {
		end := len(text)
		if i+1 < len(headers) {
			end = headers[i+1][0]
		}
		task := BoardTask{ID: text[h[2]:h[3]], Title: text[h[4]:h[5]]}
		for _, f := range boardField.FindAllStringSubmatch(text[h[1]:end], -1) {
			switch f[1] {
			case "State":
				task.State = f[2]
			case "Depends on":
				task.DependsOn = f[2]
			case "Owner":
				task.Owner = f[2]
			case "Acceptance":
				task.Acceptance = f[2]
			case "Evidence":
				task.Evidence = f[2]
			case "Blocker":
				task.Blocker = f[2]
			case "Verification":
				task.Verification = f[2]
			case "Requirements":
				for _, id := range strings.Split(f[2], ",") {
					if id = strings.TrimSpace(id); id != "" && id != "none" {
						task.Requirements = append(task.Requirements, id)
					}
				}
			}
		}
		if task.State != "CANCELLED" {
			b.Active++
		}
		if task.State == "DONE" {
			b.Done++
		}
		b.Tasks = append(b.Tasks, task)
	}
	return b
}

// ProjectUser is the name Git signs with in root, "" when none is set. Boards
// write people in Owner, so it tells which tasks are the user's.
func ProjectUser(ctx context.Context, root string) (string, error) {
	out, err := gitOutput(ctx, root, "", "config", "user.name")
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return "", nil
	}
	return strings.TrimSpace(out), err
}

func isBoardPath(rel string) bool {
	name, ok := strings.CutPrefix(rel, boardsDir)
	return ok && name != "" && !strings.ContainsAny(name, `/\`) && isMarkdown(name)
}

// ListBoards returns the project's boards (odd/tasks/*.md, not subfolders)
// among the documents ListDocs exposes. A board that cannot be read is
// returned with Error set.
func ListBoards(ctx context.Context, root string) ([]Board, error) {
	docs, err := ListDocs(ctx, root)
	if err != nil {
		return nil, err
	}
	boards := []Board{}
	for _, d := range docs {
		if !isBoardPath(d.Path) {
			continue
		}
		doc, err := ReadDoc(root, d.Path)
		if err != nil {
			boards = append(boards, Board{Path: d.Path, Tasks: []BoardTask{}, Error: err.Error()})
			continue
		}
		boards = append(boards, ParseBoard(d.Path, doc.Body))
	}
	return boards, nil
}

// ValidityStatus is the outcome of checking a board.
type ValidityStatus string

const (
	Valid     ValidityStatus = "valid"
	Invalid   ValidityStatus = "invalid"
	Unchecked ValidityStatus = "unchecked"
)

// Validity reports whether taskboard.py accepted a board. Valid is only set
// when the validator ran and said so; anything else is Invalid (with its
// output) or Unchecked (with the cause).
type Validity struct {
	Status  ValidityStatus `json:"status"`
	Output  string         `json:"output"`
	Cause   string         `json:"cause"`
	Profile string         `json:"profile"`
}

// Profile is an installed Chuli profile that may hold the validator.
type Profile struct {
	Name string
	Home string
}

// DefaultProfiles lists the supported clients' profile folders, in catalog
// order, honouring each client's home environment variable.
func DefaultProfiles() []Profile {
	var out []Profile
	for _, c := range manager.Clients() {
		home, err := manager.ResolveClientHome(c.ID)
		if err != nil {
			continue
		}
		out = append(out, Profile{Name: c.Name, Home: home})
	}
	return out
}

// Validator runs a profile's taskboard.py. When Problem is set it could not
// be located and every check is Unchecked.
type Validator struct {
	Command []string // Python executable and its leading arguments
	Script  string
	Profile string
	Problem string
	Timeout time.Duration
}

// LocateValidator picks the first profile holding harness/bin/taskboard.py
// and a Python interpreter found through lookPath (exec.LookPath, which
// never resolves to the current folder).
func LocateValidator(profiles []Profile, lookPath func(string) (string, error)) Validator {
	var v Validator
	for _, p := range profiles {
		if p.Home == "" {
			continue
		}
		script := filepath.Join(p.Home, "harness", "bin", "taskboard.py")
		if info, err := os.Stat(script); err == nil && info.Mode().IsRegular() {
			v.Script, v.Profile = script, p.Name
			break
		}
	}
	if v.Script == "" {
		v.Problem = "no se encontró harness/bin/taskboard.py en ningún perfil instalado de Chuli"
		return v
	}
	for _, c := range [][]string{{"python"}, {"python3"}, {"py", "-3"}} {
		if p, err := lookPath(c[0]); err == nil {
			v.Command = append([]string{p}, c[1:]...)
			return v
		}
	}
	v.Problem = "no se encontró Python (python, python3 o py) para ejecutar el validador"
	return v
}

// Check runs `taskboard.py check` on one board of the project at root.
func (v Validator) Check(ctx context.Context, root, rel string) Validity {
	return v.run(ctx, root, rel)
}

// CheckCurrent runs `taskboard.py check --current`, which also compares each
// DONE task's recorded fingerprint with the files as they are now (v3.1 T2).
func (v Validator) CheckCurrent(ctx context.Context, root, rel string) Validity {
	return v.run(ctx, root, rel, "--current")
}

func (v Validator) run(ctx context.Context, root, rel string, extra ...string) Validity {
	unchecked := func(cause string) Validity {
		return Validity{Status: Unchecked, Cause: cause, Profile: v.Profile}
	}
	if v.Problem != "" {
		return unchecked(v.Problem)
	}
	if !isBoardPath(rel) {
		return unchecked("solo se comprueban tableros de " + boardsDir)
	}
	full, err := resolveInside(root, rel)
	if err != nil {
		return unchecked(err.Error())
	}
	timeout := v.Timeout
	if timeout <= 0 {
		timeout = checkTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// -I keeps the project folder off sys.path and ignores PYTHON* variables;
	// -X utf8 avoids the Windows console code page in the output.
	args := append(append([]string{}, v.Command[1:]...), "-I", "-X", "utf8", v.Script, "check", full, "--root", root)
	args = append(args, extra...)
	cmd := exec.CommandContext(ctx, v.Command[0], args...)
	cmd.Dir = root
	cmd.WaitDelay = time.Second
	hideConsole(cmd)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	runErr := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return unchecked(fmt.Sprintf("el validador tardó más de %s", timeout))
	}
	exit := -1
	var exitErr *exec.ExitError
	if runErr == nil {
		exit = 0
	} else if errors.As(runErr, &exitErr) {
		exit, runErr = exitErr.ExitCode(), nil
	}
	text := out.String()
	if len(text) > maxCheckOutput {
		text = text[:maxCheckOutput] + "\n…"
	}
	res := classifyCheck(exit, text, runErr)
	res.Profile = v.Profile
	return res
}

// classifyCheck turns a validator run into a Validity. Only a clean exit
// that prints "OK" is valid; a failure is Invalid only when the validator
// itself reported board errors.
func classifyCheck(exit int, out string, runErr error) Validity {
	trimmed := strings.TrimSpace(out)
	switch {
	case runErr != nil:
		return Validity{Status: Unchecked, Cause: "no se pudo ejecutar el validador: " + runErr.Error(), Output: trimmed}
	case strings.Contains(out, "Traceback (most recent call last)"):
		return Validity{Status: Unchecked, Cause: "el validador falló con un error interno", Output: trimmed}
	case exit == 0 && strings.HasPrefix(trimmed, "OK"):
		return Validity{Status: Valid, Output: trimmed}
	case exit != 0 && regexp.MustCompile(`(?m)^ERROR:`).MatchString(out):
		return Validity{Status: Invalid, Output: trimmed}
	case exit == 9009:
		return Validity{Status: Unchecked, Cause: "Python no está instalado (solo está el acceso directo de Windows)", Output: trimmed}
	default:
		return Validity{Status: Unchecked, Cause: fmt.Sprintf("respuesta inesperada del validador (código %d)", exit), Output: trimmed}
	}
}
