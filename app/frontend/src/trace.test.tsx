import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { TraceView, conventionUrl, stageText } from "./Trace";
import {
  normalizeGraph,
  type Board,
  type DocsApi,
  type DocsChanged,
  type EnvironmentsView,
  type Pipeline,
  type PipelinePR,
  type ProjectsApi,
  type TaskboardsApi,
  type TraceApi,
  type TraceGraph,
  type TracePRs,
} from "./api";

const graph = (): TraceGraph => ({
  epics: [{ id: "EP-001", type: "epic", title: "Reservas", status: "ready", path: "docs/product/epics/ep-001.md", epic: "", requirements: [] }],
  stories: [
    { id: "US-001", type: "story", title: "Reservar turno", status: "in_progress", path: "docs/product/stories/us-001.md", epic: "EP-001", requirements: ["demo#REQ-001"] },
  ],
  problems: [],
  boards: [
    { name: "demo", path: "odd/tasks/demo.md", title: "Feature: Demo", traced: true },
    { name: "legacy", path: "odd/tasks/legacy.md", title: "Legado", traced: false },
  ],
  requirements: [
    { id: "demo#REQ-001", board: "demo", text: "Reservar un turno" },
    { id: "demo#REQ-002", board: "demo", text: "Cancelar un turno" },
  ],
  tasks: [
    {
      id: "demo#TASK-001",
      board: "demo",
      path: "odd/tasks/demo.md",
      title: "Reservar",
      state: "DONE",
      requirements: ["demo#REQ-001"],
      evidence: { status: "current", cases: [{ name: "api", kind: "test", status: "passed" }] },
    },
    { id: "demo#TASK-002", board: "demo", path: "odd/tasks/demo.md", title: "Cancelar", state: "READY", requirements: ["demo#REQ-002"], evidence: { status: "none" } },
    { id: "legacy#TASK-001", board: "legacy", path: "odd/tasks/legacy.md", title: "Viejo", state: "DONE", requirements: [], evidence: { status: "stale", cause: "la huella cambió" } },
  ],
  unclassified: [],
});

const prs = (extra: Partial<TracePRs> = {}): TracePRs => ({
  repo: "o/r",
  read: 3,
  limit: 200,
  pullRequests: [{ number: 12, title: "feat: reservar", state: "MERGED", url: "https://github.com/o/r/pull/12", tasks: ["demo#TASK-001"], requirements: [] }],
  problems: [],
  problem: null,
  ...extra,
});

function traceApi(g: TraceGraph = graph(), p: TracePRs = prs()): TraceApi {
  return { graph: vi.fn(async () => g), pullRequests: vi.fn(async () => p), openExternal: vi.fn(async () => {}) };
}

/** The tree item that holds keyboard focus. */
function focusedItem() {
  return (document.activeElement as HTMLElement | null)?.closest('[role="treeitem"]');
}

const item = (name: RegExp) => screen.getByRole("treeitem", { name });

/** Enters the tree the way Tab does: on its one row with tabindex 0. */
function focusTree() {
  act(() => (screen.getByRole("tree").querySelector('[tabindex="0"]') as HTMLElement).focus());
}

