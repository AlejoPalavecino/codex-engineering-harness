package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// SessionsPathEnv overrides the persisted sessions metadata path (useful in
// tests and disposable app runs).
const SessionsPathEnv = "CHULI_APP_SESSIONS"

const (
	defaultSessionCols         = 80
	defaultSessionRows         = 24
	defaultStopGrace           = 2 * time.Second
	DefaultSessionHistoryBytes = 128 * 1024
)

// SessionState identifies whether a session has a live PTY process, is stopped
// with an existing worktree, or lost its worktree on disk (v3.2 REQ-004).
type SessionState string

const (
	SessionStateRunning SessionState = "running"
	SessionStateStopped SessionState = "stopped"
	SessionStateMissing SessionState = "missing"
)

var (
	// ErrSessionNotFound is returned when a session ID is not in sessions.json.
	ErrSessionNotFound = errors.New("la sesión no existe")
	// ErrSessionRunning is returned when trying to open an already active session.
	ErrSessionRunning = errors.New("la sesión ya está activa")
	// ErrSessionStopped is returned when writing/resizing a session with no live process.
	ErrSessionStopped = errors.New("la sesión está detenida")
	// ErrSessionWorktreeMissing is returned when reopening a session whose worktree folder disappeared.
	ErrSessionWorktreeMissing = errors.New("la carpeta del worktree de la sesión ya no existe")
)

// SessionRecord stores the durable metadata for one session in sessions.json.
// Secrets and environment variables are never persisted here.
type SessionRecord struct {
	ID           string    `json:"id"`
	ProjectID    string    `json:"projectID"`
	Title        string    `json:"title"`
	Client       string    `json:"client"`
	Branch       string    `json:"branch"`
	BaseRef      string    `json:"baseRef"`
	WorktreePath string    `json:"worktreePath"`
	CreatedAt    time.Time `json:"createdAt"`
	LastActiveAt time.Time `json:"lastActiveAt"`
	// BoardPath and TaskID name the board task the session works on, both or
	// neither. Sessions saved by earlier versions have none.
	BoardPath string `json:"boardPath,omitempty"`
	TaskID    string `json:"taskID,omitempty"`
}

type sessionStoreFile struct {
	Version  int             `json:"version"`
	Sessions []SessionRecord `json:"sessions"`
}

// SessionStore persists session metadata atomically in JSON format.
type SessionStore struct {
	path string
	mu   sync.Mutex
}

// DefaultSessionsPath returns $CHULI_APP_SESSIONS when set, otherwise
// <UserConfigDir>/chuli-app/sessions.json (v3.2 S5).
func DefaultSessionsPath() (string, error) {
	if override := strings.TrimSpace(os.Getenv(SessionsPathEnv)); override != "" {
		return filepath.Clean(override), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("no se pudo ubicar la configuración del usuario: %w", err)
	}
	return filepath.Join(dir, "chuli-app", "sessions.json"), nil
}

// NewSessionStore returns a store backed by path. The file is created on first write.
func NewSessionStore(path string) *SessionStore {
	return &SessionStore{path: path}
}

// List returns all persisted sessions sorted newest first.
func (s *SessionStore) List() ([]SessionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	recs, err := s.load()
	if err != nil {
		return nil, err
	}
	sortSessionRecords(recs)
	return recs, nil
}

// ListByProject returns persisted sessions belonging only to projectID.
func (s *SessionStore) ListByProject(projectID string) ([]SessionRecord, error) {
	recs, err := s.List()
	if err != nil {
		return nil, err
	}
	out := make([]SessionRecord, 0, len(recs))
	for _, r := range recs {
		if r.ProjectID == projectID {
			out = append(out, r)
		}
	}
	return out, nil
}

// Get returns a single persisted session by ID.
func (s *SessionStore) Get(id string) (SessionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	recs, err := s.load()
	if err != nil {
		return SessionRecord{}, err
	}
	for _, r := range recs {
		if r.ID == id {
			return r, nil
		}
	}
	return SessionRecord{}, ErrSessionNotFound
}

