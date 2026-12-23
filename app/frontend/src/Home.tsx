import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { errorMessage, type Board, type DocsApi, type EnvironmentsApi, type EnvironmentsView, type GitHubApi, type GitHubData, type PendingDecision, type SessionsApi, type SessionView, type TaskboardsApi } from "./api";
import { boardName, isFinished, nextStep, openByOwner, type OwnedTask } from "./boardState";
import { Icon } from "./Icon";
import type { View } from "./views";

type Load<T> = { value?: T; error?: string };

/** Remote answers kept between visits: each one runs gh, and Inicio opens often. */
export interface RemoteCache {
  at: number;
  github?: Promise<GitHubData>;
  environments?: Promise<EnvironmentsView>;
}
const remoteFresh = 2 * 60_000;
const perBlock = 5;

interface Props {
  projectId: string;
  docsApi?: DocsApi;
  boardsApi?: TaskboardsApi;
  sessionsApi?: SessionsApi;
  githubApi?: GitHubApi;
  environmentsApi?: EnvironmentsApi;
  /** Decisions of this project, or why they are unknown. */
  decisions: PendingDecision[];
  decisionsState: "loading" | "ok" | "error";
  cache: Map<string, RemoteCache>;
  onView(v: View): void;
  onOpenBoard(path: string, task?: string): void;
  onOpenSession(id: string): void;
  onNewSession(): void;
  onDecision(d: PendingDecision): void;
}

function Block({ title, children, action }: { title: string; children: ReactNode; action?: ReactNode }) {
  return (
    <section aria-label={title} className="home-block">
      <header>
        <h2>{title}</h2>
        {action}
      </header>
      {children}
    </section>
  );
}

function Failed({ what, cause }: { what: string; cause: string }) {
  return (
    <p className="home-failed">
      <strong>{what}</strong> {cause}
    </p>
  );
}

function TaskLinks({ tasks, onOpen }: { tasks: OwnedTask[]; onOpen(path: string, task: string): void }) {
  return (
    <ul className="home-list">
      {tasks.map(({ board, task }) => (
        <li key={`${board.path}-${task.id}`}>
          <button type="button" className="home-row" onClick={() => onOpen(board.path, task.id)}>
            <span className="home-title">{task.title}</span>
            <span className={task.state === "BLOCKED" ? "home-bad" : "muted"}>{stateName[task.state] ?? task.state}</span>
            <span className="muted home-next">{boardName(board)}</span>
          </button>
        </li>
      ))}
    </ul>
  );
}

const stateName: Record<string, string> = { BLOCKED: "Bloqueada", IN_PROGRESS: "En curso", VERIFYING: "En verificación", READY: "Lista para empezar", PLANNED: "Pendiente" };

function progress(b: Board): string {
  return `${b.done} de ${b.active} ${b.active === 1 ? "tarea" : "tareas"}`;
}

function sessionState(s: SessionView, waiting: boolean): { text: string; className: string } {
  if (waiting) return { text: "Te espera", className: "notice" };
  if (s.state === "running") return { text: "Activa", className: "home-ok" };
  return s.state === "missing" ? { text: "Sin worktree", className: "home-bad" } : { text: "Detenida", className: "muted" };
}

