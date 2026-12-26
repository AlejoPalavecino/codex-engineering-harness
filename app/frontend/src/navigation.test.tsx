import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import type { DocsApi, PendingDecision, ProjectsApi, SessionsApi, SessionView, TaskboardsApi } from "./api";
import type { TerminalHandle } from "./TerminalPane";
import { expectProject, expectView, openView, selectProject, viewButton } from "./testNav";

const session = (id: string, title: string): SessionView => ({
  id, projectID: "p1", title, client: "codex", branch: `chuli/${id}`, baseRef: "main", worktreePath: "/wt", createdAt: "2026-12-01T10:00:00Z", lastActiveAt: "2026-12-01T10:00:00Z", state: "stopped",
  worktree: { exists: true, branch: `chuli/${id}`, dirty: false, changedFiles: 0, aheadCommits: 0 },
});

function setup(over: { boards?: Partial<TaskboardsApi>; decisions?: PendingDecision[] } = {}) {
  const projects: ProjectsApi = {
    list: vi.fn(async () => [
      { id: "p1", name: "uno", path: "/repos/uno", available: true },
      { id: "p2", name: "dos", path: "/repos/dos", available: true },
    ]),
    add: vi.fn(), remove: vi.fn(), pickFolder: vi.fn(async () => ""),
  };
  const docs: DocsApi = {
    list: vi.fn(async () => [{ path: "README.md", dir: "", name: "README.md" }, { path: "docs/guia-de-operacion.md", dir: "docs", name: "guia-de-operacion.md" }]),
    read: vi.fn(async (_p: string, path: string) => ({ path, meta: null, body: `# Leído ${path}` })),
    openExternal: vi.fn(),
  };
  const boards: TaskboardsApi = {
    list: vi.fn(async () => [{
      path: "odd/tasks/reservas.md", title: "Feature: Reservas", approval: "approved", done: 1, active: 1,
      tasks: [{ id: "TASK-001", title: "Cancelación rápida", state: "DONE", dependsOn: "none", owner: "o", acceptance: "a", evidence: "none", blocker: "none" }],
    }]),
    check: vi.fn(async () => ({ status: "valid" as const, output: "", cause: "", profile: "Codex" })),
    ...over.boards,
  };
  const sessions = {
    clients: vi.fn(async () => [{ id: "shell", label: "Shell", binary: "pwsh", available: true }]),
    list: vi.fn(async (p: string) => (p === "p1" ? [session("s1", "Primera"), session("s2", "Ajuste del filtro")] : [])),
    history: vi.fn(async () => ""), onOutput: vi.fn(() => () => {}), onExit: vi.fn(() => () => {}), onCloseRequested: vi.fn(() => () => {}),
    pendingDecisions: vi.fn(async () => over.decisions ?? []),
  } as unknown as SessionsApi;
  const off = { dispose: () => {} };
  const terminal: TerminalHandle = { cols: 80, rows: 24, open: vi.fn(), write: vi.fn(), clear: vi.fn(), focus: vi.fn(), dispose: vi.fn(), fit: vi.fn(), onData: () => off, onResize: () => off, attachCustomKeyEventHandler: vi.fn() };
  render(<App api={projects} docsApi={docs} boardsApi={boards} sessionsApi={sessions} createTerminal={() => terminal} />);
  return { projects, docs, boards, sessions };
}

const openSearch = async () => {
  await viewButton("Inicio");
  await userEvent.keyboard("{Control>}k{/Control}");
  return screen.findByRole("dialog", { name: "Buscar" });
};

describe("Navegación (REQ-001)", () => {
  it("abre en Inicio, agrupa las vistas y al volver a un proyecto conserva su última vista", async () => {
    setup();
    await expectView("Inicio");
    expect(within(screen.getByRole("list", { name: "Trabajo" })).getAllByRole("button").map((b) => b.title)).toEqual(["Tableros", "Sesiones", "Crear sesión", "Mostrar las sesiones"]);
    expect(within(screen.getByRole("list", { name: "Conocimiento" })).getAllByRole("button").map((b) => b.title)).toEqual(["Documentos"]);
    await openView("Documentos");
    await selectProject("dos");
    await expectView("Inicio");
    await selectProject("uno");
    await expectView("Documentos");
  });

  it("el selector se cierra con Escape y devuelve el foco", async () => {
    setup();
    const toggle = await screen.findByRole("button", { name: "Proyecto: uno" });
    await userEvent.click(toggle);
    await userEvent.tab();
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("list", { name: "Proyectos" })).toBeNull();
    expect(toggle).toHaveFocus();
  });

  it("marca las sesiones del proyecto que esperan respuesta", async () => {
    const d = (sessionID: string, projectID: string): PendingDecision => ({ sessionID, projectID, projectName: "x", sessionTitle: "t", client: "codex", branch: "b", source: "adapter", kind: "question", summary: "¿Sigo?", detectedAt: "2026-12-01T10:00:00Z" });
    setup({ decisions: [d("s1", "p1"), d("z", "p2")] });
    expect(await screen.findByLabelText("1 sesión te espera")).toHaveTextContent("1");
    expect(screen.getByLabelText("2 decisiones pendientes")).toHaveTextContent("2");
  });
});

