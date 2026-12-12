package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// LiveCodexDirEnv overrides the Codex CLI state directory for live monitoring.
	LiveCodexDirEnv = "CHULI_LIVE_CODEX_DIR"
	// LiveClaudeDirEnv overrides the Claude Code state directory for live monitoring.
	LiveClaudeDirEnv = "CHULI_LIVE_CLAUDE_DIR"
	// LiveAGYDirEnv overrides the AGY CLI state directory for live monitoring.
	LiveAGYDirEnv = "CHULI_LIVE_AGY_DIR"

	defaultMaxReadBytesPerTick int64 = 256 * 1024
	maxSummaryRunes                  = 200
)

// AdapterSourceStatus describes the health of a client CLI log adapter.
type AdapterSourceStatus string

const (
	AdapterStatusActive      AdapterSourceStatus = "active"
	AdapterStatusDegraded    AdapterSourceStatus = "degraded"
	AdapterStatusUnavailable AdapterSourceStatus = "unavailable"
)

// LiveAdapterConfig configures directories and safety caps for log polling.
type LiveAdapterConfig struct {
	CodexDir            string
	ClaudeDir           string
	AGYDir              string
	MaxReadBytesPerTick int64
}

// AdapterPendingDecision holds sanitized metadata about a pending CLI question/decision.
type AdapterPendingDecision struct {
	ID      string `json:"id,omitempty"`
	Kind    string `json:"kind"`
	Summary string `json:"summary"`
}

// LiveAdapterUpdate represents the incremental state emitted by a single Poll call.
type LiveAdapterUpdate struct {
	Source          string                  `json:"source"`
	SourceStatus    AdapterSourceStatus     `json:"sourceStatus"`
	SourceCause     string                  `json:"sourceCause,omitempty"`
	Focus           string                  `json:"focus,omitempty"`
	Steps           []LivePlanStep          `json:"steps,omitempty"`
	StepsUpdated    bool                    `json:"stepsUpdated,omitempty"`
	PendingDecision *AdapterPendingDecision `json:"pendingDecision,omitempty"`
	LogPath         string                  `json:"logPath,omitempty"`
	Offset          int64                   `json:"offset"`
}

// LiveAdapterReader incrementally tails a single CLI session log matching a worktree.
type LiveAdapterReader struct {
	client       string
	worktreePath string
	createdAt    time.Time
	cfg          LiveAdapterConfig

	baseDir  string
	logPath  string
	offset   int64
	hasState bool

	focus           string
	steps           []LivePlanStep
	pendingDecision *AdapterPendingDecision
}

