package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// PlanSourceWorktreeTTP identifies plan steps projected from odd/tasks/*.md inside the worktree.
	PlanSourceWorktreeTTP = "worktree-ttp"
	// PlanSourceNone indicates neither a client CLI adapter nor a TTP board produced plan steps.
	PlanSourceNone = "none"

	// PendingDecisionSourceAdapter identifies a structured decision prompt from a CLI JSONL log.
	PendingDecisionSourceAdapter = "adapter"
	// PendingDecisionSourcePTY identifies a decision inferred from quiet ANSI-stripped PTY output.
	PendingDecisionSourcePTY = "pty-heuristic"

	defaultMonitorPollInterval = 1200 * time.Millisecond
	defaultQuietThreshold      = 2 * time.Second
	maxPTYTailBytes            = 4 * 1024
)

// LiveSnapshot represents the real-time read-only Plan, Files, and PendingDecision view of a session.
type LiveSnapshot struct {
	SessionID       string               `json:"sessionID"`
	ProjectID       string               `json:"projectID"`
	PlanSource      string               `json:"planSource"`
	SourceStatus    AdapterSourceStatus  `json:"sourceStatus"`
	SourceCause     string               `json:"sourceCause,omitempty"`
	Focus           string               `json:"focus,omitempty"`
	BoardPath       string               `json:"boardPath,omitempty"`
	Steps           []LivePlanStep       `json:"steps"`
	Files           []WorktreeFileChange `json:"files"`
	FilesError      string               `json:"filesError,omitempty"`
	PendingDecision *PendingDecision     `json:"pendingDecision,omitempty"`
	UpdatedAt       time.Time            `json:"updatedAt"`
}

// PendingDecision describes an active session paused waiting for user confirmation or input.
type PendingDecision struct {
	ID           string    `json:"id,omitempty"`
	SessionID    string    `json:"sessionID"`
	ProjectID    string    `json:"projectID"`
	ProjectName  string    `json:"projectName"`
	SessionTitle string    `json:"sessionTitle"`
	Client       string    `json:"client"`
	Branch       string    `json:"branch"`
	Source       string    `json:"source"`
	Kind         string    `json:"kind"`
	Summary      string    `json:"summary"`
	DetectedAt   time.Time `json:"detectedAt"`
}

// LiveEventPayload is emitted via OnUpdate whenever tracked session snapshots or pending decisions change.
type LiveEventPayload struct {
	Snapshots         []LiveSnapshot    `json:"snapshots"`
	PendingDecisions  []PendingDecision `json:"pendingDecisions"`
	RemovedSessionIDs []string          `json:"removedSessionIDs,omitempty"`
}

// LiveMonitorConfig wires SessionManager, log adapter overrides, and update callbacks for LiveMonitor.
type LiveMonitorConfig struct {
	Manager        *SessionManager
	Adapters       LiveAdapterConfig
	PollInterval   time.Duration
	QuietThreshold time.Duration
	Now            func() time.Time
	OnUpdate       func(LiveEventPayload)
}

type sessionLiveState struct {
	rec                  SessionRecord
	adapter              *LiveAdapterReader
	ptyTail              string
	lastOutputAt         time.Time
	lastInputAt          time.Time
	suppressedAdapterKey string
	snapshot             *LiveSnapshot
	pending              *PendingDecision
	lastHash             string
}

// LiveMonitor coordinates incremental Layer 1 (Git worktree + TTP) and Layer 2 (CLI JSONL adapters)
// plus bounded PTY-heuristic pending decision detection while at least one session runs (v3.3 REQ-004..REQ-005).
type LiveMonitor struct {
	manager        *SessionManager
	adapters       LiveAdapterConfig
	pollInterval   time.Duration
	quietThreshold time.Duration
	now            func() time.Time
	onUpdate       func(LiveEventPayload)

	refreshMu sync.Mutex
	mu        sync.Mutex
	states    map[string]*sessionLiveState

	polling      bool
	closed       bool
	pollerCancel context.CancelFunc
	wg           sync.WaitGroup
}