describe("Buscador (REQ-002)", () => {
  it("llega con el teclado a una tarea terminada, sin tildes ni mayúsculas", async () => {
    setup();
    const dialog = await openSearch();
    const input = within(dialog).getByRole("combobox");
    expect(input).toHaveFocus();
    await userEvent.type(input, "CANCELACION");
    const option = await within(dialog).findByRole("option", { name: /TASK-001 · Cancelación rápida/ });
    expect(option).toHaveAttribute("aria-selected", "true");
    expect(input).toHaveAttribute("aria-activedescendant", option.id);
    await userEvent.keyboard("{Enter}");
    expect(screen.queryByRole("dialog")).toBeNull();
    await expectView("Tableros");
    await waitFor(() => expect(screen.getByRole("group", { name: "TASK-001 Cancelación rápida" })).toHaveFocus());
  });

  it("abre un documento aunque ya se esté en Documentos", async () => {
    const { docs } = setup();
    await openView("Documentos");
    await screen.findByRole("heading", { name: "Leído README.md" });
    await openSearch();
    await userEvent.keyboard("guia oper");
    await screen.findByRole("option", { name: /guia-de-operacion/ });
    await userEvent.keyboard("{Enter}");
    expect(await screen.findByRole("heading", { name: "Leído docs/guia-de-operacion.md" })).toBeInTheDocument();
    expect(docs.read).toHaveBeenLastCalledWith("p1", "docs/guia-de-operacion.md");
    expect(screen.getByRole("main")).toHaveFocus();
  });

  it("abre una sesión y otro proyecto", async () => {
    setup();
    await openSearch();
    await userEvent.keyboard("filtro");
    await userEvent.click(await screen.findByRole("option", { name: /Ajuste del filtro/ }));
    await expectView("Sesiones");
    expect(await screen.findByRole("heading", { name: "Ajuste del filtro" })).toBeInTheDocument();
    await openSearch();
    await userEvent.click(within(screen.getByRole("group", { name: "Proyectos" })).getByRole("option", { name: /dos/ }));
    await expectProject("dos");
  });

  it("flechas recorren, Escape cierra y devuelve el foco", async () => {
    setup();
    const opener = await screen.findByRole("button", { name: "Buscar" });
    await userEvent.click(opener);
    const options = screen.getAllByRole("option");
    await userEvent.keyboard("{ArrowDown}");
    expect(options[1]).toHaveAttribute("aria-selected", "true");
    await userEvent.keyboard("{ArrowUp}{ArrowUp}");
    expect(options[options.length - 1]).toHaveAttribute("aria-selected", "true");
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(opener).toHaveFocus();
  });

  it("si una fuente falla lo dice y muestra el resto", async () => {
    setup({ boards: { list: vi.fn(async () => { throw new Error("sin permiso"); }) } });
    const dialog = await openSearch();
    await userEvent.keyboard("readme");
    expect(await within(dialog).findByRole("option", { name: /README\.md/ })).toBeInTheDocument();
    expect(within(dialog).getByRole("status")).toHaveTextContent("No se pudo leer: tareas.");
  });

  it("dentro de una terminal Ctrl K es de la terminal y Ctrl Shift K busca", async () => {
    setup();
    await viewButton("Inicio");
    const host = document.createElement("div");
    host.className = "terminal-host";
    const area = host.appendChild(document.createElement("textarea"));
    document.body.appendChild(host);
    const press = (shiftKey: boolean) => {
      const e = new KeyboardEvent("keydown", { key: shiftKey ? "K" : "k", ctrlKey: true, shiftKey, bubbles: true, cancelable: true });
      const reached = vi.fn();
      area.addEventListener("keydown", reached, { once: true });
      act(() => void area.dispatchEvent(e));
      area.removeEventListener("keydown", reached);
      return reached.mock.calls.length > 0;
    };
    expect(press(false)).toBe(true);
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(press(true)).toBe(false);
    expect(screen.getByRole("dialog", { name: "Buscar" })).toBeInTheDocument();
    host.remove();
  });
});