export function HomeView({ projectId, docsApi, boardsApi, sessionsApi, githubApi, environmentsApi, decisions, decisionsState, cache, onView, onOpenBoard, onOpenSession, onNewSession, onDecision }: Props) {
  const [boards, setBoards] = useState<Load<Board[]>>({});
  const [user, setUser] = useState<Load<string>>({});
  const [sessions, setSessions] = useState<Load<SessionView[]>>({});
  const [github, setGitHub] = useState<Load<GitHubData>>({});
  const [environments, setEnvironments] = useState<Load<EnvironmentsView>>({});
  const [openError, setOpenError] = useState<string | null>(null);
  const alive = useRef(true);
  // Only the latest read of the boards or the sessions counts.
  const turn = useRef({ boards: 0, sessions: 0 });

  const loadBoards = useCallback(() => {
    const n = ++turn.current.boards;
    const settle = (l: Load<Board[]>) => alive.current && n === turn.current.boards && setBoards(l);
    boardsApi?.list(projectId).then((value) => settle({ value }), (err) => settle({ error: errorMessage(err) }));
  }, [boardsApi, projectId]);

  const loadSessions = useCallback(() => {
    const n = ++turn.current.sessions;
    const settle = (l: Load<SessionView[]>) => alive.current && n === turn.current.sessions && setSessions(l);
    sessionsApi?.list(projectId).then((value) => settle({ value }), (err) => settle({ error: errorMessage(err) }));
  }, [sessionsApi, projectId]);

  const loadUser = useCallback(() => {
    boardsApi?.user?.(projectId).then(
      (value) => alive.current && setUser({ value }),
      (err) => alive.current && setUser({ error: errorMessage(err) }),
    );
  }, [boardsApi, projectId]);

  const loadRemote = useCallback(
    (force: boolean) => {
      let entry = cache.get(projectId);
      if (force || !entry || Date.now() - entry.at >= remoteFresh) {
        entry = { at: Date.now(), github: githubApi?.open(projectId), environments: environmentsApi?.pipeline(projectId) };
        cache.set(projectId, entry);
      }
      const asked = entry;
      // A failure is not kept: the next visit asks again. An answer that a newer read replaced is ignored.
      const drop = () => cache.get(projectId) === asked && cache.delete(projectId);
      const replaced = () => !alive.current || (cache.has(projectId) && cache.get(projectId) !== asked);
      const settle = <T extends { problem: unknown }>(answer: Promise<T> | undefined, set: (l: Load<T>) => void) =>
        answer?.then(
          (value) => {
            if (!replaced()) set({ value });
            if (value.problem) drop();
          },
          (err) => {
            if (!replaced()) set({ error: errorMessage(err) });
            drop();
          },
        );
      void settle(asked.github, setGitHub);
      void settle(asked.environments, setEnvironments);
    },
    [cache, githubApi, environmentsApi, projectId],
  );

  useEffect(() => {
    alive.current = true;
    loadBoards();
    loadSessions();
    loadUser();
    loadRemote(false);
    // Without the observer Inicio still works: «Actualizar» reads again.
    docsApi?.watch?.(projectId).catch(() => {});
    const offDocs = docsApi?.onChanged?.((e) => e.projectId === projectId && e.paths.some((p) => p.startsWith("odd/tasks/")) && loadBoards());
    const offExit = sessionsApi?.onExit(() => loadSessions());
    return () => {
      alive.current = false;
      offDocs?.();
      offExit?.();
    };
  }, [docsApi, sessionsApi, projectId, loadBoards, loadSessions, loadUser, loadRemote]);

  const list = boards.value ?? [];
  const active = list.filter((b) => !b.error && !isFinished(b));
  const attention = [
    ...decisions.map((d) => ({ key: `d-${d.sessionID}-${d.id ?? d.detectedAt}`, icon: "decisions" as const, tone: "notice", title: d.summary || "Una sesión espera tu respuesta", detail: `${d.client} · ${d.sessionTitle}`, action: "Responder", primary: true, open: () => onDecision(d) })),
    ...active.flatMap((b) =>
      b.tasks
        .filter((t) => t.state === "BLOCKED")
        .map((t) => ({ key: `t-${b.path}-${t.id}`, icon: "blocked" as const, tone: "home-bad", title: `Bloqueada: ${t.title}`, detail: `${t.blocker && t.blocker !== "none" ? t.blocker : "Sin motivo registrado"} · ${boardName(b)}`, action: "Ver tarea", primary: false, open: () => onOpenBoard(b.path, t.id) })),
    ),
    ...list
      .filter((b) => b.error)
      .map((b) => ({ key: `b-${b.path}`, icon: "blocked" as const, tone: "home-bad", title: `No se pudo leer ${b.path}`, detail: b.error ?? "", action: "Ver tablero", primary: false, open: () => onOpenBoard(b.path) })),
  ];
  const loadingAttention = (boardsApi && !boards.value && !boards.error) || (sessionsApi && decisionsState === "loading");
  const unknown = [boards.error && "los tableros", decisionsState === "error" && "las decisiones pendientes"].filter(Boolean).join(" ni ");
  const shownAttention = attention.slice(0, perBlock);

  const share = openByOwner(list, user.value ?? "");

  const ordered = [...(sessions.value ?? [])].sort((a, b) => Number(b.state === "running") - Number(a.state === "running") || b.lastActiveAt.localeCompare(a.lastActiveAt));
  const pipeline = environments.value?.pipeline;

  return (
    <div className="home">
      <div className="home-actions">
        <button
          type="button"
          onClick={() => {
            loadBoards();
            loadSessions();
            loadUser();
            loadRemote(true);
          }}
        >
          Actualizar
        </button>
        {sessionsApi && (
          <button type="button" className="primary" onClick={onNewSession}>
            Nueva sesión
          </button>
        )}
      </div>
      {openError && (
        <div role="alert" className="alert">
          {openError}
        </div>
      )}

      {(boardsApi || sessionsApi) && (
        <Block title="Necesita tu atención">
          {shownAttention.length > 0 && (
            <ul className="home-list">
              {shownAttention.map((a) => (
                <li key={a.key}>
                  <span className={a.tone}>
                    <Icon name={a.icon} />
                  </span>
                  <div>
                    <p>{a.title}</p>
                    <p className="muted">{a.detail}</p>
                  </div>
                  <button type="button" className={a.primary ? "primary" : undefined} aria-label={`${a.action}: ${a.title}`} onClick={a.open}>
                    {a.action}
                  </button>
                </li>
              ))}
            </ul>
          )}
          {attention.length > perBlock && <p className="muted">Hay {attention.length - perBlock} más en Tableros y Decisiones.</p>}
          {unknown && <Failed what={`No se pudieron leer ${unknown}.`} cause={boards.error ?? "Probá con Actualizar."} />}
          {loadingAttention ? <p className="muted">Revisando pendientes…</p> : attention.length === 0 && !unknown && <p className="muted">Nada necesita tu atención.</p>}
        </Block>
      )}

      {boardsApi && (
        <Block
          title="En curso"
          action={
            <button type="button" className="ghost" onClick={() => onView("boards")}>
              Ver tableros
            </button>
          }
        >
          {boards.error ? (
            <Failed what="No se pudieron leer los tableros." cause={boards.error} />
          ) : !boards.value ? (
            <p className="muted">Buscando tableros…</p>
          ) : active.length === 0 ? (
            <p className="muted">{list.length === 0 ? "Este proyecto no tiene tableros en odd/tasks/." : "No hay tableros activos."}</p>
          ) : (
            <ul className="home-list">
              {active.slice(0, perBlock).map((b) => (
                <li key={b.path}>
                  <button type="button" className="home-board" onClick={() => onOpenBoard(b.path)}>
                    <span className="home-title">{boardName(b)}</span>
                    <span className="muted home-count">{progress(b)}</span>
                    <span className="muted home-next">{nextStep(b)}</span>
                    <span className="progress-track" aria-hidden="true">
                      <span className="progress-fill" style={{ width: `${b.active > 0 ? Math.round((b.done / b.active) * 100) : 0}%` }} />
                    </span>
                  </button>
                </li>
              ))}
            </ul>
          )}
          {active.length > perBlock && <p className="muted">Hay {active.length - perBlock} más en Tableros.</p>}
        </Block>
      )}

      {boardsApi?.user && boards.value && (user.value !== undefined || user.error) && share.mine.length + share.others.length > 0 && (
        <Block title="Te toca">
          {user.error ? (
            <Failed what="No se pudo saber quién sos en este proyecto." cause={user.error} />
          ) : !user.value ? (
            <p className="muted">Git no tiene tu nombre en este proyecto: configurá user.name para ver tus tareas acá.</p>
          ) : share.mine.length === 0 ? (
            <p className="muted">Ninguna tarea abierta tiene a «{user.value}» como responsable.</p>
          ) : (
            <TaskLinks tasks={share.mine} onOpen={onOpenBoard} />
          )}
          {share.others.length > 0 && (
            <details className="home-owners">
              <summary>Qué tiene cada responsable</summary>
              {share.others.map((o) => (
                <section key={o.owner} aria-label={o.owner}>
                  <h3>
                    {o.owner} <span className="muted">({o.tasks.length})</span>
                  </h3>
                  <TaskLinks tasks={o.tasks} onOpen={onOpenBoard} />
                </section>
              ))}
            </details>
          )}
        </Block>
      )}

      <div className="home-pair">
        {sessionsApi && (
          <Block
            title="Sesiones"
            action={
              <button type="button" className="ghost" onClick={() => onView("sessions")}>
                Ver sesiones
              </button>
            }
          >
            {sessions.error ? (
              <Failed what="No se pudieron leer las sesiones." cause={sessions.error} />
            ) : !sessions.value ? (
              <p className="muted">Cargando sesiones…</p>
            ) : ordered.length === 0 ? (
              <p className="muted">Todavía no hay sesiones en este proyecto.</p>
            ) : (
              <ul className="home-list">
                {ordered.slice(0, perBlock).map((s) => {
                  const st = sessionState(s, decisions.some((d) => d.sessionID === s.id));
                  return (
                    <li key={s.id}>
                      <button type="button" className="home-row" onClick={() => onOpenSession(s.id)}>
                        <span className="home-title">{s.title}</span>
                        <span className={st.className}>{st.text}</span>
                        <span className="muted home-next">{s.client}</span>
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
          </Block>
        )}

        {githubApi && (
          <Block
            title="Pull requests abiertos"
            action={
              <button type="button" className="ghost" onClick={() => onView("github")}>
                Ver GitHub
              </button>
            }
          >
            {github.error ? (
              <Failed what="No se pudo consultar GitHub." cause={github.error} />
            ) : !github.value ? (
              <p className="muted">Consultando GitHub…</p>
            ) : github.value.problem ? (
              <Failed what={github.value.problem.message} cause={github.value.problem.hint} />
            ) : github.value.pullRequests.length === 0 ? (
              <p className="muted">No hay pull requests abiertos.</p>
            ) : (
              <ul className="home-list">
                {github.value.pullRequests.slice(0, perBlock).map((pr) => (
                  <li key={pr.number}>
                    <button type="button" className="home-row" title="Se abre en el navegador" onClick={() => githubApi.openExternal(pr.url).catch((err) => setOpenError(errorMessage(err)))}>
                      <span className="home-title">
                        #{pr.number} {pr.title}
                      </span>
                      <span className="muted">{pr.updatedAt.slice(0, 10)}</span>
                      <span className="muted home-next">{pr.author}</span>
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </Block>
        )}
      </div>

      {environmentsApi && (
        <Block
          title="Dónde está cada cambio"
          action={
            <button type="button" className="ghost" onClick={() => onView("environments")}>
              Ver entornos
            </button>
          }
        >
          {environments.error ? (
            <Failed what="No se pudieron leer los entornos." cause={environments.error} />
          ) : !environments.value ? (
            <p className="muted">Consultando entornos…</p>
          ) : environments.value.problem ? (
            <Failed what={environments.value.problem.message} cause={environments.value.problem.hint} />
          ) : !environments.value.file.found ? (
            <p className="muted">Este proyecto todavía no describe sus entornos. Entornos muestra cómo empezar.</p>
          ) : !pipeline || pipeline.stages.length === 0 ? (
            <p className="muted">No se pudieron armar las etapas. Entornos muestra la causa.</p>
          ) : (
            <ol className="home-stages">
              {pipeline.stages.map((s) => {
                const prs = pipeline.pullRequests.filter((pr) => pr.current === s.name);
                return (
                  <li key={s.name}>
                    <p className="home-title">{s.name}</p>
                    <p className={s.checked ? "muted" : "notice"}>
                      {!s.checked
                        ? "Sin comprobar"
                        : prs.length === 0
                          ? "Sin cambios propios"
                          : prs.slice(0, 3).map((pr) => `#${pr.number}`).join(", ") + (prs.length > 3 ? ` y ${prs.length - 3} más` : "")}
                    </p>
                  </li>
                );
              })}
            </ol>
          )}
        </Block>
      )}
    </div>
  );
}
