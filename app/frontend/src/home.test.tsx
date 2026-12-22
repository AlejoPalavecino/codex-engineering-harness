import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { HomeView, type RemoteCache } from "./Home";
import type { Board, BoardTask, DocsApi, DocsChanged, EnvironmentsApi, EnvironmentsView, GitHubApi, GitHubData, PendingDecision, SessionsApi, SessionView, TaskboardsApi } from "./api";

const task = (id: string, title: string, state: string, blocker = "none"): BoardTask => ({ id, title, state, blocker, dependsOn: "none", owner: "o", acceptance: "a", evidence: "none" });
const reservas: Board = { path: "odd/tasks/r.md", title: "Feature: Reservas", approval: "approved", done: 1, active: 3, tasks: [task("TASK-001", "Reservar", "DONE"), task("TASK-002", "Cancelar", "IN_PROGRESS"), task("TASK-003", "Cobrar seña", "BLOCKED", "falta el acceso al cobro")] };
const cerrado: Board = { ...reservas, path: "odd/tasks/c.md", title: "Feature: Cerrado", done: 1, active: 1, tasks: [task("TASK-001", "Listo", "DONE")] };
const roto: Board = { path: "odd/tasks/x.md", title: "", approval: "", done: 0, active: 0, tasks: [], error: "archivo ilegible" };
const decision: PendingDecision = { id: "d1", sessionID: "s1", projectID: "p1", projectName: "uno", sessionTitle: "Cancelar reserva", client: "claude", branch: "b", source: "adapter", kind: "question", summary: "¿Se cancela el mismo día?", detectedAt: "2026-12-01T10:00:00Z" };
const sess = (id: string, title: string, state: SessionView["state"]) => ({ id, projectID: "p1", title, client: "codex", state, lastActiveAt: "2026-12-01T10:00:00Z" }) as SessionView;
const pr = { number: 42, title: "Listado", author: "ana", labels: [], updatedAt: "2026-12-02T10:00:00Z", url: "https://github.com/x/y/pull/42" };
const gh: GitHubData = { repo: "x/y", pullRequests: [pr], issues: [], problem: null };
const envs = {
  file: { path: "", found: true, stages: [], problems: [] }, problem: null,
  pipeline: { stages: [{ name: "Desarrollo", checked: true }, { name: "Producción", checked: false }], pullRequests: [{ number: 40, current: "Desarrollo" }], gaps: [], problems: [], drift: [] },
} as unknown as EnvironmentsView;

function setup(over: { boards?: () => Promise<Board[]>; github?: () => Promise<GitHubData>; decisions?: PendingDecision[]; decisionsState?: "loading" | "ok" | "error"; cache?: Map<string, RemoteCache>; docsApi?: DocsApi } = {}) {
  const boards: TaskboardsApi = { list: vi.fn(over.boards ?? (async () => [reservas, cerrado])), check: vi.fn() };
  const github: GitHubApi = { open: vi.fn(over.github ?? (async () => gh)), openExternal: vi.fn(async () => {}) };
  const environments = { pipeline: vi.fn(async () => envs) } as unknown as EnvironmentsApi;
  let exit: () => void = () => {};
  const sessions = { list: vi.fn(async () => [sess("s2", "Vieja", "stopped"), sess("s1", "Cancelar reserva", "running")]), onExit: vi.fn((cb: () => void) => ((exit = cb), () => {})) } as unknown as SessionsApi;
  const on = { onView: vi.fn(), onOpenBoard: vi.fn(), onOpenSession: vi.fn(), onNewSession: vi.fn(), onDecision: vi.fn() };
  const view = render(
    <HomeView projectId="p1" docsApi={over.docsApi} boardsApi={boards} githubApi={github} environmentsApi={environments} sessionsApi={sessions} decisions={over.decisions ?? []} decisionsState={over.decisionsState ?? "ok"} cache={over.cache ?? new Map()} {...on} />,
  );
  return { boards, github, environments, sessions, on, view, exit: () => exit() };
}
const block = (name: string) => screen.findByRole("region", { name });

