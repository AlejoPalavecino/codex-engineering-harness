import type { SessionState, SessionView } from "./api";
import { taskLabel } from "./boardState";

export function stateBadge(state: SessionState): { symbol: string; label: string; className: string } {
  switch (state) {
    case "running":
      return { symbol: "●", label: "Activa", className: "state state-done" };
    case "missing":
      return { symbol: "▲", label: "Sin worktree", className: "state state-blocked" };
    default:
      return { symbol: "■", label: "Detenida", className: "state state-ready" };
  }
}

/** Sessions of the same task together, in the order of their newest session; without tasks, one plain list. */
export function groupByTask(sessions: SessionView[]): { label: string; heading?: string; sessions: SessionView[] }[] {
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

/** What the worktree of a session holds, or nothing when it is clean. */
function worktreeNote({ worktree: w }: SessionView): string {
  if (!w.exists) return "";
  const parts = [];
  if (w.dirty) parts.push(`${w.changedFiles} ${w.changedFiles === 1 ? "cambio" : "cambios"}`);
  if (w.aheadCommits > 0) parts.push(`+${w.aheadCommits} ${w.aheadCommits === 1 ? "commit" : "commits"}`);
  return parts.join(" · ");
}

interface Props {
  id: string;
  sessions: SessionView[];
  loading: boolean;
  error: string | null;
  /** The session on screen, or null while another view is. */
  current: string | null;
  /** Sessions with a pending decision. */
  waiting: Set<string>;
  onOpen(id: string): void;
}

/** The sessions of the project, inside the sidebar. */
export function SessionNav({ id, sessions, loading, error, current, waiting, onOpen }: Props) {
  if (sessions.length === 0)
    return (
      <p id={id} className={error ? "session-nav-note notice" : "session-nav-note"}>
        {loading ? "Cargando sesiones…" : error ? "No se pudieron leer las sesiones." : "Todavía no hay sesiones."}
      </p>
    );
  return (
    <div id={id} className="session-nav">
      {groupByTask(sessions).map((g) => (
        <section key={g.label} aria-label={g.label}>
          {g.heading && <h3 title={g.heading}>{g.heading}</h3>}
          <ul aria-label={g.label}>
            {g.sessions.map((s) => {
              const badge = stateBadge(s.state);
              const note = worktreeNote(s);
              return (
                <li key={s.id}>
                  <button type="button" className="session-link" aria-current={s.id === current ? "true" : undefined} title={`${s.title}\n${s.client} · ${s.branch}`} onClick={() => onOpen(s.id)}>
                    <span className={`session-dot ${s.state}`} aria-hidden="true">
                      {badge.symbol}
                    </span>
                    <span className="session-link-text">
                      <span className="session-link-title">{s.title}</span>
                      <span className="session-link-meta">
                        <span className="sr-only">{badge.label}, </span>
                        {s.client}
                        {note && ` · ${note}`}
                      </span>
                    </span>
                    {waiting.has(s.id) && <span className="badge warn">te espera</span>}
                  </button>
                </li>
              );
            })}
          </ul>
        </section>
      ))}
    </div>
  );
}
