package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// WorktreesDirEnv overrides the worktree storage root (useful in tests and
// disposable app runs).
const WorktreesDirEnv = "CHULI_APP_WORKTREES"

const worktreeBranchPrefix = "chuli/"

var (
	safeWorktreeID   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	safeWorktreeSlug = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	worktreeMu       sync.Mutex
	reservedWinNames = map[string]bool{
		"CON": true, "PRN": true, "AUX": true, "NUL": true,
		"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
		"COM6": true, "COM7": true, "COM8": true, "COM9": true,
		"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
		"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
	}
)

// WorktreeSpec defines an isolated worktree and branch to create for a session
// under WorktreesRoot (v3.2 REQ-002).
type WorktreeSpec struct {
	WorktreesRoot string
	RepoPath      string
	ProjectID     string
	SessionID     string
	Slug          string
	BaseRef       string
}

// WorktreeInfo describes a newly created worktree.
type WorktreeInfo struct {
	Path    string `json:"path"`
	Branch  string `json:"branch"`
	BaseRef string `json:"baseRef"`
}

// WorktreeStatus summarizes the live Git state of a session worktree.
type WorktreeStatus struct {
	Exists       bool   `json:"exists"`
	Branch       string `json:"branch,omitempty"`
	Dirty        bool   `json:"dirty"`
	ChangedFiles int    `json:"changedFiles"`
	AheadCommits int    `json:"aheadCommits"`
	Cause        string `json:"cause,omitempty"`
}

// DefaultWorktreesRoot returns $CHULI_APP_WORKTREES when set, otherwise
// <UserCacheDir>/chuli-app/worktrees (v3.2 S1).
func DefaultWorktreesRoot() (string, error) {
	if override := strings.TrimSpace(os.Getenv(WorktreesDirEnv)); override != "" {
		return filepath.Clean(override), nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("no se pudo ubicar la caché del usuario: %w", err)
	}
	return filepath.Join(dir, "chuli-app", "worktrees"), nil
}

// ValidateWorktreePath verifies targetPath sits strictly inside worktreesRoot
// without passing through symlinks or Windows reparse points/junctions in any
// user-controlled ancestor, rootClean, or descendant segment.
func ValidateWorktreePath(worktreesRoot, targetPath string) (string, error) {
	if strings.TrimSpace(worktreesRoot) == "" || strings.TrimSpace(targetPath) == "" {
		return "", errors.New("la ruta de worktrees está vacía")
	}
	rootAbs, err := filepath.Abs(worktreesRoot)
	if err != nil {
		return "", fmt.Errorf("raíz de worktrees inválida: %w", err)
	}
	rootClean := filepath.Clean(rootAbs)
	targetAbs, err := filepath.Abs(targetPath)
	if err != nil {
		return "", fmt.Errorf("ruta de worktree inválida: %w", err)
	}
	targetClean := filepath.Clean(targetAbs)

	rel, err := filepath.Rel(rootClean, targetClean)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", ErrPathOutsideProject
	}

	if err := checkWorktreeRootChain(rootClean); err != nil {
		return "", err
	}
	cur := rootClean
	for _, seg := range strings.Split(rel, string(filepath.Separator)) {
		if seg == "" || seg == "." || seg == ".." {
			return "", ErrPathOutsideProject
		}
		cur = filepath.Join(cur, seg)
		info, err := os.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("no se pudo revisar %s: %w", seg, err)
		}
		if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return "", fmt.Errorf("la ruta de trabajo atraviesa un enlace: %w", ErrPathOutsideProject)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("la ruta esperada no es una carpeta: %s", seg)
		}
	}
	return targetClean, nil
}

