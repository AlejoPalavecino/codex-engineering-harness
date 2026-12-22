package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"
)

var (
	// ErrRemoveConfirmationRequired is returned when Remove is called without explicit user confirmation.
	ErrRemoveConfirmationRequired = errors.New("se requiere confirmación explícita para eliminar la sesión")
	// ErrRemoveDirtyRequiresForce is returned when removing a dirty worktree without force confirmation.
	ErrRemoveDirtyRequiresForce = errors.New("el worktree tiene cambios sin guardar; confirmá con force para descartarlos")
	// ErrRemoveUnmergedBranchRequiresForce is returned when DeleteBranch is requested without Force on a branch with unmerged commits.
	ErrRemoveUnmergedBranchRequiresForce = errors.New("la rama de la sesión tiene commits sin integrar; confirmá con force para eliminarla")
	// ErrSessionRemoving is returned on concurrent Remove/Open over the same session ID.
	ErrSessionRemoving = errors.New("la sesión ya está siendo eliminada")
	// ErrSessionOpening is returned when Remove races with an active Open call.
	ErrSessionOpening = errors.New("la sesión se está abriendo; intentá nuevamente")
)

// SessionRemoveSummary describes the live state and uncommitted work before
// asking the user to confirm deletion (v3.2 REQ-005).
type SessionRemoveSummary struct {
	SessionID     string         `json:"sessionID"`
	ProjectID     string         `json:"projectID"`
	Title         string         `json:"title"`
	Branch        string         `json:"branch"`
	BaseRef       string         `json:"baseRef"`
	WorktreePath  string         `json:"worktreePath"`
	Running       bool           `json:"running"`
	Worktree      WorktreeStatus `json:"worktree"`
	Dirty         bool           `json:"dirty"`
	ChangedFiles  int            `json:"changedFiles"`
	AheadCommits  int            `json:"aheadCommits"`
	RequiresForce bool           `json:"requiresForce"`
}

// RemoveSessionOptions controls explicit deletion confirmation and cleanup
// behavior (v3.2 REQ-005, REQ-007).
type RemoveSessionOptions struct {
	Confirm      bool          `json:"confirm"`
	Force        bool          `json:"force"`
	DeleteBranch bool          `json:"deleteBranch"`
	Grace        time.Duration `json:"grace,omitempty"`
}

// RemoveSummary inspects the session and its worktree without modifying disk or processes.
func (m *SessionManager) RemoveSummary(ctx context.Context, sessionID string) (SessionRemoveSummary, error) {
	rec, err := m.sessions.Get(sessionID)
	if err != nil {
		return SessionRemoveSummary{}, err
	}
	running := m.lookupActive(sessionID) != nil
	wt := InspectWorktree(ctx, m.worktreesRoot, rec.WorktreePath, rec.BaseRef)
	return SessionRemoveSummary{
		SessionID:     rec.ID,
		ProjectID:     rec.ProjectID,
		Title:         rec.Title,
		Branch:        rec.Branch,
		BaseRef:       rec.BaseRef,
		WorktreePath:  rec.WorktreePath,
		Running:       running,
		Worktree:      wt,
		Dirty:         wt.Dirty,
		ChangedFiles:  wt.ChangedFiles,
		AheadCommits:  wt.AheadCommits,
		RequiresForce: wt.Exists && (wt.Dirty || wt.ChangedFiles > 0 || wt.Cause != ""),
	}, nil
}

// Remove deletes a session's isolated worktree (or prunes a missing one) and
// removes its entry from sessions.json after explicit confirmation.
// It never touches the main repository checkout or any path outside worktreesRoot.
func (m *SessionManager) Remove(ctx context.Context, sessionID string, opts RemoveSessionOptions) error {
	if !opts.Confirm {
		return ErrRemoveConfirmationRequired
	}

	m.mu.Lock()
	if m.removing[sessionID] {
		m.mu.Unlock()
		return ErrSessionRemoving
	}
	if m.opening[sessionID] {
		m.mu.Unlock()
		return ErrSessionOpening
	}
	m.removing[sessionID] = true
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.removing, sessionID)
		m.mu.Unlock()
	}()

	rec, err := m.sessions.Get(sessionID)
	if err != nil {
		return err
	}
	cleanWT, err := ValidateWorktreePath(m.worktreesRoot, rec.WorktreePath)
	if err != nil {
		return err
	}

	proj, projErr := m.projects.Get(rec.ProjectID)
	projReady := projErr == nil && proj.Available && isGitRepository(ctx, proj.Path)
	if projErr == nil && proj.Path != "" && sameCleanPath(proj.Path, cleanWT) {
		return ErrPathOutsideProject
	}

	if opts.DeleteBranch {
		if err := validateSessionBranchName(rec.Branch); err != nil {
			return err
		}
	}

	wt := InspectWorktree(ctx, m.worktreesRoot, cleanWT, rec.BaseRef)
	if wt.Exists {
		if (wt.Dirty || wt.ChangedFiles > 0 || wt.Cause != "") && !opts.Force {
			return ErrRemoveDirtyRequiresForce
		}
		if !projReady {
			return fmt.Errorf("el repositorio del proyecto %q no está disponible para limpiar el worktree", rec.ProjectID)
		}
		if err := checkDeleteBranchPrecondition(ctx, proj.Path, rec.Branch, opts); err != nil {
			return err
		}
		if err := m.Stop(sessionID, opts.Grace); err != nil {
			return err
		}
		if !opts.Force {
			wtAfter := InspectWorktree(ctx, m.worktreesRoot, cleanWT, rec.BaseRef)
			if wtAfter.Exists && (wtAfter.Dirty || wtAfter.ChangedFiles > 0 || wtAfter.Cause != "") {
				return ErrRemoveDirtyRequiresForce
			}
		}
		if err := removeGitWorktree(ctx, proj.Path, m.worktreesRoot, cleanWT, opts.Force); err != nil {
			return err
		}
	} else {
		_, statErr := os.Lstat(cleanWT)
		switch {
		case errors.Is(statErr, fs.ErrNotExist):
			if projReady {
				if err := checkDeleteBranchPrecondition(ctx, proj.Path, rec.Branch, opts); err != nil {
					return err
				}
			}
			if err := m.Stop(sessionID, opts.Grace); err != nil {
				return err
			}
			if projReady {
				if err := pruneGitWorktrees(ctx, proj.Path); err != nil {
					return err
				}
			}
		case statErr == nil:
			return fmt.Errorf("la carpeta %q no es un worktree Git válido; no se eliminará automáticamente", cleanWT)
		default:
			return statErr
		}
	}

	if opts.DeleteBranch && projReady {
		if err := deleteSessionBranch(ctx, proj.Path, rec.Branch, opts.Force); err != nil {
			return err
		}
	}

	if err := m.sessions.Delete(sessionID); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.history, sessionID)
	delete(m.lastExit, sessionID)
	m.mu.Unlock()
	return nil
}