describe("Inicio (REQ-003)", () => {
  it("junta decisiones y bloqueos, y cada uno lleva a donde se resuelve", async () => {
    const { on, boards } = setup({ decisions: [decision], boards: async () => [reservas, cerrado, roto] });
    const attention = await block("Necesita tu atención");
    await userEvent.click(within(attention).getByRole("button", { name: "Responder: ¿Se cancela el mismo día?" }));
    expect(on.onDecision).toHaveBeenCalledWith(decision);
    await userEvent.click(await within(attention).findByRole("button", { name: "Ver tarea: Bloqueada: Cobrar seña" }));
    expect(on.onOpenBoard).toHaveBeenCalledWith("odd/tasks/r.md", "TASK-003");
    expect(within(attention).getByText(/falta el acceso al cobro/)).toBeInTheDocument();
    expect(within(attention).getByText("No se pudo leer odd/tasks/x.md")).toBeInTheDocument();
    expect(within(attention).queryByText(/Nada necesita/)).toBeNull();
    // The validator runs Python per board: Inicio never does.
    expect(boards.check).not.toHaveBeenCalled();
  });

  it("muestra lo activo, las sesiones con su estado, los PR y las etapas", async () => {
    const { on, github } = setup({ decisions: [decision] });
    const doing = await block("En curso");
    expect(await within(doing).findByText("TASK-002 · Cancelar")).toBeInTheDocument();
    expect(within(doing).getByText("1 de 3 tareas")).toBeInTheDocument();
    expect(within(doing).queryByText("Cerrado")).toBeNull();
    const rows = await within(await block("Sesiones")).findAllByRole("listitem");
    expect(rows.map((r) => r.textContent)).toEqual(["Cancelar reservaTe esperacodex", "ViejaDetenidacodex"]);
    await userEvent.click(within(rows[0]).getByRole("button"));
    expect(on.onOpenSession).toHaveBeenCalledWith("s1");
    await userEvent.click(await within(await block("Pull requests abiertos")).findByRole("button", { name: /#42 Listado/ }));
    expect(github.openExternal).toHaveBeenCalledWith(pr.url);
    const stages = await within(await block("Dónde está cada cambio")).findAllByRole("listitem");
    expect(stages.map((s) => s.textContent)).toEqual(["Desarrollo#40", "ProducciónSin comprobar"]);
  });

  it("si GitHub falla, el resto sigue disponible", async () => {
    setup({ github: async () => { throw new Error("sin red"); } });
    expect(await within(await block("Pull requests abiertos")).findByText(/sin red/)).toBeInTheDocument();
    expect(await screen.findByText("TASK-002 · Cancelar")).toBeInTheDocument();
  });

  it("sólo dice que no hay pendientes cuando pudo leer todo", async () => {
    const ok = setup({ boards: async () => [cerrado] });
    expect(await screen.findByText("Nada necesita tu atención.")).toBeInTheDocument();
    expect(screen.getByText("No hay tableros activos.")).toBeInTheDocument();
    ok.view.unmount();

    const failed = setup({ boards: async () => { throw new Error("sin permiso"); } });
    expect(await screen.findByText("No se pudieron leer los tableros.", { selector: "section[aria-label^=Necesita] strong" })).toBeInTheDocument();
    expect(screen.queryByText("Nada necesita tu atención.")).toBeNull();
    failed.view.unmount();

    setup({ boards: async () => [cerrado], decisionsState: "error" });
    expect(await screen.findByText("No se pudieron leer las decisiones pendientes.")).toBeInTheDocument();
    expect(screen.queryByText("Nada necesita tu atención.")).toBeNull();
  });

  it("no repite la consulta a GitHub en cada visita, salvo con Actualizar o tras un fallo", async () => {
    const cache = new Map<string, RemoteCache>();
    const first = setup({ cache });
    await screen.findByText(/#42 Listado/);
    first.view.unmount();
    const second = setup({ cache });
    expect(await screen.findByText(/#42 Listado/)).toBeInTheDocument();
    expect(second.github.open).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole("button", { name: "Actualizar" }));
    expect(second.github.open).toHaveBeenCalledTimes(1);
    expect(second.boards.list).toHaveBeenCalledTimes(2);
    second.view.unmount();

    const failing = new Map<string, RemoteCache>();
    setup({ cache: failing, github: async () => ({ ...gh, problem: { kind: "auth", message: "Sin sesión", hint: "Ejecutá gh auth login", detail: "" } }) });
    expect(await screen.findByText("Sin sesión")).toBeInTheDocument();
    await waitFor(() => expect(failing.has("p1")).toBe(false));
  });

  it("relee los tableros cuando cambia un archivo de tareas de este proyecto", async () => {
    let emit: (e: DocsChanged) => void = () => {};
    const off = vi.fn();
    const docsApi = { watch: vi.fn(async () => {}), onChanged: vi.fn((cb: typeof emit) => ((emit = cb), off)) } as unknown as DocsApi;
    const { boards, view } = setup({ docsApi });
    await screen.findByText("TASK-002 · Cancelar");
    act(() => emit({ projectId: "p1", paths: ["docs/a.md"] }));
    act(() => emit({ projectId: "p2", paths: ["odd/tasks/r.md"] }));
    expect(boards.list).toHaveBeenCalledTimes(1);
    act(() => emit({ projectId: "p1", paths: ["odd/tasks/r.md"] }));
    await waitFor(() => expect(boards.list).toHaveBeenCalledTimes(2));
    view.unmount();
    expect(off).toHaveBeenCalled();
  });

  it("relee las sesiones cuando una termina", async () => {
    const { sessions, exit } = setup();
    await screen.findByText("Vieja");
    act(() => exit());
    await waitFor(() => expect(sessions.list).toHaveBeenCalledTimes(2));
  });
});