// checkWorktreeRootChain walks existing ancestors of rootClean down to rootClean
// to reject symlinks/junctions planted above the worktrees folder.
func checkWorktreeRootChain(rootClean string) error {
	vol := filepath.VolumeName(rootClean)
	rest := strings.TrimPrefix(rootClean, vol)
	rest = strings.TrimLeft(rest, string(filepath.Separator))
	if rest == "" {
		return ErrPathOutsideProject
	}
	cur := vol + string(filepath.Separator)
	parts := strings.Split(rest, string(filepath.Separator))
	for i, part := range parts {
		if part == "" {
			continue
		}
		cur = filepath.Join(cur, part)
		// macOS places user TempDir under /var -> /private/var (and /tmp -> /private/tmp).
		if runtime.GOOS != "windows" && i == 0 && (cur == "/var" || cur == "/tmp" || cur == "/etc") {
			continue
		}
		info, err := os.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("no se pudo revisar la raíz de worktrees: %w", err)
		}
		if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return fmt.Errorf("la ruta de worktrees atraviesa un enlace: %w", ErrPathOutsideProject)
		}
		if !info.IsDir() {
			return errors.New("la raíz de worktrees no es una carpeta")
		}
	}
	return nil
}

func isReservedWinName(val string) bool {
	stem := strings.ToUpper(strings.Split(val, ".")[0])
	return reservedWinNames[stem]
}

func validateWorktreeSegment(label, val string) error {
	if !safeWorktreeID.MatchString(val) || strings.Contains(val, "..") || strings.HasSuffix(val, ".") || isReservedWinName(val) {
		return fmt.Errorf("%s inválido: %q", label, val)
	}
	return nil
}

func isSafeGitRefInput(ref string) bool {
	return ref != "" && !strings.HasPrefix(ref, "-") && !strings.HasPrefix(ref, "^") && !strings.Contains(ref, "..")
}

