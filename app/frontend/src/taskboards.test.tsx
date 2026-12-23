import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { TaskboardsView } from "./Taskboards";
import type { Board, DocsApi, ProjectsApi, TaskboardsApi, Validity } from "./api";
import { expectView, openView } from "./testNav";

const board = (path: string, title: string, extra: Partial<Board> = {}): Board => ({
  path,
  title,
  approval: "approved",
  done: 1,
  active: 2,
  tasks: [
    { id: "TASK-001", title: "Reservar", state: "DONE", dependsOn: "none", owner: "chuli_worker", acceptance: "Se reserva un turno.", evidence: '{"runs":{}}', blocker: "none" },
    { id: "TASK-002", title: "Cancelar", state: "BLOCKED", dependsOn: "TASK-001", owner: "chuli_worker", acceptance: "Se cancela.", evidence: "none", blocker: "falta la decisión de reembolsos" },
  ],
  ...extra,
});

function boardsApi(validity: Record<string, Validity>, boards = [board("odd/tasks/a.md", "Feature: Reservas")]) {
  const api: TaskboardsApi = {
    list: vi.fn(async () => boards),
    check: vi.fn(async (_id: string, path: string) => validity[path]),
  };
  return api;
}

describe("TaskboardsView (REQ-006)", () => {
  it("muestra título, aprobación, conteo y tareas", async () => {
    const api = boardsApi({ "odd/tasks/a.md": { status: "valid", output: "OK: 2 tareas válidas", cause: "", profile: "Claude Code" } });
    render(<TaskboardsView api={api} projectId="p1" />);
    const card = await screen.findByRole("article", { name: "Feature: Reservas" });
    expect(within(card).getByText("odd/tasks/a.md")).toBeInTheDocument();
    expect(within(card).getByText(/Aprobación: approved/)).toBeInTheDocument();
    expect(within(card).getByText("1 de 2 tareas hechas")).toBeInTheDocument();
    expect(await within(card).findByText(/Válido · comprobado con el perfil Claude Code/)).toBeInTheDocument();

    const task = within(card).getByRole("group", { name: "TASK-002 Cancelar" });
    expect(within(task).getByText("BLOCKED")).toBeInTheDocument();
    expect(within(task).getByText("TASK-001")).toBeInTheDocument();
    expect(within(task).getByText("chuli_worker")).toBeInTheDocument();
    expect(within(task).getByText("Se cancela.")).toBeInTheDocument();
    expect(within(task).getByText("falta la decisión de reembolsos")).toBeInTheDocument();
    expect(api.check).toHaveBeenCalledWith("p1", "odd/tasks/a.md");
  });

  const four = [
    board("odd/tasks/a.md", "Feature: Cerrado A", { done: 2, active: 2 }),
    board("odd/tasks/b.md", "Feature: Pendiente B"),
    board("odd/tasks/c.md", "Feature: Cerrado C", { done: 1, active: 1 }),
    board("odd/tasks/d.md", "Ilegible D", { done: 0, active: 0, tasks: [], error: "no se pudo leer" }),
  ];
  const valid: Validity = { status: "valid", output: "", cause: "", profile: "Codex" };
  const allValid = Object.fromEntries(four.map((b) => [b.path, valid]));
  const listed = (name: string) =>
    within(screen.getByRole("navigation", { name }))
      .getAllByRole("button")
      .map((b) => b.firstChild?.textContent);

  it("abre en los activos, con los ilegibles, y comprueba un terminado recién al abrirlo", async () => {
    const api = boardsApi(allValid, four);
    render(<TaskboardsView api={api} projectId="p1" />);
    expect(await screen.findByRole("article", { name: "Feature: Pendiente B" })).toBeInTheDocument();
    expect(listed("Tableros activos")).toEqual(["Pendiente B", "Ilegible D"]);
    expect(vi.mocked(api.check).mock.calls.map((c) => c[1])).toEqual(["odd/tasks/b.md", "odd/tasks/d.md"]);

    await userEvent.click(screen.getByRole("button", { name: "Terminados (2)" }));
    expect(listed("Tableros terminados")).toEqual(["Cerrado A", "Cerrado C"]);
    expect(await screen.findByRole("article", { name: "Feature: Cerrado A" })).toBeInTheDocument();
    expect(api.check).toHaveBeenCalledTimes(3);
    await userEvent.click(screen.getByRole("button", { name: /^Cerrado C/ }));
    expect(api.check).toHaveBeenLastCalledWith("p1", "odd/tasks/c.md");
    expect(await screen.findByText(/^Válido/)).toBeInTheDocument();
  });

  it("agrupa por estado, pliega lo hecho y muestra un estado desconocido tal cual", async () => {
    const task = (id: string, state: string) => ({ id, title: `T${id}`, state, dependsOn: "none", owner: "o", acceptance: "a", evidence: "none", blocker: "none" });
    const tasks = [task("TASK-001", "DONE"), task("TASK-002", "PLANNED"), task("TASK-003", "PAUSADA"), task("TASK-004", "VERIFYING"), task("TASK-005", "BLOCKED")];
    render(<TaskboardsView api={boardsApi({ "x.md": valid }, [board("x.md", "X", { tasks, done: 1, active: 5 })])} projectId="p1" />);
    const card = await screen.findByRole("article", { name: "X" });
    const groups = [...card.querySelectorAll("details.board-group")];
    expect(groups.map((g) => [g.querySelector("summary")?.textContent, g.hasAttribute("open")])).toEqual([
      ["Bloqueadas (1)", true],
      ["En curso (1)", true],
      ["Pendientes (1)", true],
      ["Con otro estado (1)", true],
      ["Hechas (1)", false],
    ]);
    expect(within(card).getByText("PAUSADA")).toBeInTheDocument();
  });

  it("un enlace abre un tablero terminado y enfoca la tarea, sin pisar lo que se elige después", async () => {
    const api = boardsApi(allValid, four);
    render(<TaskboardsView api={api} projectId="p1" focus={{ path: "odd/tasks/c.md", task: "TASK-001" }} />);
    const card = await screen.findByRole("article", { name: "Feature: Cerrado C" });
    await waitFor(() => expect(within(card).getByRole("group", { name: "TASK-001 Reservar" })).toHaveFocus());
    await userEvent.click(screen.getByRole("button", { name: /^Activos/ }));
    await userEvent.click(screen.getByRole("button", { name: "Volver a comprobar" }));
    await waitFor(() => expect(api.list).toHaveBeenCalledTimes(2));
    expect(await screen.findByRole("article", { name: "Feature: Pendiente B" })).toBeInTheDocument();
  });

  it("sin activos lo dice y deja ver los terminados", async () => {
    render(<TaskboardsView api={boardsApi(allValid, [four[0]])} projectId="p1" />);
    expect(await screen.findByText(/No hay tableros activos/)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Terminados (1)" })).toBeInTheDocument();
  });

  it("muestra el avance como barra accesible y el estado de cada tarea como chip", async () => {
    const api = boardsApi({ "odd/tasks/a.md": { status: "valid", output: "", cause: "", profile: "Codex" } });
    render(<TaskboardsView api={api} projectId="p1" />);
    const card = await screen.findByRole("article", { name: "Feature: Reservas" });
    const bar = within(card).getByRole("progressbar", { name: "Progreso de Feature: Reservas" });
    expect(bar).toHaveAttribute("aria-valuenow", "1");
    expect(bar).toHaveAttribute("aria-valuemax", "2");
    expect(bar).toHaveAttribute("aria-valuetext", "1 de 2 tareas hechas");
    expect(within(card).getByText("BLOCKED")).toHaveClass("state", "state-blocked");
  });

  it("marca inválido un tablero que falla, con la salida del validador", async () => {
    const api = boardsApi({ "odd/tasks/a.md": { status: "invalid", output: "ERROR: TASK-001: DONE requiere Evidence", cause: "", profile: "Codex" } });
    render(<TaskboardsView api={api} projectId="p1" />);
    const card = await screen.findByRole("article", { name: "Feature: Reservas" });
    expect(await within(card).findByText(/Inválido/)).toBeInTheDocument();
    expect(within(card).getByText("ERROR: TASK-001: DONE requiere Evidence")).toBeInTheDocument();
    expect(within(card).queryByText(/Válido/)).toBeNull();
  });

  it("sin Python muestra no comprobado con la causa, nunca válido", async () => {
    const api = boardsApi({ "odd/tasks/a.md": { status: "unchecked", output: "", cause: "no se encontró Python (python, python3 o py) para ejecutar el validador", profile: "Claude Code" } });
    render(<TaskboardsView api={api} projectId="p1" />);
    const card = await screen.findByRole("article", { name: "Feature: Reservas" });
    expect(await within(card).findByText(/No comprobado: no se encontró Python/)).toBeInTheDocument();
    expect(within(card).queryByText(/Válido/)).toBeNull();
  });

  it("si la comprobación falla se muestra como no comprobado", async () => {
    const api = boardsApi({});
    api.check = vi.fn(async () => {
      throw new Error("se cortó la conexión");
    });
    render(<TaskboardsView api={api} projectId="p1" />);
    const card = await screen.findByRole("article", { name: "Feature: Reservas" });
    expect(await within(card).findByText(/No comprobado: se cortó la conexión/)).toBeInTheDocument();
  });

  it("muestra mientras comprueba y permite volver a comprobar", async () => {
    let resolve: (v: Validity) => void = () => {};
    const api = boardsApi({});
    api.check = vi.fn(() => new Promise<Validity>((r) => (resolve = r)));
    render(<TaskboardsView api={api} projectId="p1" />);
    const card = await screen.findByRole("article", { name: "Feature: Reservas" });
    expect(within(card).getByText("Comprobando…")).toBeInTheDocument();
    resolve({ status: "valid", output: "OK", cause: "", profile: "Codex" });
    expect(await within(card).findByText(/Válido/)).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Volver a comprobar" }));
    expect(api.check).toHaveBeenCalledTimes(2);
  });

  it("sin tableros lo dice", async () => {
    const api = boardsApi({}, []);
    render(<TaskboardsView api={api} projectId="p1" />);
    expect(await screen.findByText(/no tiene tableros en odd\/tasks/)).toBeInTheDocument();
  });
});

describe("App · Documentos y Tableros", () => {
  it("cambia entre documentos y tableros del proyecto", async () => {
    const projects: ProjectsApi = {
      list: vi.fn(async () => [{ id: "p1", name: "alfa", path: "C:/alfa", available: true }]),
      add: vi.fn(),
      remove: vi.fn(),
      pickFolder: vi.fn(),
    };
    const docs: DocsApi = {
      list: vi.fn(async () => [{ path: "README.md", dir: "", name: "README.md" }]),
      read: vi.fn(async () => ({ path: "README.md", meta: null, body: "# Portada" })),
      openExternal: vi.fn(),
    };
    const boards = boardsApi({ "odd/tasks/a.md": { status: "valid", output: "OK", cause: "", profile: "Codex" } });
    render(<App api={projects} docsApi={docs} boardsApi={boards} />);
    await openView("Documentos");
    expect(await screen.findByRole("heading", { name: "Portada" })).toBeInTheDocument();

    await openView("Tableros");
    expect(await screen.findByRole("article", { name: "Feature: Reservas" })).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Portada" })).toBeNull();
    await expectView("Tableros");
  });
});
