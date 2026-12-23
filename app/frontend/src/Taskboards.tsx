import { useEffect, useRef, useState } from "react";
import { boardName, groupTasks, isFinished, type TaskRef } from "./boardState";
import { errorMessage, type Board, type BoardTask, type TaskboardsApi, type Validity } from "./api";

/** Board, and maybe task, to open and bring into view. A new object asks again. */
export interface BoardFocus {
  path: string;
  task?: string;
}

interface Props {
  api: TaskboardsApi;
  projectId: string;
  focus?: BoardFocus;
  /** Offers to work on an open task in a new session. */
  onStartSession?(task: TaskRef): void;
}

function ValidityLine({ validity }: { validity: Validity | undefined }) {
  if (!validity) return <p className="validity checking">Comprobando…</p>;
  switch (validity.status) {
    case "valid":
      return (
        <p className="validity valid">
          <span aria-hidden="true">✓ </span>Válido · comprobado con el perfil {validity.profile}
        </p>
      );
    case "invalid":
      return (
        <div className="validity invalid">
          <p>
            <span aria-hidden="true">✕ </span>Inválido según taskboard.py del perfil {validity.profile}:
          </p>
          <pre>{validity.output}</pre>
        </div>
      );
    default:
      return (
        <div className="validity unchecked">
          <p>
            <span aria-hidden="true">! </span>No comprobado: {validity.cause}
          </p>
          {validity.output && <pre>{validity.output}</pre>}
        </div>
      );
  }
}

function Field({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <dt>{label}</dt>
      <dd>{value}</dd>
    </div>
  );
}

function TaskItem({ task, focus, onStart }: { task: BoardTask; focus?: BoardFocus; onStart?: () => void }) {
  const label = `${task.id} ${task.title}`;
  const hasEvidence = task.evidence && task.evidence !== "none";
  const ref = useRef<HTMLLIElement>(null);
  useEffect(() => {
    if (!focus) return;
    ref.current?.scrollIntoView?.({ block: "center" });
    ref.current?.focus();
  }, [focus]);
  return (
    <li ref={ref} role="group" aria-label={label} className="board-task" tabIndex={focus ? -1 : undefined}>
      <p className="board-task-head">
        <span className="task-id">{task.id}</span> {task.title}
        <span className={`state state-${task.state.toLowerCase()}`}>{task.state}</span>
      </p>
      <dl>
        <Field label="Depende de" value={task.dependsOn} />
        <Field label="Responsable" value={task.owner} />
        <Field label="Aceptación" value={task.acceptance} />
        {task.blocker && task.blocker !== "none" && <Field label="Bloqueo" value={task.blocker} />}
      </dl>
      {hasEvidence ? (
        <details>
          <summary>Evidencia</summary>
          <pre>{task.evidence}</pre>
        </details>
      ) : (
        <p className="muted">Sin evidencia registrada.</p>
      )}
      {onStart && task.state !== "DONE" && task.state !== "CANCELLED" && (
        <button type="button" className="board-task-start" aria-label={`Trabajar en una sesión: ${label}`} onClick={onStart}>
          Trabajar en una sesión
        </button>
      )}
    </li>
  );
}

function Progress({ title, done, active }: { title: string; done: number; active: number }) {
  const text = `${done} de ${active} tareas hechas`;
  const pct = active > 0 ? Math.round((done / active) * 100) : 0;
  return (
    <div className="board-progress">
      <div
        role="progressbar"
        aria-label={`Progreso de ${title}`}
        aria-valuemin={0}
        aria-valuemax={active}
        aria-valuenow={done}
        aria-valuetext={text}
        className="progress-track"
      >
        <span className="progress-fill" style={{ width: `${pct}%` }} />
      </div>
      <span>{text}</span>
    </div>
  );
}

function BoardDetail({ board, validity, focus, onStartSession }: { board: Board; validity: Validity | undefined; focus?: BoardFocus; onStartSession?: Props["onStartSession"] }) {
  const title = board.title || board.path;
  const ref = useRef<HTMLElement>(null);
  const task = board.tasks.find((t) => t.id === focus?.task)?.id;
  useEffect(() => {
    if (!focus || task) return;
    ref.current?.scrollIntoView?.({ block: "start" });
    ref.current?.focus();
  }, [focus, task]);
  return (
    <article ref={ref} className="board" aria-label={title} tabIndex={focus ? -1 : undefined}>
      <header>
        <h2>{title}</h2>
        <p className="path">{board.path}</p>
        <p className="board-summary">
          <span className="board-approval">Aprobación: {board.approval || "sin indicar"}</span>
        </p>
        <Progress title={title} done={board.done} active={board.active} />
      </header>
      <ValidityLine validity={validity} />
      {board.error ? (
        <p className="alert">No se pudo leer: {board.error}</p>
      ) : board.tasks.length === 0 ? (
        <p className="muted">Este tablero no tiene tareas.</p>
      ) : (
        groupTasks(board.tasks).map((g) => {
          const label = `${g.label} (${g.tasks.length})`;
          const holds = g.tasks.some((t) => t.id === task);
          return (
            // In a finished board the closed work is all there is to read.
            <details key={`${g.id}-${holds}`} className={`board-group group-${g.id}`} open={!g.closed || holds || isFinished(board)}>
              <summary>{label}</summary>
              <ul className="board-tasks" aria-label={label}>
                {g.tasks.map((t) => (
                  <TaskItem
                    key={t.id}
                    task={t}
                    focus={t.id === task ? focus : undefined}
                    onStart={onStartSession && (() => onStartSession({ boardPath: board.path, taskID: t.id, title: t.title }))}
                  />
                ))}
              </ul>
            </details>
          );
        })
      )}
    </article>
  );
}