// CreateWorktree creates an isolated Git worktree and branch chuli/<slug>
// under WorktreesRoot without touching the main checkout (v3.2 REQ-002).
// Hooks are redirected to an empty folder and core.fsmonitor is forced off.
func CreateWorktree(ctx context.Context, spec WorktreeSpec) (WorktreeInfo, error) {
	if err := validateWorktreeSegment("proyecto", spec.ProjectID); err != nil {
		return WorktreeInfo{}, err
	}
	if err := validateWorktreeSegment("sesión", spec.SessionID); err != nil {
		return WorktreeInfo{}, err
	}
	if !safeWorktreeSlug.MatchString(spec.Slug) || isReservedWinName(spec.Slug) {
		return WorktreeInfo{}, fmt.Errorf("nombre de sesión inválido (solo minúsculas, dígitos y guiones): %q", spec.Slug)
	}
	baseRef := strings.TrimSpace(spec.BaseRef)
	if !isSafeGitRefInput(baseRef) {
		return WorktreeInfo{}, fmt.Errorf("referencia base inválida: %q", spec.BaseRef)
	}
	if !isDir(spec.RepoPath) || !isGitRepository(ctx, spec.RepoPath) {
		return WorktreeInfo{}, fmt.Errorf("%s: %w", spec.RepoPath, ErrNotGitRepository)
	}

	root := spec.WorktreesRoot
	if strings.TrimSpace(root) == "" {
		var err error
		if root, err = DefaultWorktreesRoot(); err != nil {
			return WorktreeInfo{}, err
		}
	}

	worktreeMu.Lock()
	defer worktreeMu.Unlock()

	target := filepath.Join(root, spec.ProjectID, spec.SessionID)
	cleanTarget, err := ValidateWorktreePath(root, target)
	if err != nil {
		return WorktreeInfo{}, err
	}
	if _, err := os.Lstat(cleanTarget); err == nil {
		return WorktreeInfo{}, fmt.Errorf("ya existe un worktree para la sesión %q", spec.SessionID)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return WorktreeInfo{}, err
	}

	branch := worktreeBranchPrefix + spec.Slug
	gctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	if _, err := gitOutput(gctx, spec.RepoPath, "", "check-ref-format", "--branch", branch); err != nil {
		return WorktreeInfo{}, fmt.Errorf("nombre de rama inválido %q: %w", branch, err)
	}
	if _, err := gitOutput(gctx, spec.RepoPath, "", "rev-parse", "--verify", "--end-of-options", baseRef+"^{commit}"); err != nil {
		return WorktreeInfo{}, fmt.Errorf("la referencia base %q no existe en el repositorio", baseRef)
	}
	if _, err := gitOutput(gctx, spec.RepoPath, "", "show-ref", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
		return WorktreeInfo{}, fmt.Errorf("la rama %q ya existe en el repositorio", branch)
	}

	if err := os.MkdirAll(filepath.Dir(cleanTarget), 0o755); err != nil {
		return WorktreeInfo{}, fmt.Errorf("no se pudo crear la carpeta del worktree: %w", err)
	}

	emptyHooks, err := os.MkdirTemp("", "chuli-empty-hooks-*")
	if err != nil {
		return WorktreeInfo{}, fmt.Errorf("no se pudo preparar aislamiento de hooks: %w", err)
	}
	defer os.RemoveAll(emptyHooks)

	// A worktree of a partial clone may need to fetch the blobs it checks
	// out, so this one command keeps transports (without prompts).
	cmd := gitRemoteCommand(gctx, spec.RepoPath, "-c", "core.hooksPath="+emptyHooks, "worktree", "add", "-b", branch, cleanTarget, baseRef)
	if out, err := cmd.CombinedOutput(); err != nil {
		return WorktreeInfo{}, fmt.Errorf("no se pudo crear el worktree: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return WorktreeInfo{Path: cleanTarget, Branch: branch, BaseRef: baseRef}, nil
}

// InspectWorktree reports the read-only Git status of a session worktree
// with core.fsmonitor disabled (v3.2 REQ-004, REQ-007).
func InspectWorktree(ctx context.Context, worktreesRoot, worktreePath, baseRef string) WorktreeStatus {
	clean, err := ValidateWorktreePath(worktreesRoot, worktreePath)
	if err != nil {
		return WorktreeStatus{Cause: err.Error()}
	}
	if !isDir(clean) {
		return WorktreeStatus{Cause: "la carpeta del worktree no existe"}
	}
	if _, err := os.Lstat(filepath.Join(clean, ".git")); err != nil {
		return WorktreeStatus{Cause: "la carpeta no contiene un worktree Git"}
	}
	gctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	topOut, err := gitOutput(gctx, clean, "", "rev-parse", "--show-toplevel")
	if err != nil || !sameCleanPath(clean, strings.TrimSpace(topOut)) {
		return WorktreeStatus{Cause: "la carpeta no corresponde a la raíz de un worktree"}
	}
	headOut, err := gitOutput(gctx, clean, "", "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return WorktreeStatus{Cause: "el worktree no es válido o fue desconectado"}
	}
	st := WorktreeStatus{
		Exists: true,
		Branch: strings.TrimSpace(headOut),
	}

	porcelain, err := gitBytes(gctx, clean, "status", "--porcelain")
	if err != nil {
		st.Cause = "no se pudo consultar el estado de cambios del worktree"
		if errors.Is(err, ErrMissingGitObject) {
			st.Cause += ": " + ErrMissingGitObject.Error()
		}
		return st
	}
	for _, line := range strings.Split(strings.TrimRight(string(porcelain), "\r\n"), "\n") {
		if strings.TrimSpace(line) != "" {
			st.ChangedFiles++
		}
	}
	st.Dirty = st.ChangedFiles > 0

	base := strings.TrimSpace(baseRef)
	if isSafeGitRefInput(base) {
		if _, err := gitOutput(gctx, clean, "", "rev-parse", "--verify", "--end-of-options", base+"^{commit}"); err == nil {
			if cnt, err := gitOutput(gctx, clean, "", "rev-list", "--count", base+"..HEAD"); err == nil {
				st.AheadCommits, _ = strconv.Atoi(strings.TrimSpace(cnt))
			}
		}
	}
	return st
}

func sameCleanPath(a, b string) bool {
	ca, cb := filepath.Clean(a), filepath.Clean(b)
	if ra, err := filepath.EvalSymlinks(ca); err == nil {
		ca = ra
	}
	if rb, err := filepath.EvalSymlinks(cb); err == nil {
		cb = rb
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.EqualFold(ca, cb)
	}
	return ca == cb
}
