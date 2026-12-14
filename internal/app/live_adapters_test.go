package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func appendJSONLine(t *testing.T, path string, line string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("open append %s: %v", path, err)
	}
	defer f.Close()
	if !strings.HasSuffix(line, "\n") {
		line += "\n"
	}
	if _, err := f.WriteString(line); err != nil {
		t.Fatalf("write line %s: %v", path, err)
	}
}

func appendRawText(t *testing.T, path string, raw string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("open append %s: %v", path, err)
	}
	defer f.Close()
	if _, err := f.WriteString(raw); err != nil {
		t.Fatalf("write raw %s: %v", path, err)
	}
}

func mustJSONString(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal json: %v", err)
	}
	return string(b)
}

func TestLiveAdaptersIncrementalCodexClaudeAndAGY(t *testing.T) {
	base := t.TempDir()
	worktreePath := filepath.Join(base, "worktree-feature")
	otherWorktree := filepath.Join(base, "other-worktree")
	if err := os.MkdirAll(worktreePath, 0o755); err != nil {
		t.Fatalf("mkdir worktree: %v", err)
	}
	if err := os.MkdirAll(otherWorktree, 0o755); err != nil {
		t.Fatalf("mkdir other worktree: %v", err)
	}
	createdAt := time.Now().Add(-1 * time.Minute)

	t.Run("codex incremental offset and plan/question lifecycle", func(t *testing.T) {
		codexDir := filepath.Join(base, "codex")
		wrongLog := filepath.Join(codexDir, "sessions", "2026", "05", "01", "rollout-other.jsonl")
		appendJSONLine(t, wrongLog, mustJSONString(t, map[string]any{
			"type": "session_meta",
			"payload": map[string]any{
				"cwd": otherWorktree,
			},
		}))
		appendJSONLine(t, wrongLog, mustJSONString(t, map[string]any{
			"type": "response_item",
			"payload": map[string]any{
				"type":      "function_call",
				"name":      "update_plan",
				"call_id":   "wrong-1",
				"arguments": mustJSONString(t, map[string]any{"explanation": "Wrong tree", "plan": []map[string]any{{"step": "Wrong", "status": "in_progress"}}}),
			},
		}))

		targetLog := filepath.Join(codexDir, "sessions", "2026", "05", "01", "rollout-target.jsonl")
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type": "session_meta",
			"payload": map[string]any{
				"cwd": worktreePath,
			},
		}))
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type": "response_item",
			"payload": map[string]any{
				"type":    "function_call",
				"name":    "update_plan",
				"call_id": "call-plan-1",
				"arguments": mustJSONString(t, map[string]any{
					"explanation": "Implementando parser incremental de Codex",
					"plan": []map[string]any{
						{"step": "Definir contratos", "status": "completed"},
						{"step": "Leer offset incremental", "status": "in_progress"},
						{"step": "Agregar tests negativos", "status": "pending"},
					},
				}),
			},
		}))

		reader := NewLiveAdapterReader(ClientCodex, worktreePath, createdAt, LiveAdapterConfig{CodexDir: codexDir})
		up1 := reader.Poll()
		if up1.Source != ClientCodex {
			t.Fatalf("Source = %q, want %q", up1.Source, ClientCodex)
		}
		if up1.SourceStatus != AdapterStatusActive {
			t.Fatalf("Poll 1 SourceStatus = %q (cause=%q), want active", up1.SourceStatus, up1.SourceCause)
		}
		if up1.LogPath != targetLog {
			t.Fatalf("Poll 1 LogPath = %q, want %q", up1.LogPath, targetLog)
		}
		if up1.Offset <= 0 {
			t.Fatalf("Poll 1 Offset = %d, want > 0", up1.Offset)
		}
		if up1.Focus != "Implementando parser incremental de Codex" {
			t.Fatalf("Poll 1 Focus = %q", up1.Focus)
		}
		if len(up1.Steps) != 3 {
			t.Fatalf("Poll 1 len(Steps) = %d, want 3", len(up1.Steps))
		}
		if up1.Steps[0].Status != "done" || up1.Steps[1].Status != "in_progress" || up1.Steps[2].Status != "pending" {
			t.Fatalf("Poll 1 mapped steps = %+v", up1.Steps)
		}
		if up1.PendingDecision != nil {
			t.Fatalf("Poll 1 PendingDecision = %+v, want nil", up1.PendingDecision)
		}

		// Poll 2: append pending question at new offset
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type": "response_item",
			"payload": map[string]any{
				"type":    "function_call",
				"name":    "ask_user_question",
				"call_id": "call-q-1",
				"arguments": mustJSONString(t, map[string]any{
					"question": "\x1b[33m¿Confirmamos usar offset por bytes?\x1b[0m\nCon soporte Windows.",
				}),
			},
		}))

		up2 := reader.Poll()
		if up2.SourceStatus != AdapterStatusActive {
			t.Fatalf("Poll 2 SourceStatus = %q (cause=%q), want active", up2.SourceStatus, up2.SourceCause)
		}
		if up2.Offset <= up1.Offset {
			t.Fatalf("Poll 2 Offset = %d <= Poll 1 %d", up2.Offset, up1.Offset)
		}
		if len(up2.Steps) != 3 {
			t.Fatalf("Poll 2 should preserve prior steps, got %d", len(up2.Steps))
		}
		if up2.PendingDecision == nil {
			t.Fatal("Poll 2 expected PendingDecision, got nil")
		}
		if up2.PendingDecision.ID != "call-q-1" || up2.PendingDecision.Kind != "question" {
			t.Fatalf("Poll 2 PendingDecision = %+v", up2.PendingDecision)
		}
		if strings.Contains(up2.PendingDecision.Summary, "\x1b") {
			t.Fatalf("Poll 2 Summary contains ANSI escape: %q", up2.PendingDecision.Summary)
		}

		// Poll 3: append function_call_output to resolve question
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type": "response_item",
			"payload": map[string]any{
				"type":    "function_call_output",
				"call_id": "call-q-1",
				"output":  "Sí, dale.",
			},
		}))

		up3 := reader.Poll()
		if up3.SourceStatus != AdapterStatusActive {
			t.Fatalf("Poll 3 SourceStatus = %q (cause=%q), want active", up3.SourceStatus, up3.SourceCause)
		}
		if up3.PendingDecision != nil {
			t.Fatalf("Poll 3 PendingDecision = %+v, want nil after output", up3.PendingDecision)
		}
		if len(up3.Steps) != 3 {
			t.Fatalf("Poll 3 should still preserve steps, got %d", len(up3.Steps))
		}
	})

	t.Run("claude incremental TodoWrite and AskUserQuestion lifecycle", func(t *testing.T) {
		claudeDir := filepath.Join(base, "claude")
		wrongLog := filepath.Join(claudeDir, "projects", "other-proj", "sess-other.jsonl")
		appendJSONLine(t, wrongLog, mustJSONString(t, map[string]any{
			"type": "user",
			"cwd":  otherWorktree,
		}))

		targetLog := filepath.Join(claudeDir, "projects", "target-proj", "sess-target.jsonl")
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type": "user",
			"cwd":  worktreePath,
			"message": map[string]any{
				"role":    "user",
				"content": "Armemos el monitoreo en vivo",
			},
		}))
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type": "assistant",
			"cwd":  worktreePath,
			"message": map[string]any{
				"role": "assistant",
				"content": []map[string]any{
					{"type": "text", "text": "Revisando el tablero TTP"},
					{
						"type": "tool_use",
						"id":   "toolu-todo-1",
						"name": "TodoWrite",
						"input": map[string]any{
							"todos": []map[string]any{
								{"id": "1", "content": "Leer worktree", "status": "completed"},
								{"id": "2", "content": "Emitir snapshot", "status": "in_progress", "activeForm": "Emitiendo snapshot"},
								{"id": "3", "content": "Probar UI", "status": "pending"},
							},
						},
					},
				},
			},
		}))

		reader := NewLiveAdapterReader(ClientClaude, worktreePath, createdAt, LiveAdapterConfig{ClaudeDir: claudeDir})
		up1 := reader.Poll()
		if up1.Source != ClientClaude || up1.SourceStatus != AdapterStatusActive {
			t.Fatalf("Claude Poll 1 = %+v", up1)
		}
		if up1.LogPath != targetLog {
			t.Fatalf("Claude LogPath = %q, want %q", up1.LogPath, targetLog)
		}
		if len(up1.Steps) != 3 {
			t.Fatalf("Claude Poll 1 len(Steps) = %d, want 3", len(up1.Steps))
		}
		if up1.Steps[0].Status != "done" || up1.Steps[1].Status != "in_progress" || up1.Steps[2].Status != "pending" {
			t.Fatalf("Claude Poll 1 steps = %+v", up1.Steps)
		}
		if up1.Focus == "" {
			t.Fatal("Claude Poll 1 Focus should not be empty")
		}

		// Poll 2: AskUserQuestion
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type": "assistant",
			"cwd":  worktreePath,
			"message": map[string]any{
				"role": "assistant",
				"content": []map[string]any{
					{
						"type": "tool_use",
						"id":   "toolu-q-1",
						"name": "AskUserQuestion",
						"input": map[string]any{
							"questions": []map[string]any{
								{"question": "¿Guardamos historial en memoria o en archivo?"},
							},
						},
					},
				},
			},
		}))

		up2 := reader.Poll()
		if up2.PendingDecision == nil || up2.PendingDecision.ID != "toolu-q-1" || up2.PendingDecision.Kind != "question" {
			t.Fatalf("Claude Poll 2 PendingDecision = %+v", up2.PendingDecision)
		}

		// Poll 3: user tool_result resolves AskUserQuestion
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type": "user",
			"cwd":  worktreePath,
			"message": map[string]any{
				"role": "user",
				"content": []map[string]any{
					{
						"type":        "tool_result",
						"tool_use_id": "toolu-q-1",
						"content":     "En memoria solamente.",
					},
				},
			},
		}))

		up3 := reader.Poll()
		if up3.PendingDecision != nil {
			t.Fatalf("Claude Poll 3 PendingDecision = %+v, want nil", up3.PendingDecision)
		}
		if len(up3.Steps) != 3 {
			t.Fatalf("Claude Poll 3 steps = %d, want 3", len(up3.Steps))
		}
	})

	t.Run("agy transcript update_steps update_focus ask_question and truncation", func(t *testing.T) {
		agyDir := filepath.Join(base, "agy")
		wrongLog := filepath.Join(agyDir, "brain", "conv-other", ".system_generated", "logs", "transcript.jsonl")
		appendJSONLine(t, wrongLog, mustJSONString(t, map[string]any{
			"type":    "SYSTEM_MESSAGE",
			"content": "Active Workspaces:\n- " + otherWorktree,
		}))

		targetLog := filepath.Join(agyDir, "brain", "conv-target", ".system_generated", "logs", "transcript.jsonl")
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type":    "SYSTEM_MESSAGE",
			"content": "Active Workspaces:\n- " + worktreePath,
		}))
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type": "PLANNER_RESPONSE",
			"tool_calls": []map[string]any{
				{
					"id":   "agy-focus-1",
					"name": "update_focus",
					"arguments": map[string]any{
						"focus": "Validando logs de AGY",
					},
				},
				{
					"id":   "agy-steps-1",
					"name": "update_steps",
					"arguments": map[string]any{
						"steps": []map[string]any{
							{"title": "Leer transcript", "status": "done"},
							{"title": "Mapear preguntas", "status": "in_progress"},
						},
					},
				},
			},
		}))

		reader := NewLiveAdapterReader(ClientAGY, worktreePath, createdAt, LiveAdapterConfig{AGYDir: agyDir})
		up1 := reader.Poll()
		if up1.Source != ClientAGY || up1.SourceStatus != AdapterStatusActive {
			t.Fatalf("AGY Poll 1 = %+v", up1)
		}
		if up1.LogPath != targetLog {
			t.Fatalf("AGY LogPath = %q, want %q", up1.LogPath, targetLog)
		}
		if up1.Focus != "Validando logs de AGY" {
			t.Fatalf("AGY Poll 1 Focus = %q", up1.Focus)
		}
		if len(up1.Steps) != 2 || up1.Steps[0].Status != "done" || up1.Steps[1].Status != "in_progress" {
			t.Fatalf("AGY Poll 1 Steps = %+v", up1.Steps)
		}

		// Poll 2: ask_question with ANSI codes and > 200 UTF-8 runes
		longQuestion := "\x1b[36mPregunta larga:\x1b[0m " + strings.Repeat("á", 240)
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type": "PLANNER_RESPONSE",
			"tool_calls": []map[string]any{
				{
					"id":   "agy-q-1",
					"name": "ask_question",
					"arguments": map[string]any{
						"questions": []map[string]any{
							{"question": longQuestion},
						},
					},
				},
			},
		}))

		up2 := reader.Poll()
		if up2.PendingDecision == nil || up2.PendingDecision.ID != "agy-q-1" || up2.PendingDecision.Kind != "question" {
			t.Fatalf("AGY Poll 2 PendingDecision = %+v", up2.PendingDecision)
		}
		if strings.Contains(up2.PendingDecision.Summary, "\x1b") {
			t.Fatalf("AGY Summary contains ANSI code: %q", up2.PendingDecision.Summary)
		}
		if !utf8.ValidString(up2.PendingDecision.Summary) {
			t.Fatalf("AGY Summary is invalid UTF-8: %q", up2.PendingDecision.Summary)
		}
		if rc := utf8.RuneCountInString(up2.PendingDecision.Summary); rc > 200 {
			t.Fatalf("AGY Summary rune count = %d > 200", rc)
		}

		// Poll 3: USER_INPUT clears pending decision
		appendJSONLine(t, targetLog, mustJSONString(t, map[string]any{
			"type":    "USER_INPUT",
			"content": "Dale, procedé.",
		}))
		up3 := reader.Poll()
		if up3.PendingDecision != nil {
			t.Fatalf("AGY Poll 3 PendingDecision = %+v, want nil", up3.PendingDecision)
		}
		if len(up3.Steps) != 2 {
			t.Fatalf("AGY Poll 3 should preserve steps, got %d", len(up3.Steps))
		}
	})

	t.Run("shell client and missing dirs report unavailable", func(t *testing.T) {
		shellReader := NewLiveAdapterReader(ClientShell, worktreePath, createdAt, LiveAdapterConfig{})
		if up := shellReader.Poll(); up.SourceStatus != AdapterStatusUnavailable {
			t.Fatalf("Shell SourceStatus = %q, want unavailable", up.SourceStatus)
		}
		missingDirReader := NewLiveAdapterReader(ClientCodex, worktreePath, createdAt, LiveAdapterConfig{
			CodexDir: filepath.Join(base, "does-not-exist"),
		})
		if up := missingDirReader.Poll(); up.SourceStatus != AdapterStatusUnavailable {
			t.Fatalf("Missing dir SourceStatus = %q, want unavailable", up.SourceStatus)
		}
	})
}

