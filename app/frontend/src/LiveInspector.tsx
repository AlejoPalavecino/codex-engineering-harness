import { useCallback, useEffect, useRef, useState, type KeyboardEvent } from "react";
import {
  errorMessage,
  normalizeLiveSnapshot,
  type LivePlanStep,
  type LiveSnapshot,
  type SessionView,
  type SessionsApi,
  type WorktreeFileDiff,
} from "./api";

type InspectorTab = "plan" | "files";

interface LiveInspectorProps {
  api: SessionsApi;
  projectId: string;
  session: SessionView;
}

function stepVisual(status: LivePlanStep["status"]): {
  symbol: string;
  label: string;
  className: string;
} {
  switch (status) {
    case "done":
    case "completed":
      return { symbol: "✓", label: "hecho", className: "state state-done" };
    case "in_progress":
      return { symbol: "●", label: "en curso", className: "state state-active" };
    case "blocked":
    case "failed":
      return { symbol: "▲", label: "bloqueado", className: "state state-blocked" };
    case "skipped":
      return { symbol: "–", label: "omitido", className: "state state-ready" };
    default:
      return { symbol: "○", label: "pendiente", className: "state state-ready" };
  }
}

function diffLineClass(line: string): string {
  if (line.startsWith("+") && !line.startsWith("+++")) return "diff-line diff-line-add";
  if (line.startsWith("-") && !line.startsWith("---")) return "diff-line diff-line-del";
  if (line.startsWith("@@")) return "diff-line diff-line-hunk";
  return "diff-line";
}

