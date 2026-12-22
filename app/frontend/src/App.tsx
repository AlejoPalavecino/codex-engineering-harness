import { useCallback, useEffect, useMemo, useRef, useState, type KeyboardEvent } from "react";
import { errorMessage, type ArchitectureApi, type DocsApi, type EnvironmentsApi, type GitHubApi, type PendingDecision, type ProfileApi, type Project, type ProjectsApi, type SessionsApi, type TaskboardsApi, type TraceApi } from "./api";
import { ArchitectureView } from "./Architecture";
import { DecisionsInbox } from "./DecisionsInbox";
import { DocsView } from "./Docs";
import { EnvironmentsView } from "./Environments";
import { GitHubView } from "./GitHub";
import { ProfileView } from "./Profile";
import { SessionsView } from "./Sessions";
import { TaskboardsView } from "./Taskboards";
import { requestTerminalFocus, type TerminalHandle } from "./TerminalPane";
import { TraceView } from "./Trace";
import { Welcome } from "./Welcome";

interface Props {
  api: ProjectsApi;
  docsApi?: DocsApi;
  boardsApi?: TaskboardsApi;
  githubApi?: GitHubApi;
  profileApi?: ProfileApi;
  traceApi?: TraceApi;
  environmentsApi?: EnvironmentsApi;
  architectureApi?: ArchitectureApi;
  sessionsApi?: SessionsApi;
  createTerminal?: () => TerminalHandle;
}

type View = "docs" | "boards" | "github" | "trace" | "architecture" | "environments" | "sessions";
const allViews: { id: View; label: string }[] = [
  { id: "docs", label: "Documentos" },
  { id: "boards", label: "Tableros" },
  { id: "github", label: "GitHub" },
  { id: "trace", label: "Trazabilidad" },
  { id: "architecture", label: "Arquitectura" },
  { id: "environments", label: "Entornos" },
  { id: "sessions", label: "Sesiones" },
];

