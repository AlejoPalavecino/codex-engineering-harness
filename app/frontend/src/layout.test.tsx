import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import type { PendingDecision, ProjectsApi, SessionExitEvent, SessionsApi, SessionView } from "./api";
import type { TerminalHandle } from "./TerminalPane";
import { expectView, openView, selectProject, viewButton } from "./testNav";

const session = (id: string, projectID: string, title: string, extra: Partial<SessionView> = {}): SessionView => ({
  id, projectID, title, client: "codex", branch: `chuli/${id}`, baseRef: "main", worktreePath: `/w/${id}`, createdAt: "2026-12-01T10:00:00Z", lastActiveAt: "2026-12-01T10:00:00Z", state: "running",
  worktree: { exists: true, dirty: false, changedFiles: 0, aheadCommits: 0 }, ...extra,
});

function setup({ list }: { list?: (p: string) => Promise<SessionView[]> } = {}) {
  const all = [session("s1", "p1", "Montos"), session("s2", "p1", "Fechas", { state: "stopped", worktree: { exists: true, dirty: true, changedFiles: 3, aheadCommits: 1 } }), session("s9", "p2", "Ajena")];
  const projects: ProjectsApi = {
    list: async () => [
      { id: "p1", name: "uno", path: "/uno", available: true },
      { id: "p2", name: "dos", path: "/dos", available: true },
    ],
    add: vi.fn(), remove: vi.fn(), pickFolder: vi.fn(),
  };
  const exits = new Set<(ev: SessionExitEvent) => void>();
  const sessions = {
    clients: async () => [{ id: "shell", label: "Shell", binary: "sh", available: true }],
    list: vi.fn(list ?? (async (p: string) => all.filter((s) => s.projectID === p))),
    history: async () => "", write: vi.fn(async () => {}), resize: vi.fn(async () => {}),
    onOutput: () => () => {}, onCloseRequested: () => () => {},
    onExit: (cb: (ev: SessionExitEvent) => void) => (exits.add(cb), () => exits.delete(cb)),
    pendingDecisions: async () => [{ id: "d", sessionID: "s2", projectID: "p1" } as PendingDecision],
  } as unknown as SessionsApi;
  const terminals: (TerminalHandle & { setFontSize: ReturnType<typeof vi.fn> })[] = [];
  const off = { dispose: () => {} };
  const createTerminal = () => {
    const t = { cols: 80, rows: 24, open: vi.fn(), write: vi.fn(), clear: vi.fn(), focus: vi.fn(), dispose: vi.fn(), fit: vi.fn(), setFontSize: vi.fn(), onData: () => off, onResize: () => off, attachCustomKeyEventHandler: vi.fn() };
    terminals.push(t);
    return t;
  };
  const view = render(<App api={projects} sessionsApi={sessions} createTerminal={createTerminal} />);
  return { sessions, terminals, view, exit: (ev: SessionExitEvent) => exits.forEach((cb) => cb(ev)) };
}

const railButton = (name: "Contraer" | "Expandir") => screen.findByRole("button", { name: `${name} la barra lateral` });
const sessionList = () => screen.findByRole("list", { name: "Sesiones del proyecto" });
const separator = (name: string) => screen.findByRole("separator", { name });

beforeEach(() => window.localStorage.clear());
afterEach(() => vi.unstubAllGlobals());

