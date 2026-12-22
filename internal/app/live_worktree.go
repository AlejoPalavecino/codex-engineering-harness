package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxWorktreeDiffBytes caps how many UTF-8 bytes ReadWorktreeFileDiff returns (v3.3 REQ-001).
const MaxWorktreeDiffBytes = 64 * 1024

const binaryProbeBytes = 8 * 1024

// WorktreeFileChange describes one changed or untracked file inside an isolated session worktree.
type WorktreeFileChange struct {
	Path      string `json:"path"`
	Status    string `json:"status"` // M, A, D, R, ?
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	Binary    bool   `json:"binary,omitempty"`
}

// WorktreeFileDiff holds the bounded read-only diff of one file inside a worktree.
type WorktreeFileDiff struct {
	Path      string `json:"path"`
	Status    string `json:"status"`
	Diff      string `json:"diff"`
	Truncated bool   `json:"truncated,omitempty"`
	Binary    bool   `json:"binary,omitempty"`
}

// LivePlanStep represents one step of an agent plan or fallback TTP board.
type LivePlanStep struct {
	ID     string `json:"id,omitempty"`
	Title  string `json:"title"`
	Status string `json:"status"` // pending, in_progress, done, blocked, skipped
}

// WorktreeTTPPlan summarizes the best matching odd/tasks/*.md board in the worktree (REQ-002).
type WorktreeTTPPlan struct {
	Found       bool           `json:"found"`
	BoardPath   string         `json:"boardPath,omitempty"`
	Title       string         `json:"title,omitempty"`
	Focus       string         `json:"focus,omitempty"`
	DoneCount   int            `json:"doneCount"`
	ActiveCount int            `json:"activeCount"`
	Steps       []LivePlanStep `json:"steps"`
}

