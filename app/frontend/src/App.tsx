import { useCallback, useEffect, useMemo, useRef, useState, type CSSProperties } from "react";
import { errorMessage, type ArchitectureApi, type DocsApi, type EnvironmentsApi, type GitHubApi, type PendingDecision, type ProfileApi, type Project, type ProjectsApi, type SessionsApi, type TaskboardsApi, type TraceApi } from "./api";
import { ArchitectureView } from "./Architecture";
import { DecisionsInbox } from "./DecisionsInbox";
import { DocsView } from "./Docs";
import { EnvironmentsView } from "./Environments";
import { GitHubView } from "./GitHub";
import { HomeView, type RemoteCache } from "./Home";
import { ProfileView } from "./Profile";
import { SearchDialog, type SearchTarget } from "./Search";
import { SessionsView } from "./Sessions";
import type { TaskRef } from "./boardState";
import { useNumberPref, useSidebarRail } from "./prefs";
import { Sidebar } from "./Sidebar";
import { Splitter } from "./Splitter";
import { UpdatesPanel, useUpdates } from "./Updates";
import { TaskboardsView, type BoardFocus } from "./Taskboards";
import { requestTerminalFocus, type TerminalHandle } from "./TerminalPane";
import { TraceView } from "./Trace";
import { useSessions } from "./useSessions";
import { allViews, type View } from "./views";
import { Welcome } from "./Welcome";

