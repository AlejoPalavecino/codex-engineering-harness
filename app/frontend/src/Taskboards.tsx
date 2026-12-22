import { useCallback, useEffect, useRef, useState } from "react";
import { errorMessage, type Board, type BoardTask, type TaskboardsApi, type Validity } from "./api";

interface Props {
  api: TaskboardsApi;
  projectId: string;
  /** Path of a board to open and bring into view (from Trazabilidad). */
  focus?: string;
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

function TaskItem({ task }: { task: BoardTask }) {
  const label = `${task.id} ${task.title}`;
  const hasEvidence = task.evidence && task.evidence !== "none";
  return (
    <li role="group" aria-label={label} className="board-task">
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

function BoardCard({ board, validity, focused }: { board: Board; validity: Validity | undefined; focused: boolean }) {
  const title = board.title || board.path;
  const ref = useRef<HTMLElement>(null);
  useEffect(() => {
    if (!focused) return;
    ref.current?.scrollIntoView?.({ block: "start" });
    ref.current?.focus();
  }, [focused]);
  return (
    <article ref={ref} className="board" aria-label={title} tabIndex={focused ? -1 : undefined}>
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
      ) : (
        <details open={focused || undefined}>
          <summary>Tareas ({board.tasks.length})</summary>
          <ul className="board-tasks">
            {board.tasks.map((t) => (
              <TaskItem key={t.id} task={t} />
            ))}
          </ul>
        </details>
      )}
    </article>
  );
}

function isFinished(b: Board): boolean {
  return !b.error && b.active > 0 && b.done >= b.active;
}

export function TaskboardsView({ api, projectId, focus }: Props) {
  const [boards, setBoards] = useState<Board[] | null>(null);
  const [validity, setValidity] = useState<Record<string, Validity>>({});
  const [error, setError] = useState<string | null>(null);
  const [round, setRound] = useState(0);

  useEffect(() => {
    let cancelled = false;
    setError(null);
    setValidity({});
    api
      .list(projectId)
      .then((list) => {
        if (cancelled) return;
        setBoards(list);
        for (const b of list) {
          api
            .check(projectId, b.path)
            // A failed call is never a pass: show it as unchecked with the cause.
            .catch((err): Validity => ({ status: "unchecked", output: "", cause: errorMessage(err), profile: "" }))
            .then((v) => !cancelled && setValidity((m) => ({ ...m, [b.path]: v })));
        }
      })
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [api, projectId, round]);

  const recheck = useCallback(() => setRound((r) => r + 1), []);

  if (error)
    return (
      <div role="alert" className="alert">
        {error}
      </div>
    );
  if (boards === null) return <p className="muted">Buscando tableros…</p>;
  if (boards.length === 0) return <p className="muted">Este proyecto no tiene tableros en odd/tasks/.</p>;

  // Boards with work left (or that could not be read) go first; sort() is stable.
  const ordered = [...boards].sort((a, b) => Number(isFinished(a)) - Number(isFinished(b)));

  return (
    <div className="boards">
      <div className="boards-toolbar">
        <p className="muted">
          La validez la decide taskboard.py del perfil instalado de Chuli; sin él, el tablero queda sin comprobar.
        </p>
        <button type="button" onClick={recheck}>
          Volver a comprobar
        </button>
      </div>
      {ordered.map((b) => (
        <BoardCard key={b.path} board={b} validity={validity[b.path]} focused={b.path === focus} />
      ))}
    </div>
  );
}