describe("Barra lateral ajustable (REQ-001)", () => {
  it("se contrae con el botón, lo recuerda al volver a abrir y se expande con Ctrl B", async () => {
    const first = setup();
    await userEvent.click(await railButton("Contraer"));
    expect(await railButton("Expandir")).toHaveFocus();
    expect(screen.queryByRole("separator", { name: "Ancho de la barra lateral" })).toBeNull();
    first.view.unmount();

    setup();
    await railButton("Expandir");
    await userEvent.keyboard("{Control>}b{/Control}");
    expect(await railButton("Contraer")).toHaveAttribute("aria-expanded", "true");
  });

  it("dentro de una terminal Ctrl B es de la terminal y Ctrl Shift B de la barra", async () => {
    setup();
    await openView("Sesiones");
    const terminal = await screen.findByRole("region", { name: "Terminal de sesión s1" });
    expect(fireEvent.keyDown(terminal, { key: "b", ctrlKey: true })).toBe(true);
    await railButton("Contraer");
    expect(fireEvent.keyDown(terminal, { key: "B", ctrlKey: true, shiftKey: true })).toBe(false);
    await railButton("Expandir");
  });

  it("cambia de ancho con las flechas dentro de sus límites, lo recuerda y Enter lo restablece", async () => {
    const first = setup();
    const line = await separator("Ancho de la barra lateral");
    line.focus();
    await userEvent.keyboard("{ArrowRight}");
    expect(line).toHaveAttribute("aria-valuenow", "248");
    await userEvent.keyboard("{End}{ArrowRight}");
    expect(line).toHaveAttribute("aria-valuenow", line.getAttribute("aria-valuemax")!);
    first.view.unmount();

    setup();
    const again = await separator("Ancho de la barra lateral");
    expect(again).toHaveAttribute("aria-valuenow", "420");
    again.focus();
    await userEvent.keyboard("{Enter}");
    expect(again).toHaveAttribute("aria-valuenow", "232");
  });

  it("un valor guardado inválido usa el inicial", async () => {
    window.localStorage.setItem("chuli.sidebar.width", "ancho");
    setup();
    expect(await separator("Ancho de la barra lateral")).toHaveAttribute("aria-valuenow", "232");
  });

  it("en una ventana angosta empieza contraída, se puede abrir y no pisa la preferencia de la ancha", async () => {
    let onChange = () => {};
    const query = { matches: true, addEventListener: (_: string, cb: () => void) => (onChange = cb), removeEventListener: () => {} };
    vi.stubGlobal("matchMedia", () => query);
    setup();
    await userEvent.click(await railButton("Expandir"));
    await railButton("Contraer");
    query.matches = false;
    act(() => onChange());
    await railButton("Contraer");
    query.matches = true;
    act(() => onChange());
    await railButton("Expandir");
  });
});

describe("Sesiones en la barra (REQ-002)", () => {
  it("sigue a la vista hasta que la persona elige, y entonces lo recuerda", async () => {
    const first = setup();
    await viewButton("Inicio");
    expect(screen.queryByRole("list", { name: "Sesiones del proyecto" })).toBeNull();
    await openView("Sesiones");
    await sessionList();
    await userEvent.click(screen.getByRole("button", { name: "Lista de sesiones" }));
    expect(screen.queryByRole("list", { name: "Sesiones del proyecto" })).toBeNull();
    first.view.unmount();

    setup();
    await openView("Sesiones");
    expect(await screen.findByRole("button", { name: "Lista de sesiones" })).toHaveAttribute("aria-expanded", "false");
  });

  it("muestra estado, cambios y cuál espera, y abre la elegida desde otra vista", async () => {
    setup();
    await userEvent.click(await screen.findByRole("button", { name: "Lista de sesiones" }));
    const item = within(await sessionList()).getByRole("button", { name: /Fechas/ });
    expect(item).toHaveTextContent(/Detenida.*3 cambios · \+1 commit/);
    await waitFor(() => expect(item).toHaveTextContent("te espera"));
    await userEvent.click(item);
    await expectView("Sesiones");
    expect(await screen.findByRole("heading", { name: "Fechas" })).toBeInTheDocument();
    expect(within(await sessionList()).getByRole("button", { name: /Fechas/ })).toHaveAttribute("aria-current", "true");
  });

  it("una respuesta tardía de otro proyecto no se mezcla", async () => {
    let late: (s: SessionView[]) => void = () => {};
    setup({ list: (p) => (p === "p1" ? new Promise((r) => (late = r)) : Promise.resolve([session("s9", "p2", "Ajena")])) });
    await selectProject("dos");
    await userEvent.click(await screen.findByRole("button", { name: "Lista de sesiones" }));
    await act(async () => late([session("s1", "p1", "Montos")]));
    expect(within(await sessionList()).getAllByRole("button")).toHaveLength(1);
    expect(screen.queryByText("Montos")).toBeNull();
  });

  it("con la barra contraída se cambia de sesión y se crea otra desde la consola", async () => {
    setup();
    await openView("Sesiones");
    await screen.findByRole("heading", { name: "Montos" });
    expect(screen.queryByRole("combobox", { name: "Sesión" })).toBeNull();
    await userEvent.click(await railButton("Contraer"));
    await userEvent.selectOptions(screen.getByRole("combobox", { name: "Sesión" }), "s2");
    expect(await screen.findByRole("heading", { name: "Fechas" })).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Crear sesión" }));
    expect(await screen.findByLabelText("Título")).toHaveFocus();
    await userEvent.click(screen.getByRole("button", { name: "Cancelar" }));
    expect(screen.queryByLabelText("Título")).toBeNull();
  });

  it("si la lista no se puede leer lo dice", async () => {
    setup({ list: async () => Promise.reject(new Error("índice dañado")) });
    await openView("Sesiones");
    expect(await screen.findByRole("alert")).toHaveTextContent("índice dañado");
    expect(screen.getByText("No se pudieron leer las sesiones.")).toBeInTheDocument();
    expect(screen.queryByText("Todavía no hay sesiones")).toBeNull();
  });

  it("al terminar un proceso la barra muestra la sesión detenida", async () => {
    const { exit } = setup();
    await openView("Sesiones");
    const item = within(await sessionList()).getByRole("button", { name: /Montos/ });
    expect(item).toHaveTextContent("Activa");
    act(() => exit({ sessionID: "s1", exitCode: 0 }));
    expect(item).toHaveTextContent("Detenida");
  });
});