// ListWorktreeChanges lists changed and untracked files in a validated worktree
// using core.fsmonitor=false and --no-optional-locks (v3.3 REQ-001).
func ListWorktreeChanges(ctx context.Context, worktreesRoot, worktreePath string) ([]WorktreeFileChange, error) {
	cleanWT, err := verifiedWorktreeDir(ctx, worktreesRoot, worktreePath)
	if err != nil {
		return nil, err
	}
	gctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	rawStatus, err := gitBytes(gctx, cleanWT, "--no-optional-locks", "status", "--porcelain=v1", "-z", "-uall")
	if err != nil {
		return nil, fmt.Errorf("no se pudieron leer los cambios del worktree: %w", err)
	}
	parsed := parsePorcelainZ(rawStatus)
	if len(parsed) == 0 {
		return []WorktreeFileChange{}, nil
	}

	stats := readWorktreeNumstat(gctx, cleanWT)
	out := make([]WorktreeFileChange, 0, len(parsed))
	for _, entry := range parsed {
		if _, _, relErr := validateWorktreeRelPath(cleanWT, entry.path); relErr != nil {
			continue
		}
		ch := WorktreeFileChange{
			Path:   entry.path,
			Status: entry.status,
		}
		if st, ok := stats[entry.path]; ok {
			ch.Additions = st.adds
			ch.Deletions = st.dels
			ch.Binary = st.binary
		}
		out = append(out, ch)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// ReadWorktreeFileDiff returns a read-only unified diff capped at MaxWorktreeDiffBytes
// for a single validated path inside worktreePath (v3.3 REQ-001, REQ-007).
func ReadWorktreeFileDiff(ctx context.Context, worktreesRoot, worktreePath, relPath string) (WorktreeFileDiff, error) {
	cleanWT, err := verifiedWorktreeDir(ctx, worktreesRoot, worktreePath)
	if err != nil {
		return WorktreeFileDiff{}, err
	}
	slashRel, fullPath, err := validateWorktreeRelPath(cleanWT, relPath)
	if err != nil {
		return WorktreeFileDiff{}, err
	}

	gctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	rawSt, err := gitBytes(gctx, cleanWT, "--no-optional-locks", "status", "--porcelain=v1", "-z", "-uall", "--", slashRel)
	if err != nil {
		return WorktreeFileDiff{}, fmt.Errorf("no se pudo consultar el estado de %q: %w", slashRel, err)
	}
	entries := parsePorcelainZ(rawSt)
	status := "M"
	for _, e := range entries {
		if e.path == slashRel {
			status = e.status
			break
		}
	}

	if status == "?" {
		return readUntrackedFileDiff(slashRel, fullPath)
	}

	// If the file still exists on disk as a regular file, check binary NUL marker directly first.
	if info, statErr := os.Lstat(fullPath); statErr == nil && info.Mode().IsRegular() {
		if isBinaryFileOnDisk(fullPath) {
			return WorktreeFileDiff{Path: slashRel, Status: status, Binary: true}, nil
		}
	}

	args := []string{"--no-optional-locks", "diff", "--no-color", "--no-ext-diff", "--no-textconv"}
	if hasGitHEAD(gctx, cleanWT) {
		args = append(args, "HEAD")
	} else {
		args = append(args, "--cached")
	}
	args = append(args, "--", slashRel)

	rawDiff, truncated, err := runGitDiffBounded(gctx, cleanWT, MaxWorktreeDiffBytes, args...)
	if err != nil {
		return WorktreeFileDiff{}, fmt.Errorf("no se pudo leer el diff de %q: %w", slashRel, err)
	}
	if looksLikeBinaryDiff(rawDiff) {
		return WorktreeFileDiff{Path: slashRel, Status: status, Binary: true}, nil
	}
	diffStr := string(rawDiff)
	if !utf8.ValidString(diffStr) {
		diffStr = strings.ToValidUTF8(diffStr, "\uFFFD")
	}
	if len(diffStr) > MaxWorktreeDiffBytes {
		diffStr = truncateValidUTF8(diffStr, MaxWorktreeDiffBytes)
		truncated = true
	}
	return WorktreeFileDiff{
		Path:      slashRel,
		Status:    status,
		Diff:      diffStr,
		Truncated: truncated,
	}, nil
}

// ReadWorktreeTTPPlan reads odd/tasks/*.md from cleanWT as fallback plan data (REQ-002).
// It prefers a board changed in the worktree, then one in progress, then one with
// tasks left. Untouched finished boards are past work and never become the plan.
func ReadWorktreeTTPPlan(ctx context.Context, worktreesRoot, worktreePath string) (WorktreeTTPPlan, error) {
	cleanWT, err := verifiedWorktreeDir(ctx, worktreesRoot, worktreePath)
	if err != nil {
		return WorktreeTTPPlan{}, err
	}
	boards, err := ListBoards(ctx, cleanWT)
	if err != nil {
		return WorktreeTTPPlan{}, err
	}
	if len(boards) == 0 {
		return WorktreeTTPPlan{Steps: []LivePlanStep{}}, nil
	}

	changes, err := ListWorktreeChanges(ctx, worktreesRoot, cleanWT)
	changedSet := make(map[string]bool, len(changes))
	if err == nil {
		for _, ch := range changes {
			changedSet[ch.Path] = true
		}
	}

	var chosen *Board
	for i := range boards {
		if changedSet[boards[i].Path] && len(boards[i].Tasks) > 0 {
			chosen = &boards[i]
			break
		}
	}
	if chosen == nil {
		for i := range boards {
			if boardHasActiveTask(boards[i]) {
				chosen = &boards[i]
				break
			}
		}
	}
	if chosen == nil {
		for i := range boards {
			if boardHasOpenTask(boards[i]) {
				chosen = &boards[i]
				break
			}
		}
	}
	if chosen == nil {
		return WorktreeTTPPlan{Steps: []LivePlanStep{}}, nil
	}

	steps := make([]LivePlanStep, 0, len(chosen.Tasks))
	focus := ""
	for _, t := range chosen.Tasks {
		st := mapTTPState(t.State)
		if focus == "" && st == "in_progress" {
			focus = t.Title
		}
		steps = append(steps, LivePlanStep{
			ID:     t.ID,
			Title:  t.Title,
			Status: st,
		})
	}
	if focus == "" {
		for _, s := range steps {
			if s.Status == "blocked" {
				focus = s.Title
				break
			}
		}
	}
	return WorktreeTTPPlan{
		Found:       true,
		BoardPath:   chosen.Path,
		Title:       chosen.Title,
		Focus:       focus,
		DoneCount:   chosen.Done,
		ActiveCount: chosen.Active,
		Steps:       steps,
	}, nil
}

func boardHasActiveTask(b Board) bool {
	for _, t := range b.Tasks {
		switch t.State {
		case "IN_PROGRESS", "VERIFYING", "BLOCKED":
			return true
		}
	}
	return false
}

func boardHasOpenTask(b Board) bool {
	for _, t := range b.Tasks {
		if st := mapTTPState(t.State); st != "done" && st != "skipped" {
			return true
		}
	}
	return false
}

func mapTTPState(state string) string {
	switch strings.TrimSpace(state) {
	case "DONE":
		return "done"
	case "IN_PROGRESS", "VERIFYING":
		return "in_progress"
	case "BLOCKED":
		return "blocked"
	case "CANCELLED":
		return "skipped"
	default:
		return "pending"
	}
}

func verifiedWorktreeDir(ctx context.Context, worktreesRoot, worktreePath string) (string, error) {
	clean, err := ValidateWorktreePath(worktreesRoot, worktreePath)
	if err != nil {
		return "", err
	}
	if !isDir(clean) {
		return "", fmt.Errorf("la carpeta del worktree no existe: %q", clean)
	}
	gitInfo, err := os.Lstat(filepath.Join(clean, ".git"))
	if err != nil {
		return "", fmt.Errorf("la carpeta no contiene un worktree Git: %w", ErrPathOutsideProject)
	}
	if gitInfo.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return "", fmt.Errorf("el marcador .git atraviesa un enlace externo: %w", ErrPathOutsideProject)
	}
	gctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	topOut, err := gitOutput(gctx, clean, "", "--no-optional-locks", "rev-parse", "--show-toplevel")
	if err != nil || !sameCleanPath(clean, strings.TrimSpace(topOut)) {
		return "", fmt.Errorf("la carpeta no corresponde a un worktree válido: %w", ErrPathOutsideProject)
	}
	return clean, nil
}

func validateWorktreeRelPath(cleanWT, relPath string) (string, string, error) {
	if strings.TrimSpace(relPath) == "" || strings.IndexByte(relPath, 0) >= 0 {
		return "", "", fmt.Errorf("ruta de archivo inválida: %w", ErrPathOutsideProject)
	}
	rawSlash := strings.ReplaceAll(relPath, "\\", "/")
	if strings.HasPrefix(rawSlash, "-") || strings.HasPrefix(rawSlash, "/") || filepath.IsAbs(relPath) || strings.Contains(rawSlash, ":") {
		return "", "", fmt.Errorf("ruta fuera del worktree (%q): %w", relPath, ErrPathOutsideProject)
	}
	slashRel := path.Clean(rawSlash)
	if slashRel == "." || slashRel == ".." || strings.HasPrefix(slashRel, "../") || strings.HasPrefix(slashRel, "/") {
		return "", "", fmt.Errorf("escape de ruta (%q): %w", relPath, ErrPathOutsideProject)
	}

	segs := strings.Split(slashRel, "/")
	for _, seg := range segs {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, "-") || strings.EqualFold(strings.TrimRight(seg, ". "), ".git") {
			return "", "", fmt.Errorf("segmento de ruta inválido (%q): %w", seg, ErrPathOutsideProject)
		}
	}

	cur := cleanWT
	for _, seg := range segs {
		cur = filepath.Join(cur, seg)
		info, err := os.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return "", "", fmt.Errorf("no se pudo inspeccionar %q: %w", seg, err)
		}
		if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return "", "", fmt.Errorf("la ruta atraviesa un enlace externo (%q): %w", seg, ErrPathOutsideProject)
		}
	}

	fullPath := filepath.Clean(filepath.Join(cleanWT, filepath.FromSlash(slashRel)))
	relCheck, err := filepath.Rel(cleanWT, fullPath)
	if err != nil || relCheck == "." || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("ruta fuera del worktree: %w", ErrPathOutsideProject)
	}
	return slashRel, fullPath, nil
}

