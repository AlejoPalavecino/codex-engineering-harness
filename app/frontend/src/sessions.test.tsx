import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import type {
  AgentClient,
  CreateSessionRequest,
  DocsApi,
  Project,
  ProjectsApi,
  RemoveSessionOptions,
  SessionCloseRequestedEvent,
  SessionExitEvent,
  SessionOutputEvent,
  SessionRemoveSummary,
  SessionView,
  SessionsApi,
} from "./api";
import type { TerminalHandle } from "./TerminalPane";

interface FakeTerminalRecord extends TerminalHandle {
  written: string[];
  disposed: boolean;
  emitData(data: string): void;
  emitResize(cols: number, rows: number): void;
  triggerKey(ev: Partial<KeyboardEvent>): boolean;
}

function makeFakeTerminalFactory() {
  const handles: FakeTerminalRecord[] = [];
  const create = (): FakeTerminalRecord => {
    let dataCb: ((data: string) => void) | null = null;
    let resizeCb: ((size: { cols: number; rows: number }) => void) | null = null;
    let keyHandler: ((ev: KeyboardEvent) => boolean) | null = null;
    const rec: FakeTerminalRecord = {
      cols: 80,
      rows: 24,
      written: [],
      disposed: false,
      open: vi.fn(),
      write: vi.fn((d: string) => {
        rec.written.push(d);
      }),
      clear: vi.fn(),
      focus: vi.fn(),
      dispose: vi.fn(() => {
        rec.disposed = true;
      }),
      fit: vi.fn(),
      onData: vi.fn((cb) => {
        dataCb = cb;
        return { dispose: () => { dataCb = null; } };
      }),
      onResize: vi.fn((cb) => {
        resizeCb = cb;
        return { dispose: () => { resizeCb = null; } };
      }),
      attachCustomKeyEventHandler: vi.fn((fn) => {
        keyHandler = fn;
      }),
      emitData: (data: string) => dataCb?.(data),
      emitResize: (cols: number, rows: number) => resizeCb?.({ cols, rows }),
      triggerKey: (ev: Partial<KeyboardEvent>) =>
        keyHandler
          ? keyHandler({
              type: "keydown",
              shiftKey: false,
              key: "",
              preventDefault: vi.fn(),
              ...ev,
            } as KeyboardEvent)
          : true,
    };
    handles.push(rec);
    return rec;
  };
  return { handles, create };
}

function fakeProjectsApi(projects: Project[]): ProjectsApi {
  return {
    list: vi.fn(async () => projects),
    add: vi.fn(),
    remove: vi.fn(),
    pickFolder: vi.fn(async () => ""),
  };
}

function fakeDocsApi(): DocsApi {
  return {
    list: vi.fn(async () => [{ path: "README.md", dir: "", name: "README.md" }]),
    read: vi.fn(async () => ({ path: "README.md", meta: null, body: "# Readme" })),
    openExternal: vi.fn(),
  };
}

