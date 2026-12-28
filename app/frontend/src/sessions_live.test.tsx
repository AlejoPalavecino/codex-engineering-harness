import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { SessionsView } from "./Sessions";
import { useSessions } from "./useSessions";
import type {
  AgentClient,
  DocsApi,
  LiveEventPayload,
  LiveSnapshot,
  PendingDecision,
  Project,
  ProjectsApi,
  SessionView,
  SessionsApi,
  WorktreeFileDiff,
} from "./api";
import type { TerminalHandle } from "./TerminalPane";
import { expectProject, expectView } from "./testNav";

function makeTerminal(): TerminalHandle {
  return {
    cols: 80,
    rows: 24,
    open: vi.fn(),
    write: vi.fn(),
    clear: vi.fn(),
    focus: vi.fn(),
    dispose: vi.fn(),
    fit: vi.fn(),
    onData: vi.fn(() => ({ dispose: () => {} })),
    onResize: vi.fn(() => ({ dispose: () => {} })),
    attachCustomKeyEventHandler: vi.fn(),
  };
}

function createLiveSessionsMock(initialSessions: SessionView[]) {
  const snapshots = new Map<string, LiveSnapshot>();
  const diffs = new Map<string, WorktreeFileDiff>();
  const liveListeners = new Set<(ev: LiveEventPayload) => void>();

  const clients: AgentClient[] = [
    { id: "codex", label: "Codex CLI", binary: "codex", available: true },
    { id: "shell", label: "Shell", binary: "sh", available: true },
  ];

  const api: SessionsApi = {
    clients: vi.fn(async () => clients),
    list: vi.fn(async (projectId: string) =>
      initialSessions.filter((s) => s.projectID === projectId),
    ),
    create: vi.fn(),
    open: vi.fn(),
    write: vi.fn(async () => {}),
    resize: vi.fn(async () => {}),
    history: vi.fn(async () => ""),
    stop: vi.fn(async () => {}),
    removeSummary: vi.fn(),
    remove: vi.fn(async () => {}),
    onOutput: vi.fn(() => () => {}),
    onExit: vi.fn(() => () => {}),
    confirmClose: vi.fn(async () => {}),
    onCloseRequested: vi.fn(() => () => {}),
    liveSnapshot: vi.fn(async (sessionId: string): Promise<LiveSnapshot> => {
      const snap = snapshots.get(sessionId);
      if (snap) return snap;
      const sess = initialSessions.find((s) => s.id === sessionId);
      return {
        sessionID: sessionId,
        projectID: sess?.projectID ?? "",
        planSource: "none",
        sourceStatus: "unavailable",
        steps: [],
        files: [],
        updatedAt: "2026-12-11T18:00:00Z",
      };
    }),
    worktreeFileDiff: vi.fn(async (sessionId: string, relPath: string) => {
      const diff = diffs.get(`${sessionId}:${relPath}`);
      if (!diff) throw new Error("diff no encontrado");
      return diff;
    }),
    pendingDecisions: vi.fn(async () => []),
    onLive: vi.fn((cb) => {
      liveListeners.add(cb);
      return () => liveListeners.delete(cb);
    }),
  };

  return {
    api,
    setSnapshot: (snap: LiveSnapshot) => snapshots.set(snap.sessionID, snap),
    setDiff: (sessionId: string, diff: WorktreeFileDiff) =>
      diffs.set(`${sessionId}:${diff.path}`, diff),
    emitLive: (ev: LiveEventPayload) => {
      liveListeners.forEach((cb) => cb(ev));
    },
  };
}

const sessionProjA: SessionView = {
  id: "sess-a1",
  projectID: "proj-a",
  title: "Plan vivo A",
  client: "codex",
  branch: "chuli/plan-vivo-a",
  baseRef: "main",
  worktreePath: "/cache/wt/proj-a/sess-a1",
  createdAt: "2026-12-11T17:00:00Z",
  lastActiveAt: "2026-12-11T17:00:00Z",
  state: "running",
  worktree: { exists: true, dirty: true, changedFiles: 2, aheadCommits: 0 },
};

const sessionProjB: SessionView = {
  id: "sess-b1",
  projectID: "proj-b",
  title: "Otra app B",
  client: "claude",
  branch: "chuli/otra-app-b",
  baseRef: "main",
  worktreePath: "/cache/wt/proj-b/sess-b1",
  createdAt: "2026-12-11T17:10:00Z",
  lastActiveAt: "2026-12-11T17:10:00Z",
  state: "running",
  worktree: { exists: true, dirty: false, changedFiles: 0, aheadCommits: 0 },
};