type porcelainEntry struct {
	path   string
	status string
}

func parsePorcelainZ(raw []byte) []porcelainEntry {
	var out []porcelainEntry
	for len(raw) > 0 {
		nul := bytes.IndexByte(raw, 0)
		var rec []byte
		if nul < 0 {
			rec = raw
			raw = nil
		} else {
			rec = raw[:nul]
			raw = raw[nul+1:]
		}
		if len(rec) < 4 {
			continue
		}
		x, y := rec[0], rec[1]
		p := filepath.ToSlash(string(rec[3:]))
		if x == 'R' || x == 'C' {
			// Skip the original path record in porcelain -z rename entries.
			if nul2 := bytes.IndexByte(raw, 0); nul2 >= 0 {
				raw = raw[nul2+1:]
			} else {
				raw = nil
			}
		}
		var st string
		switch {
		case x == '?' && y == '?':
			st = "?"
		case x == 'D' || y == 'D':
			st = "D"
		case x == 'R':
			st = "R"
		case x == 'A':
			st = "A"
		default:
			st = "M"
		}
		out = append(out, porcelainEntry{path: p, status: st})
	}
	return out
}

type numstatEntry struct {
	adds   int
	dels   int
	binary bool
}

func readWorktreeNumstat(ctx context.Context, cleanWT string) map[string]numstatEntry {
	res := make(map[string]numstatEntry)
	if hasGitHEAD(ctx, cleanWT) {
		if raw, err := gitBytes(ctx, cleanWT, "--no-optional-locks", "diff", "--numstat", "-z", "HEAD", "--"); err == nil {
			mergeNumstatZ(res, raw)
		}
		return res
	}
	if raw, err := gitBytes(ctx, cleanWT, "--no-optional-locks", "diff", "--numstat", "-z", "--cached", "--"); err == nil {
		mergeNumstatZ(res, raw)
	}
	if raw, err := gitBytes(ctx, cleanWT, "--no-optional-locks", "diff", "--numstat", "-z", "--"); err == nil {
		mergeNumstatZ(res, raw)
	}
	return res
}

