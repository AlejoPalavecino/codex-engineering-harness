import { useCallback, useEffect, useRef, useState, type FormEvent } from "react";
import { errorMessage, type AgentClient, type SessionRemoveSummary, type SessionView, type SessionsApi } from "./api";
import { taskBrief, taskLabel, type TaskRef } from "./boardState";
import { Icon } from "./Icon";
import { LiveInspector } from "./LiveInspector";
import { clamp, readPref, savePref, useNumberPref } from "./prefs";
import { stateBadge } from "./SessionNav";
import { Splitter } from "./Splitter";
import { requestTerminalFocus, terminalFont, TerminalPane, type TerminalHandle } from "./TerminalPane";
import { useModal } from "./useModal";
import type { SessionList } from "./useSessions";

const inspectorKey = "chuli.liveInspector.open";
/** Below this width the terminal would lose its 80 columns, so the inspector goes under it. */
const sideBySide = 920;
const inspectorWidth = { initial: 280, min: 240, max: 900 };
const inspectorHeight = { initial: 170, min: 110, max: 900 };
/** What dragging the inspector always leaves for the terminal. */
const terminalMin = { width: 380, height: 220 };

interface SessionsViewProps {
  api: SessionsApi;
  projectId: string;
  list: SessionList;
  selectedSessionId?: string;
  onSelectSession: (sessionId: string | null) => void;
  createTerminal?: () => TerminalHandle;
  /** The new session dialog is open; with a task, the session is for it. */
  creating: boolean | TaskRef;
  onCreating: (open: boolean) => void;
  onOpenBoard?: (path: string, task?: string) => void;
  /** The sidebar does not show the sessions, so they are chosen here. */
  navHidden?: boolean;
  /** Only the terminal is on screen. */
  expanded?: boolean;
  onExpanded?: (on: boolean) => void;
}

function defaultClientId(list: AgentClient[]): string {
  const firstAi = list.find((c) => c.id !== "shell" && c.available);
  if (firstAi) return firstAi.id;
  const shell = list.find((c) => c.id === "shell" && c.available);
  return shell?.id ?? list[0]?.id ?? "shell";
}

function MissingClients({ clients }: { clients: AgentClient[] }) {
  return (
    <>
      <strong>CLIs no disponibles en PATH:</strong>
      <ul>
        {clients.map((c) => (
          <li key={c.id}>
            <span>{c.label}</span>
            {c.cause ? ` — ${c.cause}. ` : " "}
            {c.hint ? <span className="muted">{c.hint}</span> : null}
          </li>
        ))}
      </ul>
    </>
  );
}

interface NewSessionProps {
  api: SessionsApi;
  projectId: string;
  clients: AgentClient[];
  task?: TaskRef;
  onClose(): void;
  onCreated(s: SessionView): Promise<void>;
}

function NewSessionDialog({ api, projectId, clients, task: startTask, onClose, onCreated }: NewSessionProps) {
  const dialog = useModal();
  const [title, setTitle] = useState(startTask ? `${startTask.taskID} ${startTask.title}` : "");
  const [task, setTask] = useState(startTask);
  const [chosen, setChosen] = useState<string | null>(null);
  const [baseRef, setBaseRef] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const missing = clients.filter((c) => !c.available);
  // A task is work for an agent; without one, a plain terminal is the first choice.
  const shell = !startTask && clients.some((c) => c.id === "shell" && c.available);
  const clientId = chosen ?? (shell ? "shell" : defaultClientId(clients));

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (!title.trim()) return setError("Ingresá un título para la sesión.");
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
      await onCreated(created);
    } catch (err) {
      setError(errorMessage(err));
      setBusy(false);
    }
  }

  return (
    <dialog
      ref={dialog}
      className="session-dialog"
      aria-labelledby="new-session-title"
      onCancel={(e) => {
        e.preventDefault();
        if (!busy) onClose();
      }}
    >
      <form className="session-form" aria-label="Nueva sesión" onSubmit={submit}>
        <h2 id="new-session-title">Nueva sesión</h2>
        <p className="muted">Trabaja en su propia copia del proyecto, en una rama aparte.</p>
        {error && (
          <div role="alert" className="alert">
            {error}
          </div>
        )}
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
          <input type="text" data-autofocus value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Ej: Ajuste de validación" disabled={busy} />
        </label>
        <label>
          Cliente
          <select value={clientId} onChange={(e) => setChosen(e.target.value)} disabled={busy}>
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
          <input type="text" value={baseRef} onChange={(e) => setBaseRef(e.target.value)} placeholder="Rama actual / HEAD" disabled={busy} />
        </label>
        {missing.length > 0 && (
          <details>
            <summary>Herramientas que faltan ({missing.length})</summary>
            <MissingClients clients={missing} />
          </details>
        )}
        <div className="session-form-actions">
          <button type="submit" className="primary" disabled={busy || !clients.some((c) => c.available)}>
            Iniciar sesión
          </button>
          <button type="button" disabled={busy} onClick={onClose}>
            Cancelar
          </button>
        </div>
      </form>
    </dialog>
  );
}