export function App({ api, docsApi, boardsApi, githubApi, profileApi, traceApi, environmentsApi, architectureApi, sessionsApi, createTerminal }: Props) {
  const [projects, setProjects] = useState<Project[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [pendingRemove, setPendingRemove] = useState<string | null>(null);
  const [closePromptCount, setClosePromptCount] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  // Last document or session opened in each project, so coming back resumes the context.
  const [openDocs, setOpenDocs] = useState<Record<string, string>>({});
  const [openSessions, setOpenSessions] = useState<Record<string, string>>({});
  const [view, setView] = useState<View>("docs");
  // The Chuli profile and Decisions inbox are global, not per project.
  const [section, setSection] = useState<"project" | "decisions" | "profile" | "welcome">("project");
  const [pendingDecisions, setPendingDecisions] = useState<PendingDecision[]>([]);
  const [sessionJumpSeq, setSessionJumpSeq] = useState(0);
  // Once opened, the profile view stays mounted: leaving it while a change is
  // being applied must not lose that state or re-enable its actions.
  const [profileOpened, setProfileOpened] = useState(false);
  // The first-run guide, also kept mounted while it is open.
  const [guideOpen, setGuideOpen] = useState(false);
  const [profileSeq, setProfileSeq] = useState(0);
  const firstRunChecked = useRef(false);
  // Board to bring into view when Tableros opens from Trazabilidad.
  const [boardFocus, setBoardFocus] = useState<string | null>(null);
  const tabRefs = useRef<Record<View, HTMLButtonElement | null>>({ docs: null, boards: null, github: null, trace: null, architecture: null, environments: null, sessions: null });
  // Only the views whose API is available get a tab.
  const views = useMemo(() => {
    const available: Record<View, unknown> = { docs: true, boards: boardsApi, github: githubApi, trace: traceApi, architecture: architectureApi, environments: environmentsApi, sessions: sessionsApi };
    return allViews.filter((v) => available[v.id]);
  }, [boardsApi, githubApi, traceApi, architectureApi, environmentsApi, sessionsApi]);

  function selectView(v: View) {
    setView(v);
    setBoardFocus(null);
  }

  // Tabs follow the ARIA pattern: arrows (and Home/End) move and select.
  function onTabKey(e: KeyboardEvent) {
    const i = views.findIndex((v) => v.id === view);
    const next =
      e.key === "ArrowRight" ? (i + 1) % views.length
      : e.key === "ArrowLeft" ? (i - 1 + views.length) % views.length
      : e.key === "Home" ? 0
      : e.key === "End" ? views.length - 1
      : -1;
    if (next < 0) return;
    e.preventDefault();
    selectView(views[next].id);
    tabRefs.current[views[next].id]?.focus();
  }

  const rememberDoc = useCallback(
    (projectId: string, path: string) =>
      setOpenDocs((m) => (m[projectId] === path ? m : { ...m, [projectId]: path })),
    [],
  );
  const onOpenDoc = useMemo(
    () => (selectedId ? (path: string) => rememberDoc(selectedId, path) : undefined),
    [selectedId, rememberDoc],
  );

  const refresh = useCallback(async () => {
    try {
      const list = await api.list();
      setProjects(list);
      setSelectedId((current) =>
        current && list.some((p) => p.id === current) ? current : list[0]?.id ?? null,
      );
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }, [api]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  // First run: no projects and no tool with Chuli. Checked once per launch and
  // never stored, so skipping the guide lasts until the app is opened again.
  useEffect(() => {
    if (loading || firstRunChecked.current) return;
    firstRunChecked.current = true;
    if (!profileApi || projects.length > 0) return;
    profileApi
      .clients()
      .then((list) => {
        if (list.length > 0 && list.every((c) => !c.installed && !c.error)) openGuide();
      })
      .catch(() => {}); // Perfil shows why the profiles cannot be read
  }, [loading, projects, profileApi]);

  function openGuide() {
    setGuideOpen(true);
    setSection("welcome");
  }

  function closeGuide() {
    setGuideOpen(false);
    setProfileSeq((n) => n + 1);
    setSection("project");
  }

  useEffect(() => {
    if (!sessionsApi) return;
    return sessionsApi.onCloseRequested((ev) => {
      setClosePromptCount(ev.runningCount);
    });
  }, [sessionsApi]);

  const refreshPendingDecisions = useCallback(async () => {
    if (!sessionsApi?.pendingDecisions) return;
    try {
      const list = await sessionsApi.pendingDecisions();
      setPendingDecisions(list);
    } catch {
      // Ignorar errores transitorios al refrescar decisiones pendientes.
    }
  }, [sessionsApi]);

  useEffect(() => {
    if (!sessionsApi) {
      setPendingDecisions([]);
      return;
    }
    let cancelled = false;
    void sessionsApi
      .pendingDecisions?.()
      .then((list) => {
        if (!cancelled) setPendingDecisions(list);
      })
      .catch(() => {});

    const offLive = sessionsApi.onLive?.((ev) => {
      if (!cancelled) {
        setPendingDecisions(ev.pendingDecisions ?? []);
      }
    });
    return () => {
      cancelled = true;
      offLive?.();
    };
  }, [sessionsApi]);

  const handleSelectDecision = useCallback((decision: PendingDecision) => {
    requestTerminalFocus(decision.sessionID);
    setOpenSessions((prev) =>
      prev[decision.projectID] === decision.sessionID
        ? prev
        : { ...prev, [decision.projectID]: decision.sessionID },
    );
    setSessionJumpSeq((n) => n + 1);
    setSelectedId(decision.projectID);
    setView("sessions");
    setSection("project");
  }, []);

  async function confirmAppClose() {
    if (!sessionsApi) return;
    setError(null);
    try {
      setClosePromptCount(null);
      await sessionsApi.confirmClose();
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  async function addProject() {
    setError(null);
    try {
      const path = await api.pickFolder();
      if (!path) return;
      const project = await api.add(path);
      await refresh();
      setSelectedId(project.id);
      setSection("project");
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  async function confirmRemove(id: string) {
    setError(null);
    try {
      await api.remove(id);
      setPendingRemove(null);
      setOpenDocs(({ [id]: _dropped, ...rest }) => rest);
      await refresh();
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  const selected = projects.find((p) => p.id === selectedId) ?? null;

  return (
    <div className="shell">
      <nav className="sidebar" aria-label="Proyectos">
        <header className="sidebar-header">
          <span className="brand">
            CHULI<span className="cursor" aria-hidden="true" />
          </span>
          <button type="button" className="add-project" onClick={addProject}>
            <span aria-hidden="true">+ </span>Agregar proyecto
          </button>
          <p className="sidebar-label">Proyectos</p>
        </header>
        {loading ? (
          <p className="muted">Cargando proyectos…</p>
        ) : projects.length === 0 ? (
          <p className="muted">Todavía no agregaste proyectos.</p>
        ) : (
          <ul className="project-list">
            {projects.map((p) => (
              <li key={p.id}>
                <button
                  type="button"
                  className="project-item"
                  aria-current={section === "project" && p.id === selectedId ? "page" : undefined}
                  onClick={() => {
                    setSelectedId(p.id);
                    setSection("project");
                  }}
                  title={p.path}
                >
                  <span className="project-name">{p.name}</span>
                  {!p.available && <span className="badge warn">no disponible</span>}
                </button>
              </li>
            ))}
          </ul>
        )}
        {(sessionsApi || profileApi) && (
          <div className="sidebar-footer">
            {sessionsApi && (
              <button
                type="button"
                aria-current={section === "decisions" ? "page" : undefined}
                onClick={() => setSection("decisions")}
                style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: "0.5rem" }}
              >
                <span>Decisiones</span>
                <span
                  className={pendingDecisions.length > 0 ? "badge warn" : "badge"}
                  aria-label={`${pendingDecisions.length} ${pendingDecisions.length === 1 ? "decisión pendiente" : "decisiones pendientes"}`}
                >
                  {pendingDecisions.length}
                </span>
              </button>
            )}
            {profileApi && (
              <button
                type="button"
                aria-current={section === "profile" ? "page" : undefined}
                onClick={() => {
                  setSection("profile");
                  setProfileOpened(true);
                }}
              >
                Perfil de Chuli
              </button>
            )}
          </div>
        )}
      </nav>

      <main className="content">
        {closePromptCount !== null && (
          <div className="confirm close-confirm" role="alertdialog" aria-labelledby="close-app-title">
            <p id="close-app-title">
              Hay {closePromptCount} {closePromptCount === 1 ? "sesión activa" : "sesiones activas"} en
              ejecución. ¿Querés detenerlas antes de cerrar Chuli?
            </p>
            <button type="button" className="danger" onClick={confirmAppClose}>
              Detener sesiones y cerrar
            </button>
            <button type="button" onClick={() => setClosePromptCount(null)}>
              Seguir trabajando
            </button>
          </div>
        )}
        {error && (
          <div role="alert" className="alert">
            {error}
          </div>
        )}
        {profileApi && profileOpened && (
          <section aria-labelledby="profile-title" className="project" hidden={section !== "profile"}>
            <header className="project-header">
              <h1 id="profile-title">Perfil de Chuli</h1>
            </header>
            <ProfileView api={profileApi} onOpenGuide={openGuide} reloadKey={profileSeq} />
          </section>
        )}
        {profileApi && guideOpen && (
          <div className="welcome-host" hidden={section !== "welcome"}>
            <Welcome
              api={profileApi}
              onClose={closeGuide}
              onAddProject={() => {
                closeGuide();
                void addProject();
              }}
            />
          </div>
        )}
        {section === "decisions" && sessionsApi ? (
          <DecisionsInbox
            decisions={pendingDecisions}
            onSelectDecision={handleSelectDecision}
            onRefresh={() => void refreshPendingDecisions()}
          />
        ) : section === "profile" || section === "welcome" ? null : selected ? (
          <section aria-labelledby="project-title" className="project">
            <header className="project-header">
            <div className="project-title">
              <h1 id="project-title">{selected.name}</h1>
              <p className="path">{selected.path}</p>
            </div>
            {!selected.available && (
              <p role="status" className="notice">
                La carpeta ya no existe o no se puede abrir. Podés quitar el proyecto de la lista.
              </p>
            )}
            {pendingRemove === selected.id ? (
              <div className="confirm" role="group" aria-label="Confirmar quitar proyecto">
                <p>
                  Se quita <strong>{selected.name}</strong> de la lista. No se borra ni se mueve ningún
                  archivo de su carpeta.
                </p>
                <button type="button" className="danger" onClick={() => confirmRemove(selected.id)}>
                  Quitar de la lista
                </button>
                <button type="button" onClick={() => setPendingRemove(null)}>
                  Cancelar
                </button>
              </div>
            ) : (
              <button type="button" className="ghost" onClick={() => setPendingRemove(selected.id)}>
                Quitar proyecto…
              </button>
            )}
            </header>
            {selected.available && views.length > 1 && (
              <div role="tablist" aria-label="Vista del proyecto" className="tabs" onKeyDown={onTabKey}>
                {views.map((v) => (
                  <button
                    key={v.id}
                    ref={(el) => {
                      tabRefs.current[v.id] = el;
                    }}
                    type="button"
                    role="tab"
                    id={`tab-${v.id}`}
                    aria-selected={view === v.id}
                    aria-controls="project-view"
                    tabIndex={view === v.id ? 0 : -1}
                    onClick={() => selectView(v.id)}
                  >
                    {v.label}
                  </button>
                ))}
              </div>
            )}
            {selected.available && (
              // Keyed by project: switching remounts the view, so nothing from the
              // previous project (including in-flight reads) can leak into this one.
              <div
                id="project-view"
                key={selected.id}
                role={views.length > 1 ? "tabpanel" : undefined}
                aria-labelledby={views.length > 1 ? `tab-${view}` : undefined}
              >
                {view === "boards" && boardsApi ? (
                  <TaskboardsView api={boardsApi} projectId={selected.id} focus={boardFocus ?? undefined} />
                ) : view === "github" && githubApi ? (
                  <GitHubView api={githubApi} projectId={selected.id} />
                ) : view === "environments" && environmentsApi ? (
                  <EnvironmentsView api={environmentsApi} projectId={selected.id} />
                ) : view === "architecture" && architectureApi ? (
                  <ArchitectureView
                    api={architectureApi}
                    projectId={selected.id}
                    onOpenDoc={(path) => {
                      rememberDoc(selected.id, path);
                      setView("docs");
                    }}
                    onOpenBoard={
                      boardsApi
                        ? (path) => {
                            setBoardFocus(path);
                            setView("boards");
                          }
                        : undefined
                    }
                  />
                ) : view === "sessions" && sessionsApi ? (
                  <SessionsView
                    key={`${selected.id}:${sessionJumpSeq}`}
                    api={sessionsApi}
                    projectId={selected.id}
                    selectedSessionId={openSessions[selected.id]}
                    onSelectSession={(sid) =>
                      setOpenSessions((prev) => {
                        if (!sid) {
                          const { [selected.id]: _dropped, ...rest } = prev;
                          return rest;
                        }
                        return prev[selected.id] === sid ? prev : { ...prev, [selected.id]: sid };
                      })
                    }
                    createTerminal={createTerminal}
                  />
                ) : view === "trace" && traceApi ? (
                  <TraceView
                    api={traceApi}
                    projectId={selected.id}
                    onOpenDoc={(path) => {
                      // DocsView reads the document to restore when it mounts.
                      rememberDoc(selected.id, path);
                      setView("docs");
                    }}
                    onOpenBoard={(path) => {
                      setBoardFocus(path);
                      setView("boards");
                    }}
                  />
                ) : (
                  docsApi && (
                    <DocsView
                      api={docsApi}
                      projectId={selected.id}
                      initialPath={openDocs[selected.id]}
                      onOpen={onOpenDoc}
                    />
                  )
                )}
              </div>
            )}
          </section>
        ) : (
          !loading && (
            <section className="empty">
              <h1>Tus proyectos, en un solo lugar</h1>
              <p>Agregá la carpeta de un repositorio Git para empezar.</p>
            </section>
          )
        )}
      </main>
    </div>
  );
}