function createFakeSessionsApi(
  initialClients: AgentClient[],
  initialSessions: SessionView[] = [],
) {
  let sessions = [...initialSessions];
  const histories = new Map<string, string>();
  const outputListeners = new Set<(ev: SessionOutputEvent) => void>();
  const exitListeners = new Set<(ev: SessionExitEvent) => void>();
  const closeListeners = new Set<(ev: SessionCloseRequestedEvent) => void>();
  let seq = 1;

  const api: SessionsApi = {
    clients: vi.fn(async () => initialClients),
    list: vi.fn(async (projectId: string) =>
      sessions.filter((s) => s.projectID === projectId),
    ),
    create: vi.fn(async (req: CreateSessionRequest) => {
      const id = `sess-${seq++}`;
      const created: SessionView = {
        id,
        projectID: req.projectID,
        title: req.title,
        client: req.client,
        branch: `chuli/${req.title.toLowerCase().replace(/\s+/g, "-")}`,
        baseRef: req.baseRef || "main",
        worktreePath: `/cache/worktrees/${req.projectID}/${id}`,
        createdAt: "2026-12-11T16:00:00Z",
        lastActiveAt: "2026-12-11T16:00:00Z",
        state: "running",
        worktree: { exists: true, branch: `chuli/${id}`, dirty: false, changedFiles: 0, aheadCommits: 0 },
      };
      sessions = [created, ...sessions];
      return created;
    }),
    open: vi.fn(async (sessionId: string) => {
      sessions = sessions.map((s) =>
        s.id === sessionId ? { ...s, state: "running" as const } : s,
      );
      return sessions.find((s) => s.id === sessionId)!;
    }),
    write: vi.fn(async () => {}),
    resize: vi.fn(async () => {}),
    history: vi.fn(async (sessionId: string) => histories.get(sessionId) ?? ""),
    stop: vi.fn(async (sessionId: string) => {
      sessions = sessions.map((s) =>
        s.id === sessionId ? { ...s, state: "stopped" as const } : s,
      );
    }),
    removeSummary: vi.fn(async (sessionId: string): Promise<SessionRemoveSummary> => {
      const s = sessions.find((item) => item.id === sessionId)!;
      return {
        sessionID: s.id,
        projectID: s.projectID,
        title: s.title,
        branch: s.branch,
        baseRef: s.baseRef,
        worktreePath: s.worktreePath,
        running: s.state === "running",
        worktree: s.worktree,
        dirty: s.worktree.dirty,
        changedFiles: s.worktree.changedFiles,
        aheadCommits: s.worktree.aheadCommits,
        requiresForce: s.worktree.exists && s.worktree.dirty,
      };
    }),
    remove: vi.fn(async (sessionId: string, _opts: RemoveSessionOptions) => {
      sessions = sessions.filter((s) => s.id !== sessionId);
    }),
    onOutput: vi.fn((cb) => {
      outputListeners.add(cb);
      return () => outputListeners.delete(cb);
    }),
    onExit: vi.fn((cb) => {
      exitListeners.add(cb);
      return () => exitListeners.delete(cb);
    }),
    confirmClose: vi.fn(async () => {}),
    onCloseRequested: vi.fn((cb) => {
      closeListeners.add(cb);
      return () => closeListeners.delete(cb);
    }),
  };

  return {
    api,
    setHistory: (id: string, data: string) => histories.set(id, data),
    setSessions: (next: SessionView[]) => {
      sessions = next;
    },
    emitOutput: (ev: SessionOutputEvent) => {
      histories.set(ev.sessionID, (histories.get(ev.sessionID) ?? "") + ev.data);
      outputListeners.forEach((cb) => cb(ev));
    },
    emitExit: (ev: SessionExitEvent) => {
      sessions = sessions.map((s) =>
        s.id === ev.sessionID ? { ...s, state: "stopped" as const, exitCode: ev.exitCode } : s,
      );
      exitListeners.forEach((cb) => cb(ev));
    },
    emitCloseRequested: (runningCount: number) => {
      closeListeners.forEach((cb) => cb({ runningCount }));
    },
  };
}

const projA: Project = { id: "proj-a", name: "Alpha", path: "/repos/alpha", available: true };
const projB: Project = { id: "proj-b", name: "Beta", path: "/repos/beta", available: true };

const shellOnlyClients: AgentClient[] = [
  { id: "codex", label: "Codex", binary: "codex", available: false, cause: "no se encontró «codex» en PATH", hint: "Instalá Codex CLI." },
  { id: "claude", label: "Claude Code", binary: "claude", available: false, cause: "no se encontró «claude» en PATH", hint: "Instalá Claude Code." },
  { id: "agy", label: "AGY CLI", binary: "agy", available: false, cause: "no se encontró «agy» en PATH", hint: "Instalá AGY CLI." },
  { id: "shell", label: "Shell", binary: "pwsh", path: "C:\\pwsh.exe", available: true },
];