/** The size of an element, followed as it changes; zero until it is measured. */
function useSize() {
  const [size, setSize] = useState({ width: 0, height: 0 });
  const observer = useRef<ResizeObserver | null>(null);
  const ref = useCallback((el: HTMLElement | null) => {
    observer.current?.disconnect();
    if (!el || typeof ResizeObserver === "undefined") return;
    observer.current = new ResizeObserver(() => setSize({ width: el.clientWidth, height: el.clientHeight }));
    observer.current.observe(el);
  }, []);
  return [ref, size] as const;
}

export function SessionsView({ api, projectId, list, selectedSessionId, onSelectSession, createTerminal, creating, onCreating, onOpenBoard, navHidden = false, expanded = false, onExpanded }: SessionsViewProps) {
  const [clients, setClients] = useState<AgentClient[] | null>(null);
  const [busy, setBusy] = useState(false);
  const [ownError, setError] = useState<string | null>(null);
  const [briefed, setBriefed] = useState<string | null>(null);

  const [deleteSummary, setDeleteSummary] = useState<SessionRemoveSummary | null>(null);
  const [deleteBranch, setDeleteBranch] = useState(false);
  const [confirmForce, setConfirmForce] = useState(false);

  const [inspectorOpen, setInspectorOpen] = useState(() => readPref(inspectorKey) !== "false");
  const [sideWidth, setSideWidth] = useNumberPref("chuli.inspector.width", inspectorWidth.initial, inspectorWidth.min, inspectorWidth.max);
  const [stackHeight, setStackHeight] = useNumberPref("chuli.inspector.height", inspectorHeight.initial, inspectorHeight.min, inspectorHeight.max);
  const [fontSize, setFontSize] = useNumberPref("chuli.terminal.fontSize", terminalFont.initial, terminalFont.min, terminalFont.max);
  const [workspace, space] = useSize();

  const toolbarFocusRef = useRef<HTMLButtonElement | null>(null);
  const { sessions, reload } = list;
  const selected = sessions.find((s) => s.id === selectedSessionId) ?? sessions[0] ?? null;
  const error = ownError ?? list.error;
  const missingClients = (clients ?? []).filter((c) => !c.available);
  const anyAvailable = (clients ?? []).some((c) => c.available);

  // Coming back to the view reads what changed in the worktrees meanwhile.
  useEffect(() => {
    let cancelled = false;
    setError(null);
    api
      .clients()
      .then((c) => !cancelled && setClients(c))
      .catch((err) => !cancelled && setError(errorMessage(err)));
    void reload();
    return () => {
      cancelled = true;
    };
  }, [api, reload]);

  // Messages and confirmations belong to the session they were asked for.
  useEffect(() => {
    setError(null);
    setDeleteSummary(null);
    setConfirmForce(false);
  }, [selected?.id]);

  /** Runs one action at a time and shows why it failed. */
  async function run(action: () => Promise<unknown>) {
    setBusy(true);
    setError(null);
    try {
      await action();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  const handleOpen = (id: string) =>
    run(async () => {
      await api.open(id, 80, 24);
      onSelectSession(id);
      requestTerminalFocus(id);
      await reload();
    });

  const handleStop = (id: string) =>
    run(async () => {
      await api.stop(id);
      await reload();
    });

  async function handleBrief(s: SessionView) {
    setError(null);
    try {
      await api.write(s.id, taskBrief(s));
      setBriefed(s.id);
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  const handleRequestDelete = (id: string) =>
    run(async () => {
      setDeleteSummary(await api.removeSummary(id));
      setDeleteBranch(false);
      setConfirmForce(false);
    });

  const needsForceConfirmation = Boolean(
    deleteSummary && (deleteSummary.requiresForce || (deleteBranch && deleteSummary.aheadCommits > 0)),
  );

  function handleConfirmDelete() {
    if (!deleteSummary || (needsForceConfirmation && !confirmForce)) return;
    const id = deleteSummary.sessionID;
    void run(async () => {
      await api.remove(id, { confirm: true, force: needsForceConfirmation, deleteBranch });
      setDeleteSummary(null);
      setConfirmForce(false);
      const next = await reload();
      if (selected?.id === id) onSelectSession(next?.[0]?.id ?? null);
    });
  }

  const showInspector = inspectorOpen && !expanded;
  const stacked = space.width > 0 && space.width < sideBySide;
  const limits = stacked ? inspectorHeight : inspectorWidth;
  const room = stacked ? space.height - terminalMin.height : space.width - terminalMin.width;
  const inspectorMax = space.width > 0 ? clamp(room, limits.min, limits.max) : limits.max;
  const inspectorSize = Math.min(stacked ? stackHeight : sideWidth, inspectorMax);
  const badge = selected && stateBadge(selected.state);

  return (
    <div className="sessions">
      {creating !== false && clients && (
        <NewSessionDialog
          api={api}
          projectId={projectId}
          clients={clients}
          task={typeof creating === "object" ? creating : undefined}
          onClose={() => onCreating(false)}
          onCreated={async (s) => {
            await reload();
            onSelectSession(s.id);
            onCreating(false);
            // Once the dialog is gone: a modal keeps the focus from leaving it.
            window.setTimeout(() => requestTerminalFocus(s.id));
          }}
        />
      )}
      <section className="sessions-main" aria-label="Terminal de sesión">
        {error && (
          <div role="alert" className="alert">
            {error}
          </div>
        )}

        {selected && badge ? (
          <>
            <header className="sessions-toolbar">
              <div className="sessions-toolbar-info">
                <div className="sessions-toolbar-title">
                  <h2 className={navHidden ? "sr-only" : undefined}>{selected.title}</h2>
                  {navHidden && (
                    <>
                      <select
                        aria-label="Sesión"
                        className="session-switch"
                        value={selected.id}
                        onChange={(e) => {
                          onSelectSession(e.target.value);
                          requestTerminalFocus(e.target.value);
                        }}
                      >
                        {sessions.map((s) => (
                          <option key={s.id} value={s.id}>
                            {stateBadge(s.state).symbol} {s.title}
                          </option>
                        ))}
                      </select>
                      <button type="button" className="icon-button" aria-label="Crear sesión" title="Crear sesión" disabled={busy || !anyAvailable} onClick={() => onCreating(true)}>
                        <Icon name="plus" />
                      </button>
                    </>
                  )}
                  <span className={badge.className}>
                    <span aria-hidden="true">{badge.symbol} </span>
                    {badge.label}
                  </span>
                </div>
                <p className="path" title={`${selected.client} · ${selected.branch} · base ${selected.baseRef}`}>
                  {selected.client} · {selected.branch} · base {selected.baseRef}
                </p>
              </div>
              <div className="sessions-toolbar-actions">
                {selected.state === "running" ? (
                  <button ref={toolbarFocusRef} type="button" disabled={busy} onClick={() => void handleStop(selected.id)}>
                    Detener
                  </button>
                ) : selected.state === "stopped" ? (
                  <button ref={toolbarFocusRef} type="button" className="primary" disabled={busy} onClick={() => void handleOpen(selected.id)}>
                    Abrir / Conectar
                  </button>
                ) : null}
                <button
                  ref={selected.state === "missing" ? toolbarFocusRef : undefined}
                  type="button"
                  className="ghost danger"
                  disabled={busy}
                  onClick={() => void handleRequestDelete(selected.id)}
                >
                  Eliminar…
                </button>
                <div role="group" aria-label="Tamaño de letra de la terminal" className="font-size">
                  <button type="button" aria-label="Achicar letra" title="Achicar letra (Ctrl y rueda)" disabled={fontSize <= terminalFont.min} onClick={() => setFontSize(fontSize - 1)}>
                    A−
                  </button>
                  <button type="button" aria-label={`Letra de ${fontSize} px, restablecer`} title="Restablecer la letra" onClick={() => setFontSize(terminalFont.initial)}>
                    {fontSize}
                  </button>
                  <button type="button" aria-label="Agrandar letra" title="Agrandar letra (Ctrl y rueda)" disabled={fontSize >= terminalFont.max} onClick={() => setFontSize(fontSize + 1)}>
                    A+
                  </button>
                </div>
                {!expanded && (
                  <button
                    type="button"
                    aria-expanded={inspectorOpen}
                    aria-controls="live-inspector-panel"
                    onClick={() => {
                      setInspectorOpen(!inspectorOpen);
                      savePref(inspectorKey, String(!inspectorOpen));
                    }}
                  >
                    Plan | Archivos
                  </button>
                )}
                {onExpanded && (
                  <button type="button" className="with-icon" aria-pressed={expanded} title={expanded ? "Volver a mostrar la barra y el panel" : "Dejar sólo la consola"} onClick={() => onExpanded(!expanded)}>
                    <Icon name={expanded ? "reduce" : "expand"} />
                    Ampliar
                  </button>
                )}
              </div>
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
                    <button type="button" className="ghost" onClick={() => void handleBrief(selected)}>
                      Escribir el pedido
                    </button>
                  )}
                  {briefed === selected.id && <span role="status"> Quedó escrito en la terminal: revisalo y envialo con Enter.</span>}
                </p>
              )}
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

            <div
              ref={workspace}
              className={`sessions-workspace${showInspector ? (stacked ? " stacked" : " beside") : ""}`}
              style={showInspector ? { [stacked ? "gridTemplateRows" : "gridTemplateColumns"]: `minmax(0, 1fr) auto ${inspectorSize}px` } : undefined}
            >
              <TerminalPane
                key={selected.id}
                api={api}
                sessionId={selected.id}
                isRunning={selected.state === "running"}
                onEscapeFocus={() => toolbarFocusRef.current?.focus()}
                fontSize={fontSize}
                onZoom={(step) => setFontSize(fontSize + step)}
                createTerminal={createTerminal}
              />
              {showInspector && (
                <>
                  <Splitter
                    label="Tamaño del panel Plan y Archivos"
                    orientation={stacked ? "horizontal" : "vertical"}
                    value={inspectorSize}
                    min={limits.min}
                    max={inspectorMax}
                    initial={limits.initial}
                    after
                    onChange={stacked ? setStackHeight : setSideWidth}
                  />
                  <LiveInspector api={api} projectId={projectId} session={selected} />
                </>
              )}
            </div>
            <p className="terminal-hint">
              <kbd>Shift+Esc</kbd> sale de la terminal · <kbd>Ctrl</kbd> y rueda cambian la letra
            </p>
          </>
        ) : list.error ? (
          <div className="sessions-empty">
            <button type="button" onClick={() => void reload()}>
              Reintentar
            </button>
          </div>
        ) : list.loading || (!clients && !ownError) ? (
          <p className="muted">Cargando sesiones…</p>
        ) : (
          <div className="sessions-empty">
            <h2>Todavía no hay sesiones</h2>
            <p className="muted">Una sesión abre un agente o una terminal en su propia copia del proyecto, sin tocar tu carpeta.</p>
            <button type="button" className="primary" disabled={busy || !anyAvailable} onClick={() => onCreating(true)}>
              + Nueva sesión
            </button>
            {missingClients.length > 0 && (
              <div className="sessions-clients-status" role="status">
                <MissingClients clients={missingClients} />
              </div>
            )}
          </div>
        )}
      </section>
    </div>
  );
}