describe("Consola ajustable (REQ-003)", () => {
  it("ampliar deja sólo la consola sin reiniciarla, y salir de la vista lo deshace", async () => {
    const { terminals } = setup();
    await openView("Sesiones");
    await userEvent.click(await screen.findByRole("button", { name: "Ampliar" }));
    expect(screen.queryByRole("complementary", { name: /Inspector en vivo/ })).toBeNull();
    expect(document.querySelector(".shell")).toHaveClass("only-terminal");
    expect(terminals).toHaveLength(1);
    expect(terminals[0].dispose).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole("button", { name: "Ampliar" }));
    expect(await screen.findByRole("complementary", { name: /Inspector en vivo/ })).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Ampliar" }));
    await openView("Inicio");
    expect(document.querySelector(".shell")).not.toHaveClass("only-terminal");
  });

  it("la letra cambia con botones o Ctrl y la rueda, sin reiniciar la terminal", async () => {
    const { terminals } = setup();
    await openView("Sesiones");
    await userEvent.click(await screen.findByRole("button", { name: "Agrandar letra" }));
    expect(terminals[0].setFontSize).toHaveBeenLastCalledWith(14);
    const terminal = screen.getByRole("region", { name: "Terminal de sesión s1" });
    expect(fireEvent.wheel(terminal, { deltaY: 100, ctrlKey: true })).toBe(false);
    expect(terminals[0].setFontSize).toHaveBeenLastCalledWith(13);
    expect(fireEvent.wheel(terminal, { deltaY: 100 })).toBe(true);
    expect(terminals[0].setFontSize).toHaveBeenLastCalledWith(13);
    expect(terminals).toHaveLength(1);
    expect(window.localStorage.getItem("chuli.terminal.fontSize")).toBe("13");
  });

  it("el panel se agranda hacia la consola con el teclado y arrastrando", async () => {
    setup();
    await openView("Sesiones");
    const line = await separator("Tamaño del panel Plan y Archivos");
    line.focus();
    await userEvent.keyboard("{ArrowLeft}");
    expect(line).toHaveAttribute("aria-valuenow", "296");
    fireEvent.pointerDown(line, { button: 0, clientX: 500 });
    fireEvent.pointerMove(line, { clientX: 460 });
    fireEvent.pointerUp(line);
    fireEvent.pointerMove(line, { clientX: 100 });
    expect(line).toHaveAttribute("aria-valuenow", "336");
  });
});