// Upsert inserts or updates a session record atomically.
func (s *SessionStore) Upsert(rec SessionRecord) error {
	if strings.TrimSpace(rec.ID) == "" {
		return errors.New("falta el identificador de la sesión")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	recs, err := s.load()
	if err != nil {
		return err
	}
	updated := false
	for i := range recs {
		if recs[i].ID == rec.ID {
			recs[i] = rec
			updated = true
			break
		}
	}
	if !updated {
		recs = append(recs, rec)
	}
	return s.save(recs)
}

// Delete removes a session record by ID.
func (s *SessionStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	recs, err := s.load()
	if err != nil {
		return err
	}
	kept := make([]SessionRecord, 0, len(recs))
	found := false
	for _, r := range recs {
		if r.ID == id {
			found = true
			continue
		}
		kept = append(kept, r)
	}
	if !found {
		return ErrSessionNotFound
	}
	return s.save(kept)
}

// UpdateLastActiveAt refreshes LastActiveAt only if id still exists in sessions.json,
// preventing concurrent Open calls from resurrecting a deleted record.
func (s *SessionStore) UpdateLastActiveAt(id string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	recs, err := s.load()
	if err != nil {
		return err
	}
	for i := range recs {
		if recs[i].ID == id {
			recs[i].LastActiveAt = at
			return s.save(recs)
		}
	}
	return ErrSessionNotFound
}

func (s *SessionStore) load() ([]SessionRecord, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer la lista de sesiones: %w", err)
	}
	var f sessionStoreFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("la lista de sesiones está dañada (%s): %w", s.path, err)
	}
	return f.Sessions, nil
}

func (s *SessionStore) save(sessions []SessionRecord) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("no se pudo crear la carpeta de configuración: %w", err)
	}
	if sessions == nil {
		sessions = []SessionRecord{}
	}
	data, err := json.MarshalIndent(sessionStoreFile{Version: 1, Sessions: sessions}, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), "sessions-*.json")
	if err != nil {
		return fmt.Errorf("no se pudo guardar la lista de sesiones: %w", err)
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
		return fmt.Errorf("no se pudo guardar la lista de sesiones: %w", err)
	}
	return nil
}

func sortSessionRecords(recs []SessionRecord) {
	sort.SliceStable(recs, func(i, j int) bool {
		if !recs[i].CreatedAt.Equal(recs[j].CreatedAt) {
			return recs[i].CreatedAt.After(recs[j].CreatedAt)
		}
		return recs[i].ID < recs[j].ID
	})
}

// SessionView combines persisted metadata with runtime process and worktree status.
type SessionView struct {
	SessionRecord
	State    SessionState   `json:"state"`
	Worktree WorktreeStatus `json:"worktree"`
	ExitCode *int           `json:"exitCode,omitempty"`
}

// SessionCallbacks receives asynchronous PTY output chunks and exit events.
type SessionCallbacks struct {
	OnOutput func(sessionID, data string)
	OnExit   func(sessionID string, exitCode int, err error)
}

// SessionManagerConfig wires dependencies for SessionManager.
type SessionManagerConfig struct {
	Projects       *ProjectStore
	Sessions       *SessionStore
	WorktreesRoot  string
	Discovery      ClientDiscovery
	StartPTY       func(PTYOptions) (PTYProcess, error)
	Now            func() time.Time
	Callbacks      SessionCallbacks
	MaxHistorySize int
}

// CreateSessionRequest specifies parameters to create and start a new session.
type CreateSessionRequest struct {
	ProjectID string `json:"projectID"`
	Title     string `json:"title"`
	Slug      string `json:"slug,omitempty"`
	Client    string `json:"client"`
	BaseRef   string `json:"baseRef,omitempty"`
	Cols      int    `json:"cols,omitempty"`
	Rows      int    `json:"rows,omitempty"`
	BoardPath string `json:"boardPath,omitempty"`
	TaskID    string `json:"taskID,omitempty"`
}

type activeSession struct {
	proc  PTYProcess
	ready chan struct{}
	done  chan struct{}
}

