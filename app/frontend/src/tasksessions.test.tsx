import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { openByOwner, taskBrief } from "./boardState";
import type { Board, BoardTask, CreateSessionRequest, SessionsApi, SessionView, TaskboardsApi } from "./api";
import type { TerminalHandle } from "./TerminalPane";
import { expectView, openView } from "./testNav";

const task = (id: string, title: string, state: string, owner: string): BoardTask => ({ id, title, state, owner, blocker: "none", dependsOn: "none", acceptance: "a", evidence: "none" });
const turnos: Board = {
  path: "odd/tasks/turnos.md", title: "Feature: Turnos", approval: "approved", done: 1, active: 4,
  tasks: [task("TASK-001", "Reservar", "DONE", "Ana Pérez"), task("TASK-002", "Cancelar", "READY", "ana perez"), task("TASK-003", "Cobrar", "PLANNED", "@luis, Marta"), task("TASK-004", "Avisar", "PLANNED", "none")],
};
const session = (id: string, title: string, extra: Partial<SessionView> = {}): SessionView => ({
  id, projectID: "p1", title, client: "codex", branch: `chuli/${id}`, baseRef: "main", worktreePath: `/w/${id}`, createdAt: "2026-12-01T10:00:00Z", lastActiveAt: "2026-12-01T10:00:00Z",
  state: "running", worktree: { exists: true, dirty: false, changedFiles: 0, aheadCommits: 0 }, ...extra,
});
const terminal = () => {
  const off = { dispose: () => {} };
  return { cols: 80, rows: 24, open() {}, write() {}, clear() {}, focus() {}, dispose() {}, fit() {}, onData: () => off, onResize: () => off, attachCustomKeyEventHandler() {} } as unknown as TerminalHandle;
};

function open(initial: SessionView[], user: string | (() => Promise<string>) = "Ana Pérez") {
  let list = initial;
  const sessions = {
    clients: async () => [{ id: "shell", label: "Shell", binary: "sh", available: true }, { id: "codex", label: "Codex", binary: "codex", available: true }],
    list: async () => list,
    create: vi.fn(async (r: CreateSessionRequest) => {
      const s = session("nueva", r.title, { boardPath: r.boardPath, taskID: r.taskID });
      list = [s, ...list];
      return s;
    }),
    write: vi.fn(async () => {}), resize: async () => {}, history: async () => "", onOutput: () => () => {}, onExit: () => () => {}, onCloseRequested: () => () => {}, pendingDecisions: async () => [],
  } as unknown as SessionsApi;
  const boards: TaskboardsApi = { list: async () => [turnos], check: async () => ({ status: "valid", output: "", cause: "", profile: "Codex" }), user: typeof user === "string" ? async () => user : user };
  const projects = { list: async () => [{ id: "p1", name: "tienda", path: "C:/tienda", available: true }], add: vi.fn(), remove: vi.fn(), pickFolder: vi.fn() };
  render(<App api={projects} boardsApi={boards} sessionsApi={sessions} createTerminal={terminal} />);
  return sessions;
}

describe("Trabajo por tarea", () => {
  it("de la tarea a su sesión, con el pedido escrito sin enviarlo, y de vuelta al tablero", async () => {
    const api = open([session("otra", "Explorar")]);
    await openView("Tableros");
    expect(screen.queryByRole("button", { name: /Trabajar en una sesión: TASK-001/ })).toBeNull();
    await userEvent.click(await screen.findByRole("button", { name: "Trabajar en una sesión: TASK-002 Cancelar" }));
    await expectView("Sesiones");
    expect(await screen.findByLabelText("Título")).toHaveValue("TASK-002 Cancelar");
    await userEvent.click(screen.getByRole("button", { name: "Iniciar sesión" }));
    expect(api.create).toHaveBeenCalledWith(expect.objectContaining({ client: "codex", boardPath: "odd/tasks/turnos.md", taskID: "TASK-002" }));

    const group = await screen.findByRole("region", { name: /TASK-002 · turnos/ });
    expect(within(group).getByText("TASK-002 Cancelar")).toBeInTheDocument();
    expect(within(screen.getByRole("region", { name: /Sin tarea/ })).getByText("Explorar")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Escribir el pedido" }));
    const sent = vi.mocked(api.write).mock.calls.at(-1)!;
    expect(sent[0]).toBe("nueva");
    expect(sent[1]).toContain("TASK-002 del tablero odd/tasks/turnos.md");
    expect(sent[1]).not.toMatch(/[\r\n]/);
    expect(await screen.findByText(/revisalo y envialo/)).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: /Ver tarea TASK-002/ }));
    await expectView("Tableros");
    await waitFor(() => expect(screen.getByRole("group", { name: "TASK-002 Cancelar" })).toHaveFocus());
  });

  it("se puede crear sin la tarea, y en una terminal común no se ofrece el pedido", async () => {
    const api = open([session("sh", "Consola", { client: "shell", boardPath: "odd/tasks/turnos.md", taskID: "TASK-002" })]);
    await openView("Tableros");
    await userEvent.click(await screen.findByRole("button", { name: "Trabajar en una sesión: TASK-002 Cancelar" }));
    expect(screen.queryByRole("button", { name: "Escribir el pedido" })).toBeNull();
    await userEvent.click(await screen.findByRole("button", { name: "Quitar tarea" }));
    await userEvent.click(screen.getByRole("button", { name: "Iniciar sesión" }));
    expect(vi.mocked(api.create).mock.calls[0][0]).not.toHaveProperty("taskID");
  });

  it("Inicio separa lo tuyo de lo que tiene cada responsable", async () => {
    open([]);
    const mine = await screen.findByRole("region", { name: "Te toca" });
    expect(within(mine).getAllByText("Cancelar")).toHaveLength(1);
    expect(within(mine).queryByText("Reservar")).toBeNull();
    await userEvent.click(within(mine).getByText("Qué tiene cada responsable"));
    expect(within(within(mine).getByRole("region", { name: "luis" })).getByText("Cobrar")).toBeInTheDocument();
    expect(within(within(mine).getByRole("region", { name: "Sin responsable" })).getByText("Avisar")).toBeInTheDocument();
    await userEvent.click(within(mine).getByRole("button", { name: /Cancelar/ }));
    await expectView("Tableros");
  });

  it.each([
    ["", /configurá user\.name/],
    ["Zoe", /tiene a «Zoe» como responsable/],
    [async () => Promise.reject(new Error("git no está")), /git no está/],
  ])("dice por qué no hay nada tuyo (%#)", async (user, text) => {
    open([], user as string);
    expect(await within(await screen.findByRole("region", { name: "Te toca" })).findByText(text)).toBeInTheDocument();
  });

  it("el pedido no lleva caracteres de control", () => {
    expect(taskBrief({ boardPath: "odd/tasks/a\r\u001b[2J\u0003.md", taskID: "TASK-001" })).not.toMatch(/\p{C}/u);
  });

  it("un tablero ilegible o terminado no reparte tareas", () => {
    expect(openByOwner([{ ...turnos, error: "x" }, { ...turnos, done: 4 }], "Ana Pérez")).toEqual({ mine: [], others: [] });
  });
});