var (
	ansiEscapeRegexp = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[@-Z\\-_]`)
	errUnknownSchema = errors.New("unknown log envelope schema")
)

// NewLiveAdapterReader builds an incremental read-only reader for the given CLI client and worktree.
func NewLiveAdapterReader(client, worktreePath string, createdAt time.Time, cfg LiveAdapterConfig) *LiveAdapterReader {
	if cfg.MaxReadBytesPerTick <= 0 {
		cfg.MaxReadBytesPerTick = defaultMaxReadBytesPerTick
	}
	normalizedClient := strings.ToLower(strings.TrimSpace(client))
	return &LiveAdapterReader{
		client:       normalizedClient,
		worktreePath: filepath.Clean(strings.TrimSpace(worktreePath)),
		createdAt:    createdAt,
		cfg:          cfg,
		baseDir:      resolveAdapterBaseDir(normalizedClient, cfg),
	}
}

// Poll inspects the client's log directory (if needed) and reads newly appended JSONL lines.
func (r *LiveAdapterReader) Poll() LiveAdapterUpdate {
	if r == nil {
		return LiveAdapterUpdate{SourceStatus: AdapterStatusUnavailable, SourceCause: "adaptador no inicializado"}
	}
	update := LiveAdapterUpdate{
		Source: r.client,
	}

	if r.client != ClientCodex && r.client != ClientClaude && r.client != ClientAGY {
		update.SourceStatus = AdapterStatusUnavailable
		update.SourceCause = fmt.Sprintf("cliente %q sin adaptador de logs", r.client)
		return update
	}
	if r.baseDir == "" || !isSafeExistingDir(r.baseDir) {
		update.SourceStatus = AdapterStatusUnavailable
		update.SourceCause = "directorio de logs no disponible"
		return update
	}

	if r.logPath == "" {
		found := r.discoverMatchingLog()
		if found == "" {
			update.SourceStatus = AdapterStatusUnavailable
			update.SourceCause = "no se encontró log asociado al worktree"
			return update
		}
		r.logPath = found
		r.offset = 0
	}

	if !isAllowedLogFile(r.client, r.baseDir, r.logPath) {
		r.logPath = ""
		r.offset = 0
		return r.degradedOrUnavailable("ruta de log rechazada por guardas de seguridad")
	}

	lines, nextOffset, partialEOF, readErr := readIncrementalLines(r.logPath, r.offset, r.cfg.MaxReadBytesPerTick)
	if readErr != nil {
		if errors.Is(readErr, os.ErrNotExist) {
			r.logPath = ""
			r.offset = 0
		}
		return r.degradedOrUnavailable(readErr.Error())
	}

	r.offset = nextOffset
	var causes []string
	if partialEOF {
		causes = append(causes, "línea JSONL incompleta al final del archivo")
	}

	stepsUpdated := false
	for _, line := range lines {
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			continue
		}
		changedSteps, err := r.applyLine(trimmed)
		if err != nil {
			causes = append(causes, err.Error())
			continue
		}
		r.hasState = true
		if changedSteps {
			stepsUpdated = true
		}
	}

	update.LogPath = r.logPath
	update.Offset = r.offset
	update.Focus = r.focus
	update.Steps = cloneLivePlanSteps(r.steps)
	update.StepsUpdated = stepsUpdated
	update.PendingDecision = clonePendingDecision(r.pendingDecision)
	if len(causes) > 0 {
		update.SourceStatus = AdapterStatusDegraded
		update.SourceCause = sanitizeLiveSummary(strings.Join(causes, "; "), maxSummaryRunes)
		return update
	}
	update.SourceStatus = AdapterStatusActive
	return update
}

func (r *LiveAdapterReader) degradedOrUnavailable(cause string) LiveAdapterUpdate {
	status := AdapterStatusUnavailable
	if r.hasState {
		status = AdapterStatusDegraded
	}
	return LiveAdapterUpdate{
		Source:          r.client,
		SourceStatus:    status,
		SourceCause:     sanitizeLiveSummary(cause, maxSummaryRunes),
		Focus:           r.focus,
		Steps:           cloneLivePlanSteps(r.steps),
		PendingDecision: clonePendingDecision(r.pendingDecision),
		LogPath:         r.logPath,
		Offset:          r.offset,
	}
}

func resolveAdapterBaseDir(client string, cfg LiveAdapterConfig) string {
	switch client {
	case ClientCodex:
		if v := strings.TrimSpace(cfg.CodexDir); v != "" {
			return filepath.Clean(v)
		}
		if v := strings.TrimSpace(os.Getenv(LiveCodexDirEnv)); v != "" {
			return filepath.Clean(v)
		}
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, ".codex")
		}
	case ClientClaude:
		if v := strings.TrimSpace(cfg.ClaudeDir); v != "" {
			return filepath.Clean(v)
		}
		if v := strings.TrimSpace(os.Getenv(LiveClaudeDirEnv)); v != "" {
			return filepath.Clean(v)
		}
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, ".claude")
		}
	case ClientAGY:
		if v := strings.TrimSpace(cfg.AGYDir); v != "" {
			return filepath.Clean(v)
		}
		if v := strings.TrimSpace(os.Getenv(LiveAGYDirEnv)); v != "" {
			return filepath.Clean(v)
		}
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, ".gemini", "antigravity")
		}
	}
	return ""
}

func isSafeExistingDir(dir string) bool {
	info, err := os.Lstat(dir)
	if err != nil {
		return false
	}
	if !info.IsDir() || info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return false
	}
	return true
}

func isAllowedLogFile(client, baseDir, candidatePath string) bool {
	if baseDir == "" || candidatePath == "" {
		return false
	}
	cleanBase := filepath.Clean(baseDir)
	cleanCandidate := filepath.Clean(candidatePath)

	rel, err := filepath.Rel(cleanBase, cleanCandidate)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return false
	}
	if !strings.EqualFold(filepath.Ext(cleanCandidate), ".jsonl") {
		return false
	}

	baseName := strings.ToLower(filepath.Base(cleanCandidate))
	if isCredentialFilename(baseName) {
		return false
	}
	if client == ClientAGY && baseName != "transcript.jsonl" {
		return false
	}

	if !isSafeExistingDir(cleanBase) {
		return false
	}

	parts := strings.Split(rel, string(os.PathSeparator))
	cur := cleanBase
	for i, part := range parts {
		if part == "" || part == "." {
			continue
		}
		lowerPart := strings.ToLower(part)
		if isCredentialFilename(lowerPart) {
			return false
		}
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		if err != nil {
			return false
		}
		if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return false
		}
		if i < len(parts)-1 {
			if !info.IsDir() {
				return false
			}
		} else if !info.Mode().IsRegular() {
			return false
		}
	}
	return true
}

func isCredentialFilename(lowerName string) bool {
	if strings.HasPrefix(lowerName, ".env") || strings.Contains(lowerName, ".env.") {
		return true
	}
	blockedSubstrings := []string{
		"auth",
		"credential",
		"secret",
		"token",
		"password",
		"passwd",
		"apikey",
		"api_key",
		"api-key",
		"private_key",
		"private-key",
	}
	for _, sub := range blockedSubstrings {
		if strings.Contains(lowerName, sub) {
			return true
		}
	}
	stem := strings.TrimSuffix(lowerName, filepath.Ext(lowerName))
	for _, part := range strings.FieldsFunc(stem, func(r rune) bool {
		return r == '.' || r == '_' || r == '-'
	}) {
		if part == "key" || part == "keys" {
			return true
		}
	}
	return false
}

type logCandidate struct {
	path    string
	modTime time.Time
}

func (r *LiveAdapterReader) discoverMatchingLog() string {
	scanRoot := r.preferredScanRoot()
	if !isSafeExistingDir(scanRoot) {
		return ""
	}

	var candidates []logCandidate
	cutoff := time.Time{}
	if !r.createdAt.IsZero() {
		cutoff = r.createdAt.Add(-10 * time.Minute)
	}

	_ = filepath.WalkDir(scanRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path != scanRoot {
			info, lerr := os.Lstat(path)
			if lerr != nil || info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				if isCredentialFilename(strings.ToLower(d.Name())) {
					return filepath.SkipDir
				}
				return nil
			}
			if !info.Mode().IsRegular() {
				return nil
			}
			if !isAllowedLogFile(r.client, r.baseDir, path) {
				return nil
			}
			if !cutoff.IsZero() && info.ModTime().Before(cutoff) {
				return nil
			}
			candidates = append(candidates, logCandidate{path: path, modTime: info.ModTime()})
		}
		return nil
	})

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].modTime.After(candidates[j].modTime)
	})

	for _, c := range candidates {
		if r.fileMatchesWorktree(c.path) {
			return c.path
		}
	}
	return ""
}

func (r *LiveAdapterReader) preferredScanRoot() string {
	switch r.client {
	case ClientCodex:
		sessions := filepath.Join(r.baseDir, "sessions")
		if isSafeExistingDir(sessions) {
			return sessions
		}
	case ClientClaude:
		projects := filepath.Join(r.baseDir, "projects")
		if isSafeExistingDir(projects) {
			return projects
		}
	case ClientAGY:
		brain := filepath.Join(r.baseDir, "brain")
		if isSafeExistingDir(brain) {
			return brain
		}
	}
	return r.baseDir
}

func (r *LiveAdapterReader) fileMatchesWorktree(path string) bool {
	if !isAllowedLogFile(r.client, r.baseDir, path) {
		return false
	}
	lines, _, _, err := readIncrementalLines(path, 0, r.cfg.MaxReadBytesPerTick)
	if err != nil {
		return false
	}
	limit := len(lines)
	if limit > 32 {
		limit = 32
	}
	for i := 0; i < limit; i++ {
		trimmed := bytes.TrimSpace(lines[i])
		if len(trimmed) == 0 {
			continue
		}
		if r.lineMatchesWorktree(trimmed) {
			return true
		}
	}
	return false
}

func (r *LiveAdapterReader) lineMatchesWorktree(line []byte) bool {
	if r.worktreePath == "" {
		return false
	}
	switch r.client {
	case ClientCodex:
		var env struct {
			Type    string `json:"type"`
			CWD     string `json:"cwd"`
			Payload struct {
				CWD string `json:"cwd"`
			} `json:"payload"`
		}
		if err := json.Unmarshal(line, &env); err != nil {
			return false
		}
		if env.Payload.CWD != "" && sameCleanPath(env.Payload.CWD, r.worktreePath) {
			return true
		}
		if env.CWD != "" && sameCleanPath(env.CWD, r.worktreePath) {
			return true
		}
	case ClientClaude:
		var env struct {
			CWD     string `json:"cwd"`
			Payload struct {
				CWD string `json:"cwd"`
			} `json:"payload"`
		}
		if err := json.Unmarshal(line, &env); err != nil {
			return false
		}
		if env.CWD != "" && sameCleanPath(env.CWD, r.worktreePath) {
			return true
		}
		if env.Payload.CWD != "" && sameCleanPath(env.Payload.CWD, r.worktreePath) {
			return true
		}
	case ClientAGY:
		var env struct {
			CWD          string   `json:"cwd"`
			Workspace    string   `json:"workspace"`
			WorktreePath string   `json:"worktreePath"`
			Workspaces   []string `json:"workspaces"`
			Content      string   `json:"content"`
		}
		if err := json.Unmarshal(line, &env); err != nil {
			return false
		}
		for _, cand := range append([]string{env.CWD, env.Workspace, env.WorktreePath}, env.Workspaces...) {
			if cand != "" && sameCleanPath(cand, r.worktreePath) {
				return true
			}
		}
		if env.Content != "" && contentMentionsPath(env.Content, r.worktreePath) {
			return true
		}
	}
	return false
}

func contentMentionsPath(content, targetPath string) bool {
	cleanTarget := filepath.Clean(targetPath)
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "- "))
		line = strings.Trim(line, "`\"'")
		if line != "" && sameCleanPath(line, cleanTarget) {
			return true
		}
		for _, field := range strings.Fields(rawLine) {
			cleaned := strings.Trim(field, "`\"',;")
			if cleaned != "" && sameCleanPath(cleaned, cleanTarget) {
				return true
			}
		}
	}
	return false
}