// SessionManager coordinates isolated worktrees, persisted session metadata,
// and live PTY processes across projects (v3.2 REQ-001..REQ-004, REQ-007).
type SessionManager struct {
	projects       *ProjectStore
	sessions       *SessionStore
	worktreesRoot  string
	discovery      ClientDiscovery
	startPTY       func(PTYOptions) (PTYProcess, error)
	now            func() time.Time
	callbacks      SessionCallbacks
	maxHistorySize int

	mu       sync.Mutex
	active   map[string]*activeSession
	opening  map[string]bool
	removing map[string]bool
	history  map[string]string
	lastExit map[string]int
}

// NewSessionManager constructs a SessionManager with safe defaults for paths and PTY creation.
func NewSessionManager(cfg SessionManagerConfig) (*SessionManager, error) {
	if cfg.Projects == nil {
		return nil, errors.New("falta ProjectStore para gestionar sesiones")
	}
	sessions := cfg.Sessions
	if sessions == nil {
		p, err := DefaultSessionsPath()
		if err != nil {
			return nil, err
		}
		sessions = NewSessionStore(p)
	}
	wtRoot := strings.TrimSpace(cfg.WorktreesRoot)
	if wtRoot == "" {
		r, err := DefaultWorktreesRoot()
		if err != nil {
			return nil, err
		}
		wtRoot = r
	} else {
		wtRoot = filepath.Clean(wtRoot)
	}
	startPTY := cfg.StartPTY
	if startPTY == nil {
		startPTY = StartPTY
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	maxHist := cfg.MaxHistorySize
	if maxHist <= 0 {
		maxHist = DefaultSessionHistoryBytes
	}
	return &SessionManager{
		projects:       cfg.Projects,
		sessions:       sessions,
		worktreesRoot:  wtRoot,
		discovery:      cfg.Discovery,
		startPTY:       startPTY,
		now:            nowFn,
		callbacks:      cfg.Callbacks,
		maxHistorySize: maxHist,
		active:         make(map[string]*activeSession),
		opening:        make(map[string]bool),
		removing:       make(map[string]bool),
		history:        make(map[string]string),
		lastExit:       make(map[string]int),
	}, nil
}

// DiscoverClients reports installed CLIs and the interactive system shell.
func (m *SessionManager) DiscoverClients() []AgentClient {
	return DiscoverClients(m.discovery)
}

// Create provisions an isolated worktree, persists the session record, and starts its PTY.
func (m *SessionManager) Create(ctx context.Context, req CreateSessionRequest) (SessionView, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return SessionView{}, errors.New("el título de la sesión no puede estar vacío")
	}
	if (req.BoardPath != "" || req.TaskID != "") && (!isBoardPath(req.BoardPath) || !boardTaskID.MatchString(req.TaskID)) {
		return SessionView{}, fmt.Errorf("tarea inválida: %q en %q", req.TaskID, req.BoardPath)
	}
	proj, err := m.projects.Get(req.ProjectID)
	if err != nil {
		return SessionView{}, err
	}
	if !proj.Available {
		return SessionView{}, fmt.Errorf("el proyecto %q no está disponible en disco", proj.Name)
	}
	cols, rows, err := normalizePTYDimensions(req.Cols, req.Rows)
	if err != nil {
		return SessionView{}, err
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = slugifySessionTitle(title)
		if req.TaskID != "" {
			slug = freeSessionSlug(ctx, proj.Path, slug)
		}
	}
	if !safeWorktreeSlug.MatchString(slug) || isReservedWinName(slug) {
		return SessionView{}, fmt.Errorf("nombre de sesión inválido (usá letras, dígitos o guiones): %q", slug)
	}
	cmd, err := BuildClientCommand(req.Client, m.discovery)
	if err != nil {
		return SessionView{}, err
	}
	baseRef := strings.TrimSpace(req.BaseRef)
	if baseRef == "" {
		baseRef = resolveProjectBaseRef(ctx, proj.Path)
	}
	sessionID, err := newSessionID()
	if err != nil {
		return SessionView{}, err
	}

	wtInfo, err := CreateWorktree(ctx, WorktreeSpec{
		WorktreesRoot: m.worktreesRoot,
		RepoPath:      proj.Path,
		ProjectID:     proj.ID,
		SessionID:     sessionID,
		Slug:          slug,
		BaseRef:       baseRef,
	})
	if err != nil {
		return SessionView{}, err
	}

	ts := m.now().UTC()
	rec := SessionRecord{
		ID:           sessionID,
		ProjectID:    proj.ID,
		Title:        title,
		Client:       req.Client,
		Branch:       wtInfo.Branch,
		BaseRef:      wtInfo.BaseRef,
		WorktreePath: wtInfo.Path,
		CreatedAt:    ts,
		LastActiveAt: ts,
		BoardPath:    req.BoardPath,
		TaskID:       req.TaskID,
	}
	if err := m.sessions.Upsert(rec); err != nil {
		return SessionView{}, err
	}
	if err := m.launchSession(rec, cmd, cols, rows); err != nil {
		return SessionView{}, err
	}
	wt := InspectWorktree(ctx, m.worktreesRoot, rec.WorktreePath, rec.BaseRef)
	return m.buildView(rec, wt), nil
}