const validityMark: Record<Validity["status"], string> = { valid: "", invalid: "Inválido", unchecked: "Sin comprobar" };

export function TaskboardsView({ api, projectId, focus, onStartSession }: Props) {
  const [boards, setBoards] = useState<Board[] | null>(null);
  const [validity, setValidity] = useState<Record<string, Validity>>({});
  const [error, setError] = useState<string | null>(null);
  const [round, setRound] = useState(0);
  const [finished, setFinished] = useState(false);
  const [selected, setSelected] = useState<string | null>(null);
  // Boards already sent to the validator in this round.
  const asked = useRef(new Set<string>());
  const currentRound = useRef(round);
  currentRound.current = round;

  useEffect(() => {
    let cancelled = false;
    setError(null);
    setValidity({});
    asked.current = new Set();
    api
      .list(projectId)
      .then((list) => !cancelled && setBoards(list))
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [api, projectId, round]);

  // A link opens its board even when the current filter would hide it. Once per
  // link: checking again must not undo what the person selected since.
  const followed = useRef<BoardFocus | null>(null);
  useEffect(() => {
    const b = focus && boards?.find((x) => x.path === focus.path);
    if (!b || followed.current === focus) return;
    followed.current = focus;
    setFinished(isFinished(b));
    setSelected(b.path);
  }, [focus, boards]);

  const shown = (boards ?? []).filter((b) => isFinished(b) === finished);
  const current = shown.find((b) => b.path === selected) ?? shown[0] ?? null;

  // Each check runs Python: the active boards at once, a finished one when it is opened.
  useEffect(() => {
    for (const b of boards ?? []) {
      if (asked.current.has(b.path) || (isFinished(b) && b.path !== current?.path)) continue;
      asked.current.add(b.path);
      api
        .check(projectId, b.path)
        // A failed call is never a pass: show it as unchecked with the cause.
        .catch((err): Validity => ({ status: "unchecked", output: "", cause: errorMessage(err), profile: "" }))
        .then((v) => round === currentRound.current && setValidity((m) => ({ ...m, [b.path]: v })));
    }
  }, [api, projectId, boards, current?.path, round]);

  if (error)
    return (
      <div role="alert" className="alert">
        {error}
      </div>
    );
  if (boards === null) return <p className="muted">Buscando tableros…</p>;
  if (boards.length === 0) return <p className="muted">Este proyecto no tiene tableros en odd/tasks/.</p>;

  const closed = boards.filter(isFinished).length;
  const filters = [
    { label: `Activos (${boards.length - closed})`, value: false },
    { label: `Terminados (${closed})`, value: true },
  ];

  return (
    <div className="boards">
      <div className="boards-toolbar">
        <div role="group" aria-label="Tableros que se muestran" className="board-filter">
          {filters.map((f) => (
            <button key={f.label} type="button" aria-pressed={finished === f.value} onClick={() => setFinished(f.value)}>
              {f.label}
            </button>
          ))}
        </div>
        <button type="button" title="Vuelve a leer los tableros y a ejecutar taskboard.py del perfil instalado" onClick={() => setRound((n) => n + 1)}>
          Volver a comprobar
        </button>
      </div>
      {current === null ? (
        <p className="muted">{finished ? "Todavía no hay tableros terminados." : "No hay tableros activos: todo el trabajo registrado está terminado."}</p>
      ) : (
        <div className="boards-split">
          <nav aria-label={finished ? "Tableros terminados" : "Tableros activos"} className="board-list">
            <ul>
              {shown.map((b) => {
                const blocked = b.tasks.filter((t) => t.state === "BLOCKED").length;
                const check = validity[b.path];
                const mark = b.error ? "No se pudo leer" : check && validityMark[check.status];
                return (
                  <li key={b.path}>
                    <button type="button" aria-current={b.path === current.path ? "true" : undefined} onClick={() => setSelected(b.path)}>
                      <span>{boardName(b)}</span>
                      <span className="board-list-meta">
                        {b.done} de {b.active}
                        {blocked > 0 && <span className="home-bad"> · {blocked === 1 ? "1 bloqueada" : `${blocked} bloqueadas`}</span>}
                        {mark && <span className="notice"> · {mark}</span>}
                      </span>
                    </button>
                  </li>
                );
              })}
            </ul>
          </nav>
          <BoardDetail key={current.path} board={current} validity={validity[current.path]} focus={focus?.path === current.path ? focus : undefined} onStartSession={onStartSession} />
        </div>
      )}
    </div>
  );
}
