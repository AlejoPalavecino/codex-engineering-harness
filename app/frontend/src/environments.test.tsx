import { act, cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { EnvironmentsView as EnvironmentsTab } from "./Environments";
import {
  normalizeEnvironments,
  normalizeLevels,
  type DocsApi,
  type DocsChanged,
  type EnvironmentsApi,
  type EnvironmentsView,
  type PipelinePR,
  type ProjectLevels,
  type ProjectsApi,
} from "./api";

// Go sends empty slices as null and omits empty optional fields; the views
// always get arrays.
describe("normalización de Entornos", () => {
  it("convierte en listas los null del pipeline", () => {
    const raw = {
      file: { path: ".chuli/environments.json", found: true, stages: null, problems: null },
      pipeline: {
        stages: null,
        pullRequests: [{ number: 3, title: "t", url: "u", mergedAt: "", mergeCommit: "", base: "develop", stages: null, current: "dev", named: null, gates: [{ kind: "ci", source: "github", status: "met", details: null }] }],
        gaps: null,
        problems: null,
        drift: null,
      },
      repo: "acme/demo",
      read: 1,
      limit: 200,
      linked: null,
      tasks: null,
      problem: undefined,
    } as unknown as EnvironmentsView;
    const v = normalizeEnvironments(raw);
    expect(v.file.stages).toEqual([]);
    expect(v.file.problems).toEqual([]);
    expect(v.pipeline?.stages).toEqual([]);
    expect(v.pipeline?.gaps).toEqual([]);
    expect(v.pipeline?.drift).toEqual([]);
    expect(v.pipeline?.pullRequests[0].gates[0].details).toEqual([]);
    expect(v.pipeline?.pullRequests[0].named).toEqual([]);
    expect(v.linked).toEqual({});
    expect(v.tasks).toEqual([]);
    expect(v.problem).toBeNull();
    expect(normalizeEnvironments({ ...raw, pipeline: null }).pipeline).toBeNull();
  });

  it("convierte en listas los null de los niveles", () => {
    const l = normalizeLevels({ level: 0, atLeast: false, steps: null, next: { from: 0, to: 1, gain: "g", files: null, notes: null } } as unknown as ProjectLevels);
    expect(l.steps).toEqual([]);
    expect(l.next?.files).toEqual([]);
    expect(l.next?.notes).toEqual([]);
    expect(normalizeLevels({ level: 3, atLeast: false, steps: [], next: null }).next).toBeNull();
  });
});

const stages3 = [
  { name: "dev", signal: "branch" as const, branch: "develop" },
  { name: "preprod", signal: "branch" as const, branch: "release" },
  { name: "prod", signal: "branch" as const, branch: "main" },
];

const pr = (number: number, current: string, extra: Partial<PipelinePR> = {}): PipelinePR => ({
  number,
  title: `PR ${number}`,
  url: `https://github.com/acme/demo/pull/${number}`,
  mergedAt: "2026-12-01T10:00:00Z",
  mergeCommit: `c${number}`,
  base: "develop",
  stages: [
    { stage: "dev", status: current ? "present" : "absent" },
    { stage: "preprod", status: "unchecked" },
    { stage: "prod", status: current === "prod" ? "present" : "absent" },
  ],
  current,
  named: [],
  gates: [],
  ...extra,
});

const view = (extra: Partial<EnvironmentsView> = {}): EnvironmentsView => ({
  file: { path: ".chuli/environments.json", found: true, stages: stages3, problems: [] },
  pipeline: {
    stages: [
      { name: "dev", signal: "branch", ref: "develop", commit: "a1b2c3d4e5f6", checked: true },
      { name: "preprod", signal: "branch", ref: "release", checked: false, cause: "la rama «release» no existe en el remoto", hint: "Creala o corregí el archivo." },
      { name: "prod", signal: "branch", ref: "main", commit: "f6e5d4c3b2a1", checked: true },
    ],
    pullRequests: [
      pr(1, "prod", { title: "Reservar turno" }),
      pr(3, "dev", {
        title: "Cancelación de turnos",
        next: "preprod",
        gates: [
          { kind: "ci", source: "github", status: "met", details: ["go: SUCCESS"] },
          { kind: "evidence", source: "tablero", status: "pending", details: ["legado#TASK-001: none"] },
          { kind: "rules", source: "github", status: "unchecked", details: [], cause: "la rama «release» no existe" },
        ],
      }),
      pr(5, "", {
        title: "Sin desplegar",
        next: "dev",
        gates: [{ kind: "ci", source: "github", status: "failed", details: ["go: FAILURE"] }],
      }),
      pr(7, "prod", { title: "Hotfix de pagos", base: "main", hotfix: { stage: "prod", reason: "caída de pagos" } }),
    ],
    gaps: [{ kind: "hotfix-sin-back-merge", pr: 7, stage: "dev", task: "Back-merge de #7 a develop" }],
    problems: [{ path: "https://github.com/acme/demo/pull/3", id: "#3", message: "Promoción: etapa «qa» desconocida" }],
    drift: [{ kind: "rama-inexistente", level: "problem", stage: "preprod", ref: "release", cause: "la rama «release» no existe en GitHub", hint: "Creala o corregí el archivo." }],
  },
  repo: "acme/demo",
  read: 4,
  limit: 200,
  linked: { 3: ["legado#TASK-001"] },
  tasks: [],
  problem: null,
  ...extra,
});

function envApi(v: EnvironmentsView = view()): EnvironmentsApi & { notify(e: DocsChanged): void } {
  let cb: (e: DocsChanged) => void = () => {};
  return {
    pipeline: vi.fn(async () => v),
    levels: vi.fn(async () => ({ level: 0, atLeast: false, steps: [], next: null })),
    openExternal: vi.fn(async () => {}),
    watch: vi.fn(async () => {}),
    onChanged: vi.fn((f) => {
      cb = f;
      return () => {};
    }),
    notify: (e) => cb(e),
  };
}

const column = (name: string) => screen.getByRole("region", { name: new RegExp(`^${name} `) });
/** The PR cards: buttons that fold and unfold, not the gap links that also start with #N. */
const cards = () => screen.queryAllByRole("button", { name: /^#\d+ / }).filter((b) => b.hasAttribute("aria-expanded"));
const card = (n: number) => cards().find((b) => b.textContent?.startsWith(`#${n} `))!;
const shown = () => cards().map((b) => /^#\d+/.exec(b.textContent ?? "")?.[0]);

async function renderTab(api = envApi()) {
  render(<EnvironmentsTab api={api} projectId="p1" />);
  await screen.findByRole("region", { name: /^Sin etapa / });
  return api;
}

describe("EnvironmentsView · pipeline (v3.1 Corte 2 REQ-007)", () => {
  it("muestra «Sin etapa» y una columna por etapa, en orden, con sus PRs", async () => {
    await renderTab();
    const names = screen.getAllByRole("region").filter((r) => r.classList.contains("env-column")).map((r) => r.getAttribute("aria-label"));
    expect(names).toEqual(["Sin etapa (1 PR)", "dev (1 PR)", "preprod (0 PRs)", "prod (2 PRs)"]);
    expect(within(column("Sin etapa")).getByText("Sin desplegar")).toBeInTheDocument();
    expect(within(column("dev")).getByText("Cancelación de turnos")).toBeInTheDocument();
    expect(within(column("prod")).getByText("Reservar turno")).toBeInTheDocument();
    expect(within(column("dev")).getByText("a1b2c3d")).toBeInTheDocument();
    expect(within(column("preprod")).getByText(/sin comprobar/)).toBeInTheDocument();
    expect(within(column("preprod")).getByText(/la rama «release» no existe en el remoto/)).toBeInTheDocument();
  });

  it("la tarjeta cerrada dice el estado de cada puerta con palabra, no solo color", async () => {
    await renderTab();
    const c3 = card(3);
    expect(c3).toHaveAttribute("aria-expanded", "false");
    expect(within(c3).getByText("legado#TASK-001")).toBeInTheDocument();
    expect(within(c3).getByText("CI: cumplida")).toBeInTheDocument();
    expect(within(c3).getByText("Evidencia: pendiente")).toBeInTheDocument();
    expect(within(c3).getByText("Reglas: sin comprobar")).toBeInTheDocument();
    expect(within(c3).getByText(/hacia preprod/)).toBeInTheDocument();
    expect(within(card(5)).getByText("CI: falló")).toBeInTheDocument();
    expect(within(card(1)).getByText("Última etapa")).toBeInTheDocument();
    expect(within(card(7)).getByText(/hotfix en prod/)).toBeInTheDocument();
  });

  it("Enter expande la tarjeta con el detalle, la presencia por etapa y «Abrir en GitHub»", async () => {
    const api = await renderTab();
    act(() => card(3).focus());
    await userEvent.keyboard("{Enter}");
    expect(card(3)).toHaveAttribute("aria-expanded", "true");
    const detail = document.getElementById(card(3).getAttribute("aria-controls")!)!;
    expect(within(detail).getByText("legado#TASK-001: none")).toBeInTheDocument();
    expect(within(detail).getByText("la rama «release» no existe")).toBeInTheDocument();
    expect(within(detail).getByText("dev: está")).toBeInTheDocument();
    expect(within(detail).getByText("preprod: sin comprobar")).toBeInTheDocument();
    expect(within(detail).getByText("prod: no está")).toBeInTheDocument();
    await userEvent.click(within(detail).getByRole("button", { name: "Abrir en GitHub" }));
    expect(api.openExternal).toHaveBeenCalledWith("https://github.com/acme/demo/pull/3");
    act(() => card(3).focus());
    await userEvent.keyboard("{Enter}");
    expect(card(3)).toHaveAttribute("aria-expanded", "false");
  });

  it("←/→ cambian de columna saltando las vacías y ↑/↓ cambian de tarjeta", async () => {
    await renderTab();
    const tabbable = cards().filter((b) => b.tabIndex === 0);
    expect(tabbable).toEqual([card(5)]);
    act(() => card(5).focus());
    await userEvent.keyboard("{ArrowRight}");
    expect(card(3)).toHaveFocus();
    await userEvent.keyboard("{ArrowRight}");
    expect(card(1)).toHaveFocus();
    await userEvent.keyboard("{ArrowDown}");
    expect(card(7)).toHaveFocus();
    await userEvent.keyboard("{ArrowDown}");
    expect(card(7)).toHaveFocus();
    await userEvent.keyboard("{ArrowUp}");
    expect(card(1)).toHaveFocus();
    await userEvent.keyboard("{ArrowLeft}");
    expect(card(3)).toHaveFocus();
    expect(card(3).tabIndex).toBe(0);
    expect(card(5).tabIndex).toBe(-1);
  });

  it("el panel de huecos lleva a cada caso con un clic", async () => {
    const api = await renderTab();
    const gaps = screen.getByRole("region", { name: "Huecos" });
    expect(within(gaps).getByRole("heading")).toHaveTextContent("Huecos (4)");
    await userEvent.click(within(gaps).getByRole("button", { name: /#7 hotfix en prod sin back-merge a dev/ }));
    expect(card(7)).toHaveFocus();
    expect(card(7)).toHaveAttribute("aria-expanded", "true");
    await userEvent.click(within(gaps).getByRole("button", { name: /#3: Promoción: etapa «qa» desconocida/ }));
    expect(card(3)).toHaveFocus();
    await userEvent.click(within(gaps).getByRole("button", { name: /preprod sin comprobar/ }));
    expect(within(column("preprod")).getByRole("heading")).toHaveFocus();
    await userEvent.click(within(gaps).getByRole("button", { name: /la rama «release» no existe en GitHub/ }));
    expect(within(column("preprod")).getByRole("heading")).toHaveFocus();
    const writeText = vi.fn(async () => {});
    Object.defineProperty(navigator, "clipboard", { value: { writeText }, configurable: true });
    await userEvent.click(within(gaps).getByRole("button", { name: "Copiar tarea de back-merge de #7" }));
    expect(writeText).toHaveBeenCalledWith("Back-merge de #7 a develop");
    expect(await within(gaps).findByText("Copiado")).toBeInTheDocument();
    expect(api.openExternal).not.toHaveBeenCalled();
  });

  it("el panel cuenta los problemas del archivo y dice si una diferencia es problema o aviso", async () => {
    const base = view();
    const drift = [...base.pipeline!.drift, { kind: "rama-sin-reglas", level: "warning" as const, stage: "dev", ref: "develop", cause: "la rama «develop» no tiene reglas", hint: "Protegela." }];
    const file = { ...base.file, problems: [{ path: ".chuli/environments.json", id: "stages[3]", message: "falta la rama" }] };
    await renderTab(envApi({ ...base, file, pipeline: { ...base.pipeline!, drift } }));
    const gaps = screen.getByRole("region", { name: "Huecos" });
    expect(within(gaps).getByRole("heading")).toHaveTextContent("Huecos (6)");
    expect(within(gaps).getByRole("button", { name: "Problema en preprod: la rama «release» no existe en GitHub" })).toBeInTheDocument();
    await userEvent.click(within(gaps).getByRole("button", { name: "Aviso en dev: la rama «develop» no tiene reglas" }));
    expect(within(column("dev")).getByRole("heading")).toHaveFocus();
    // The file is not shown in this tab: its problems are listed without a link.
    expect(within(gaps).getByText(".chuli/environments.json stages[3]: falta la rama").tagName).toBe("SPAN");
  });

  it("formatea problemas de archivo sin id y problemas de PR no mergeado sin enlace", async () => {
    const base = view();
    const file = { ...base.file, problems: [{ path: ".chuli/environments.json", id: "", message: "etapa 2: falta la señal" }] };
    const problems = [{ path: "https://github.com/acme/demo/pull/99", id: "#99", message: "Promoción: etapa «qa» desconocida" }];
    await renderTab(envApi({ ...base, file, pipeline: { ...base.pipeline!, problems } }));
    const gaps = screen.getByRole("region", { name: "Huecos" });
    expect(within(gaps).getByText(".chuli/environments.json: etapa 2: falta la señal").tagName).toBe("SPAN");
    expect(within(gaps).getByText("#99: Promoción: etapa «qa» desconocida").tagName).toBe("SPAN");
  });

  it("«Actualizar» avisa mientras lee", async () => {
    let release = () => {};
    const api = envApi();
    await renderTab(api);
    (api.pipeline as ReturnType<typeof vi.fn>).mockImplementationOnce(() => new Promise((r) => (release = () => r(view()))));
    await userEvent.click(screen.getByRole("button", { name: "Actualizar" }));
    expect(screen.getByRole("button", { name: "Actualizando…" })).toBeDisabled();
    await act(async () => release());
    expect(screen.getByRole("button", { name: "Actualizar" })).toBeEnabled();
  });

  it("el filtro busca en número, título e ID de tarea sin distinguir acentos", async () => {
    await renderTab();
    const input = screen.getByRole("searchbox", { name: "Filtrar por número, título o tarea" });
    await userEvent.type(input, "legado#task");
    expect(shown()).toEqual(["#3"]);
    expect(screen.getByRole("region", { name: /^prod / })).toHaveAttribute("aria-label", "prod (0 de 2 PRs)");
    await userEvent.clear(input);
    await userEvent.type(input, "CANCELACION");
    expect(shown()).toEqual(["#3"]);
    await userEvent.clear(input);
    await userEvent.type(input, "#5");
    expect(shown()).toEqual(["#5"]);
    await userEvent.keyboard("{Escape}");
    expect(shown()).toEqual(["#5", "#3", "#1", "#7"]);
  });

  it("un hueco cuyo PR quedó oculto por el filtro lo vuelve a mostrar", async () => {
    await renderTab();
    await userEvent.type(screen.getByRole("searchbox", { name: "Filtrar por número, título o tarea" }), "#5");
    expect(shown()).toEqual(["#5"]);
    await userEvent.click(screen.getByRole("button", { name: /#7 hotfix en prod sin back-merge a dev/ }));
    expect(screen.getByRole("searchbox", { name: "Filtrar por número, título o tarea" })).toHaveValue("");
    expect(card(7)).toHaveFocus();
  });

  it("sin gh muestra la causa y la solución de la pestaña GitHub y las etapas sin comprobar", async () => {
    const problem = { kind: "gh-missing" as const, message: "GitHub CLI (gh) no está instalado.", hint: "Instalalo desde https://cli.github.com y volvé a intentar.", detail: "" };
    const base = view();
    const stages = base.pipeline!.stages.map((s) => ({ ...s, commit: undefined, checked: false, cause: problem.message, hint: problem.hint }));
    await renderTab(envApi({ ...base, problem, pipeline: { ...base.pipeline!, stages, pullRequests: [], gaps: [], problems: [] } }));
    const box = screen.getAllByRole("status").find((e) => e.classList.contains("gh-problem"))!;
    expect(within(box).getByText(problem.message)).toBeInTheDocument();
    expect(within(box).getByText(problem.hint)).toBeInTheDocument();
    for (const name of ["dev", "preprod", "prod"]) expect(within(column(name)).getByText(/sin comprobar/)).toBeInTheDocument();
  });

  it("sin archivo dice cómo empezar y con problemas los lista", async () => {
    render(<EnvironmentsTab api={envApi(view({ file: { path: ".chuli/environments.json", found: false, stages: [], problems: [] }, pipeline: null }))} projectId="p1" />);
    expect(await screen.findByText(/no tiene archivo de entornos/)).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: /^Sin etapa/ })).toBeNull();
  });

  it("lista los problemas del archivo cuando no alcanza para un pipeline", async () => {
    const file = {
      path: ".chuli/environments.json",
      found: true,
      stages: [stages3[0]],
      problems: [
        { path: ".chuli/environments.json", id: "stages[1]", message: "falta el nombre" },
        { path: ".chuli/environments.json", id: "", message: "etapa 2: falta la señal" },
      ],
    };
    render(<EnvironmentsTab api={envApi(view({ file, pipeline: null }))} projectId="p1" />);
    expect(await screen.findByText(/stages\[1\]: falta el nombre/)).toBeInTheDocument();
    expect(screen.getByText("etapa 2: falta la señal")).toBeInTheDocument();
  });

  it("se actualiza sola cuando cambia el archivo de entornos y «Actualizar» vuelve a leer", async () => {
    const api = await renderTab();
    expect(api.watch).toHaveBeenCalledWith("p1");
    act(() => {
      api.notify({ projectId: "p1", paths: ["docs/x.md"] });
      api.notify({ projectId: "otro", paths: [".chuli/environments.json"] });
    });
    expect(api.pipeline).toHaveBeenCalledTimes(1);
    act(() => api.notify({ projectId: "p1", paths: [".chuli/environments.json"] }));
    await vi.waitFor(() => expect(api.pipeline).toHaveBeenCalledTimes(2));
    await userEvent.click(await screen.findByRole("button", { name: "Actualizar" }));
    await vi.waitFor(() => expect(api.pipeline).toHaveBeenCalledTimes(3));
  });
});

const noFile = () => view({ file: { path: ".chuli/environments.json", found: false, stages: [], problems: [] }, pipeline: null });

const levels1: ProjectLevels = {
  level: 1,
  atLeast: false,
  steps: [
    { level: 1, title: "CI en PRs", status: "met" },
    { level: 2, title: "Rama principal protegida", status: "missing", cause: "main no exige checks" },
    { level: 3, title: "Entornos", status: "missing" },
  ],
  next: {
    from: 1,
    to: 2,
    gain: "GitHub no deja mergear en la rama por defecto si el CI falla.",
    files: [{ path: "ruleset.json", content: '{"name": "ci"}' }],
    command: "gh api --method POST repos/acme/demo/rulesets --input ruleset.json",
    notes: ["Comprobá los nombres de los checks."],
  },
};

function levelsApi(v: EnvironmentsView, l: ProjectLevels | Error) {
  const api = envApi(v);
  api.levels = vi.fn(async () => {
    if (l instanceof Error) throw l;
    return l;
  });
  return api;
}

describe("EnvironmentsView · niveles (v3.1 Corte 2 REQ-006)", () => {
  it("sin pipeline muestra el nivel, cada paso con palabra y la propuesta para copiar", async () => {
    const api = levelsApi(noFile(), levels1);
    render(<EnvironmentsTab api={api} projectId="p1" />);
    const region = await screen.findByRole("region", { name: "Niveles" });
    expect(within(region).getByRole("heading", { name: "Nivel 1 · CI en PRs" })).toBeInTheDocument();
    const steps = within(region).getAllByRole("listitem").map((li) => li.textContent);
    expect(steps[0]).toContain("CI en PRs: cumplido");
    expect(steps[1]).toContain("Rama principal protegida: falta");
    expect(steps[1]).toContain("main no exige checks");
    expect(within(region).getByText(levels1.next!.gain)).toBeInTheDocument();
    expect(within(region).getByText('{"name": "ci"}')).toBeInTheDocument();
    expect(within(region).getByText("Comprobá los nombres de los checks.")).toBeInTheDocument();
    const writeText = vi.fn(async () => {});
    Object.defineProperty(navigator, "clipboard", { value: { writeText }, configurable: true });
    await userEvent.click(within(region).getByRole("button", { name: "Copiar ruleset.json" }));
    expect(writeText).toHaveBeenLastCalledWith('{"name": "ci"}');
    await userEvent.click(within(region).getByRole("button", { name: "Copiar comando" }));
    expect(writeText).toHaveBeenLastCalledWith(levels1.next!.command);
    expect(api.levels).toHaveBeenCalledWith("p1");
    expect(api.openExternal).not.toHaveBeenCalled();
  });

  it("con pipeline no consulta los niveles", async () => {
    const api = await renderTab();
    expect(api.levels).not.toHaveBeenCalled();
    expect(screen.queryByRole("region", { name: "Niveles" })).toBeNull();
  });

  it("nombra el nivel 0, dice «al menos» con la causa y marca lo que no se pudo comprobar", async () => {
    render(<EnvironmentsTab api={levelsApi(noFile(), { level: 0, atLeast: false, steps: [{ level: 1, title: "CI en PRs", status: "missing" }], next: null })} projectId="p1" />);
    expect(await screen.findByRole("heading", { name: "Nivel 0 · Sin CI" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Copiar/ })).toBeNull();
    cleanup();
    const unsure: ProjectLevels = { ...levels1, atLeast: true, cause: "sin acceso a las reglas", steps: [levels1.steps[0], { level: 2, title: "Rama principal protegida", status: "unchecked", cause: "sin acceso a las reglas" }] };
    render(<EnvironmentsTab api={levelsApi(noFile(), unsure)} projectId="p1" />);
    expect(await screen.findByRole("heading", { name: "Al menos nivel 1 · CI en PRs" })).toBeInTheDocument();
    expect(screen.getByText(/No se pudo comprobar más: sin acceso a las reglas/)).toBeInTheDocument();
    expect(screen.getAllByRole("listitem")[1].textContent).toContain("Rama principal protegida: sin comprobar");
  });

  it("con el archivo incompleto lista sus problemas y además los niveles", async () => {
    const file = { path: ".chuli/environments.json", found: true, stages: [stages3[0]], problems: [{ path: ".chuli/environments.json", id: "stages[1]", message: "falta el nombre" }] };
    render(<EnvironmentsTab api={levelsApi(view({ file, pipeline: null }), levels1)} projectId="p1" />);
    expect(await screen.findByRole("region", { name: "Niveles" })).toBeInTheDocument();
    expect(screen.getByText(/stages\[1\]: falta el nombre/)).toBeInTheDocument();
  });

  it("si no se pueden leer los niveles lo dice y conserva el resto", async () => {
    render(<EnvironmentsTab api={levelsApi(noFile(), new Error("sin git"))} projectId="p1" />);
    expect(await screen.findByText(/No se pudieron leer los niveles: sin git/)).toBeInTheDocument();
    expect(screen.getByText(/no tiene archivo de entornos/)).toBeInTheDocument();
  });

  it("mantiene «Actualizando…» deshabilitado mientras levels está pendiente", async () => {
    let releaseLevels = () => {};
    const api = envApi(noFile());
    api.levels = vi.fn(() => new Promise<ProjectLevels>((r) => (releaseLevels = () => r(levels1))));
    render(<EnvironmentsTab api={api} projectId="p1" />);
    await screen.findByText(/no tiene archivo de entornos/);
    const btn = screen.getByRole("button", { name: "Actualizando…" });
    expect(btn).toBeDisabled();
    await act(async () => releaseLevels());
    expect(screen.getByRole("button", { name: "Actualizar" })).toBeEnabled();
    expect(await screen.findByRole("region", { name: "Niveles" })).toBeInTheDocument();
  });

  it("al crear o borrar el archivo pasa de niveles a pipeline y de vuelta", async () => {
    const api = levelsApi(noFile(), levels1);
    let current = noFile();
    api.pipeline = vi.fn(async () => current);
    render(<EnvironmentsTab api={api} projectId="p1" />);
    await screen.findByRole("region", { name: "Niveles" });
    current = view();
    act(() => api.notify({ projectId: "p1", paths: [".chuli/environments.json"] }));
    await screen.findByRole("region", { name: /^Sin etapa / });
    expect(screen.queryByRole("region", { name: "Niveles" })).toBeNull();
    current = noFile();
    act(() => api.notify({ projectId: "p1", paths: [".chuli/environments.json"] }));
    await screen.findByRole("region", { name: "Niveles" });
    expect(api.levels).toHaveBeenCalledTimes(2);
  });
});

describe("App · pestaña Entornos", () => {
  it("aparece después de Trazabilidad cuando hay API de entornos", async () => {
    const project = { id: "p1", name: "demo", path: "/repos/demo", available: true };
    const projects: ProjectsApi = { list: vi.fn(async () => [project]), add: vi.fn(), remove: vi.fn(), pickFolder: vi.fn() };
    const docs: DocsApi = { list: vi.fn(async () => []), read: vi.fn(), openExternal: vi.fn() };
    const api = envApi();
    render(<App api={projects} docsApi={docs} environmentsApi={api} />);
    await userEvent.click(await screen.findByRole("tab", { name: "Entornos" }));
    expect(await screen.findByRole("region", { name: /^Sin etapa/ })).toBeInTheDocument();
    expect(api.pipeline).toHaveBeenCalledWith("p1");
  });
});