func readIncrementalLines(path string, offset, maxBytes int64) ([][]byte, int64, bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, offset, false, err
	}
	if !info.Mode().IsRegular() || info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return nil, offset, false, fmt.Errorf("archivo de log inválido")
	}

	fileSize := info.Size()
	if fileSize < offset {
		offset = 0
	}
	if fileSize == offset {
		return nil, offset, false, nil
	}

	toRead := fileSize - offset
	capped := false
	if maxBytes > 0 && toRead > maxBytes {
		toRead = maxBytes
		capped = true
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, offset, false, err
	}
	defer f.Close()

	if fInfo, statErr := f.Stat(); statErr != nil || !fInfo.Mode().IsRegular() {
		return nil, offset, false, fmt.Errorf("el archivo abierto no es regular")
	}

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, offset, false, err
	}
	buf := make([]byte, toRead)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, offset, false, err
	}
	buf = buf[:n]

	lastNL := bytes.LastIndexByte(buf, '\n')
	if lastNL == -1 {
		if capped {
			// Single line exceeds MaxReadBytesPerTick: advance past cap to avoid wedging forever.
			return nil, offset + int64(len(buf)), true, nil
		}
		return nil, offset, true, nil
	}

	complete := buf[:lastNL]
	nextOffset := offset + int64(lastNL+1)
	partialEOF := lastNL < len(buf)-1 && !capped

	rawLines := bytes.Split(complete, []byte{'\n'})
	lines := make([][]byte, 0, len(rawLines))
	for _, rl := range rawLines {
		rl = bytes.TrimSuffix(rl, []byte{'\r'})
		lines = append(lines, rl)
	}
	return lines, nextOffset, partialEOF, nil
}