// List returns sessions (filtered by projectID when non-empty) along with live worktree status.
func (m *SessionManager) List(ctx context.Context, projectID string) ([]SessionView, error) {
	var recs []SessionRecord
	var err error
	if strings.TrimSpace(projectID) != "" {
		recs, err = m.sessions.ListByProject(projectID)
	} else {
		recs, err = m.sessions.List()
	}
	if err != nil {
		return nil, err
	}
	views := make([]SessionView, 0, len(recs))
	for _, rec := range recs {
		wt := InspectWorktree(ctx, m.worktreesRoot, rec.WorktreePath, rec.BaseRef)
		views = append(views, m.buildView(rec, wt))
	}
	return views, nil
}

// Get returns a single session with current process state and worktree inspection.
func (m *SessionManager) Get(ctx context.Context, sessionID string) (SessionView, error) {
	rec, err := m.sessions.Get(sessionID)
	if err != nil {
		return SessionView{}, err
	}
	wt := InspectWorktree(ctx, m.worktreesRoot, rec.WorktreePath, rec.BaseRef)
	return m.buildView(rec, wt), nil
}

// Open starts a fresh PTY process for a stopped session inside its existing worktree.
func (m *SessionManager) Open(ctx context.Context, sessionID string, cols, rows int) (SessionView, error) {
	cols, rows, err := normalizePTYDimensions(cols, rows)
	if err != nil {
		return SessionView{}, err
	}
	if err := m.beginOpen(sessionID); err != nil {
		return SessionView{}, err
	}
	defer m.endOpen(sessionID)

	rec, err := m.sessions.Get(sessionID)
	if err != nil {
		return SessionView{}, err
	}
	if _, err := ValidateWorktreePath(m.worktreesRoot, rec.WorktreePath); err != nil {
		return SessionView{}, err
	}
	wt := InspectWorktree(ctx, m.worktreesRoot, rec.WorktreePath, rec.BaseRef)
	if !wt.Exists {
		return SessionView{}, ErrSessionWorktreeMissing
	}
	cmd, err := BuildClientCommand(rec.Client, m.discovery)
	if err != nil {
		return SessionView{}, err
	}
	if err := m.launchSession(rec, cmd, cols, rows); err != nil {
		return SessionView{}, err
	}
	ts := m.now().UTC()
	if err := m.sessions.UpdateLastActiveAt(rec.ID, ts); err == nil {
		rec.LastActiveAt = ts
	}
	return m.buildView(rec, wt), nil
}

// Write delivers user input bytes to a running session's PTY.
func (m *SessionManager) Write(sessionID string, data []byte) error {
	proc, err := m.getRunningProcess(sessionID)
	if err != nil {
		return err
	}
	_, err = proc.Write(data)
	return err
}

// Resize updates the terminal window dimensions of a running session.
func (m *SessionManager) Resize(sessionID string, cols, rows int) error {
	if err := validatePTYSize(cols, rows); err != nil {
		return err
	}
	proc, err := m.getRunningProcess(sessionID)
	if err != nil {
		return err
	}
	return proc.Resize(cols, rows)
}

// Stop terminates a running session's PTY process and waits for its output loop to exit.
func (m *SessionManager) Stop(sessionID string, grace time.Duration) error {
	if grace <= 0 {
		grace = defaultStopGrace
	}
	act := m.lookupActive(sessionID)
	if act == nil {
		if _, err := m.sessions.Get(sessionID); err != nil {
			return err
		}
		return nil
	}
	<-act.ready
	if act.proc == nil {
		<-act.done
		return nil
	}
	err := act.proc.Stop(grace)
	<-act.done
	return err
}