describe("TraceView (v3.1 REQ-005)", () => {
  it("arma épica → historia → requisito → tarea → PR y deja abierto sólo el primer nivel", async () => {
    render(<TraceView api={traceApi()} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    const tree = await screen.findByRole("tree", { name: "Trazabilidad" });
    const roots = within(tree).getAllByRole("treeitem").filter((el) => el.getAttribute("aria-level") === "1");
    expect(roots.map((el) => el.getAttribute("aria-label")?.split(" · ")[0])).toEqual(["EP-001 Reservas", "Requisitos sin historia", "Tareas sin requisito"]);
    expect(item(/^EP-001 Reservas/)).toHaveAttribute("aria-expanded", "true");
    expect(item(/^US-001 Reservar turno · in_progress/)).toHaveAttribute("aria-level", "2");
    expect(item(/^US-001/)).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByRole("treeitem", { name: /^demo#REQ-001/ })).not.toBeInTheDocument();
    expect(await screen.findByText(/3 PRs leídos \(tope 200\); 1 con sección de trazabilidad/)).toBeInTheDocument();
  });

  it("se recorre con flechas, Home y End, y pliega con la flecha izquierda", async () => {
    render(<TraceView api={traceApi()} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await screen.findByText(/PRs leídos/);
    focusTree();
    expect(focusedItem()).toBe(item(/^EP-001/));
    await userEvent.keyboard("{ArrowDown}");
    expect(focusedItem()).toBe(item(/^US-001/));
    await userEvent.keyboard("{ArrowRight}");
    expect(item(/^US-001/)).toHaveAttribute("aria-expanded", "true");
    await userEvent.keyboard("{ArrowRight}{ArrowRight}{ArrowRight}");
    const task = item(/^demo#TASK-001 Reservar · DONE · evidencia vigente · casos: api passed/);
    expect(focusedItem()).toBe(task);
    expect(task).toHaveAttribute("aria-level", "4");
    await userEvent.keyboard("{ArrowRight}{ArrowRight}");
    expect(focusedItem()).toBe(item(/^#12 feat: reservar · MERGED/));
    await userEvent.keyboard("{ArrowLeft}");
    expect(focusedItem()).toBe(task);
    await userEvent.keyboard("{ArrowLeft}");
    expect(task).toHaveAttribute("aria-expanded", "false");
    await userEvent.keyboard("{End}");
    // The last visible row: groups start open, so it is the board inside the last one.
    expect(focusedItem()).toBe(item(/^Legado/));
    await userEvent.keyboard("{Home}");
    expect(focusedItem()).toBe(item(/^EP-001/));
    // Only one row is in the tab order (roving tabindex).
    expect(screen.getByRole("tree").querySelectorAll('[tabindex="0"]')).toHaveLength(1);
    expect(document.activeElement).toHaveAttribute("role", "treeitem");
  });

  it("agrupa por tablero lo que no tiene historia o requisito y marca el tablero sin trazabilidad", async () => {
    render(<TraceView api={traceApi()} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await screen.findByRole("tree");
    await userEvent.click(screen.getByText("Feature: Demo"));
    expect(item(/^demo#REQ-002 · Cancelar un turno/)).toHaveAttribute("aria-level", "3");
    await userEvent.click(screen.getByText("Legado"));
    expect(item(/^Legado · odd\/tasks\/legacy.md · tablero sin trazabilidad/)).toBeInTheDocument();
    expect(item(/^legacy#TASK-001 Viejo · DONE · evidencia desactualizada \(la huella cambió\)/)).toBeInTheDocument();
  });

  it("épica e historia abren su documento, la tarea su tablero y el PR el navegador", async () => {
    const api = traceApi();
    const onOpenDoc = vi.fn();
    const onOpenBoard = vi.fn();
    render(<TraceView api={api} projectId="p1" onOpenDoc={onOpenDoc} onOpenBoard={onOpenBoard} />);
    await screen.findByText(/PRs leídos/);
    await userEvent.click(screen.getByText("EP-001 Reservas"));
    expect(onOpenDoc).toHaveBeenCalledWith("docs/product/epics/ep-001.md");
    await userEvent.keyboard("{ArrowDown}{Enter}");
    expect(onOpenDoc).toHaveBeenLastCalledWith("docs/product/stories/us-001.md");
    await userEvent.keyboard("{ArrowRight}{ArrowRight}{ArrowRight}{ArrowRight}");
    await userEvent.keyboard("{Enter}");
    expect(onOpenBoard).toHaveBeenCalledWith("odd/tasks/demo.md");
    await userEvent.keyboard("{ArrowRight}{ArrowRight}");
    await userEvent.click(screen.getByText("#12 feat: reservar"));
    expect(api.openExternal).toHaveBeenCalledWith("https://github.com/o/r/pull/12");
  });

  it("documentos con id duplicado o sin id quedan como filas propias y no adoptan historias", async () => {
    const g = graph();
    g.epics = [
      { ...g.epics[0], path: "docs/a.md" },
      { ...g.epics[0], title: "Reservas bis", path: "docs/b.md" },
      { id: "", type: "epic", title: "", status: "draft", path: "docs/sin-id.md", epic: "", requirements: [] },
    ];
    g.stories = [{ ...g.stories[0], epic: "", requirements: [] }];
    render(<TraceView api={traceApi(g)} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await screen.findByText(/PRs leídos/);
    const [first, second] = screen.getAllByRole("treeitem", { name: /^EP-001 Reservas/ });
    expect(second).toHaveAccessibleName(/^EP-001 Reservas bis/);
    const noId = item(/^\(sin id\) docs\/sin-id\.md/);
    expect(noId).not.toHaveAttribute("aria-expanded");
    expect(within(item(/^Historias sin épica/)).getByRole("treeitem", { name: /^US-001/ })).toBeInTheDocument();
    focusTree();
    expect(focusedItem()).toBe(first);
    await userEvent.keyboard("{ArrowDown}");
    expect(focusedItem()).toBe(second);
    await userEvent.keyboard("{ArrowDown}");
    expect(focusedItem()).toBe(noId);
  });

  it("sin gh muestra la causa y la solución, y el árbol sigue sin PRs", async () => {
    const problem = { kind: "gh-missing" as const, message: "No se encontró gh.", hint: "Instalá GitHub CLI.", detail: "" };
    render(<TraceView api={traceApi(graph(), prs({ problem, pullRequests: [], read: 0 }))} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    const status = await screen.findByRole("status");
    expect(status).toHaveTextContent("No se encontró gh. Sin PRs vinculados.");
    expect(status).toHaveTextContent("Instalá GitHub CLI.");
    expect(screen.getByRole("tree", { name: "Trazabilidad" })).toBeInTheDocument();
  });

  it("un proyecto sin épicas, historias ni tableros con trazabilidad explica la convención", async () => {
    const empty = normalizeGraph({ epics: null, stories: null, problems: null, boards: [{ name: "x", path: "odd/tasks/x.md", title: "X", traced: false }], requirements: null, tasks: null } as unknown as TraceGraph);
    const api = traceApi(empty);
    render(<TraceView api={api} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    expect(await screen.findByRole("heading", { name: "Este proyecto todavía no tiene trazabilidad" })).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Ver la convención" }));
    expect(api.openExternal).toHaveBeenCalledWith(conventionUrl);
    expect(conventionUrl).toMatch(/^https:\/\//);
  });
});

/** Same project with one of each gap: a story without requirements, a requirement
 * without tasks, a DONE task without PR and with stale evidence, and a problem. */
function gapsGraph(): TraceGraph {
  const g = graph();
  g.stories.push({ id: "US-002", type: "story", title: "Cancelar turno", status: "", path: "docs/product/stories/us-002.md", epic: "EP-001", requirements: [] });
  g.requirements.push({ id: "demo#REQ-003", board: "demo", text: "Avisar por correo" });
  g.problems = [{ path: "docs/product/stories/us-002.md", id: "US-002", message: "falta el campo status" }];
  return g;
}

describe("TraceView · huecos, filtro y actualización (v3.1 REQ-005)", () => {
  it("cuenta cada hueco y cada uno lleva a su fila, abriendo lo necesario", async () => {
    render(<TraceView api={traceApi(gapsGraph())} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    const panel = await screen.findByRole("region", { name: "Huecos" });
    expect(await within(panel).findByRole("heading", { name: "Huecos (5)" })).toBeInTheDocument();
    expect(within(panel).getByText("Historias sin requisitos (1)")).toBeInTheDocument();
    expect(within(panel).getByText("Requisitos sin tareas (1)")).toBeInTheDocument();
    expect(within(panel).getByText("Tareas DONE sin PR vinculado (1)")).toBeInTheDocument();
    expect(within(panel).getByText("Tareas DONE con evidencia desactualizada o sin evidencia (1)")).toBeInTheDocument();
    expect(within(panel).getByText("Problemas (1)")).toBeInTheDocument();

    // The requirement sits inside a closed board row: going there opens it.
    expect(screen.queryByRole("treeitem", { name: /^demo#REQ-003/ })).not.toBeInTheDocument();
    await userEvent.click(within(panel).getByRole("button", { name: /^demo#REQ-003/ }));
    expect(focusedItem()).toBe(item(/^demo#REQ-003 · Avisar por correo/));

    await userEvent.click(within(panel).getByRole("button", { name: /^US-002 · falta el campo status/ }));
    expect(focusedItem()).toBe(item(/^US-002 Cancelar turno/));
  });

  it("sin PRs leídos no inventa tareas DONE sin PR: dice que no se puede comprobar", async () => {
    const problem = { kind: "auth" as const, message: "gh no tiene sesión.", hint: "Corré gh auth login.", detail: "" };
    render(<TraceView api={traceApi(gapsGraph(), prs({ problem, pullRequests: [] }))} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    const panel = await screen.findByRole("region", { name: "Huecos" });
    expect(await within(panel).findByText("Tareas DONE sin PR vinculado: no se puede comprobar (gh no tiene sesión.)")).toBeInTheDocument();
    expect(within(panel).getByRole("heading", { name: "Huecos (4)" })).toBeInTheDocument();
  });

  it("filtra por ID y título sin distinguir acentos, y Escape lo limpia", async () => {
    render(<TraceView api={traceApi()} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await screen.findByRole("tree");
    const filter = screen.getByRole("searchbox", { name: "Filtrar por ID o título" });
    await userEvent.type(filter, "RESERVÁR TURNO");
    expect(item(/^US-001 Reservar turno/)).toBeInTheDocument();
    expect(screen.queryByRole("treeitem", { name: /^legacy#TASK-001/ })).not.toBeInTheDocument();
    await userEvent.clear(filter);
    await userEvent.type(filter, "zzz");
    expect(screen.getByText("Nada coincide con «zzz».")).toBeInTheDocument();
    await userEvent.type(filter, "{Escape}");
    expect(filter).toHaveValue("");
    expect(item(/^Tareas sin requisito/)).toBeInTheDocument();
  });

  it("una fila que coincide no esconde coincidencias debajo, y se puede desplegar mientras se filtra", async () => {
    render(<TraceView api={traceApi()} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await screen.findByText(/PRs leídos/);
    const filter = screen.getByRole("searchbox", { name: "Filtrar por ID o título" });
    // US-001 coincide y también su requisito y su tarea: el camino queda abierto.
    await userEvent.type(filter, "reservar");
    expect(item(/^US-001 Reservar turno/)).toHaveAttribute("aria-expanded", "true");
    expect(item(/^demo#TASK-001 Reservar/)).toBeInTheDocument();
    // «turno» coincide con REQ-001 pero no con su tarea: la fila queda plegada y se abre igual.
    await userEvent.clear(filter);
    await userEvent.type(filter, "turno");
    const req = item(/^demo#REQ-001 · Reservar un turno/);
    expect(req).toHaveAttribute("aria-expanded", "false");
    act(() => req.focus());
    await userEvent.keyboard("{ArrowRight}");
    expect(req).toHaveAttribute("aria-expanded", "true");
    expect(item(/^demo#TASK-001 Reservar/)).toBeInTheDocument();
  });

  it("se actualiza sola al cambiar un documento o tablero, sin apilar lecturas", async () => {
    let notify: (e: { projectId: string; paths: string[] }) => void = () => {};
    const releases: (() => void)[] = [];
    let title = "Reservas";
    const api: TraceApi = {
      ...traceApi(),
      graph: vi.fn(async () => {
        if (releases.length < 99 && (api.graph as ReturnType<typeof vi.fn>).mock.calls.length > 1) await new Promise<void>((r) => releases.push(r));
        const g = graph();
        g.epics[0].title = title;
        return g;
      }),
      watch: vi.fn(async () => {}),
      onChanged: vi.fn((cb) => {
        notify = cb;
        return () => {};
      }),
    };
    render(<TraceView api={api} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await screen.findByRole("tree");
    expect(api.watch).toHaveBeenCalledWith("p1");
    title = "Reservas online";
    act(() => {
      notify({ projectId: "otro", paths: ["x.md"] });
      notify({ projectId: "p1", paths: ["odd/tasks/demo.md"] });
      notify({ projectId: "p1", paths: ["odd/tasks/demo.md"] });
      notify({ projectId: "p1", paths: ["docs/product/epics/ep-001.md"] });
    });
    // One read in flight and one pending, whatever the burst size.
    expect(api.graph).toHaveBeenCalledTimes(2);
    await act(async () => releases.shift()?.());
    await vi.waitFor(() => expect(api.graph).toHaveBeenCalledTimes(3));
    await act(async () => releases.shift()?.());
    expect(await screen.findByText("EP-001 Reservas online")).toBeInTheDocument();
    expect(api.graph).toHaveBeenCalledTimes(3);
  });

  it("«Actualizar» vuelve a leer los PRs", async () => {
    const api = traceApi();
    render(<TraceView api={api} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await screen.findByText(/PRs leídos/);
    await userEvent.click(screen.getByRole("button", { name: "Actualizar PRs" }));
    await vi.waitFor(() => expect(api.pullRequests).toHaveBeenCalledTimes(2));
  });
});

type Mark = "present" | "absent" | "unchecked";
const stageNames = ["dev", "preprod", "prod"];
const placed = (number: number, marks: Mark[]): PipelinePR => {
  const stages = marks.map((status, i) => ({ stage: stageNames[i], status }));
  return { number, title: `PR ${number}`, url: "", mergedAt: "", mergeCommit: "", base: "develop", stages, current: stages.filter((s) => s.status === "present").pop()?.stage ?? "", named: [], gates: [] };
};
const pipelineOf = (prs: PipelinePR[], unchecked: Record<string, string> = {}): Pipeline => ({
  stages: stageNames.map((name) => ({ name, signal: "branch", ref: name, checked: !(name in unchecked), cause: unchecked[name] })),
  pullRequests: prs,
  gaps: [],
  problems: [],
  drift: [],
});
const envView = (p: Pipeline | null): EnvironmentsView => ({
  file: { path: ".chuli/environments.json", found: p !== null, stages: [], problems: [] },
  pipeline: p,
  repo: "o/r",
  read: 0,
  limit: 200,
  linked: {},
  tasks: [],
  problem: null,
});

describe("stageText (v3.1 Corte 2 REQ-002 y REQ-007)", () => {
  // Same table as StageOfAll in internal/app/pipeline_test.go.
  const p = pipelineOf([placed(1, ["present", "present", "present"]), placed(2, ["present", "present", "absent"]), placed(3, ["present", "absent", "absent"]), placed(4, ["present", "present", "absent"])]);
  it("es la etapa más avanzada a la que llegaron todos los PRs", () => {
    expect(stageText(p, [1, 2])).toBe("etapa: preprod");
    expect(stageText(p, [1, 4])).toBe("etapa: preprod");
    expect(stageText(p, [1, 2, 3])).toBe("etapa: dev");
    expect(stageText(p, [1])).toBe("etapa: prod");
  });

  it("un PR solo en dev y un hotfix solo en prod no llegaron juntos a ninguna", () => {
    const q = pipelineOf([placed(1, ["present", "absent", "absent"]), placed(2, ["absent", "absent", "present"])]);
    expect(stageText(q, [1, 2])).toBe("sin etapa");
    expect(stageText(q, [1, 2, 99])).toBe("sin etapa");
  });

  it("sin PRs del pipeline no dice nada", () => {
    expect(stageText(p, [])).toBeNull();
    expect(stageText(p, [77])).toBeNull();
    // A PR not read never counts as arrived: the others alone do not decide.
    expect(stageText(p, [1, 77])).toBe("sin etapa");
  });

  it("distingue «sin comprobar» de «sin etapa» y dice la causa", () => {
    const all = { dev: "gh no está instalado", preprod: "gh no está instalado", prod: "gh no está instalado" };
    const q = pipelineOf([placed(1, ["unchecked", "unchecked", "unchecked"])], all);
    expect(stageText(q, [1])).toBe("etapa sin comprobar: gh no está instalado");
    const r = pipelineOf([placed(1, ["present", "unchecked", "absent"])], { preprod: "falta el commit; corré git fetch" });
    expect(stageText(r, [1])).toBe("etapa: dev · preprod sin comprobar: falta el commit; corré git fetch");
    expect(stageText(q, [1, 77])).toBe("sin etapa");
  });
});

describe("TraceView · etapa (v3.1 Corte 2 REQ-007)", () => {
  const twoPRs = (): TracePRs =>
    prs({
      pullRequests: [
        { number: 12, title: "feat: reservar", state: "MERGED", url: "u12", tasks: ["demo#TASK-001"], requirements: [] },
        { number: 13, title: "fix: pagos", state: "MERGED", url: "u13", tasks: ["demo#TASK-001"], requirements: [] },
        { number: 14, title: "feat: cancelar", state: "MERGED", url: "u14", tasks: ["demo#TASK-002"], requirements: [] },
        { number: 15, title: "wip", state: "OPEN", url: "u15", tasks: ["demo#TASK-002"], requirements: [] },
      ],
    });
  const pipe = () => pipelineOf([placed(12, ["present", "absent", "absent"]), placed(13, ["absent", "absent", "present"]), placed(14, ["present", "present", "present"])]);
  const withPipeline = (v: EnvironmentsView | Error) => {
    const api = traceApi(graph(), twoPRs());
    api.pipeline = vi.fn(async () => {
      if (v instanceof Error) throw v;
      return v;
    });
    return api;
  };
  it("cada PR, tarea e historia muestra su etapa", async () => {
    const api = withPipeline(envView(pipe()));
    render(<TraceView api={api} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await vi.waitFor(() => expect(item(/^US-001 Reservar turno · in_progress · sin etapa$/)).toBeInTheDocument());
    await userEvent.type(screen.getByRole("searchbox"), "#1");
    expect(item(/^#12 feat: reservar · MERGED · etapa: dev$/)).toBeInTheDocument();
    expect(item(/^#13 fix: pagos · MERGED · etapa: prod$/)).toBeInTheDocument();
    expect(item(/^#14 feat: cancelar · MERGED · etapa: prod$/)).toBeInTheDocument();
    // The open PR is not in the pipeline: it says nothing, and its task has not arrived.
    expect(item(/^#15 wip · OPEN$/)).toBeInTheDocument();
    expect(item(/^demo#TASK-001 Reservar · DONE · evidencia vigente · casos: api passed · sin etapa$/)).toBeInTheDocument();
    expect(item(/^demo#TASK-002 Cancelar · READY · sin evidencia · sin etapa$/)).toBeInTheDocument();
    expect(api.pipeline).toHaveBeenCalledWith("p1");
  });

  it("una tarea cuyos PRs llegaron a prod dice prod", async () => {
    const api = withPipeline(envView(pipelineOf([placed(12, ["present", "present", "present"]), placed(13, ["absent", "absent", "present"])])));
    render(<TraceView api={api} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await vi.waitFor(() => expect(item(/^US-001 Reservar turno · in_progress · etapa: prod$/)).toBeInTheDocument());
  });

  it("un hotfix aparece marcado con su motivo junto a su etapa en el árbol", async () => {
    const hotfix = { ...placed(13, ["absent", "absent", "present"]), hotfix: { stage: "prod", reason: "caída de pagos" } };
    const api = withPipeline(envView(pipelineOf([placed(12, ["present", "absent", "absent"]), hotfix, placed(14, ["present", "present", "present"])])));
    render(<TraceView api={api} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await vi.waitFor(() => expect(item(/^US-001 Reservar turno · in_progress · sin etapa$/)).toBeInTheDocument());
    await userEvent.type(screen.getByRole("searchbox"), "#13");
    expect(item(/^#13 fix: pagos · MERGED · hotfix en prod: caída de pagos · etapa: prod$/)).toBeInTheDocument();
  });

  it("sin pipeline, o si no se puede leer, el árbol queda igual y sin etapas", async () => {
    for (const v of [envView(null), new Error("sin gh")]) {
      const api = withPipeline(v);
      const { unmount } = render(<TraceView api={api} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
      await screen.findByText(/PRs leídos/);
      await vi.waitFor(() => expect(api.pipeline).toHaveBeenCalled());
      expect(item(/^US-001 Reservar turno · in_progress$/)).toBeInTheDocument();
      expect(screen.queryByRole("alert")).toBeNull();
      unmount();
    }
  });

  it("vuelve a leer las etapas con «Actualizar PRs» y al cambiar el archivo de entornos", async () => {
    let cb: (e: DocsChanged) => void = () => {};
    const api = { ...withPipeline(envView(pipe())), watch: vi.fn(async () => {}), onChanged: vi.fn((f: (e: DocsChanged) => void) => ((cb = f), () => {})) };
    render(<TraceView api={api} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await vi.waitFor(() => expect(api.pipeline).toHaveBeenCalledTimes(1));
    act(() => cb({ projectId: "p1", paths: ["docs/x.md"] }));
    await vi.waitFor(() => expect(api.graph).toHaveBeenCalledTimes(2));
    expect(api.pipeline).toHaveBeenCalledTimes(1);
    act(() => cb({ projectId: "p1", paths: [".chuli/environments.json"] }));
    await vi.waitFor(() => expect(api.pipeline).toHaveBeenCalledTimes(2));
    await userEvent.click(await screen.findByRole("button", { name: "Actualizar PRs" }));
    await vi.waitFor(() => expect(api.pipeline).toHaveBeenCalledTimes(3));
  });
});

describe("TraceView · sin clasificar (v3.1 REQ-006)", () => {
  const block = "---\ntype: doc\nid: DOC-001\ntitle: Guía de estilo\nstatus: draft\n---";
  const withUnclassified = (): TraceGraph => ({
    ...graph(),
    unclassified: [{ path: "docs/guia.md", type: "doc", id: "DOC-001", title: "Guía de estilo", block }],
  });

  it("lista cada documento con su propuesta, Copiar entrega el bloque exacto y lo anuncia", async () => {
    const user = userEvent.setup();
    const writeText = vi.spyOn(navigator.clipboard, "writeText").mockResolvedValue();
    const onOpenDoc = vi.fn();
    render(<TraceView api={traceApi(withUnclassified())} projectId="p1" onOpenDoc={onOpenDoc} onOpenBoard={vi.fn()} />);
    const section = await screen.findByRole("region", { name: "Sin clasificar" });
    expect(within(section).getByRole("heading", { name: "Sin clasificar (1)" })).toBeInTheDocument();
    expect(section.querySelector("pre")?.textContent).toBe(block);
    await user.click(within(section).getByRole("button", { name: "Copiar la propuesta para docs/guia.md" }));
    expect(writeText).toHaveBeenCalledWith(block);
    expect(await within(section).findByRole("status")).toHaveTextContent("Copiado");
    await user.click(within(section).getByRole("button", { name: "docs/guia.md" }));
    expect(onOpenDoc).toHaveBeenCalledWith("docs/guia.md");
  });

  it("anuncia si no pudo copiar, y sin documentos sin clasificar no muestra la sección", async () => {
    const user = userEvent.setup();
    vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new Error("denegado"));
    const { unmount } = render(<TraceView api={traceApi(withUnclassified())} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    const section = await screen.findByRole("region", { name: "Sin clasificar" });
    await user.click(within(section).getByRole("button", { name: /^Copiar la propuesta/ }));
    expect(await within(section).findByRole("status")).toHaveTextContent("No se pudo copiar");
    unmount();
    render(<TraceView api={traceApi()} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    await screen.findByRole("tree");
    expect(screen.queryByRole("region", { name: "Sin clasificar" })).not.toBeInTheDocument();
  });

  it("se muestra aunque el proyecto todavía no tenga trazabilidad", async () => {
    const g: TraceGraph = { ...withUnclassified(), epics: [], stories: [], boards: [], requirements: [], tasks: [] };
    render(<TraceView api={traceApi(g)} projectId="p1" onOpenDoc={vi.fn()} onOpenBoard={vi.fn()} />);
    expect(await screen.findByRole("heading", { name: "Este proyecto todavía no tiene trazabilidad" })).toBeInTheDocument();
    expect(screen.getByRole("region", { name: "Sin clasificar" })).toBeInTheDocument();
  });

  it("normaliza la lista nula que manda Go", () => {
    expect(normalizeGraph({ ...graph(), unclassified: null } as unknown as TraceGraph).unclassified).toEqual([]);
  });
});

describe("App · pestaña Trazabilidad", () => {
  const project = { id: "p1", name: "demo", path: "/repos/demo", available: true };
  const projects: ProjectsApi = { list: vi.fn(async () => [project]), add: vi.fn(), remove: vi.fn(), pickFolder: vi.fn() };
  const docs: DocsApi = {
    list: vi.fn(async () => [
      { path: "README.md", dir: "", name: "README.md" },
      { path: "docs/product/epics/ep-001.md", dir: "docs/product/epics", name: "ep-001.md" },
    ]),
    read: vi.fn(async (_id: string, path: string) => ({ path, meta: null, body: path === "README.md" ? "# Inicio" : "# Épica de reservas" })),
    openExternal: vi.fn(),
  };
  const board: Board = { path: "odd/tasks/demo.md", title: "Feature: Demo", approval: "approved", done: 1, active: 2, tasks: [], error: "" };
  const boards: TaskboardsApi = { list: vi.fn(async () => [board]), check: vi.fn(async () => ({ status: "valid" as const, output: "", cause: "", profile: "Claude Code" })) };

  it("abre el documento de la épica en Documentos y el tablero de la tarea en Tableros", async () => {
    render(<App api={projects} docsApi={docs} boardsApi={boards} traceApi={traceApi()} />);
    await userEvent.click(await screen.findByRole("tab", { name: "Trazabilidad" }));
    await userEvent.click(await screen.findByText("EP-001 Reservas"));
    expect(screen.getByRole("tab", { name: "Documentos" })).toHaveAttribute("aria-selected", "true");
    expect(await screen.findByRole("heading", { name: "Épica de reservas" })).toBeInTheDocument();

    await userEvent.click(screen.getByRole("tab", { name: "Trazabilidad" }));
    await screen.findByRole("tree");
    // The chevron only folds; the row itself would open the story.
    await userEvent.click(item(/^US-001/).querySelector(".chevron")!);
    await userEvent.click(item(/^demo#REQ-001/).querySelector(".chevron")!);
    act(() => (screen.getByText("demo#TASK-001 Reservar").closest('[role="treeitem"]') as HTMLElement).focus());
    await userEvent.keyboard("{Enter}");
    expect(screen.getByRole("tab", { name: "Tableros" })).toHaveAttribute("aria-selected", "true");
    const card = await screen.findByRole("article", { name: "Feature: Demo" });
    expect(card).toHaveFocus();
    expect(within(card).getByText("Tareas (0)").closest("details")).toHaveAttribute("open");
  });
});