func mergeNumstatZ(dst map[string]numstatEntry, raw []byte) {
	for len(raw) > 0 {
		nul := bytes.IndexByte(raw, 0)
		var rec []byte
		if nul < 0 {
			rec = raw
			raw = nil
		} else {
			rec = raw[:nul]
			raw = raw[nul+1:]
		}
		fields := bytes.SplitN(rec, []byte{'\t'}, 3)
		if len(fields) != 3 {
			continue
		}
		p := filepath.ToSlash(string(fields[2]))
		if p == "" {
			// Rename format in numstat -z: empty path followed by old\0new\0.
			if nulOld := bytes.IndexByte(raw, 0); nulOld >= 0 {
				raw = raw[nulOld+1:]
				if nulNew := bytes.IndexByte(raw, 0); nulNew >= 0 {
					p = filepath.ToSlash(string(raw[:nulNew]))
					raw = raw[nulNew+1:]
				}
			}
		}
		if p == "" {
			continue
		}
		addStr, delStr := string(fields[0]), string(fields[1])
		entry := numstatEntry{}
		if addStr == "-" || delStr == "-" {
			entry.binary = true
		} else {
			entry.adds, _ = strconv.Atoi(addStr)
			entry.dels, _ = strconv.Atoi(delStr)
		}
		prev := dst[p]
		dst[p] = numstatEntry{
			adds:   prev.adds + entry.adds,
			dels:   prev.dels + entry.dels,
			binary: prev.binary || entry.binary,
		}
	}
}