describe("Sesiones · pestaña, terminal xterm y confirmaciones", () => {
  it("navega por teclado a Sesiones, degrada sin CLIs de IA y opera terminal xterm y reapertura", async () => {
    const user = userEvent.setup();
    const fake = createFakeSessionsApi(shellOnlyClients);
    const termFactory = makeFakeTerminalFactory();

    render(
      <App
        api={fakeProjectsApi([projA])}
        docsApi={fakeDocsApi()}
        sessionsApi={fake.api}
        createTerminal={termFactory.create}
      />,
    );

    const docsTab = await screen.findByRole("tab", { name: "Documentos" });
    docsTab.focus();
    await user.keyboard("{End}");

    const sessionsTab = screen.getByRole("tab", { name: "Sesiones" });
    expect(sessionsTab).toHaveAttribute("aria-selected", "true");
    expect(sessionsTab).toHaveFocus();

    // Missing AI CLIs are reported without blocking Shell creation.
    const statusBox = await screen.findByRole("status");
    expect(statusBox).toHaveTextContent("no se encontró «codex» en PATH");
    expect(statusBox).toHaveTextContent("Instalá Claude Code.");

    await user.click(screen.getByRole("button", { name: "+ Nueva sesión" }));
    const select = screen.getByLabelText("Cliente") as HTMLSelectElement;
    expect(select.value).toBe("shell");
    expect(screen.getByRole("option", { name: /Codex \(no instalado\)/ })).toBeDisabled();

    await user.type(screen.getByLabelText("Título"), "Explorar shell");
    await user.click(screen.getByRole("button", { name: "Iniciar sesión" }));

    expect(fake.api.create).toHaveBeenCalledWith({
      projectID: "proj-a",
      title: "Explorar shell",
      client: "shell",
      baseRef: undefined,
      cols: 80,
      rows: 24,
    });

    await waitFor(() => expect(termFactory.handles.length).toBeGreaterThan(0));
    const term = termFactory.handles[0];

    act(() => {
      fake.emitOutput({ sessionID: "sess-1", data: "hola desde pty\r\n" });
    });
    expect(term.written.join("")).toContain("hola desde pty");

    term.emitData("ls\r");
    expect(fake.api.write).toHaveBeenCalledWith("sess-1", "ls\r");

    term.emitResize(120, 40);
    expect(fake.api.resize).toHaveBeenCalledWith("sess-1", 120, 40);

    // Shift+Escape escapes terminal focus back to session toolbar action.
    const handled = term.triggerKey({ shiftKey: true, key: "Escape" });
    expect(handled).toBe(false);
    expect(screen.getByRole("button", { name: "Detener" })).toHaveFocus();

    // Process exit updates UI to Detenida and exposes Abrir / Conectar.
    act(() => {
      fake.emitExit({ sessionID: "sess-1", exitCode: 0 });
    });
    const reopenBtn = await screen.findByRole("button", { name: "Abrir / Conectar" });
    await user.click(reopenBtn);
    expect(fake.api.open).toHaveBeenCalledWith("sess-1", 80, 24);
  });

  it("cambia entre proyectos y pestañas sin detener procesos ni mezclar sesiones", async () => {
    const user = userEvent.setup();
    const sessA: SessionView = {
      id: "sess-a",
      projectID: "proj-a",
      title: "Alpha Codex",
      client: "codex",
      branch: "chuli/alpha-codex",
      baseRef: "main",
      worktreePath: "/cache/wt/proj-a/sess-a",
      createdAt: "2026-12-11T16:00:00Z",
      lastActiveAt: "2026-12-11T16:00:00Z",
      state: "running",
      worktree: { exists: true, branch: "chuli/alpha-codex", dirty: false, changedFiles: 0, aheadCommits: 0 },
    };
    const sessB: SessionView = {
      id: "sess-b",
      projectID: "proj-b",
      title: "Beta Shell",
      client: "shell",
      branch: "chuli/beta-shell",
      baseRef: "main",
      worktreePath: "/cache/wt/proj-b/sess-b",
      createdAt: "2026-12-11T16:01:00Z",
      lastActiveAt: "2026-12-11T16:01:00Z",
      state: "running",
      worktree: { exists: true, branch: "chuli/beta-shell", dirty: false, changedFiles: 0, aheadCommits: 0 },
    };

    const fake = createFakeSessionsApi(
      [
        { id: "codex", label: "Codex", binary: "codex", path: "/bin/codex", available: true },
        shellOnlyClients[3],
      ],
      [sessA, sessB],
    );
    fake.setHistory("sess-a", "historial-alpha\n");
    const termFactory = makeFakeTerminalFactory();

    render(
      <App
        api={fakeProjectsApi([projA, projB])}
        docsApi={fakeDocsApi()}
        sessionsApi={fake.api}
        createTerminal={termFactory.create}
      />,
    );

    await user.click(await screen.findByRole("tab", { name: "Sesiones" }));
    expect(await screen.findByRole("heading", { name: "Alpha Codex" })).toBeInTheDocument();
    expect(screen.queryByText("Beta Shell")).not.toBeInTheDocument();

    // Switch to Beta: only Beta sessions appear and stop is never called.
    await user.click(screen.getByRole("button", { name: "Beta" }));
    expect(await screen.findByRole("heading", { name: "Beta Shell" })).toBeInTheDocument();
    expect(screen.queryByText("Alpha Codex")).not.toBeInTheDocument();

    // Output targeted to Alpha must not be written into Beta's active terminal handle.
    const betaTerm = termFactory.handles[termFactory.handles.length - 1];
    act(() => {
      fake.emitOutput({ sessionID: "sess-a", data: "solo-alpha\n" });
    });
    expect(betaTerm.written.join("")).not.toContain("solo-alpha");

    // Switch tab to Documentos then back to Alpha -> Sesiones: restores Alpha and history without Stop.
    await user.click(screen.getByRole("tab", { name: "Documentos" }));
    await user.click(screen.getByRole("button", { name: "Alpha" }));
    await user.click(screen.getByRole("tab", { name: "Sesiones" }));

    expect(await screen.findByRole("heading", { name: "Alpha Codex" })).toBeInTheDocument();
    expect(fake.api.stop).not.toHaveBeenCalled();

    const restoredAlphaTerm = termFactory.handles[termFactory.handles.length - 1];
    await waitFor(() =>
      expect(restoredAlphaTerm.written.join("")).toContain("historial-alpha\nsolo-alpha\n"),
    );
  });

  it("exige confirmación explícita al eliminar worktree dirty y al cerrar la app con sesiones activas", async () => {
    const user = userEvent.setup();
    const dirtySess: SessionView = {
      id: "sess-dirty",
      projectID: "proj-a",
      title: "Cambios pendientes",
      client: "shell",
      branch: "chuli/cambios-pendientes",
      baseRef: "main",
      worktreePath: "/cache/wt/proj-a/sess-dirty",
      createdAt: "2026-12-11T16:00:00Z",
      lastActiveAt: "2026-12-11T16:00:00Z",
      state: "running",
      worktree: { exists: true, branch: "chuli/cambios-pendientes", dirty: true, changedFiles: 2, aheadCommits: 1 },
    };

    const fake = createFakeSessionsApi(shellOnlyClients, [dirtySess]);
    const termFactory = makeFakeTerminalFactory();

    render(
      <App
        api={fakeProjectsApi([projA])}
        docsApi={fakeDocsApi()}
        sessionsApi={fake.api}
        createTerminal={termFactory.create}
      />,
    );

    // 1. Trigger window close interception dialog from backend event.
    await screen.findByRole("tab", { name: "Sesiones" });
    act(() => {
      fake.emitCloseRequested(2);
    });
    const closeDialog = await screen.findByRole("alertdialog", { name: /Hay 2 sesiones activas/i });
    expect(closeDialog).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Seguir trabajando" }));
    expect(fake.api.confirmClose).not.toHaveBeenCalled();

    // 2. Delete confirmation requires explicit force checkbox when dirty.
    await user.click(screen.getByRole("tab", { name: "Sesiones" }));
    await user.click(await screen.findByRole("button", { name: "Eliminar…" }));

    const confirmBtn = await screen.findByRole("button", { name: "Confirmar eliminación" });
    expect(confirmBtn).toBeDisabled();

    await user.click(screen.getByLabelText(/Eliminar también la rama chuli\/cambios-pendientes/i));
    expect(confirmBtn).toBeDisabled();

    await user.click(screen.getByLabelText(/Confirmo descartar los cambios locales sin guardar/i));
    expect(confirmBtn).toBeEnabled();
    await user.click(confirmBtn);

    expect(fake.api.remove).toHaveBeenCalledWith("sess-dirty", {
      confirm: true,
      force: true,
      deleteBranch: true,
    });

    // 3. Confirmed app close triggers confirmClose.
    act(() => {
      fake.emitCloseRequested(1);
    });
    await user.click(await screen.findByRole("button", { name: "Detener sesiones y cerrar" }));
    expect(fake.api.confirmClose).toHaveBeenCalledTimes(1);
  });
});