func (r *LiveAdapterReader) applyLine(line []byte) (bool, error) {
	switch r.client {
	case ClientCodex:
		return r.applyCodexLine(line)
	case ClientClaude:
		return r.applyClaudeLine(line)
	case ClientAGY:
		return r.applyAGYLine(line)
	default:
		return false, errUnknownSchema
	}
}

func (r *LiveAdapterReader) applyCodexLine(line []byte) (bool, error) {
	var env struct {
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(line, &env); err != nil {
		return false, fmt.Errorf("línea JSONL inválida")
	}
	switch env.Type {
	case "session_meta", "turn_context", "compacted", "turn_aborted":
		return false, nil
	case "event_msg":
		var msg struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(env.Payload, &msg); err != nil {
			return false, fmt.Errorf("payload event_msg inválido")
		}
		if msg.Type == "user_message" {
			r.pendingDecision = nil
		}
		return false, nil
	case "response_item":
		var item struct {
			Type      string          `json:"type"`
			Role      string          `json:"role"`
			Name      string          `json:"name"`
			CallID    string          `json:"call_id"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(env.Payload, &item); err != nil {
			return false, fmt.Errorf("payload response_item inválido")
		}
		switch item.Type {
		case "function_call", "custom_tool_call":
			return r.applyCodexToolCall(item.Name, item.CallID, item.Arguments)
		case "function_call_output", "custom_tool_call_output":
			if r.pendingDecision != nil && (item.CallID == "" || r.pendingDecision.ID == item.CallID) {
				r.pendingDecision = nil
			}
			return false, nil
		case "message":
			if item.Role == "user" {
				r.pendingDecision = nil
			}
			return false, nil
		case "reasoning":
			return false, nil
		default:
			return false, fmt.Errorf("%w: response_item %s", errUnknownSchema, item.Type)
		}
	default:
		return false, fmt.Errorf("%w: %s", errUnknownSchema, env.Type)
	}
}

func (r *LiveAdapterReader) applyCodexToolCall(name, callID string, rawArgs json.RawMessage) (bool, error) {
	switch name {
	case "update_plan":
		argsBytes := unwrapJSONStringOrObject(rawArgs)
		var args struct {
			Explanation string `json:"explanation"`
			Plan        []struct {
				Step   string `json:"step"`
				Title  string `json:"title"`
				Status string `json:"status"`
			} `json:"plan"`
		}
		if err := json.Unmarshal(argsBytes, &args); err != nil {
			return false, fmt.Errorf("argumentos de update_plan inválidos")
		}
		if focus := sanitizeLiveSummary(args.Explanation, maxSummaryRunes); focus != "" {
			r.focus = focus
		}
		steps := make([]LivePlanStep, 0, len(args.Plan))
		for _, p := range args.Plan {
			title := sanitizeLiveSummary(firstNonEmpty(p.Step, p.Title), maxSummaryRunes)
			if title == "" {
				continue
			}
			steps = append(steps, LivePlanStep{
				Title:  title,
				Status: normalizeLiveStepStatus(p.Status),
			})
		}
		r.steps = steps
		return true, nil
	case "ask_user_question", "request_user_input":
		summary := extractQuestionSummary(unwrapJSONStringOrObject(rawArgs))
		if summary == "" {
			summary = "Pregunta pendiente del agente"
		}
		r.pendingDecision = &AdapterPendingDecision{
			ID:      callID,
			Kind:    "question",
			Summary: sanitizeLiveSummary(summary, maxSummaryRunes),
		}
		return false, nil
	default:
		return false, nil
	}
}

func (r *LiveAdapterReader) applyClaudeLine(line []byte) (bool, error) {
	var env struct {
		Type    string `json:"type"`
		Message struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(line, &env); err != nil {
		return false, fmt.Errorf("línea JSONL inválida")
	}
	switch env.Type {
	case "system", "custom-title", "mode", "permission-mode", "queue-operation", "last-prompt", "attachment", "summary", "progress":
		return false, nil
	case "user":
		if len(env.Message.Content) == 0 {
			return false, nil
		}
		var textContent string
		if json.Unmarshal(env.Message.Content, &textContent) == nil && strings.TrimSpace(textContent) != "" {
			r.pendingDecision = nil
			return false, nil
		}
		var blocks []struct {
			Type      string `json:"type"`
			ToolUseID string `json:"tool_use_id"`
		}
		if err := json.Unmarshal(env.Message.Content, &blocks); err == nil {
			for _, b := range blocks {
				if b.Type == "tool_result" && r.pendingDecision != nil && (b.ToolUseID == "" || r.pendingDecision.ID == b.ToolUseID) {
					r.pendingDecision = nil
				}
			}
		}
		return false, nil
	case "assistant":
		if len(env.Message.Content) == 0 {
			return false, nil
		}
		var blocks []struct {
			Type  string          `json:"type"`
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Text  string          `json:"text"`
			Input json.RawMessage `json:"input"`
		}
		if err := json.Unmarshal(env.Message.Content, &blocks); err != nil {
			var str string
			if json.Unmarshal(env.Message.Content, &str) == nil {
				return false, nil
			}
			return false, fmt.Errorf("contenido assistant inválido")
		}
		stepsUpdated := false
		for _, b := range blocks {
			switch b.Type {
			case "text":
				if r.focus == "" {
					if focus := sanitizeLiveSummary(b.Text, maxSummaryRunes); focus != "" {
						r.focus = focus
					}
				}
			case "tool_use":
				changed, err := r.applyClaudeToolUse(b.ID, b.Name, b.Input)
				if err != nil {
					return stepsUpdated, err
				}
				if changed {
					stepsUpdated = true
				}
			}
		}
		return stepsUpdated, nil
	default:
		return false, fmt.Errorf("%w: %s", errUnknownSchema, env.Type)
	}
}

func (r *LiveAdapterReader) applyClaudeToolUse(id, name string, input json.RawMessage) (bool, error) {
	switch name {
	case "TodoWrite":
		var args struct {
			Todos []struct {
				ID         string `json:"id"`
				Content    string `json:"content"`
				Status     string `json:"status"`
				ActiveForm string `json:"activeForm"`
			} `json:"todos"`
		}
		if err := json.Unmarshal(input, &args); err != nil {
			return false, fmt.Errorf("input TodoWrite inválido")
		}
		steps := make([]LivePlanStep, 0, len(args.Todos))
		activeFocus := ""
		for _, td := range args.Todos {
			title := sanitizeLiveSummary(td.Content, maxSummaryRunes)
			if title == "" {
				continue
			}
			status := normalizeLiveStepStatus(td.Status)
			if status == "in_progress" && activeFocus == "" {
				activeFocus = sanitizeLiveSummary(firstNonEmpty(td.ActiveForm, td.Content), maxSummaryRunes)
			}
			steps = append(steps, LivePlanStep{
				ID:     strings.TrimSpace(td.ID),
				Title:  title,
				Status: status,
			})
		}
		r.steps = steps
		if activeFocus != "" {
			r.focus = activeFocus
		}
		return true, nil
	case "mcp__ccd_turn__update_plan", "update_plan":
		return r.applyCodexToolCall("update_plan", id, input)
	case "TaskCreate":
		var args struct {
			ID         string `json:"id"`
			Subject    string `json:"subject"`
			ActiveForm string `json:"activeForm"`
		}
		if err := json.Unmarshal(input, &args); err != nil {
			return false, fmt.Errorf("input TaskCreate inválido")
		}
		title := sanitizeLiveSummary(args.Subject, maxSummaryRunes)
		if title == "" {
			return false, nil
		}
		r.steps = append(r.steps, LivePlanStep{
			ID:     firstNonEmpty(strings.TrimSpace(args.ID), strings.TrimSpace(id)),
			Title:  title,
			Status: "pending",
		})
		return true, nil
	case "TaskUpdate":
		var args struct {
			TaskID     string `json:"taskId"`
			Status     string `json:"status"`
			Subject    string `json:"subject"`
			ActiveForm string `json:"activeForm"`
		}
		if err := json.Unmarshal(input, &args); err != nil {
			return false, fmt.Errorf("input TaskUpdate inválido")
		}
		for i := range r.steps {
			if args.TaskID != "" && r.steps[i].ID == args.TaskID {
				if args.Status != "" {
					r.steps[i].Status = normalizeLiveStepStatus(args.Status)
				}
				if t := sanitizeLiveSummary(args.Subject, maxSummaryRunes); t != "" {
					r.steps[i].Title = t
				}
				if r.steps[i].Status == "in_progress" {
					if focus := sanitizeLiveSummary(firstNonEmpty(args.ActiveForm, r.steps[i].Title), maxSummaryRunes); focus != "" {
						r.focus = focus
					}
				}
				return true, nil
			}
		}
		return false, nil
	case "AskUserQuestion", "ask_user_question":
		summary := extractQuestionSummary(input)
		if summary == "" {
			summary = "Pregunta pendiente de Claude Code"
		}
		r.pendingDecision = &AdapterPendingDecision{
			ID:      id,
			Kind:    "question",
			Summary: sanitizeLiveSummary(summary, maxSummaryRunes),
		}
		return false, nil
	default:
		return false, nil
	}
}

func (r *LiveAdapterReader) applyAGYLine(line []byte) (bool, error) {
	var env struct {
		Type      string `json:"type"`
		ToolCalls []struct {
			ID        string          `json:"id"`
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		} `json:"tool_calls"`
	}
	if err := json.Unmarshal(line, &env); err != nil {
		return false, fmt.Errorf("línea JSONL inválida")
	}
	switch env.Type {
	case "SYSTEM_MESSAGE", "GENERIC":
		return false, nil
	case "USER_INPUT":
		r.pendingDecision = nil
		return false, nil
	case "PLANNER_RESPONSE":
		stepsUpdated := false
		for _, tc := range env.ToolCalls {
			switch tc.Name {
			case "update_focus":
				var args struct {
					Focus string `json:"focus"`
				}
				if err := json.Unmarshal(unwrapJSONStringOrObject(tc.Arguments), &args); err != nil {
					return stepsUpdated, fmt.Errorf("argumentos de update_focus inválidos")
				}
				if focus := sanitizeLiveSummary(args.Focus, maxSummaryRunes); focus != "" {
					r.focus = focus
				}
			case "update_steps":
				var args struct {
					Steps []struct {
						Title  string `json:"title"`
						Status string `json:"status"`
					} `json:"steps"`
				}
				if err := json.Unmarshal(unwrapJSONStringOrObject(tc.Arguments), &args); err != nil {
					return stepsUpdated, fmt.Errorf("argumentos de update_steps inválidos")
				}
				steps := make([]LivePlanStep, 0, len(args.Steps))
				for _, s := range args.Steps {
					title := sanitizeLiveSummary(s.Title, maxSummaryRunes)
					if title == "" {
						continue
					}
					steps = append(steps, LivePlanStep{
						Title:  title,
						Status: normalizeLiveStepStatus(s.Status),
					})
				}
				r.steps = steps
				stepsUpdated = true
			case "ask_question":
				summary := extractQuestionSummary(unwrapJSONStringOrObject(tc.Arguments))
				if summary == "" {
					summary = "Pregunta pendiente de AGY CLI"
				}
				r.pendingDecision = &AdapterPendingDecision{
					ID:      tc.ID,
					Kind:    "question",
					Summary: sanitizeLiveSummary(summary, maxSummaryRunes),
				}
			}
		}
		return stepsUpdated, nil
	default:
		return false, fmt.Errorf("%w: %s", errUnknownSchema, env.Type)
	}
}

func unwrapJSONStringOrObject(raw json.RawMessage) []byte {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			return []byte(s)
		}
	}
	return trimmed
}

func extractQuestionSummary(raw []byte) string {
	var q struct {
		Question  string `json:"question"`
		Prompt    string `json:"prompt"`
		Message   string `json:"message"`
		Questions []struct {
			Question string `json:"question"`
			Prompt   string `json:"prompt"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(raw, &q); err == nil {
		if q.Question != "" {
			return q.Question
		}
		if q.Prompt != "" {
			return q.Prompt
		}
		if q.Message != "" {
			return q.Message
		}
		for _, item := range q.Questions {
			if item.Question != "" {
				return item.Question
			}
			if item.Prompt != "" {
				return item.Prompt
			}
		}
	}
	return ""
}

func normalizeLiveStepStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "completed", "done":
		return "done"
	case "in_progress", "active", "running":
		return "in_progress"
	case "blocked", "failed", "error":
		return "blocked"
	case "skipped", "cancelled", "canceled":
		return "skipped"
	default:
		return "pending"
	}
}

func sanitizeLiveSummary(raw string, maxRunes int) string {
	cleaned := ansiEscapeRegexp.ReplaceAllString(raw, "")
	var b strings.Builder
	b.Grow(len(cleaned))
	prevSpace := true
	for _, r := range cleaned {
		if r == '\uFFFD' {
			continue
		}
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		b.WriteRune(r)
		prevSpace = false
	}
	out := strings.TrimSpace(b.String())
	if maxRunes <= 0 {
		return out
	}
	if utf8.RuneCountInString(out) <= maxRunes {
		return out
	}
	runes := []rune(out)
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return strings.TrimSpace(string(runes[:maxRunes-1])) + "…"
}

func cloneLivePlanSteps(steps []LivePlanStep) []LivePlanStep {
	if len(steps) == 0 {
		return nil
	}
	out := make([]LivePlanStep, len(steps))
	copy(out, steps)
	return out
}

func clonePendingDecision(d *AdapterPendingDecision) *AdapterPendingDecision {
	if d == nil {
		return nil
	}
	cp := *d
	return &cp
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