func hasGitHEAD(ctx context.Context, cleanWT string) bool {
	_, err := gitOutput(ctx, cleanWT, "", "--no-optional-locks", "rev-parse", "--verify", "--quiet", "HEAD")
	return err == nil
}

func gitBytes(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd, err := gitContentCommand(ctx, dir, args...)
	if err != nil {
		return nil, err
	}
	out, err := cmd.Output()
	return out, explainGitError(err)
}

func runGitDiffBounded(ctx context.Context, dir string, maxBytes int, args ...string) ([]byte, bool, error) {
	cmd, err := gitContentCommand(ctx, dir, args...)
	if err != nil {
		return nil, false, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, false, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, false, err
	}
	raw, readErr := io.ReadAll(io.LimitReader(stdout, int64(maxBytes+1)))
	_, _ = io.Copy(io.Discard, stdout)
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return nil, false, ctx.Err()
	}
	if readErr != nil {
		return nil, false, readErr
	}
	if waitErr != nil {
		return nil, false, fmt.Errorf("%w (%s)", waitErr, strings.TrimSpace(stderr.String()))
	}
	truncated := len(raw) > maxBytes
	if truncated {
		raw = raw[:maxBytes]
	}
	return raw, truncated, nil
}

func readUntrackedFileDiff(slashRel, fullPath string) (WorktreeFileDiff, error) {
	info, err := os.Lstat(fullPath)
	if err != nil {
		return WorktreeFileDiff{}, err
	}
	if !info.Mode().IsRegular() {
		return WorktreeFileDiff{}, fmt.Errorf("el elemento %q no es un archivo regular", slashRel)
	}
	f, err := os.Open(fullPath)
	if err != nil {
		return WorktreeFileDiff{}, err
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, int64(MaxWorktreeDiffBytes+1)))
	if err != nil {
		return WorktreeFileDiff{}, err
	}
	if bytes.IndexByte(raw, 0) >= 0 {
		return WorktreeFileDiff{Path: slashRel, Status: "?", Binary: true}, nil
	}

	truncated := len(raw) > MaxWorktreeDiffBytes
	if truncated {
		raw = raw[:MaxWorktreeDiffBytes]
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if !utf8.ValidString(text) {
		text = strings.ToValidUTF8(text, "\uFFFD")
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if text == "" {
		lines = nil
	}

	var b strings.Builder
	b.WriteString("--- /dev/null\n")
	fmt.Fprintf(&b, "+++ b/%s\n", slashRel)
	fmt.Fprintf(&b, "@@ -0,0 +1,%d @@\n", len(lines))
	for _, line := range lines {
		b.WriteByte('+')
		b.WriteString(line)
		b.WriteByte('\n')
		if b.Len() > MaxWorktreeDiffBytes {
			truncated = true
			break
		}
	}

	diffStr := b.String()
	if len(diffStr) > MaxWorktreeDiffBytes {
		diffStr = truncateValidUTF8(diffStr, MaxWorktreeDiffBytes)
		truncated = true
	}
	return WorktreeFileDiff{
		Path:      slashRel,
		Status:    "?",
		Diff:      diffStr,
		Truncated: truncated,
	}, nil
}

func isBinaryFileOnDisk(fullPath string) bool {
	f, err := os.Open(fullPath)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, binaryProbeBytes)
	n, _ := f.Read(buf)
	return bytes.IndexByte(buf[:n], 0) >= 0
}

func looksLikeBinaryDiff(raw []byte) bool {
	if bytes.IndexByte(raw, 0) >= 0 {
		return true
	}
	s := strings.ReplaceAll(string(raw), "\r\n", "\n")
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "@@ ") {
			break
		}
		if line == "GIT binary patch" {
			return true
		}
		if strings.HasPrefix(line, "Binary files ") && strings.HasSuffix(line, " differ") {
			return true
		}
	}
	return false
}

func truncateValidUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}