const sidebarWidth = { initial: 232, min: 190, max: 420 };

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
  // Last view of each project: a project starts in Inicio and is resumed where it was left.
  const [openViews, setOpenViews] = useState<Record<string, View>>({});
  const [searching, setSearching] = useState(false);
  const [rail, toggleRail] = useSidebarRail();
  const [navWidth, setNavWidth] = useNumberPref("chuli.sidebar.width", sidebarWidth.initial, sidebarWidth.min, sidebarWidth.max);
  // Only the terminal on screen; it does not outlast the Sesiones view.
  const [expanded, setExpanded] = useState(false);
  const [creatingSession, setCreatingSession] = useState<boolean | TaskRef>(false);
  // Bumped when a jump comes from outside the view, so the focus follows it.
  const [jumpSeq, setJumpSeq] = useState(0);
  const main = useRef<HTMLElement>(null);
  const remote = useRef(new Map<string, RemoteCache>());
  // The Chuli profile and Decisions inbox are global, not per project.
  const [section, setSection] = useState<"project" | "decisions" | "profile" | "welcome">("project");
  const [pendingDecisions, setPendingDecisions] = useState<PendingDecision[]>([]);
  const [decisionsState, setDecisionsState] = useState<"loading" | "ok" | "error">("loading");
  const [docJumpSeq, setDocJumpSeq] = useState(0);
  // Once opened, the profile view stays mounted: leaving it while a change is
  // being applied must not lose that state or re-enable its actions.
  const [profileOpened, setProfileOpened] = useState(false);
  // The first-run guide, also kept mounted while it is open.
  const [guideOpen, setGuideOpen] = useState(false);
  const [profileSeq, setProfileSeq] = useState(0);
  const updates = useUpdates(profileApi);
  const firstRunChecked = useRef(false);
  // Board (and task) to bring into view when Tableros opens from another view.
  const [boardFocus, setBoardFocus] = useState<BoardFocus | null>(null);
  // Only the views whose API is available are listed.
  const views = useMemo(() => {
    const available: Record<View, unknown> = { home: true, docs: docsApi, boards: boardsApi, github: githubApi, trace: traceApi, architecture: architectureApi, environments: environmentsApi, sessions: sessionsApi };
    return allViews.filter((v) => available[v.id]);
  }, [docsApi, boardsApi, githubApi, traceApi, architectureApi, environmentsApi, sessionsApi]);

  const view = (selectedId && openViews[selectedId]) || "home";

  const showView = useCallback((projectId: string, v: View) => {
    setOpenViews((m) => (m[projectId] === v ? m : { ...m, [projectId]: v }));
    setSelectedId(projectId);
    setSection("project");
    setBoardFocus(null);
    setCreatingSession(false);
  }, []);

  const showBoard = (projectId: string, path: string, task?: string) => {
    showView(projectId, "boards");
    setBoardFocus({ path, task });
  };

  const rememberDoc = useCallback(
    (projectId: string, path: string) =>
      setOpenDocs((m) => (m[projectId] === path ? m : { ...m, [projectId]: path })),
    [],
  );
  const onOpenDoc = useMemo(
    () => (selectedId ? (path: string) => rememberDoc(selectedId, path) : undefined),
    [selectedId, rememberDoc],
  );

  const showDoc = (projectId: string, path: string) => {
    rememberDoc(projectId, path);
    setDocJumpSeq((n) => n + 1);
    showView(projectId, "docs");
  };

  const showSession = useCallback(
    (projectId: string, sessionId: string) => {
      requestTerminalFocus(sessionId);
      setOpenSessions((prev) => (prev[projectId] === sessionId ? prev : { ...prev, [projectId]: sessionId }));
      showView(projectId, "sessions");
    },
    [showView],
  );

  function openProfile() {
    setSection("profile");
    setProfileOpened(true);
  }

  /** Runs a change of view that removes the control that asked for it. */
  function jump(go: () => void) {
    go();
    setJumpSeq((n) => n + 1);
  }

  function openResult(t: SearchTarget) {
    setSearching(false);
    setJumpSeq((n) => n + 1);
    if (t.kind === "decisions") return setSection("decisions");
    if (t.kind === "profile") return openProfile();
    if (t.kind === "project") {
      setSelectedId(t.id);
      return setSection("project");
    }
    if (!selectedId) return;
    if (t.kind === "view") showView(selectedId, t.view);
    else if (t.kind === "board") showBoard(selectedId, t.path, t.task);
    else if (t.kind === "doc") showDoc(selectedId, t.path);
    else showSession(selectedId, t.id);
  }

  // After a jump the focus goes to the content, unless the view already took it.
  useEffect(() => {
    if (jumpSeq > 0 && !main.current?.contains(document.activeElement)) main.current?.focus();
  }, [jumpSeq]);

  // Captured before xterm sees it. Inside a terminal Ctrl K and Ctrl B belong to the shell.
  useEffect(() => {
    const onKey = (e: globalThis.KeyboardEvent) => {
      const key = e.key.toLowerCase();
      if ((key !== "k" && key !== "b") || e.altKey || !(e.ctrlKey || e.metaKey)) return;
      const inTerminal = e.target instanceof Element && e.target.closest(".terminal-host");
      if (inTerminal && !e.shiftKey && !e.metaKey) return;
      e.preventDefault();
      e.stopPropagation();
      if (key === "k") setSearching(true);
      else if (!e.repeat) toggleRail();
    };
    window.addEventListener("keydown", onKey, true);
    return () => window.removeEventListener("keydown", onKey, true);
  }, [toggleRail]);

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
      setDecisionsState("ok");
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
    if (!sessionsApi.pendingDecisions) setDecisionsState("ok");
    void sessionsApi
      .pendingDecisions?.()
      .then((list) => {
        if (cancelled) return;
        setPendingDecisions(list);
        setDecisionsState("ok");
      })
      .catch(() => !cancelled && setDecisionsState("error"));

    const offLive = sessionsApi.onLive?.((ev) => {
      if (!cancelled) {
        setPendingDecisions(ev.pendingDecisions ?? []);
        setDecisionsState("ok");
      }
    });
    return () => {
      cancelled = true;
      offLive?.();
    };
  }, [sessionsApi]);

  const handleSelectDecision = useCallback((d: PendingDecision) => showSession(d.projectID, d.sessionID), [showSession]);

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
      setOpenViews(({ [id]: _dropped, ...rest }) => rest);
      await refresh();
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  const selected = projects.find((p) => p.id === selectedId) ?? null;
  const ownDecisions = pendingDecisions.filter((d) => d.projectID === selectedId);
  const waiting = useMemo(() => new Set(pendingDecisions.filter((d) => d.projectID === selectedId).map((d) => d.sessionID)), [pendingDecisions, selectedId]);
  const sessionList = useSessions(sessionsApi, selected?.available ? selected.id : null);
  const inSessions = section === "project" && view === "sessions" && !!selected?.available;
  const onlyTerminal = expanded && inSessions && sessionList.sessions.length > 0;
  useEffect(() => {
    if (!inSessions) setExpanded(false);
  }, [inSessions]);
  const openSession = selectedId ? openSessions[selectedId] : undefined;
  const currentSession = inSessions ? (sessionList.sessions.find((s) => s.id === openSession) ?? sessionList.sessions[0])?.id ?? null : null;
  const newSession = (projectId: string, task: true | TaskRef = true) =>
    jump(() => {
      showView(projectId, "sessions");
      setCreatingSession(task);
    });
  const viewLabel = views.find((v) => v.id === view)?.label;

  return (
    <div className={`shell${rail ? " rail" : ""}${onlyTerminal ? " only-terminal" : ""}`} style={{ "--sidebar-width": `${navWidth}px` } as CSSProperties}>
      <Sidebar
        projects={projects}
        loading={loading}
        selected={selected}
        views={views}
        view={section === "project" ? view : null}
        section={section}
        waiting={waiting}
        sessions={sessionList}
        currentSession={currentSession}
        onOpenSession={(id) => selected && showSession(selected.id, id)}
        onNewSession={() => selected && newSession(selected.id)}
        rail={rail}
        onToggleRail={toggleRail}
        decisions={sessionsApi ? pendingDecisions.length : undefined}
        hasProfile={!!profileApi}
        updateReady={updates.unseen}
        onSelectProject={(id) => {
          setSelectedId(id);
          setBoardFocus(null);
          setCreatingSession(false);
          setSection("project");
        }}
        onAddProject={() => void addProject()}
        onSelectView={(v) => selected && showView(selected.id, v)}
        onSearch={() => setSearching(true)}
        onDecisions={() => setSection("decisions")}
        onProfile={openProfile}
      />
      {!rail && !onlyTerminal && <Splitter label="Ancho de la barra lateral" orientation="vertical" value={navWidth} min={sidebarWidth.min} max={sidebarWidth.max} initial={sidebarWidth.initial} onChange={setNavWidth} />}
      {searching && (
        <SearchDialog
          project={selected}
          projects={projects}
          views={views}
          docsApi={docsApi}
          boardsApi={boardsApi}
          sessionsApi={sessionsApi}
          hasProfile={!!profileApi}
          onClose={() => setSearching(false)}
          onOpen={openResult}
        />
      )}

      <main ref={main} className="content" tabIndex={-1}>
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
            <UpdatesPanel state={updates} onOpen={(url) => profileApi.openExternal(url)} />
            <ProfileView api={profileApi} onOpenGuide={openGuide} reloadKey={profileSeq} onApplied={() => void updates.check(false)} />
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
              <h1 id="project-title">{selected.available ? viewLabel : selected.name}</h1>
              <p className="path">{selected.available && view !== "home" ? selected.name : selected.path}</p>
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
              (view === "home" || !selected.available) && (
                <button type="button" className="ghost" onClick={() => setPendingRemove(selected.id)}>
                  Quitar proyecto…
                </button>
              )
            )}
            </header>
            {selected.available && (
              // Keyed by project: switching remounts the view, so nothing from the
              // previous project (including in-flight reads) can leak into this one.
              <div id="project-view" key={selected.id}>
                {view === "home" ? (
                  <HomeView
                    projectId={selected.id}
                    docsApi={docsApi}
                    boardsApi={boardsApi}
                    sessionsApi={sessionsApi}
                    githubApi={githubApi}
                    environmentsApi={environmentsApi}
                    decisions={ownDecisions}
                    decisionsState={decisionsState}
                    cache={remote.current}
                    onView={(v) => jump(() => showView(selected.id, v))}
                    onOpenBoard={(path, task) => jump(() => showBoard(selected.id, path, task))}
                    onOpenSession={(id) => jump(() => showSession(selected.id, id))}
                    onDecision={(d) => jump(() => handleSelectDecision(d))}
                    onNewSession={() => newSession(selected.id)}
                  />
                ) : view === "boards" && boardsApi ? (
                  <TaskboardsView
                    api={boardsApi}
                    projectId={selected.id}
                    focus={boardFocus ?? undefined}
                    onStartSession={sessionsApi && ((task) => newSession(selected.id, task))}
                  />
                ) : view === "github" && githubApi ? (
                  <GitHubView api={githubApi} projectId={selected.id} />
                ) : view === "environments" && environmentsApi ? (
                  <EnvironmentsView api={environmentsApi} projectId={selected.id} />
                ) : view === "architecture" && architectureApi ? (
                  <ArchitectureView
                    api={architectureApi}
                    projectId={selected.id}
                    onOpenDoc={(path) => showDoc(selected.id, path)}
                    onOpenBoard={
                      boardsApi ? (path) => showBoard(selected.id, path) : undefined
                    }
                  />
                ) : view === "sessions" && sessionsApi ? (
                  <SessionsView
                    api={sessionsApi}
                    projectId={selected.id}
                    list={sessionList}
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
                    creating={creatingSession}
                    onCreating={setCreatingSession}
                    navHidden={rail || onlyTerminal}
                    expanded={onlyTerminal}
                    onExpanded={setExpanded}
                    onOpenBoard={boardsApi ? (path, task) => jump(() => showBoard(selected.id, path, task)) : undefined}
                  />
                ) : view === "trace" && traceApi ? (
                  <TraceView
                    api={traceApi}
                    projectId={selected.id}
                    onOpenDoc={(path) => showDoc(selected.id, path)}
                    onOpenBoard={(path) => showBoard(selected.id, path)}
                  />
                ) : (
                  docsApi && (
                    // DocsView reads the document to restore when it mounts.
                    <DocsView
                      key={docJumpSeq}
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