// History returns the bounded recent UTF-8 output recorded for sessionID.
func (m *SessionManager) History(sessionID string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.history[sessionID]
}

// HasRunning reports whether at least one session currently has an active PTY.
func (m *SessionManager) HasRunning() bool {
	return m.RunningCount() > 0
}

// RunningCount returns the number of currently active PTY sessions.
func (m *SessionManager) RunningCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.active)
}

// CloseAll cleanly stops every running session before application shutdown.
func (m *SessionManager) CloseAll(grace time.Duration) error {
	if grace <= 0 {
		grace = defaultStopGrace
	}
	m.mu.Lock()
	ids := make([]string, 0, len(m.active))
	for id := range m.active {
		ids = append(ids, id)
	}
	m.mu.Unlock()

	var firstErr error
	for _, id := range ids {
		if err := m.Stop(id, grace); err != nil && !errors.Is(err, ErrSessionNotFound) && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (m *SessionManager) beginOpen(sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.removing[sessionID] {
		return ErrSessionRemoving
	}
	if m.opening[sessionID] {
		return ErrSessionRunning
	}
	if _, exists := m.active[sessionID]; exists {
		return ErrSessionRunning
	}
	m.opening[sessionID] = true
	return nil
}

func (m *SessionManager) endOpen(sessionID string) {
	m.mu.Lock()
	delete(m.opening, sessionID)
	m.mu.Unlock()
}

func (m *SessionManager) launchSession(rec SessionRecord, cmd ClientCommand, cols, rows int) error {
	act := &activeSession{
		ready: make(chan struct{}),
		done:  make(chan struct{}),
	}
	m.mu.Lock()
	if m.removing[rec.ID] {
		m.mu.Unlock()
		return ErrSessionRemoving
	}
	if _, exists := m.active[rec.ID]; exists {
		m.mu.Unlock()
		return ErrSessionRunning
	}
	delete(m.lastExit, rec.ID)
	m.active[rec.ID] = act
	m.mu.Unlock()

	proc, err := m.startPTY(PTYOptions{
		Binary: cmd.Binary,
		Args:   cmd.Args,
		Dir:    rec.WorktreePath,
		Cols:   cols,
		Rows:   rows,
	})
	if err != nil {
		m.mu.Lock()
		if m.active[rec.ID] == act {
			delete(m.active, rec.ID)
		}
		m.mu.Unlock()
		close(act.ready)
		close(act.done)
		return err
	}

	act.proc = proc
	close(act.ready)
	go m.pumpOutput(rec.ID, act)
	return nil
}

func (m *SessionManager) pumpOutput(sessionID string, act *activeSession) {
	defer close(act.done)

	buf := make([]byte, 4096)
	var pending []byte
	for {
		n, err := act.proc.Read(buf)
		if n > 0 {
			pending = append(pending, buf[:n]...)
			text, rem := splitValidUTF8(pending)
			pending = rem
			if text != "" {
				m.emitOutput(sessionID, text)
			}
		}
		if err != nil {
			if len(pending) > 0 {
				m.emitOutput(sessionID, string(pending))
			}
			break
		}
	}

	code, waitErr := act.proc.Wait()
	_ = act.proc.Close()

	m.mu.Lock()
	if m.active[sessionID] == act {
		delete(m.active, sessionID)
	}
	m.lastExit[sessionID] = code
	m.mu.Unlock()

	if m.callbacks.OnExit != nil {
		m.callbacks.OnExit(sessionID, code, waitErr)
	}
}

func (m *SessionManager) emitOutput(sessionID, text string) {
	m.mu.Lock()
	combined := m.history[sessionID] + text
	if len(combined) > m.maxHistorySize {
		combined = trimHistoryUTF8(combined, m.maxHistorySize)
	}
	m.history[sessionID] = combined
	m.mu.Unlock()

	if m.callbacks.OnOutput != nil {
		m.callbacks.OnOutput(sessionID, text)
	}
}

func (m *SessionManager) lookupActive(sessionID string) *activeSession {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active[sessionID]
}

func (m *SessionManager) getRunningProcess(sessionID string) (PTYProcess, error) {
	act := m.lookupActive(sessionID)
	if act == nil {
		if _, err := m.sessions.Get(sessionID); err != nil {
			return nil, err
		}
		return nil, ErrSessionStopped
	}
	<-act.ready
	if act.proc == nil {
		return nil, ErrSessionStopped
	}
	return act.proc, nil
}

func (m *SessionManager) buildView(rec SessionRecord, wt WorktreeStatus) SessionView {
	m.mu.Lock()
	_, running := m.active[rec.ID]
	code, hasCode := m.lastExit[rec.ID]
	m.mu.Unlock()

	state := SessionStateStopped
	if running {
		state = SessionStateRunning
	} else if !wt.Exists {
		state = SessionStateMissing
	}
	var exitPtr *int
	if !running && hasCode {
		c := code
		exitPtr = &c
	}
	return SessionView{
		SessionRecord: rec,
		State:         state,
		Worktree:      wt,
		ExitCode:      exitPtr,
	}
}

func normalizePTYDimensions(cols, rows int) (int, int, error) {
	if cols == 0 && rows == 0 {
		return defaultSessionCols, defaultSessionRows, nil
	}
	if err := validatePTYSize(cols, rows); err != nil {
		return 0, 0, err
	}
	return cols, rows, nil
}

func resolveProjectBaseRef(ctx context.Context, repoPath string) string {
	gctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := gitOutput(gctx, repoPath, "", "rev-parse", "--abbrev-ref", "HEAD")
	if err == nil {
		ref := strings.TrimSpace(out)
		if ref != "" && ref != "HEAD" && isSafeGitRefInput(ref) {
			return ref
		}
	}
	return "HEAD"
}

func newSessionID() (string, error) {
	var raw [6]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("no se pudo generar el identificador de sesión: %w", err)
	}
	return "sess-" + hex.EncodeToString(raw[:]), nil
}

var accentReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "ä", "a", "â", "a",
	"é", "e", "è", "e", "ë", "e", "ê", "e",
	"í", "i", "ì", "i", "ï", "i", "î", "i",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o",
	"ú", "u", "ù", "u", "ü", "u", "û", "u",
	"ñ", "n",
)