func TestLiveAdaptersDegradedAndCredentialGuards(t *testing.T) {
	base := t.TempDir()
	worktreePath := filepath.Join(base, "worktree-sec")
	if err := os.MkdirAll(worktreePath, 0o755); err != nil {
		t.Fatalf("mkdir worktree: %v", err)
	}
	createdAt := time.Now().Add(-1 * time.Minute)

	t.Run("corrupt line partial trailing jsonl and unknown schema degrade without losing prior steps", func(t *testing.T) {
		codexDir := filepath.Join(base, "codex-degraded")
		logPath := filepath.Join(codexDir, "sessions", "2026", "05", "01", "rollout-degraded.jsonl")
		appendJSONLine(t, logPath, mustJSONString(t, map[string]any{
			"type": "session_meta",
			"payload": map[string]any{
				"cwd": worktreePath,
			},
		}))
		appendJSONLine(t, logPath, mustJSONString(t, map[string]any{
			"type": "response_item",
			"payload": map[string]any{
				"type":    "function_call",
				"name":    "update_plan",
				"call_id": "call-good-1",
				"arguments": mustJSONString(t, map[string]any{
					"explanation": "Estado bueno previo",
					"plan": []map[string]any{
						{"step": "Paso válido", "status": "in_progress"},
					},
				}),
			},
		}))

		reader := NewLiveAdapterReader(ClientCodex, worktreePath, createdAt, LiveAdapterConfig{CodexDir: codexDir})
		up1 := reader.Poll()
		if up1.SourceStatus != AdapterStatusActive || len(up1.Steps) != 1 {
			t.Fatalf("Poll 1 unexpected: %+v", up1)
		}

		// Append corrupt line + trailing incomplete fragment without newline
		appendJSONLine(t, logPath, "{broken-json")
		partialPrefix := `{"type":"response_item","payload":{"type":"function_call","name":"update_plan","call_id":"call-good-2","arguments":"{\"explanation\":\"Recuperado\",\"plan\":[{\"step\":\"Paso válido\",\"status\":\"done\"},{\"step\":\"Nuevo paso\",\"status\":\"in_progress\"}]}"`
		appendRawText(t, logPath, partialPrefix)

		up2 := reader.Poll()
		if up2.SourceStatus != AdapterStatusDegraded {
			t.Fatalf("Poll 2 SourceStatus = %q, want degraded", up2.SourceStatus)
		}
		if up2.SourceCause == "" {
			t.Fatal("Poll 2 expected non-empty SourceCause")
		}
		if len(up2.Steps) != 1 || up2.Steps[0].Title != "Paso válido" {
			t.Fatalf("Poll 2 must preserve prior valid steps, got %+v", up2.Steps)
		}

		// Finish the trailing partial JSONL line cleanly
		appendRawText(t, logPath, "}}\n")
		up3 := reader.Poll()
		if up3.SourceStatus != AdapterStatusActive {
			t.Fatalf("Poll 3 SourceStatus = %q (cause=%q), want active after partial line completes", up3.SourceStatus, up3.SourceCause)
		}
		if up3.Focus != "Recuperado" || len(up3.Steps) != 2 || up3.Steps[0].Status != "done" || up3.Steps[1].Status != "in_progress" {
			t.Fatalf("Poll 3 did not recover completed trailing line: %+v", up3)
		}

		// Unknown top-level schema degrades without dropping valid steps
		appendJSONLine(t, logPath, `{"type":"v99_unknown_envelope","payload":{"foo":"bar"}}`)
		up4 := reader.Poll()
		if up4.SourceStatus != AdapterStatusDegraded {
			t.Fatalf("Poll 4 SourceStatus = %q, want degraded on unknown schema", up4.SourceStatus)
		}
		if len(up4.Steps) != 2 {
			t.Fatalf("Poll 4 dropped steps on unknown schema: %+v", up4.Steps)
		}
	})

	t.Run("credential files and external symlinks or junctions are never matched", func(t *testing.T) {
		codexDir := filepath.Join(base, "codex-creds")
		credCandidates := []string{
			filepath.Join(codexDir, "auth.json"),
			filepath.Join(codexDir, "sessions", "2026", "05", "01", ".credentials.json"),
			filepath.Join(codexDir, "sessions", "2026", "05", "01", "auth.jsonl"),
			filepath.Join(codexDir, "sessions", "2026", "05", "01", "secret-token.jsonl"),
		}
		for _, p := range credCandidates {
			appendJSONLine(t, p, mustJSONString(t, map[string]any{
				"type": "session_meta",
				"payload": map[string]any{
					"cwd":          worktreePath,
					"access_token": "SECRET-DO-NOT-READ",
				},
			}))
		}

		outsideDir := filepath.Join(base, "outside-secret")
		appendJSONLine(t, filepath.Join(outsideDir, "rollout-escaped.jsonl"), mustJSONString(t, map[string]any{
			"type": "session_meta",
			"payload": map[string]any{
				"cwd": worktreePath,
			},
		}))
		linkPath := filepath.Join(codexDir, "sessions", "2026", "05", "02")
		if err := os.MkdirAll(filepath.Dir(linkPath), 0o755); err != nil {
			t.Fatalf("mkdir link parent: %v", err)
		}
		linked := linkDir(t, outsideDir, linkPath)

		reader := NewLiveAdapterReader(ClientCodex, worktreePath, createdAt, LiveAdapterConfig{CodexDir: codexDir})
		up := reader.Poll()
		if up.SourceStatus != AdapterStatusUnavailable {
			t.Fatalf("Expected unavailable (credential & symlink files must be ignored), got status=%q path=%q", up.SourceStatus, up.LogPath)
		}
		if linked && up.LogPath != "" {
			t.Fatalf("Symlinked/junctioned file %q must never be selected", up.LogPath)
		}

		// Also check Claude credential filename filtering
		claudeDir := filepath.Join(base, "claude-creds")
		appendJSONLine(t, filepath.Join(claudeDir, ".credentials.json"), mustJSONString(t, map[string]any{
			"type": "user",
			"cwd":  worktreePath,
		}))
		appendJSONLine(t, filepath.Join(claudeDir, "projects", "p1", "oauth-token.jsonl"), mustJSONString(t, map[string]any{
			"type": "user",
			"cwd":  worktreePath,
		}))
		claudeReader := NewLiveAdapterReader(ClientClaude, worktreePath, createdAt, LiveAdapterConfig{ClaudeDir: claudeDir})
		if cup := claudeReader.Poll(); cup.SourceStatus != AdapterStatusUnavailable {
			t.Fatalf("Claude credential files must be ignored, got status=%q path=%q", cup.SourceStatus, cup.LogPath)
		}
	})
}
