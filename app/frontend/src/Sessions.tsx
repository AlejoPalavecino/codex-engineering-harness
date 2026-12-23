import { useCallback, useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import {
  errorMessage,
  type AgentClient,
  type SessionRemoveSummary,
  type SessionState,
  type SessionView,
  type SessionsApi,
} from "./api";
import { taskBrief, taskLabel, type TaskRef } from "./boardState";
import { LiveInspector } from "./LiveInspector";
import { TerminalPane, type TerminalHandle } from "./TerminalPane";

const INSPECTOR_STORAGE_KEY = "chuli.liveInspector.open";

function readInspectorOpen(): boolean {
  try {
    return window.localStorage.getItem(INSPECTOR_STORAGE_KEY) !== "false";
  } catch {
    return true;
  }
}

function saveInspectorOpen(open: boolean) {
  try {
    window.localStorage.setItem(INSPECTOR_STORAGE_KEY, open ? "true" : "false");
  } catch {
    // Ignorar si storage está deshabilitado.
  }
}

interface SessionsViewProps {
  api: SessionsApi;
  projectId: string;
  selectedSessionId?: string;
  onSelectSession?: (sessionId: string | null) => void;
  createTerminal?: () => TerminalHandle;
  /** Opens with the new session form ready. */
  startCreating?: boolean;
  /** Task the new session is for. */
  task?: TaskRef;
  onOpenBoard?: (path: string, task?: string) => void;
}

function stateBadge(state: SessionState): { symbol: string; label: string; className: string } {
  switch (state) {
    case "running":
      return { symbol: "●", label: "Activa", className: "state state-done" };
    case "missing":
      return { symbol: "▲", label: "Sin worktree", className: "state state-blocked" };
    default:
      return { symbol: "■", label: "Detenida", className: "state state-ready" };
  }
}

function defaultClientId(list: AgentClient[]): string {
  const firstAi = list.find((c) => c.id !== "shell" && c.available);
  if (firstAi) return firstAi.id;
  const shell = list.find((c) => c.id === "shell" && c.available);
  return shell?.id ?? list[0]?.id ?? "shell";
}

/** Sessions of the same task together, in the order of their newest session; without tasks, one plain list. */
function groupByTask(sessions: SessionView[]): { label: string; heading?: string; sessions: SessionView[] }[] {
  const all = "Sesiones del proyecto";
  if (!sessions.some((s) => s.taskID)) return [{ label: all, sessions }];
  const groups = new Map<string, { label: string; heading: string; sessions: SessionView[] }>();
  for (const s of sessions) {
    const heading = s.taskID ? taskLabel(s) : "Sin tarea";
    const g = groups.get(heading) ?? { label: `${all}: ${heading}`, heading, sessions: [] };
    g.sessions.push(s);
    groups.set(heading, g);
  }
  const loose = groups.get("Sin tarea");
  groups.delete("Sin tarea");
  return [...groups.values(), ...(loose ? [loose] : [])];
}

export function SessionsView({
  api,
  projectId,
  selectedSessionId,
  onSelectSession,
  createTerminal,
  startCreating = false,
  task: startTask,
  onOpenBoard,
}: SessionsViewProps) {
  const [clients, setClients] = useState<AgentClient[]>([]);
  const [sessions, setSessions] = useState<SessionView[]>([]);
  const [localSelectedId, setLocalSelectedId] = useState<string | null>(selectedSessionId ?? null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [creating, setCreating] = useState(startCreating);
  const [title, setTitle] = useState(startTask ? `${startTask.taskID} ${startTask.title}` : "");
  const [task, setTask] = useState<TaskRef | undefined>(startTask);
  const [briefed, setBriefed] = useState<string | null>(null);
  // A task is work for an agent: the first one installed is chosen when the list arrives.
  const [clientId, setClientId] = useState(startTask ? "" : "shell");
  const [baseRef, setBaseRef] = useState("");

  const [deleteSummary, setDeleteSummary] = useState<SessionRemoveSummary | null>(null);
  const [deleteBranch, setDeleteBranch] = useState(false);
  const [confirmForce, setConfirmForce] = useState(false);
  const [inspectorOpen, setInspectorOpen] = useState<boolean>(() => readInspectorOpen());

  const toolbarFocusRef = useRef<HTMLButtonElement | null>(null);
  const selectedSessionRef = useRef(selectedSessionId);
  selectedSessionRef.current = selectedSessionId;

  const selectSession = useCallback(
    (id: string | null) => {
      setLocalSelectedId(id);
      onSelectSession?.(id);
    },
    [onSelectSession],
  );

  const loadAll = useCallback(async (): Promise<SessionView[] | null> => {
    try {
      const [cls, list] = await Promise.all([api.clients(), api.list(projectId)]);
      setClients(cls);
      setClientId((cur) => (cls.some((c) => c.id === cur && c.available) ? cur : defaultClientId(cls)));
      setSessions(list);
      return list;
    } catch (err) {
      setError(errorMessage(err));
      return null;
    } finally {
      setLoading(false);
    }
  }, [api, projectId]);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);
    setDeleteSummary(null);
    setConfirmForce(false);

    Promise.all([api.clients(), api.list(projectId)])
      .then(([cls, list]) => {
        if (cancelled) return;
        setClients(cls);
        setClientId((cur) => (cls.some((c) => c.id === cur && c.available) ? cur : defaultClientId(cls)));
        setSessions(list);
        const initialId = selectedSessionRef.current;
        const preferred =
          initialId && list.some((s) => s.id === initialId) ? initialId : list[0]?.id ?? null;
        setLocalSelectedId(preferred);
      })
      .catch((err) => {
        if (!cancelled) setError(errorMessage(err));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, [api, projectId]);

  useEffect(() => {
    const offExit = api.onExit((ev) => {
      setSessions((prev) =>
        prev.map((s) =>
          s.id === ev.sessionID
            ? { ...s, state: s.worktree.exists ? "stopped" : "missing", exitCode: ev.exitCode }
            : s,
        ),
      );
      void api.list(projectId).then((list) => setSessions(list)).catch(() => {});
    });
    return offExit;
  }, [api, projectId]);

  const activeId = useMemo(() => {
    if (localSelectedId && sessions.some((s) => s.id === localSelectedId)) {
      return localSelectedId;
    }
    return sessions[0]?.id ?? null;
  }, [localSelectedId, sessions]);

  const selected = sessions.find((s) => s.id === activeId) ?? null;
  const missingClients = clients.filter((c) => !c.available);
  const anyAvailable = clients.some((c) => c.available);

  async function handleCreate(e: FormEvent) {
    e.preventDefault();
    if (!title.trim()) {
      setError("Ingresá un título para la sesión.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      const created = await api.create({
        projectID: projectId,
        title: title.trim(),
        client: clientId,
        baseRef: baseRef.trim() || undefined,
        cols: 80,
        rows: 24,
        ...(task && { boardPath: task.boardPath, taskID: task.taskID }),
      });
      setTitle("");
      setTask(undefined);
      setBaseRef("");
      setCreating(false);
      await loadAll();
      selectSession(created.id);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleOpen(sessionId: string) {
    setBusy(true);
    setError(null);
    try {
      const opened = await api.open(sessionId, 80, 24);
      setSessions((prev) => prev.map((s) => (s.id === sessionId ? opened : s)));
      selectSession(opened.id);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleBrief(s: SessionView) {
    setError(null);
    try {
      await api.write(s.id, taskBrief(s));
      setBriefed(s.id);
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  async function handleStop(sessionId: string) {
    setBusy(true);
    setError(null);
    try {
      await api.stop(sessionId);
      await loadAll();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleRequestDelete(sessionId: string) {
    setBusy(true);
    setError(null);
    try {
      const sum = await api.removeSummary(sessionId);
      setDeleteSummary(sum);
      setDeleteBranch(false);
      setConfirmForce(false);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  const needsForceConfirmation = Boolean(
    deleteSummary &&
      (deleteSummary.requiresForce || (deleteBranch && deleteSummary.aheadCommits > 0)),
  );

  async function handleConfirmDelete() {
    if (!deleteSummary) return;
    if (needsForceConfirmation && !confirmForce) return;
    setBusy(true);
    setError(null);
    try {
      await api.remove(deleteSummary.sessionID, {
        confirm: true,
        force: needsForceConfirmation,
        deleteBranch,
      });
      const removedId = deleteSummary.sessionID;
      setDeleteSummary(null);
      setConfirmForce(false);
      const list = await api.list(projectId);
      setSessions(list);
      if (activeId === removedId) {
        selectSession(list[0]?.id ?? null);
      }
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="sessions">
      <aside className="sessions-list-pane" aria-label="Listado de sesiones">
        <div className="sessions-list-head">
          <h2>Sesiones</h2>
          <button
            type="button"
            className="primary"
            aria-expanded={creating}
            disabled={busy || !anyAvailable}
            onClick={() => {
              setError(null);
              setCreating((v) => !v);
            }}
          >
            + Nueva sesión
          </button>
        </div>

        {missingClients.length > 0 && (
          <div className="sessions-clients-status" role="status">
            <strong>CLIs no disponibles en PATH:</strong>
            <ul>
              {missingClients.map((c) => (
                <li key={c.id}>
                  <span>{c.label}</span>
                  {c.cause ? ` — ${c.cause}. ` : " "}
                  {c.hint ? <span className="muted">{c.hint}</span> : null}
                </li>
              ))}
            </ul>
          </div>
        )}

        {creating && (
          <form className="session-form" aria-label="Nueva sesión" onSubmit={handleCreate}>
            {task && (
              <p className="session-form-task">
                Para <strong>{taskLabel(task)}</strong>
                <button type="button" className="ghost" disabled={busy} onClick={() => setTask(undefined)}>
                  Quitar tarea
                </button>
              </p>
            )}
            <label>
              Título
              <input
                type="text"
                autoFocus
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Ej: Ajuste de validación"
                disabled={busy}
              />
            </label>
            <label>
              Cliente
              <select value={clientId} onChange={(e) => setClientId(e.target.value)} disabled={busy}>
                {clients.map((c) => (
                  <option key={c.id} value={c.id} disabled={!c.available}>
                    {c.label}
                    {!c.available ? " (no instalado)" : ""}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Rama base (opcional)
              <input
                type="text"
                value={baseRef}
                onChange={(e) => setBaseRef(e.target.value)}
                placeholder="Rama actual / HEAD"
                disabled={busy}
              />
            </label>
            <div className="session-form-actions">
              <button type="submit" className="primary" disabled={busy || !anyAvailable}>
                Iniciar sesión
              </button>
              <button type="button" disabled={busy} onClick={() => setCreating(false)}>
                Cancelar
              </button>
            </div>
          </form>
        )}

        {loading ? (
          <p className="muted">Cargando sesiones…</p>
        ) : sessions.length === 0 ? (
          <p className="muted">No hay sesiones en este proyecto todavía.</p>
        ) : (
          groupByTask(sessions).map((g) => (
            <section key={g.label} aria-label={g.label} className="session-group">
              {g.heading && <h3>{g.heading}</h3>}
              <ul className="session-list" aria-label={g.label}>
                {g.sessions.map((s) => {
                  const badge = stateBadge(s.state);
                  const isCurrent = s.id === selected?.id;
                  return (
                    <li key={s.id}>
                      <button
                        type="button"
                        className="session-item"
                        aria-current={isCurrent ? "true" : undefined}
                        onClick={() => {
                          setDeleteSummary(null);
                          selectSession(s.id);
                        }}
                      >
                        <span className="session-item-top">
                          <strong>{s.title}</strong>
                          <span className={badge.className}>
                            <span aria-hidden="true">{badge.symbol} </span>
                            {badge.label}
                          </span>
                        </span>
                        <span className="session-item-meta">
                          <span>{s.client}</span>
                          <span>{s.branch}</span>
                        </span>
                        {(s.worktree.dirty || s.worktree.aheadCommits > 0 || !s.worktree.exists) && (
                          <span className="session-item-worktree">
                            {!s.worktree.exists ? (
                              <span className="notice">worktree ausente</span>
                            ) : (
                              <>
                                {s.worktree.dirty && (
                                  <span className="notice">
                                    {s.worktree.changedFiles}{" "}
                                    {s.worktree.changedFiles === 1 ? "cambio" : "cambios"}
                                  </span>
                                )}
                                {s.worktree.aheadCommits > 0 && (
                                  <span>+{s.worktree.aheadCommits} commits</span>
                                )}
                              </>
                            )}
                          </span>
                        )}
                      </button>
                    </li>
                  );
                })}
              </ul>
            </section>
          ))
        )}
      </aside>

      <section className="sessions-main" aria-label="Terminal de sesión">
        {error && (
          <div role="alert" className="alert">
            {error}
          </div>
        )}

        {selected ? (
          <>
            <header className="sessions-toolbar">
              <div className="sessions-toolbar-info">
                <h3>{selected.title}</h3>
                <p className="path">
                  {selected.client} · {selected.branch} · base {selected.baseRef}
                </p>
                {selected.taskID && (
                  <p className="session-task">
                    {onOpenBoard && selected.boardPath ? (
                      <button type="button" className="ghost" onClick={() => onOpenBoard(selected.boardPath!, selected.taskID)}>
                        Ver tarea {taskLabel(selected)}
                      </button>
                    ) : (
                      <>Tarea {taskLabel(selected)}</>
                    )}
                    {selected.state === "running" && selected.client !== "shell" && (
                      <button type="button" onClick={() => void handleBrief(selected)}>
                        Escribir el pedido
                      </button>
                    )}
                    {briefed === selected.id && <span role="status"> Quedó escrito en la terminal: revisalo y envialo con Enter.</span>}
                  </p>
                )}
              </div>
              <div className="sessions-toolbar-actions">
                {selected.state === "running" ? (
                  <button
                    ref={toolbarFocusRef}
                    type="button"
                    disabled={busy}
                    onClick={() => handleStop(selected.id)}
                  >
                    Detener
                  </button>
                ) : selected.state === "stopped" ? (
                  <button
                    ref={toolbarFocusRef}
                    type="button"
                    className="primary"
                    disabled={busy}
                    onClick={() => handleOpen(selected.id)}
                  >
                    Abrir / Conectar
                  </button>
                ) : (
                  <button
                    ref={toolbarFocusRef}
                    type="button"
                    className="danger"
                    disabled={busy}
                    onClick={() => handleRequestDelete(selected.id)}
                  >
                    Eliminar…
                  </button>
                )}
                {selected.state !== "missing" && (
                  <button
                    type="button"
                    className="danger"
                    disabled={busy}
                    onClick={() => handleRequestDelete(selected.id)}
                  >
                    Eliminar…
                  </button>
                )}
                <button
                  type="button"
                  aria-expanded={inspectorOpen}
                  aria-controls="live-inspector-panel"
                  onClick={() => {
                    const next = !inspectorOpen;
                    setInspectorOpen(next);
                    saveInspectorOpen(next);
                  }}
                >
                  Plan | Archivos
                </button>
              </div>
              <p className="sessions-kbd-hint muted">
                Atajo: <code>Shift+Esc</code> vuelve desde la terminal
              </p>
            </header>

            {deleteSummary && deleteSummary.sessionID === selected.id && (
              <div
                className="confirm session-delete-confirm"
                role="alertdialog"
                aria-labelledby="delete-session-title"
              >
                <p id="delete-session-title">
                  Eliminar sesión <strong>{deleteSummary.title}</strong> ({deleteSummary.branch})
                </p>
                <ul className="session-delete-details">
                  {deleteSummary.running && (
                    <li className="notice">El proceso activo se detendrá al eliminar.</li>
                  )}
                  {!deleteSummary.worktree.exists ? (
                    <li>La carpeta del worktree ya no existe; se saneará con Git prune.</li>
                  ) : (
                    <>
                      <li>
                        Cambios sin commitear: {deleteSummary.changedFiles}{" "}
                        {deleteSummary.dirty ? "(requiere confirmación)" : "(limpio)"}
                      </li>
                      <li>Commits adelantados sobre {deleteSummary.baseRef}: {deleteSummary.aheadCommits}</li>
                    </>
                  )}
                </ul>
                <label className="session-checkbox">
                  <input
                    type="checkbox"
                    checked={deleteBranch}
                    onChange={(e) => {
                      setDeleteBranch(e.target.checked);
                      setConfirmForce(false);
                    }}
                  />
                  Eliminar también la rama {deleteSummary.branch}
                </label>
                {needsForceConfirmation && (
                  <label className="session-checkbox notice">
                    <input
                      type="checkbox"
                      checked={confirmForce}
                      onChange={(e) => setConfirmForce(e.target.checked)}
                    />
                    Confirmo descartar los cambios locales sin guardar
                  </label>
                )}
                <div className="session-form-actions">
                  <button
                    type="button"
                    className="danger"
                    disabled={busy || (needsForceConfirmation && !confirmForce)}
                    onClick={handleConfirmDelete}
                  >
                    Confirmar eliminación
                  </button>
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => {
                      setDeleteSummary(null);
                      setConfirmForce(false);
                    }}
                  >
                    Cancelar
                  </button>
                </div>
              </div>
            )}

            {selected.state === "stopped" && (
              <p role="status" className="sessions-state-banner muted">
                Sesión detenida. Reabrila con «Abrir / Conectar» para retomar sobre el mismo worktree.
              </p>
            )}
            {selected.state === "missing" && (
              <p role="status" className="sessions-state-banner notice">
                {selected.worktree.cause ?? "La carpeta del worktree ya no existe en disco."}
              </p>
            )}

            <div className={inspectorOpen ? "sessions-workspace with-inspector" : "sessions-workspace"}>
              <TerminalPane
                key={selected.id}
                api={api}
                sessionId={selected.id}
                isRunning={selected.state === "running"}
                onEscapeFocus={() => toolbarFocusRef.current?.focus()}
                createTerminal={createTerminal}
              />
              {inspectorOpen && (
                <LiveInspector api={api} projectId={projectId} session={selected} />
              )}
            </div>
          </>
        ) : (
          <div className="sessions-empty">
            <p className="muted">
              Seleccioná una sesión del proyecto o creá una nueva para trabajar en un worktree aislado.
            </p>
          </div>
        )}
      </section>
    </div>
  );
}