func validateSessionBranchName(branch string) error {
	if !strings.HasPrefix(branch, worktreeBranchPrefix) {
		return fmt.Errorf("rama protegida o fuera de espacio de sesiones: %q", branch)
	}
	slug := strings.TrimPrefix(branch, worktreeBranchPrefix)
	if !safeWorktreeSlug.MatchString(slug) || isReservedWinName(slug) || !isSafeGitRefInput(branch) {
		return fmt.Errorf("nombre de rama de sesión inválido: %q", branch)
	}
	return nil
}

func checkDeleteBranchPrecondition(ctx context.Context, repoPath, branch string, opts RemoveSessionOptions) error {
	if !opts.DeleteBranch || opts.Force {
		return nil
	}
	merged, err := isSessionBranchMerged(ctx, repoPath, branch)
	if err != nil {
		return err
	}
	if !merged {
		return ErrRemoveUnmergedBranchRequiresForce
	}
	return nil
}

func isSessionBranchMerged(ctx context.Context, repoPath, branch string) (bool, error) {
	if err := validateSessionBranchName(branch); err != nil {
		return false, err
	}
	gctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := gitOutput(gctx, repoPath, "", "show-ref", "--verify", "--quiet", "refs/heads/"+branch); err != nil {
		return true, nil
	}
	cmd := gitCommand(gctx, repoPath, "merge-base", "--is-ancestor", "refs/heads/"+branch, "HEAD")
	err := cmd.Run()
	return err == nil, nil
}

func removeGitWorktree(ctx context.Context, repoPath, worktreesRoot, cleanWT string, force bool) error {
	worktreeMu.Lock()
	defer worktreeMu.Unlock()

	verified, err := ValidateWorktreePath(worktreesRoot, cleanWT)
	if err != nil {
		return err
	}
	gctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	emptyHooks, err := os.MkdirTemp("", "chuli-empty-hooks-*")
	if err != nil {
		return fmt.Errorf("no se pudo preparar aislamiento de hooks: %w", err)
	}
	defer os.RemoveAll(emptyHooks)

	args := []string{"-c", "core.hooksPath=" + emptyHooks, "worktree", "remove"}
	if force {
		args = append(args, "--force")
	}
	args = append(args, "--", verified)
	// worktree remove runs status inside the worktree.
	cmd, err := gitContentCommand(gctx, repoPath, args...)
	if err != nil {
		return fmt.Errorf("no se pudo eliminar el worktree: %w", err)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("no se pudo eliminar el worktree: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func pruneGitWorktrees(ctx context.Context, repoPath string) error {
	worktreeMu.Lock()
	defer worktreeMu.Unlock()

	gctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	emptyHooks, err := os.MkdirTemp("", "chuli-empty-hooks-*")
	if err != nil {
		return fmt.Errorf("no se pudo preparar aislamiento de hooks: %w", err)
	}
	defer os.RemoveAll(emptyHooks)

	cmd := gitCommand(gctx, repoPath, "-c", "core.hooksPath="+emptyHooks, "worktree", "prune")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("no se pudo sanear worktrees ausentes: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func deleteSessionBranch(ctx context.Context, repoPath, branch string, force bool) error {
	if err := validateSessionBranchName(branch); err != nil {
		return err
	}
	gctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if _, err := gitOutput(gctx, repoPath, "", "show-ref", "--verify", "--quiet", "refs/heads/"+branch); err != nil {
		return nil
	}

	emptyHooks, err := os.MkdirTemp("", "chuli-empty-hooks-*")
	if err != nil {
		return fmt.Errorf("no se pudo preparar aislamiento de hooks: %w", err)
	}
	defer os.RemoveAll(emptyHooks)

	flag := "-d"
	if force {
		flag = "-D"
	}
	cmd := gitCommand(gctx, repoPath, "-c", "core.hooksPath="+emptyHooks, "branch", flag, "--", branch)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("no se pudo eliminar la rama %q: %w (%s)", branch, err, strings.TrimSpace(string(out)))
	}
	return nil
}