// freeSessionSlug numbers slug when its branch exists: a task may have several
// sessions, and all of them start from the task's title.
func freeSessionSlug(ctx context.Context, repo, slug string) string {
	next := slug
	for n := 2; n < 100; n++ {
		if _, err := gitOutput(ctx, repo, "", "show-ref", "--verify", "--quiet", "refs/heads/"+worktreeBranchPrefix+next); err != nil {
			break
		}
		suffix := fmt.Sprintf("-%d", n)
		next = strings.TrimRight(slug[:min(len(slug), 64-len(suffix))], "-") + suffix
	}
	return next
}

func slugifySessionTitle(title string) string {
	s := accentReplacer.Replace(strings.ToLower(strings.TrimSpace(title)))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		case !prevDash && b.Len() > 0:
			b.WriteByte('-')
			prevDash = true
		}
		if b.Len() >= 64 {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}

// splitValidUTF8 returns the longest prefix whose trailing bytes do not form an
// incomplete multi-byte UTF-8 sequence, returning those incomplete bytes in rem.
func splitValidUTF8(b []byte) (string, []byte) {
	if len(b) == 0 {
		return "", nil
	}
	cut := len(b)
	for i := 1; i <= 3 && i <= len(b); i++ {
		tail := b[len(b)-i:]
		lead := tail[0]
		if lead < 0x80 {
			break
		}
		if lead >= 0xc2 {
			if !utf8.FullRune(tail) {
				cut = len(b) - i
			}
			break
		}
	}
	if cut == 0 {
		return "", append([]byte(nil), b...)
	}
	var rem []byte
	if cut < len(b) {
		rem = append([]byte(nil), b[cut:]...)
	}
	return string(b[:cut]), rem
}

func trimHistoryUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	start := len(s) - maxBytes
	for start < len(s) && !utf8.RuneStart(s[start]) {
		start++
	}
	return s[start:]
}