/** The view with the list App shares between it and the sidebar. */
function Sessions({ api, projectId, createTerminal }: { api: SessionsApi; projectId: string; createTerminal: () => TerminalHandle }) {
  const list = useSessions(api, projectId);
  return <SessionsView api={api} projectId={projectId} list={list} onSelectSession={() => {}} creating={false} onCreating={() => {}} createTerminal={createTerminal} />;
}

describe("LiveInspector Plan | Archivos", () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it("plega y expande el panel, persiste estado y muestra estados textuales con símbolo y modo degradado", async () => {
    const user = userEvent.setup();
    const mock = createLiveSessionsMock([sessionProjA]);
    mock.setSnapshot({
      sessionID: "sess-a1",
      projectID: "proj-a",
      planSource: "codex",
      sourceStatus: "degraded",
      sourceCause: "línea JSONL incompleta al final del archivo",
      focus: "Construyendo panel lateral",
      steps: [
        { title: "Leer worktree", status: "done" },
        { title: "Armar LiveInspector", status: "in_progress" },
        { title: "Resolver bloqueo", status: "blocked" },
        { title: "Correr build final", status: "pending" },
      ],
      files: [],
      updatedAt: "2026-12-11T18:01:00Z",
    });

    render(<Sessions api={mock.api} projectId="proj-a" createTerminal={makeTerminal} />);

    const toggleBtn = await screen.findByRole("button", { name: /Plan \| Archivos/i });
    expect(toggleBtn).toHaveAttribute("aria-expanded", "true");

    const inspector = screen.getByRole("complementary", { name: /Inspector en vivo/i });
    expect(await screen.findByText(/Construyendo panel lateral/i)).toBeInTheDocument();
    expect(within(inspector).getByText(/codex/i)).toBeInTheDocument();
    expect(within(inspector).getByText(/modo degradado/i)).toBeInTheDocument();
    expect(within(inspector).getByText(/✓ hecho/i)).toBeInTheDocument();
    expect(within(inspector).getByText(/● en curso/i)).toBeInTheDocument();
    expect(within(inspector).getByText(/▲ bloqueado/i)).toBeInTheDocument();
    expect(within(inspector).getByText(/○ pendiente/i)).toBeInTheDocument();

    // Collapse panel and verify persistence in localStorage
    await user.click(toggleBtn);
    expect(toggleBtn).toHaveAttribute("aria-expanded", "false");
    expect(window.localStorage.getItem("chuli.liveInspector.open")).toBe("false");
    expect(screen.queryByRole("tablist", { name: /Inspector de sesión/i })).not.toBeInTheDocument();

    // Expand again
    await user.click(toggleBtn);
    expect(toggleBtn).toHaveAttribute("aria-expanded", "true");
    expect(window.localStorage.getItem("chuli.liveInspector.open")).toBe("true");
    expect(await screen.findByRole("tablist", { name: /Inspector de sesión/i })).toBeInTheDocument();
  });

  it("muestra archivos cambiados, diff truncado como texto plano seguro y aviso binario", async () => {
    const user = userEvent.setup();
    const mock = createLiveSessionsMock([sessionProjA]);
    mock.setSnapshot({
      sessionID: "sess-a1",
      projectID: "proj-a",
      planSource: "worktree-ttp",
      sourceStatus: "unavailable",
      steps: [],
      files: [
        { path: "src/app.ts", status: "M", additions: 5, deletions: 2 },
        { path: "assets/logo.png", status: "A", additions: 0, deletions: 0, binary: true },
      ],
      updatedAt: "2026-12-11T18:02:00Z",
    });
    mock.setDiff("sess-a1", {
      path: "src/app.ts",
      status: "M",
      diff: "@@ -1,1 +1,1 @@\n+<script>alert(1)</script>\n-old()\n",
      truncated: true,
    });
    mock.setDiff("sess-a1", {
      path: "assets/logo.png",
      status: "A",
      diff: "",
      binary: true,
    });

    const { container } = render(
      <Sessions api={mock.api} projectId="proj-a" createTerminal={makeTerminal} />,
    );

    expect(await screen.findByText(/Sin pasos de plan reportados todavía/i)).toBeInTheDocument();

    const filesTab = screen.getByRole("tab", { name: /Archivos/i });
    await user.click(filesTab);

    const codeBtn = await screen.findByRole("button", { name: /src\/app\.ts/i });
    await user.click(codeBtn);

    expect(await screen.findByText(/truncado a 64 KiB/i)).toBeInTheDocument();
    expect(screen.getByText(/\+<script>alert\(1\)<\/script>/)).toBeInTheDocument();
    expect(container.querySelector("script")).toBeNull();

    const binBtn = screen.getByRole("button", { name: /assets\/logo\.png/i });
    await user.click(binBtn);
    expect(await screen.findByText(/Archivo binario/i)).toBeInTheDocument();
  });

  it("distingue un fallo al leer los archivos de un worktree sin cambios", async () => {
    const user = userEvent.setup();
    const mock = createLiveSessionsMock([sessionProjA]);
    const base: LiveSnapshot = {
      sessionID: "sess-a1",
      projectID: "proj-a",
      planSource: "none",
      sourceStatus: "unavailable",
      steps: [],
      files: [],
      updatedAt: "2026-12-26T18:00:00Z",
    };
    mock.setSnapshot({ ...base, filesError: "la carpeta del worktree no existe" });
    render(<Sessions api={mock.api} projectId="proj-a" createTerminal={makeTerminal} />);

    // The tab itself says it, since the panel opens on Plan.
    await user.click(await screen.findByRole("tab", { name: "Archivos (!), error de lectura" }));
    const alert = screen.getByRole("alert");
    expect(alert).toHaveTextContent(/No se pudieron leer los archivos modificados/i);
    expect(alert).toHaveTextContent(/la carpeta del worktree no existe/i);
    expect(screen.queryByText(/Sin cambios locales/i)).not.toBeInTheDocument();

    act(() => mock.emitLive({ snapshots: [base], pendingDecisions: [] }));
    expect(await screen.findByRole("tab", { name: "Archivos (0)" })).toBeInTheDocument();
    expect(screen.getByText(/Sin cambios locales/i)).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("aisla eventos onLive por proyecto y sesión y limpia el inspector al cambiar de proyecto", async () => {
    const mock = createLiveSessionsMock([sessionProjA, sessionProjB]);
    mock.setSnapshot({
      sessionID: "sess-a1",
      projectID: "proj-a",
      planSource: "codex",
      sourceStatus: "active",
      focus: "Foco inicial A",
      steps: [{ title: "Paso inicial A", status: "in_progress" }],
      files: [],
      updatedAt: "2026-12-11T18:03:00Z",
    });
    mock.setSnapshot({
      sessionID: "sess-b1",
      projectID: "proj-b",
      planSource: "claude",
      sourceStatus: "active",
      focus: "Foco exclusivo B",
      steps: [{ title: "Paso B", status: "pending" }],
      files: [],
      updatedAt: "2026-12-11T18:03:00Z",
    });

    const { rerender } = render(
      <Sessions api={mock.api} projectId="proj-a" createTerminal={makeTerminal} />,
    );

    expect(await screen.findByText(/Foco inicial A/i)).toBeInTheDocument();

    // Event for another project/session must be ignored while viewing proj-a
    act(() => {
      mock.emitLive({
        snapshots: [
          {
            sessionID: "sess-b1",
            projectID: "proj-b",
            planSource: "claude",
            sourceStatus: "active",
            focus: "Fuga de proyecto B",
            steps: [{ title: "Paso secreto B", status: "in_progress" }],
            files: [],
            updatedAt: "2026-12-11T18:04:00Z",
          },
        ],
        pendingDecisions: [],
      });
    });

    expect(screen.queryByText(/Fuga de proyecto B/i)).not.toBeInTheDocument();
    expect(screen.getByText(/Foco inicial A/i)).toBeInTheDocument();

    // Event for matching project and session updates immediately
    act(() => {
      mock.emitLive({
        snapshots: [
          {
            sessionID: "sess-a1",
            projectID: "proj-a",
            planSource: "codex",
            sourceStatus: "active",
            focus: "Foco actualizado A",
            steps: [{ title: "Paso inicial A", status: "done" }],
            files: [],
            updatedAt: "2026-12-11T18:05:00Z",
          },
        ],
        pendingDecisions: [],
      });
    });

    expect(await screen.findByText(/Foco actualizado A/i)).toBeInTheDocument();

    // Switching project clears snapshot from A and loads B cleanly
    rerender(<Sessions api={mock.api} projectId="proj-b" createTerminal={makeTerminal} />);
    await waitFor(() => {
      expect(screen.queryByText(/Foco actualizado A/i)).not.toBeInTheDocument();
      expect(screen.getByText(/Foco exclusivo B/i)).toBeInTheDocument();
    });
  });
});

function fakeAppProjectsApi(projects: Project[]): ProjectsApi {
  return {
    list: vi.fn(async () => projects),
    add: vi.fn(),
    remove: vi.fn(),
    pickFolder: vi.fn(async () => ""),
  };
}

function fakeAppDocsApi(): DocsApi {
  return {
    list: vi.fn(async () => [{ path: "README.md", dir: "", name: "README.md" }]),
    read: vi.fn(async () => ({ path: "README.md", meta: null, body: "# Readme" })),
    openExternal: vi.fn(),
  };
}

describe("Bandeja global Decisiones y salto al foco", () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  it("actualiza el badge global, lista decisiones multi-proyecto y salta al TerminalPane sin escribir en PTY", async () => {
    const user = userEvent.setup();
    const projects: Project[] = [
      { id: "proj-a", name: "alpha-app", path: "/repos/alpha", available: true },
      { id: "proj-b", name: "beta-app", path: "/repos/beta", available: true },
    ];
    const terminals: TerminalHandle[] = [];
    const createTrackingTerminal = () => {
      const h = makeTerminal();
      terminals.push(h);
      return h;
    };

    const mock = createLiveSessionsMock([sessionProjA, sessionProjB]);
    render(
      <App
        api={fakeAppProjectsApi(projects)}
        docsApi={fakeAppDocsApi()}
        sessionsApi={mock.api}
        createTerminal={createTrackingTerminal}
      />,
    );

    await expectProject("alpha-app");

    // Badge global inicia en 0
    const navBtn = screen.getByRole("button", { name: /Decisiones/i });
    expect(navBtn).toHaveTextContent("0");

    // Emitir 2 decisiones pendientes entre proj-a y proj-b (incluyendo posible intento HTML en summary)
    const d1: PendingDecision = {
      id: "call-a1",
      sessionID: "sess-a1",
      projectID: "proj-a",
      projectName: "alpha-app",
      sessionTitle: "Plan vivo A",
      client: "codex",
      branch: "chuli/plan-vivo-a",
      source: "adapter",
      kind: "question",
      summary: "¿Aprobamos la migración inicial?",
      detectedAt: new Date(Date.now() - 45_000).toISOString(),
    };
    const d2: PendingDecision = {
      id: "pty-b1",
      sessionID: "sess-b1",
      projectID: "proj-b",
      projectName: "beta-app",
      sessionTitle: "Otra app B",
      client: "claude",
      branch: "chuli/otra-app-b",
      source: "pty-heuristic",
      kind: "approval",
      summary: "Confirm <img src=x onerror=alert(1)> deploy?",
      detectedAt: new Date(Date.now() - 15_000).toISOString(),
    };

    act(() => {
      mock.emitLive({
        snapshots: [],
        pendingDecisions: [d1, d2],
      });
    });

    const badge = await screen.findByLabelText("2 decisiones pendientes");
    expect(badge).toHaveTextContent("2");
    expect(badge.className).toContain("warn");

    // Abrir bandeja global Decisiones
    await user.click(screen.getByRole("button", { name: /Decisiones/i }));
    expect(await screen.findByRole("heading", { name: "Decisiones pendientes" })).toBeInTheDocument();

    const inboxList = screen.getByRole("list", { name: /Decisiones pendientes por sesión/i });
    expect(within(inboxList).getByText(/alpha-app/i)).toBeInTheDocument();
    expect(within(inboxList).getByText(/beta-app/i)).toBeInTheDocument();
    expect(within(inboxList).getByText(/adaptador/i)).toBeInTheDocument();
    expect(within(inboxList).getByText(/heurística PTY/i)).toBeInTheDocument();
    expect(within(inboxList).getByText(/Confirm <img src=x onerror=alert\(1\)> deploy\?/i)).toBeInTheDocument();
    expect(document.querySelector("img")).toBeNull();

    // Elegir la decisión de beta-app (sess-b1): cambia de proyecto, abre Sesiones, selecciona sess-b1 y enfoca TerminalPane sin llamar write()
    const targetItem = screen.getByRole("button", { name: /Otra app B/i });
    await user.click(targetItem);

    await expectProject("beta-app");
    await expectView("Sesiones");
    expect(await screen.findByRole("heading", { name: "Otra app B" })).toBeInTheDocument();

    await waitFor(() => {
      expect(terminals.length).toBeGreaterThan(0);
      expect(terminals[terminals.length - 1].focus).toHaveBeenCalled();
    });
    expect(mock.api.write).not.toHaveBeenCalled();

    // Al resolverse todas las decisiones pendientes, el badge vuelve a 0
    act(() => {
      mock.emitLive({
        snapshots: [],
        pendingDecisions: [],
      });
    });
    expect(screen.getByLabelText("0 decisiones pendientes")).toHaveTextContent("0");
  });
});