var (
	approvalPromptRegexp = regexp.MustCompile(`(?i)(\[[ys]/n\]|\(y/n\)|\(yes/no\)|\[yes/no\]|\[s/n\]|\(s/n\)|\bapprove\b|\bconfirm\b|\baprobar\b|\bpermitir\b|\bautorizar\b|allow once|allow always|run this command|continue\s*\?)`)
	inputPromptRegexp    = regexp.MustCompile(`(?i)(press enter|hit enter|press any key|presiona enter|presione enter|waiting for .*input)`)
)

// NewLiveMonitor constructs a LiveMonitor bound to cfg.Manager.
func NewLiveMonitor(cfg LiveMonitorConfig) (*LiveMonitor, error) {
	if cfg.Manager == nil {
		return nil, errors.New("falta SessionManager para LiveMonitor")
	}
	poll := cfg.PollInterval
	if poll <= 0 {
		poll = defaultMonitorPollInterval
	}
	quiet := cfg.QuietThreshold
	if quiet <= 0 {
		quiet = defaultQuietThreshold
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	return &LiveMonitor{
		manager:        cfg.Manager,
		adapters:       cfg.Adapters,
		pollInterval:   poll,
		quietThreshold: quiet,
		now:            nowFn,
		onUpdate:       cfg.OnUpdate,
		states:         make(map[string]*sessionLiveState),
	}, nil
}

// NotifyStarted starts background polling if not closed and at least one session is running.
func (m *LiveMonitor) NotifyStarted(sessionID string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	_ = sessionID
	m.ensurePollerLocked()
}

// NotifyOutput appends UTF-8 PTY output to the bounded 4 KiB tail, clears active PTY heuristic prompts,
// and emits an update if an alert was dismissed.
func (m *LiveMonitor) NotifyOutput(sessionID, data string) {
	if m == nil || data == "" {
		return
	}
	now := m.now().UTC()
	var payload *LiveEventPayload

	m.mu.Lock()
	if !m.closed {
		st := m.ensureStateLocked(sessionID)
		st.ptyTail = appendBoundedTail(st.ptyTail, data, maxPTYTailBytes)
		if hasSubstantiveText(data) {
			st.lastOutputAt = now
			if st.pending != nil && st.pending.Source == PendingDecisionSourcePTY {
				st.pending = nil
				if st.snapshot != nil {
					st.snapshot.PendingDecision = nil
					st.snapshot.UpdatedAt = now
					st.lastHash = computeSnapshotHash(*st.snapshot)
					p := m.buildEventLocked([]LiveSnapshot{cloneLiveSnapshot(*st.snapshot)}, nil)
					payload = &p
				} else {
					p := m.buildEventLocked(nil, nil)
					payload = &p
				}
			}
		}
	}
	m.mu.Unlock()

	if payload != nil {
		m.emit(*payload)
	}
}

// NotifyWrite marks recent human input, clears PTY tail and any pending decision immediately,
// and suppresses the active adapter prompt key until the CLI advances or emits a different decision.
func (m *LiveMonitor) NotifyWrite(sessionID string) {
	if m == nil {
		return
	}
	now := m.now().UTC()
	var payload *LiveEventPayload

	m.mu.Lock()
	if !m.closed {
		st := m.ensureStateLocked(sessionID)
		st.lastInputAt = now
		st.ptyTail = ""
		if st.pending != nil {
			if st.pending.Source == PendingDecisionSourceAdapter {
				st.suppressedAdapterKey = decisionKey(st.pending.Source, st.pending.ID, st.pending.Kind, st.pending.Summary)
			}
			st.pending = nil
			if st.snapshot != nil {
				st.snapshot.PendingDecision = nil
				st.snapshot.UpdatedAt = now
				st.lastHash = computeSnapshotHash(*st.snapshot)
				p := m.buildEventLocked([]LiveSnapshot{cloneLiveSnapshot(*st.snapshot)}, nil)
				payload = &p
			} else {
				p := m.buildEventLocked(nil, nil)
				payload = &p
			}
		}
	}
	m.mu.Unlock()

	if payload != nil {
		m.emit(*payload)
	}
}

// NotifyExit clears transient pending decisions/tails for sessionID and stops polling if no active sessions remain.
func (m *LiveMonitor) NotifyExit(sessionID string) {
	if m == nil {
		return
	}
	now := m.now().UTC()
	var payload *LiveEventPayload
	var stopCancel context.CancelFunc

	m.mu.Lock()
	if st, ok := m.states[sessionID]; ok {
		st.ptyTail = ""
		st.suppressedAdapterKey = ""
		if st.pending != nil {
			st.pending = nil
			if st.snapshot != nil {
				st.snapshot.PendingDecision = nil
				st.snapshot.UpdatedAt = now
				st.lastHash = computeSnapshotHash(*st.snapshot)
				p := m.buildEventLocked([]LiveSnapshot{cloneLiveSnapshot(*st.snapshot)}, nil)
				payload = &p
			} else {
				p := m.buildEventLocked(nil, nil)
				payload = &p
			}
		}
	}
	if !m.manager.HasRunning() {
		stopCancel = m.detachPollerLocked()
	}
	m.mu.Unlock()

	if stopCancel != nil {
		stopCancel()
	}
	if payload != nil && !m.isClosed() {
		m.emit(*payload)
	}
}

// NotifyRemoved drops all in-memory state for sessionID, emits RemovedSessionIDs, and stops polling if idle.
func (m *LiveMonitor) NotifyRemoved(sessionID string) {
	if m == nil {
		return
	}
	var payload *LiveEventPayload
	var stopCancel context.CancelFunc

	m.mu.Lock()
	_, existed := m.states[sessionID]
	delete(m.states, sessionID)
	if !m.closed && existed {
		p := m.buildEventLocked(nil, []string{sessionID})
		payload = &p
	}
	if !m.manager.HasRunning() {
		stopCancel = m.detachPollerLocked()
	}
	m.mu.Unlock()

	if stopCancel != nil {
		stopCancel()
	}
	if payload != nil {
		m.emit(*payload)
	}
}

// RefreshNow polls active sessions, merges Layer 1 and Layer 2, detects pending decisions,
// and invokes OnUpdate only when semantic session state changes.
func (m *LiveMonitor) RefreshNow(ctx context.Context) {
	if m == nil || m.isClosed() {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	m.refreshMu.Lock()
	defer m.refreshMu.Unlock()

	if m.isClosed() || ctx.Err() != nil {
		return
	}

	recs, err := m.manager.sessions.List()
	if err != nil {
		return
	}

	projectNames := m.loadProjectNames()
	activeSet := make(map[string]struct{}, len(recs))
	var runningRecs []SessionRecord
	for _, rec := range recs {
		activeSet[rec.ID] = struct{}{}
		if m.manager.lookupActive(rec.ID) != nil {
			runningRecs = append(runningRecs, rec)
		}
	}

	// Prune states whose sessions disappeared from store.
	var removedIDs []string
	m.mu.Lock()
	for id := range m.states {
		if _, ok := activeSet[id]; !ok {
			delete(m.states, id)
			removedIDs = append(removedIDs, id)
		}
	}
	sort.Strings(removedIDs)
	m.mu.Unlock()

	var changed []LiveSnapshot
	for _, rec := range runningRecs {
		if ctx.Err() != nil || m.isClosed() {
			break
		}
		snap, didChange := m.evaluateAndStore(ctx, rec, true, projectNames[rec.ProjectID])
		if didChange {
			changed = append(changed, snap)
		}
	}

	var stopCancel context.CancelFunc
	var payload *LiveEventPayload
	m.mu.Lock()
	if !m.manager.HasRunning() {
		stopCancel = m.detachPollerLocked()
	}
	if !m.closed && (len(changed) > 0 || len(removedIDs) > 0) {
		p := m.buildEventLocked(changed, removedIDs)
		payload = &p
	}
	m.mu.Unlock()

	if stopCancel != nil {
		stopCancel()
	}
	if payload != nil {
		m.emit(*payload)
	}
}

// LiveSnapshot returns an up-to-date read-only snapshot for sessionID on demand.
func (m *LiveMonitor) LiveSnapshot(ctx context.Context, sessionID string) (LiveSnapshot, error) {
	if m == nil {
		return LiveSnapshot{}, errors.New("LiveMonitor no inicializado")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	rec, err := m.manager.sessions.Get(sessionID)
	if err != nil {
		return LiveSnapshot{}, err
	}
	projectNames := m.loadProjectNames()
	running := m.manager.lookupActive(rec.ID) != nil
	snap, _ := m.evaluateAndStore(ctx, rec, running, projectNames[rec.ProjectID])
	return snap, nil
}

// WorktreeFileDiff validates sessionID and delegates bounded diff reading to ReadWorktreeFileDiff.
func (m *LiveMonitor) WorktreeFileDiff(ctx context.Context, sessionID, relPath string) (WorktreeFileDiff, error) {
	if m == nil {
		return WorktreeFileDiff{}, errors.New("LiveMonitor no inicializado")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	rec, err := m.manager.sessions.Get(sessionID)
	if err != nil {
		return WorktreeFileDiff{}, err
	}
	return ReadWorktreeFileDiff(ctx, m.manager.worktreesRoot, rec.WorktreePath, relPath)
}

// PendingDecisions returns a sorted snapshot of all active pending decisions across sessions.
func (m *LiveMonitor) PendingDecisions() []PendingDecision {
	if m == nil {
		return []PendingDecision{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.collectPendingLocked()
}

// IsPolling reports whether the periodic background poller is running.
func (m *LiveMonitor) IsPolling() bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.polling
}

// Close stops background polling cleanly and waits for the goroutine to exit. Calling Close twice is safe.
func (m *LiveMonitor) Close() {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.closed = true
	cancel := m.detachPollerLocked()
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	m.wg.Wait()
}

func (m *LiveMonitor) ensurePollerLocked() {
	if m.closed || m.polling || !m.manager.HasRunning() {
		return
	}
	pctx, cancel := context.WithCancel(context.Background())
	m.polling = true
	m.pollerCancel = cancel
	m.wg.Add(1)
	go m.runPoller(pctx)
}

func (m *LiveMonitor) detachPollerLocked() context.CancelFunc {
	cancel := m.pollerCancel
	m.pollerCancel = nil
	m.polling = false
	return cancel
}

func (m *LiveMonitor) runPoller(ctx context.Context) {
	defer m.wg.Done()
	ticker := time.NewTicker(m.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if m.isClosed() || !m.manager.HasRunning() {
				m.mu.Lock()
				cancel := m.detachPollerLocked()
				m.mu.Unlock()
				if cancel != nil {
					cancel()
				}
				return
			}
			m.RefreshNow(ctx)
		}
	}
}

func (m *LiveMonitor) evaluateAndStore(ctx context.Context, rec SessionRecord, running bool, projectName string) (LiveSnapshot, bool) {
	now := m.now().UTC()

	// Prepare or fetch adapter reader without holding m.mu across I/O.
	m.mu.Lock()
	st := m.ensureStateLocked(rec.ID)
	st.rec = rec
	if st.adapter == nil {
		st.adapter = NewLiveAdapterReader(rec.Client, rec.WorktreePath, rec.CreatedAt, m.adapters)
	}
	adapter := st.adapter
	ptyTail := st.ptyTail
	lastOutputAt := st.lastOutputAt
	lastInputAt := st.lastInputAt
	suppressedKey := st.suppressedAdapterKey
	prevPending := cloneSessionPendingDecision(st.pending)
	m.mu.Unlock()

	files, err := ListWorktreeChanges(ctx, m.manager.worktreesRoot, rec.WorktreePath)
	filesError := ""
	if err != nil {
		// An empty list alone would claim there is nothing to review.
		filesError = sanitizeLiveSummary(err.Error(), maxSummaryRunes)
	}
	if err != nil || files == nil {
		files = []WorktreeFileChange{}
	}
	ttpPlan, _ := ReadWorktreeTTPPlan(ctx, m.manager.worktreesRoot, rec.WorktreePath)
	if ctx.Err() != nil {
		// The app stopped the read, so it says nothing about the worktree.
		m.mu.Lock()
		prev := m.ensureStateLocked(rec.ID).snapshot
		m.mu.Unlock()
		if prev != nil {
			return cloneLiveSnapshot(*prev), false
		}
	}

	var adapterUp LiveAdapterUpdate
	if adapter != nil {
		adapterUp = adapter.Poll()
	} else {
		adapterUp = LiveAdapterUpdate{Source: rec.Client, SourceStatus: AdapterStatusUnavailable}
	}

	// Merge Layer 2 (adapter) and Layer 1 (worktree-ttp) respecting fallback rules.
	planSource := PlanSourceNone
	focus := ""
	boardPath := ttpPlan.BoardPath
	var steps []LivePlanStep

	if len(adapterUp.Steps) > 0 || (adapterUp.SourceStatus == AdapterStatusActive && adapterUp.Focus != "") {
		planSource = adapter.client
		focus = adapterUp.Focus
		steps = cloneLivePlanSteps(adapterUp.Steps)
	}
	if len(steps) == 0 && ttpPlan.Found {
		planSource = PlanSourceWorktreeTTP
		if focus == "" {
			focus = ttpPlan.Focus
		}
		steps = cloneLivePlanSteps(ttpPlan.Steps)
	}
	if steps == nil {
		steps = []LivePlanStep{}
	}

	// Detect pending decisions only while session process is running.
	var nextPending *PendingDecision
	newSuppressedKey := suppressedKey
	if running {
		if adapterUp.PendingDecision == nil {
			newSuppressedKey = ""
		} else {
			candKey := decisionKey(PendingDecisionSourceAdapter, adapterUp.PendingDecision.ID, adapterUp.PendingDecision.Kind, adapterUp.PendingDecision.Summary)
			if suppressedKey != "" && candKey == suppressedKey {
				// Still waiting for CLI to flush output after user Write; keep suppressed.
			} else {
				newSuppressedKey = ""
				if projectName == "" {
					projectName = rec.ProjectID
				}
				nextPending = &PendingDecision{
					ID:           adapterUp.PendingDecision.ID,
					SessionID:    rec.ID,
					ProjectID:    rec.ProjectID,
					ProjectName:  projectName,
					SessionTitle: rec.Title,
					Client:       rec.Client,
					Branch:       rec.Branch,
					Source:       PendingDecisionSourceAdapter,
					Kind:         adapterUp.PendingDecision.Kind,
					Summary:      sanitizeLiveSummary(adapterUp.PendingDecision.Summary, maxSummaryRunes),
					DetectedAt:   now,
				}
			}
		}

		if nextPending == nil {
			if kind, summary, matched := detectPTYHeuristic(ptyTail, lastOutputAt, lastInputAt, now, m.quietThreshold); matched {
				if projectName == "" {
					projectName = rec.ProjectID
				}
				nextPending = &PendingDecision{
					ID:           heuristicDecisionID(kind, summary),
					SessionID:    rec.ID,
					ProjectID:    rec.ProjectID,
					ProjectName:  projectName,
					SessionTitle: rec.Title,
					Client:       rec.Client,
					Branch:       rec.Branch,
					Source:       PendingDecisionSourcePTY,
					Kind:         kind,
					Summary:      summary,
					DetectedAt:   now,
				}
			}
		}
	} else {
		newSuppressedKey = ""
	}

	// Preserve DetectedAt if same pending decision stays active across refreshes.
	if nextPending != nil && prevPending != nil &&
		decisionKey(nextPending.Source, nextPending.ID, nextPending.Kind, nextPending.Summary) ==
			decisionKey(prevPending.Source, prevPending.ID, prevPending.Kind, prevPending.Summary) {
		nextPending.DetectedAt = prevPending.DetectedAt
	}

	snap := LiveSnapshot{
		SessionID:       rec.ID,
		ProjectID:       rec.ProjectID,
		PlanSource:      planSource,
		SourceStatus:    adapterUp.SourceStatus,
		SourceCause:     adapterUp.SourceCause,
		Focus:           focus,
		BoardPath:       boardPath,
		Steps:           steps,
		Files:           files,
		FilesError:      filesError,
		PendingDecision: cloneSessionPendingDecision(nextPending),
		UpdatedAt:       now,
	}
	newHash := computeSnapshotHash(snap)

	m.mu.Lock()
	cur := m.ensureStateLocked(rec.ID)
	// Do not re-apply suppressed or cleared decisions if NotifyWrite/NotifyExit occurred during slow I/O.
	if (!lastInputAt.IsZero() && cur.lastInputAt.After(lastInputAt)) || !running {
		if !cur.lastInputAt.IsZero() && cur.lastInputAt.After(lastInputAt) {
			if nextPending != nil && nextPending.Source == PendingDecisionSourceAdapter {
				newSuppressedKey = decisionKey(nextPending.Source, nextPending.ID, nextPending.Kind, nextPending.Summary)
			}
			nextPending = nil
			snap.PendingDecision = nil
			newHash = computeSnapshotHash(snap)
		}
	}
	cur.suppressedAdapterKey = newSuppressedKey
	cur.pending = cloneSessionPendingDecision(nextPending)
	didChange := cur.lastHash != newHash
	if didChange {
		cp := cloneLiveSnapshot(snap)
		cur.snapshot = &cp
		cur.lastHash = newHash
	} else if cur.snapshot != nil {
		snap = cloneLiveSnapshot(*cur.snapshot)
	}
	m.mu.Unlock()

	return snap, didChange
}

func (m *LiveMonitor) ensureStateLocked(sessionID string) *sessionLiveState {
	st, ok := m.states[sessionID]
	if !ok {
		st = &sessionLiveState{}
		m.states[sessionID] = st
	}
	return st
}

func (m *LiveMonitor) collectPendingLocked() []PendingDecision {
	out := make([]PendingDecision, 0, len(m.states))
	for _, st := range m.states {
		if st.pending != nil {
			out = append(out, *cloneSessionPendingDecision(st.pending))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].DetectedAt.Equal(out[j].DetectedAt) {
			return out[i].DetectedAt.Before(out[j].DetectedAt)
		}
		return out[i].SessionID < out[j].SessionID
	})
	return out
}

func (m *LiveMonitor) buildEventLocked(snapshots []LiveSnapshot, removedIDs []string) LiveEventPayload {
	outSnaps := make([]LiveSnapshot, len(snapshots))
	for i := range snapshots {
		outSnaps[i] = cloneLiveSnapshot(snapshots[i])
	}
	var outRemoved []string
	if len(removedIDs) > 0 {
		outRemoved = append([]string(nil), removedIDs...)
	}
	return LiveEventPayload{
		Snapshots:         outSnaps,
		PendingDecisions:  m.collectPendingLocked(),
		RemovedSessionIDs: outRemoved,
	}
}

func (m *LiveMonitor) emit(payload LiveEventPayload) {
	if m.onUpdate == nil || m.isClosed() {
		return
	}
	m.onUpdate(payload)
}

func (m *LiveMonitor) isClosed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.closed
}

func (m *LiveMonitor) loadProjectNames() map[string]string {
	out := make(map[string]string)
	projs, err := m.manager.projects.List()
	if err != nil {
		return out
	}
	for _, p := range projs {
		out[p.ID] = p.Name
	}
	return out
}

func detectPTYHeuristic(ptyTail string, lastOutputAt, lastInputAt, now time.Time, quietThreshold time.Duration) (string, string, bool) {
	if ptyTail == "" || lastOutputAt.IsZero() {
		return "", "", false
	}
	if !lastInputAt.IsZero() && !lastOutputAt.After(lastInputAt) {
		return "", "", false
	}
	if now.Sub(lastOutputAt) < quietThreshold {
		return "", "", false
	}

	cleaned := ansiEscapeRegexp.ReplaceAllString(ptyTail, "")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", "\n")
	cleaned = strings.ReplaceAll(cleaned, "\r", "\n")
	lines := strings.Split(cleaned, "\n")

	lastLine := ""
	for i := len(lines) - 1; i >= 0; i-- {
		candidate := sanitizeLiveSummary(lines[i], maxSummaryRunes)
		if candidate != "" {
			lastLine = candidate
			break
		}
	}
	if lastLine == "" || isBareShellPrompt(lastLine) {
		return "", "", false
	}

	if approvalPromptRegexp.MatchString(lastLine) {
		return "approval", lastLine, true
	}
	if inputPromptRegexp.MatchString(lastLine) {
		return "input", lastLine, true
	}
	if isQuestionLine(lastLine) {
		return "question", lastLine, true
	}
	return "", "", false
}

func isBareShellPrompt(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || trimmed == "$" || trimmed == "#" || trimmed == "%" || trimmed == ">" {
		return true
	}
	if strings.HasPrefix(trimmed, "PS ") && strings.HasSuffix(trimmed, ">") && !strings.Contains(trimmed, "?") {
		return true
	}
	if (strings.HasSuffix(trimmed, "$") || strings.HasSuffix(trimmed, "#") || strings.HasSuffix(trimmed, ">")) && !strings.Contains(trimmed, "?") {
		return true
	}
	return false
}

func isQuestionLine(line string) bool {
	if !strings.HasSuffix(line, "?") {
		return false
	}
	lower := strings.ToLower(line)
	if strings.Contains(lower, "http://") || strings.Contains(lower, "https://") {
		return false
	}
	letters := 0
	for _, r := range line {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	return letters >= 3
}

func hasSubstantiveText(data string) bool {
	cleaned := ansiEscapeRegexp.ReplaceAllString(data, "")
	for _, r := range cleaned {
		if !unicode.IsControl(r) && !unicode.IsSpace(r) {
			return true
		}
	}
	return false
}

func appendBoundedTail(existing, chunk string, limit int) string {
	if limit <= 0 {
		return ""
	}
	combined := existing + chunk
	if len(combined) <= limit {
		return combined
	}
	start := len(combined) - limit
	for start < len(combined) && !utf8.RuneStart(combined[start]) {
		start++
	}
	return combined[start:]
}

func heuristicDecisionID(kind, summary string) string {
	sum := sha256.Sum256([]byte(kind + "\x00" + summary))
	return "pty-" + hex.EncodeToString(sum[:6])
}

func decisionKey(source, id, kind, summary string) string {
	return source + "|" + id + "|" + kind + "|" + summary
}

func computeSnapshotHash(snap LiveSnapshot) string {
	type hashPending struct {
		ID      string
		Source  string
		Kind    string
		Summary string
	}
	var hp *hashPending
	if snap.PendingDecision != nil {
		hp = &hashPending{
			ID:      snap.PendingDecision.ID,
			Source:  snap.PendingDecision.Source,
			Kind:    snap.PendingDecision.Kind,
			Summary: snap.PendingDecision.Summary,
		}
	}
	payload := struct {
		SessionID       string
		ProjectID       string
		PlanSource      string
		SourceStatus    AdapterSourceStatus
		SourceCause     string
		Focus           string
		BoardPath       string
		Steps           []LivePlanStep
		Files           []WorktreeFileChange
		FilesError      string
		PendingDecision *hashPending
	}{
		SessionID:       snap.SessionID,
		ProjectID:       snap.ProjectID,
		PlanSource:      snap.PlanSource,
		SourceStatus:    snap.SourceStatus,
		SourceCause:     snap.SourceCause,
		Focus:           snap.Focus,
		BoardPath:       snap.BoardPath,
		Steps:           snap.Steps,
		Files:           snap.Files,
		FilesError:      snap.FilesError,
		PendingDecision: hp,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return fmt.Sprintf("%s|%s", snap.SessionID, snap.PlanSource)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func cloneLiveSnapshot(s LiveSnapshot) LiveSnapshot {
	cp := s
	if s.Steps != nil {
		cp.Steps = make([]LivePlanStep, len(s.Steps))
		copy(cp.Steps, s.Steps)
	} else {
		cp.Steps = []LivePlanStep{}
	}
	if s.Files != nil {
		cp.Files = make([]WorktreeFileChange, len(s.Files))
		copy(cp.Files, s.Files)
	} else {
		cp.Files = []WorktreeFileChange{}
	}
	cp.PendingDecision = cloneSessionPendingDecision(s.PendingDecision)
	return cp
}

func cloneSessionPendingDecision(d *PendingDecision) *PendingDecision {
	if d == nil {
		return nil
	}
	cp := *d
	return &cp
}