export function LiveInspector({ api, projectId, session }: LiveInspectorProps) {
  const [tab, setTab] = useState<InspectorTab>("plan");
  const [snapshot, setSnapshot] = useState<LiveSnapshot | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [selectedFile, setSelectedFile] = useState<string | null>(null);
  const [diff, setDiff] = useState<WorktreeFileDiff | null>(null);
  const [diffLoading, setDiffLoading] = useState(false);
  const [diffError, setDiffError] = useState<string | null>(null);

  const planTabRef = useRef<HTMLButtonElement | null>(null);
  const filesTabRef = useRef<HTMLButtonElement | null>(null);

  const fetchSnapshot = useCallback(async () => {
    if (!api.liveSnapshot) return;
    setLoading(true);
    setError(null);
    try {
      const next = normalizeLiveSnapshot(await api.liveSnapshot(session.id));
      if (next.projectID && next.projectID !== projectId) return;
      if (next.sessionID && next.sessionID !== session.id) return;
      setSnapshot(next);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }, [api, projectId, session.id]);

  useEffect(() => {
    let cancelled = false;
    setSnapshot(null);
    setError(null);
    setSelectedFile(null);
    setDiff(null);
    setDiffError(null);

    if (api.liveSnapshot) {
      setLoading(true);
      api
        .liveSnapshot(session.id)
        .then((raw) => {
          if (cancelled) return;
          const next = normalizeLiveSnapshot(raw);
          if (next.projectID && next.projectID !== projectId) return;
          if (next.sessionID && next.sessionID !== session.id) return;
          setSnapshot(next);
        })
        .catch((err) => {
          if (!cancelled) setError(errorMessage(err));
        })
        .finally(() => {
          if (!cancelled) setLoading(false);
        });
    }

    const offLive = api.onLive?.((ev) => {
      if (cancelled) return;
      const match = (ev.snapshots ?? []).find(
        (s) => s.sessionID === session.id && s.projectID === projectId,
      );
      if (match) {
        setSnapshot(normalizeLiveSnapshot(match));
      }
    });

    return () => {
      cancelled = true;
      offLive?.();
    };
  }, [api, projectId, session.id]);

  const handleSelectFile = useCallback(
    async (relPath: string) => {
      setSelectedFile(relPath);
      setDiff(null);
      setDiffError(null);
      if (!api.worktreeFileDiff) return;
      setDiffLoading(true);
      try {
        const res = await api.worktreeFileDiff(session.id, relPath);
        setDiff(res);
      } catch (err) {
        setDiffError(errorMessage(err));
      } finally {
        setDiffLoading(false);
      }
    },
    [api, session.id],
  );

  function handleTabKeyDown(e: KeyboardEvent<HTMLButtonElement>) {
    if (e.key === "ArrowRight" || e.key === "ArrowLeft") {
      e.preventDefault();
      const next: InspectorTab = tab === "plan" ? "files" : "plan";
      setTab(next);
      (next === "plan" ? planTabRef.current : filesTabRef.current)?.focus();
    }
  }

  const steps = snapshot?.steps ?? [];
  const files = snapshot?.files ?? [];
  const filesError = snapshot?.filesError;

  return (
    <aside
      id="live-inspector-panel"
      className="live-inspector"
      aria-label="Inspector en vivo de la sesión"
    >
      <div className="live-inspector-head">
        <div className="live-tabs" role="tablist" aria-label="Inspector de sesión">
          <button
            ref={planTabRef}
            id="live-tab-plan"
            type="button"
            role="tab"
            aria-selected={tab === "plan"}
            aria-controls="live-panel-plan"
            tabIndex={tab === "plan" ? 0 : -1}
            className={tab === "plan" ? "live-tab active" : "live-tab"}
            onClick={() => setTab("plan")}
            onKeyDown={handleTabKeyDown}
          >
            Plan
          </button>
          <button
            ref={filesTabRef}
            id="live-tab-files"
            type="button"
            role="tab"
            aria-selected={tab === "files"}
            aria-controls="live-panel-files"
            aria-label={filesError ? "Archivos (!), error de lectura" : undefined}
            tabIndex={tab === "files" ? 0 : -1}
            className={tab === "files" ? "live-tab active" : "live-tab"}
            onClick={() => setTab("files")}
            onKeyDown={handleTabKeyDown}
          >
            Archivos ({filesError ? "!" : files.length})
          </button>
        </div>
        <button
          type="button"
          className="ghost"
          disabled={loading}
          onClick={() => void fetchSnapshot()}
        >
          Actualizar
        </button>
      </div>

      {error && (
        <div role="alert" className="alert">
          {error}
        </div>
      )}

      {tab === "plan" ? (
        <div
          id="live-panel-plan"
          role="tabpanel"
          aria-labelledby="live-tab-plan"
          className="live-tabpanel"
        >
          <div className="live-meta-row">
            {snapshot?.planSource && snapshot.planSource !== "none" && (
              <span className="live-source-pill">
                Fuente: <strong>{snapshot.planSource}</strong>
              </span>
            )}
            {snapshot?.boardPath && <span className="muted path">{snapshot.boardPath}</span>}
          </div>

          {snapshot?.sourceStatus === "degraded" && (
            <p role="status" className="live-degraded-notice">
              Adaptador en modo degradado
              {snapshot.sourceCause ? `: ${snapshot.sourceCause}` : "."}
            </p>
          )}

          {snapshot?.focus && (
            <div className="live-focus-box">
              <span className="live-focus-label">Foco actual</span>
              <p className="live-focus-text">{snapshot.focus}</p>
            </div>
          )}

          {loading && !snapshot ? (
            <p className="muted">Cargando plan…</p>
          ) : steps.length === 0 ? (
            <p className="muted">Sin pasos de plan reportados todavía.</p>
          ) : (
            <ul className="live-steps" aria-label="Pasos del plan">
              {steps.map((step, idx) => {
                const visual = stepVisual(step.status);
                return (
                  <li key={`${step.id ?? idx}-${step.title}`} className="live-step-item">
                    <span className={visual.className}>
                      {visual.symbol} {visual.label}
                    </span>
                    <span className="live-step-title">{step.title}</span>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      ) : (
        <div
          id="live-panel-files"
          role="tabpanel"
          aria-labelledby="live-tab-files"
          className="live-tabpanel"
        >
          {filesError ? (
            <div role="alert" className="alert">
              No se pudieron leer los archivos modificados. Puede haber cambios que no ves acá.
              Causa: {filesError}
            </div>
          ) : files.length === 0 ? (
            <p className="muted">Sin cambios locales en el worktree.</p>
          ) : (
            <ul className="live-files" aria-label="Archivos modificados en el worktree">
              {files.map((f) => {
                const isSelected = selectedFile === f.path;
                return (
                  <li key={f.path}>
                    <button
                      type="button"
                      className="live-file-item"
                      aria-pressed={isSelected}
                      onClick={() => void handleSelectFile(f.path)}
                    >
                      <span className="live-file-status">{f.status}</span>
                      <span className="live-file-path">{f.path}</span>
                      <span className="live-file-stats muted">
                        {f.binary ? "binario" : `+${f.additions} -${f.deletions}`}
                      </span>
                    </button>
                  </li>
                );
              })}
            </ul>
          )}

          {selectedFile && (
            <div className="live-diff-viewer" aria-label="Visor diff de solo lectura">
              <div className="live-diff-head">
                <strong className="path">{selectedFile}</strong>
                {diff?.truncated && (
                  <span role="status" className="notice">
                    Diff truncado a 64 KiB
                  </span>
                )}
              </div>

              {diffLoading ? (
                <p className="muted">Cargando diff…</p>
              ) : diffError ? (
                <div role="alert" className="alert">
                  {diffError}
                </div>
              ) : diff?.binary ? (
                <p role="status" className="muted">
                  Archivo binario: vista previa de bytes omitida.
                </p>
              ) : diff ? (
                <pre className="live-diff-pre">
                  {diff.diff.split(/\r?\n/).map((line, i) => (
                    <span key={i} className={diffLineClass(line)}>
                      {line}
                      {"\n"}
                    </span>
                  ))}
                </pre>
              ) : null}
            </div>
          )}
        </div>
      )}
    </aside>
  );
}
