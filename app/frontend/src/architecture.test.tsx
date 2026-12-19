import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { ArchitectureView } from "./Architecture";
import {
  normalizeArchitecture,
  type ArchADR,
  type Architecture,
  type ArchitectureApi,
  type DiagramAsset,
  type DocsApi,
  type DocsChanged,
  type ProjectsApi,
  type TaskboardsApi,
} from "./api";
import type { MermaidRenderer } from "./Markdown";

const adr = (over: Partial<ArchADR>): ArchADR => ({
  id: "ADR-001", title: "Monolito modular", status: "superseded", date: "2026-01-10", path: "docs/adr/0001-monolito.md",
  supersedes: [], supersededBy: [], requirements: [], ...over,
});

const link = (a: ArchADR) => ({ ref: a.id, id: a.id, path: a.path, title: a.title, status: a.status, found: true });

function arch(): Architecture {
  const a1 = adr({});
  const a2 = adr({ id: "ADR-002", title: "Separar servicios", status: "accepted", date: "2026-06-01", path: "docs/adr/0002-servicios.md" });
  const a3 = adr({ id: "ADR-003", title: "Colas de mensajes", status: "proposed", date: "", path: "notas/decisión.md" });
  a1.supersededBy = [link(a2)];
  a2.supersedes = [link(a1), { ref: "ADR-099", id: "", path: "", title: "", status: "", found: false }];
  a2.supersededBy = [link(a3)];
  a2.requirements = [
    { id: "reservas#REQ-001", board: "reservas", boardPath: "odd/tasks/reservas.md", state: "known" },
    { id: "reservas#REQ-404", board: "reservas", boardPath: "odd/tasks/reservas.md", state: "missing" },
    { id: "REQ-9", board: "", boardPath: "", state: "invalid" },
  ];
  a3.supersedes = [link(a2)];
  return {
    adrs: [a1, a2, a3],
    diagrams: [
      {
        id: "DG-001", title: "Contexto del sistema", status: "done", kind: "c4", path: "docs/product/contexto.md", source: "markdown",
        blocks: [
          { index: 0, kind: "flowchart", code: "flowchart LR\n  A --> B" },
          { index: 1, kind: "sequenceDiagram", code: "sequenceDiagram\n  A->>B: hola" },
        ],
        requirements: [{ id: "reservas#REQ-002", board: "reservas", boardPath: "odd/tasks/reservas.md", state: "known" }],
      },
      { id: "", title: "flujo.mmd", status: "", kind: "mermaid", path: "docs/diagrams/flujo.mmd", source: "mermaid", blocks: [], requirements: [] },
      { id: "", title: "logo.svg", status: "", kind: "svg", path: "docs/diagrams/logo.svg", source: "image", blocks: [], requirements: [] },
      { id: "", title: "roto.mmd", status: "", kind: "mermaid", path: "docs/diagrams/roto.mmd", source: "mermaid", blocks: [], requirements: [] },
    ],
    problems: [
      { path: "docs/adr/0002-servicios.md", id: "ADR-002", message: "supersedes apunta a un ADR inexistente: ADR-099" },
      { path: "docs/adr/0002-servicios.md", id: "ADR-002", message: "requisito inexistente: reservas#REQ-404" },
      { path: "", id: "", message: "se omitieron 3 avisos más; corregí los primeros y volvé a abrir la vista" },
    ],
    unclassified: [{ path: "docs/adr/0004-sin-tipo.md", type: "adr", id: "ADR-004", title: "Sin tipo", block: "---\ntype: adr\nid: ADR-004\ntitle: Sin tipo\nstatus: proposed\n---" }],
  };
}

const svgUrl = "data:image/svg+xml;base64,PHN2Zy8+";
const assets: Record<string, DiagramAsset> = {
  "docs/diagrams/flujo.mmd": { path: "docs/diagrams/flujo.mmd", source: "mermaid", text: "flowchart TD\n  X --> Y", dataUrl: "" },
  "docs/diagrams/logo.svg": { path: "docs/diagrams/logo.svg", source: "image", text: "", dataUrl: svgUrl },
  "docs/diagrams/roto.mmd": { path: "docs/diagrams/roto.mmd", source: "mermaid", text: "esto no es mermaid", dataUrl: "" },
};

function archApi(a: Architecture = arch(), extra: Partial<ArchitectureApi> = {}): ArchitectureApi {
  return {
    index: vi.fn(async () => a),
    readDiagram: vi.fn(async (_p: string, path: string) => {
      const asset = assets[path];
      if (!asset) throw new Error(`no se pudo abrir ${path}`);
      return asset;
    }),
    readDoc: vi.fn(async (_p: string, path: string) => ({ path, meta: null, body: `# Cuerpo de ${path}\n\nVer [el anterior](0001-monolito.md) y [la guía](../guia.md).\n` })),
    openExternal: vi.fn(async () => {}),
    ...extra,
  };
}

/** Draws the code back as text, and fails like Mermaid on what is not a diagram. */
const renderMermaid: MermaidRenderer = vi.fn(async (_id, code) => {
  if (!/^(flowchart|sequenceDiagram)/.test(code)) throw new Error("Parse error on line 1");
  return { svg: `<svg><text>${code.split("\n")[0]}</text></svg>` };
});

function view(api: ArchitectureApi, handlers: { onOpenDoc?: (p: string) => void; onOpenBoard?: (p: string) => void } = {}) {
  return render(<ArchitectureView api={api} projectId="p1" onOpenDoc={handlers.onOpenDoc ?? vi.fn()} onOpenBoard={handlers.onOpenBoard ?? vi.fn()} renderMermaid={renderMermaid} />);
}

const adrList = () => screen.getByRole("list", { name: "ADRs" });
const adrNames = () => within(adrList()).getAllByRole("button").map((b) => b.textContent);
/** The ADR's row in the list (its ID also appears in other ADRs' chains). */
const pickADR = async (id: RegExp) => within(await screen.findByRole("list", { name: "ADRs" })).getByRole("button", { name: id });
const goDiagrams = () => userEvent.click(screen.getByRole("tab", { name: "Diagramas" }));

describe("ArchitectureView (v3.4 REQ-005)", () => {
  it("separa ADRs y Diagramas en subpestañas que se recorren con el teclado", async () => {
    view(archApi());
    const adrs = await screen.findByRole("tab", { name: "ADRs" });
    const diagrams = screen.getByRole("tab", { name: "Diagramas" });
    expect(adrs).toHaveAttribute("aria-selected", "true");
    expect(adrs).toHaveAttribute("tabindex", "0");
    expect(diagrams).toHaveAttribute("tabindex", "-1");
    act(() => adrs.focus());
    await userEvent.keyboard("{ArrowRight}");
    expect(diagrams).toHaveAttribute("aria-selected", "true");
    expect(diagrams).toHaveFocus();
    expect(screen.getByRole("list", { name: "Diagramas" })).toBeInTheDocument();
    await userEvent.keyboard("{ArrowRight}");
    expect(adrs).toHaveFocus();
    await userEvent.keyboard("{End}");
    expect(diagrams).toHaveAttribute("aria-selected", "true");
    await userEvent.keyboard("{Home}");
    expect(adrs).toHaveAttribute("aria-selected", "true");
    await userEvent.keyboard("{ArrowLeft}");
    expect(diagrams).toHaveFocus();
    expect(screen.getByRole("tabpanel")).toHaveAttribute("aria-labelledby", "arch-tab-diagrams");
  });

  it("lista los ADRs con el estado en símbolo y texto, y filtra por estado y por búsqueda", async () => {
    view(archApi());
    await screen.findByRole("list", { name: "ADRs" });
    expect(adrNames()).toEqual(["ADR-001 Monolito modular↷ superseded", "ADR-002 Separar servicios● accepted", "ADR-003 Colas de mensajes○ proposed"]);
    expect(screen.getByText("3 de 3 ADRs")).toBeInTheDocument();

    const status = screen.getByRole("combobox", { name: "Estado" });
    expect(within(status).getAllByRole("option").map((o) => o.textContent)).toEqual(["todos", "proposed", "accepted", "superseded", "deprecated"]);
    await userEvent.selectOptions(status, "accepted");
    expect(adrNames()).toEqual(["ADR-002 Separar servicios● accepted"]);
    expect(screen.getByText("1 de 3 ADRs")).toBeInTheDocument();
    // The detail follows the filter: the first visible ADR is shown.
    expect(await screen.findByRole("article", { name: "ADR-002 Separar servicios" })).toBeInTheDocument();
    await userEvent.selectOptions(status, "deprecated");
    expect(screen.getByText("Ningún ADR coincide con el filtro.")).toBeInTheDocument();
    expect(screen.queryByRole("article")).not.toBeInTheDocument();

    await userEvent.selectOptions(status, "todos");
    const search = screen.getByRole("searchbox", { name: "Buscar por ID, título o ruta" });
    await userEvent.type(search, "adr-003");
    expect(adrNames()).toEqual(["ADR-003 Colas de mensajes○ proposed"]);
    await userEvent.clear(search);
    await userEvent.type(search, "SERVICIOS");
    expect(adrNames()).toEqual(["ADR-002 Separar servicios● accepted"]);
    await userEvent.clear(search);
    // Accent-insensitive, and the path counts too.
    await userEvent.type(search, "notas/decision");
    expect(adrNames()).toEqual(["ADR-003 Colas de mensajes○ proposed"]);
    await userEvent.keyboard("{Escape}");
    expect(adrNames()).toHaveLength(3);
  });

  it("muestra la ficha del ADR, sus avisos y la cadena de reemplazos navegable aunque el filtro la oculte", async () => {
    view(archApi());
    await userEvent.click(await pickADR(/^ADR-002/));
    const article = await screen.findByRole("article", { name: "ADR-002 Separar servicios" });
    const card = within(article).getByRole("list", { name: "Reemplaza a" });
    const meta = within(article).getByLabelText("Ficha del ADR");
    expect(within(meta).getByText("ADR-002")).toBeInTheDocument();
    expect(within(meta).getByText("● accepted")).toBeInTheDocument();
    expect(within(meta).getByText("2026-06-01")).toBeInTheDocument();
    const alerts = within(article).getByRole("list", { name: "Avisos de este ADR" });
    expect(within(alerts).getAllByRole("listitem").map((li) => li.textContent)).toEqual([
      "⚠ supersedes apunta a un ADR inexistente: ADR-099",
      "⚠ requisito inexistente: reservas#REQ-404",
    ]);
    expect(within(card).getByRole("button", { name: "ADR-001 Monolito modular · ↷ superseded" })).toBeInTheDocument();
    expect(within(card).getByText(/no se encontró ese ADR/)).toHaveTextContent("ADR-099 ⚠ no se encontró ese ADR");
    expect(await within(article).findByRole("heading", { name: "Cuerpo de docs/adr/0002-servicios.md" })).toBeInTheDocument();

    // Hide ADR-003 with the filter, then follow the chain to it.
    await userEvent.selectOptions(screen.getByRole("combobox", { name: "Estado" }), "accepted");
    const by = within(screen.getByRole("article", { name: "ADR-002 Separar servicios" })).getByRole("list", { name: "Reemplazado por" });
    await userEvent.click(within(by).getByRole("button", { name: "ADR-003 Colas de mensajes · ○ proposed" }));
    expect(await screen.findByRole("article", { name: "ADR-003 Colas de mensajes" })).toBeInTheDocument();
    expect(screen.getByRole("combobox", { name: "Estado" })).toHaveValue("todos");
    expect(within(adrList()).getByRole("button", { name: /^ADR-003/ })).toHaveAttribute("aria-current", "true");
    // And back along supersedes.
    await userEvent.click(within(screen.getByRole("list", { name: "Reemplaza a" })).getByRole("button", { name: /^ADR-002/ }));
    expect(await screen.findByRole("article", { name: "ADR-002 Separar servicios" })).toBeInTheDocument();
  });

  it("salta a Tableros desde un requisito y a Documentos desde el ADR y sus enlaces", async () => {
    const onOpenDoc = vi.fn();
    const onOpenBoard = vi.fn();
    view(archApi(), { onOpenDoc, onOpenBoard });
    await userEvent.click(await pickADR(/^ADR-002/));
    const article = await screen.findByRole("article", { name: "ADR-002 Separar servicios" });
    const reqs = within(article).getByRole("list", { name: "Requisitos vinculados" });
    expect(within(reqs).getAllByRole("listitem").map((li) => li.textContent)).toEqual([
      "reservas#REQ-001",
      "reservas#REQ-404 ⚠ no existe en el tablero",
      "REQ-9 ⚠ formato inválido",
    ]);
    await userEvent.click(within(reqs).getByRole("button", { name: "reservas#REQ-001" }));
    expect(onOpenBoard).toHaveBeenCalledWith("odd/tasks/reservas.md");
    // A requirement without a board is text, not a dead button.
    expect(within(reqs).queryByRole("button", { name: "REQ-9" })).not.toBeInTheDocument();

    await userEvent.click(within(article).getByRole("button", { name: "Abrir en Documentos" }));
    expect(onOpenDoc).toHaveBeenCalledWith("docs/adr/0002-servicios.md");
    // A link to another ADR stays in Arquitectura; any other document opens in Documentos.
    await userEvent.click(await within(article).findByRole("link", { name: "la guía" }));
    expect(onOpenDoc).toHaveBeenLastCalledWith("docs/guia.md");
    await userEvent.click(within(article).getByRole("link", { name: "el anterior" }));
    expect(await screen.findByRole("article", { name: "ADR-001 Monolito modular" })).toBeInTheDocument();
    expect(onOpenDoc).toHaveBeenCalledTimes(2);
  });

  it("sin acceso a Tableros los requisitos se leen como texto", async () => {
    render(<ArchitectureView api={archApi()} projectId="p1" onOpenDoc={vi.fn()} renderMermaid={renderMermaid} />);
    await userEvent.click(await pickADR(/^ADR-002/));
    const reqs = await screen.findByRole("list", { name: "Requisitos vinculados" });
    expect(within(reqs).queryByRole("button")).not.toBeInTheDocument();
    expect(within(reqs).getByText("reservas#REQ-001")).toBeInTheDocument();
  });

  it("dibuja los bloques Mermaid de un documento con selector de bloque, zoom y fuente copiable", async () => {
    const onOpenDoc = vi.fn();
    view(archApi(), { onOpenDoc });
    await screen.findByRole("list", { name: "ADRs" });
    await goDiagrams();
    expect(within(screen.getByRole("list", { name: "Diagramas" })).getAllByRole("button").map((b) => b.textContent)).toEqual([
      "DG-001 Contexto del sistemac4docs/product/contexto.md",
      "flujo.mmdmermaiddocs/diagrams/flujo.mmd",
      "logo.svgsvgdocs/diagrams/logo.svg",
      "roto.mmdmermaiddocs/diagrams/roto.mmd",
    ]);
    const article = screen.getByRole("article", { name: "Contexto del sistema" });
    expect(await within(article).findByText("flowchart LR")).toBeInTheDocument();
    expect(renderMermaid).toHaveBeenCalledWith(expect.any(String), "flowchart LR\n  A --> B");

    await userEvent.selectOptions(within(article).getByRole("combobox", { name: "Bloque" }), "1");
    expect(await within(article).findByText("sequenceDiagram")).toBeInTheDocument();

    const zoom = within(article).getByRole("group", { name: "Zoom" });
    const value = within(zoom).getByRole("status", { name: "Zoom actual" });
    const zoomed = within(article).getByTestId("arch-zoomed");
    expect(value).toHaveTextContent("100%");
    expect(within(zoom).getByRole("button", { name: "Restablecer zoom al 100%" })).toBeDisabled();
    await userEvent.click(within(zoom).getByRole("button", { name: "Acercar" }));
    await userEvent.click(within(zoom).getByRole("button", { name: "Acercar" }));
    expect(value).toHaveTextContent("150%");
    expect(zoomed).toHaveAttribute("data-zoom", "150%");
    expect(zoomed.style.zoom).toBe("1.5");
    await userEvent.click(within(zoom).getByRole("button", { name: "Restablecer zoom al 100%" }));
    expect(value).toHaveTextContent("100%");
    for (let i = 0; i < 5; i++) await userEvent.click(within(zoom).getByRole("button", { name: "Alejar" })).catch(() => {});
    expect(value).toHaveTextContent("50%");
    expect(within(zoom).getByRole("button", { name: "Alejar" })).toBeDisabled();

    expect(within(article).queryByLabelText("Fuente Mermaid")).not.toBeInTheDocument();
    const toggle = within(article).getByRole("button", { name: "Ver fuente" });
    expect(toggle).toHaveAttribute("aria-pressed", "false");
    await userEvent.click(toggle);
    expect(within(article).getByLabelText("Fuente Mermaid")).toHaveTextContent("sequenceDiagram A->>B: hola");
    expect(within(article).getByRole("button", { name: "Ocultar fuente" })).toHaveAttribute("aria-pressed", "true");
    const writeText = vi.fn(async () => {});
    Object.defineProperty(navigator, "clipboard", { value: { writeText }, configurable: true });
    await userEvent.click(within(article).getByRole("button", { name: "Copiar fuente Mermaid" }));
    expect(writeText).toHaveBeenCalledWith("sequenceDiagram\n  A->>B: hola");
    expect(await within(article).findByText("Copiado")).toBeInTheDocument();

    await userEvent.click(within(article).getByRole("button", { name: "Abrir en Documentos" }));
    expect(onOpenDoc).toHaveBeenCalledWith("docs/product/contexto.md");
  });

  it("lee los .mmd a pedido, muestra imágenes sólo en <img> y explica un Mermaid inválido", async () => {
    const api = archApi();
    const { container } = view(api);
    await screen.findByRole("list", { name: "ADRs" });
    await goDiagrams();
    expect(api.readDiagram).not.toHaveBeenCalled();

    await userEvent.click(screen.getByRole("button", { name: /^flujo\.mmd/ }));
    const mmd = await screen.findByRole("article", { name: "flujo.mmd" });
    expect(await within(mmd).findByText("flowchart TD")).toBeInTheDocument();
    expect(api.readDiagram).toHaveBeenCalledWith("p1", "docs/diagrams/flujo.mmd");
    expect(within(mmd).queryByRole("button", { name: "Abrir en Documentos" })).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: /^logo\.svg/ }));
    const img = await screen.findByRole("img", { name: "logo.svg" });
    expect(img.tagName).toBe("IMG");
    expect(img).toHaveAttribute("src", svgUrl);
    // An image has no Mermaid source to show or copy, and no SVG markup is injected.
    const svg = screen.getByRole("article", { name: "logo.svg" });
    expect(within(svg).queryByRole("button", { name: "Ver fuente" })).not.toBeInTheDocument();
    expect(within(svg).queryByRole("button", { name: "Copiar fuente Mermaid" })).not.toBeInTheDocument();
    expect(container.querySelector(".arch-canvas svg")).toBeNull();
    await userEvent.click(within(svg).getByRole("button", { name: "Acercar" }));
    expect(img.style.zoom).toBe("1.25");

    await userEvent.click(screen.getByRole("button", { name: /^roto\.mmd/ }));
    const broken = await screen.findByRole("article", { name: "roto.mmd" });
    const alert = await within(broken).findByRole("alert");
    expect(alert).toHaveTextContent("No se pudo dibujar el diagrama.");
    expect(alert).toHaveTextContent("Parse error on line 1");
    // The source is still there to read and fix.
    await userEvent.click(within(broken).getByRole("button", { name: "Ver fuente" }));
    expect(within(broken).getByLabelText("Fuente Mermaid")).toHaveTextContent("esto no es mermaid");
  });

  it("no muestra como imagen lo que no es una data: URL de imagen, ni un archivo que no se pudo leer", async () => {
    const a = arch();
    a.diagrams = [
      { id: "", title: "raro.svg", status: "", kind: "svg", path: "docs/diagrams/raro.svg", source: "image", blocks: [], requirements: [] },
      { id: "", title: "falta.png", status: "", kind: "png", path: "docs/diagrams/falta.png", source: "image", blocks: [], requirements: [] },
    ];
    const api = archApi(a, {
      readDiagram: vi.fn(async (_p: string, path: string) => {
        if (path.endsWith("falta.png")) throw new Error("no se pudo abrir docs/diagrams/falta.png");
        return { path, source: "image" as const, text: "", dataUrl: "javascript:alert(1)" };
      }),
    });
    view(api);
    await screen.findByRole("list", { name: "ADRs" });
    await goDiagrams();
    expect(await screen.findByText("El archivo no se pudo mostrar como imagen.")).toBeInTheDocument();
    expect(screen.queryByRole("img")).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: /^falta\.png/ }));
    expect(await screen.findByRole("alert")).toHaveTextContent("No se pudo abrir el diagrama: no se pudo abrir docs/diagrams/falta.png");
  });

  it("lista los avisos, que llevan a su ADR, y las propuestas copiables sin escribir nada", async () => {
    const onOpenDoc = vi.fn();
    view(archApi(), { onOpenDoc });
    const notices = await screen.findByRole("region", { name: "Avisos" });
    expect(within(notices).getByRole("heading", { name: "Avisos (3)" })).toBeInTheDocument();
    await userEvent.click(within(notices).getByRole("button", { name: /requisito inexistente: reservas#REQ-404/ }));
    expect(await screen.findByRole("article", { name: "ADR-002 Separar servicios" })).toBeInTheDocument();

    // The summary of omitted notices has no path, so it is text, not a button.
    expect(within(notices).queryByRole("button", { name: /se omitieron/ })).not.toBeInTheDocument();
    const pending = screen.getByRole("region", { name: "Sin clasificar" });
    expect(within(pending).getByText(/la\s+app no lo escribe/)).toBeInTheDocument();
    const writeText = vi.fn(async () => {});
    Object.defineProperty(navigator, "clipboard", { value: { writeText }, configurable: true });
    await userEvent.click(within(pending).getByRole("button", { name: "Copiar la propuesta para docs/adr/0004-sin-tipo.md" }));
    expect(writeText).toHaveBeenCalledWith("---\ntype: adr\nid: ADR-004\ntitle: Sin tipo\nstatus: proposed\n---");
    await userEvent.click(within(pending).getByRole("button", { name: "docs/adr/0004-sin-tipo.md" }));
    expect(onOpenDoc).toHaveBeenCalledWith("docs/adr/0004-sin-tipo.md");
  });

  it("explica la convención cuando el proyecto no tiene ADRs ni diagramas, y muestra el error si no se pudo leer", async () => {
    const { unmount } = view(archApi(normalizeArchitecture({ adrs: null, diagrams: null, problems: null, unclassified: null } as unknown as Architecture)));
    expect(await screen.findByRole("heading", { name: "Este proyecto todavía no tiene ADRs ni diagramas" })).toBeInTheDocument();
    expect(screen.getByText(/nunca escribe en el proyecto/)).toBeInTheDocument();
    unmount();
    view(archApi(arch(), { index: vi.fn(async () => Promise.reject(new Error("la carpeta de demo no está disponible"))) }));
    expect(await screen.findByRole("alert")).toHaveTextContent("la carpeta de demo no está disponible");
  });

  it("se recarga ante docs:changed del mismo proyecto e ignora los de otro", async () => {
    let cb: (e: DocsChanged) => void = () => {};
    const off = vi.fn();
    const first = arch();
    const second = arch();
    second.adrs = [adr({ id: "ADR-001", title: "Monolito modular (revisado)" })];
    const index = vi.fn().mockResolvedValueOnce(first).mockResolvedValue(second);
    const api = archApi(first, { index, watch: vi.fn(async () => {}), onChanged: vi.fn((f: (e: DocsChanged) => void) => ((cb = f), off)) });
    const { unmount } = view(api);
    await screen.findByRole("list", { name: "ADRs" });
    expect(api.watch).toHaveBeenCalledWith("p1");
    const reads = vi.mocked(api.readDoc).mock.calls.length;

    act(() => cb({ projectId: "otro", paths: ["docs/adr/0001-monolito.md"] }));
    expect(index).toHaveBeenCalledTimes(1);
    act(() => cb({ projectId: "p1", paths: ["docs/adr/0001-monolito.md"] }));
    expect(await screen.findByRole("button", { name: /Monolito modular \(revisado\)/ })).toBeInTheDocument();
    expect(index).toHaveBeenCalledTimes(2);
    expect(adrNames()).toHaveLength(1);
    // The open ADR is read again too.
    await waitFor(() => expect(vi.mocked(api.readDoc).mock.calls.length).toBeGreaterThan(reads));
    unmount();
    expect(off).toHaveBeenCalled();
  });

  it("avisa cuando no puede observar el proyecto", async () => {
    view(archApi(arch(), { watch: vi.fn(async () => Promise.reject(new Error("límite de observadores"))) }));
    expect(await screen.findByText(/No se actualiza sola: límite de observadores/)).toBeInTheDocument();
  });

  it("descarta la lectura pendiente de un proyecto cuando se pasa a otro", async () => {
    const slow: { resolve?: (a: Architecture) => void } = {};
    const other = normalizeArchitecture({ adrs: [adr({ id: "ADR-050", title: "Del otro proyecto", status: "accepted", path: "docs/adr/0050.md" })], diagrams: [], problems: [], unclassified: [] });
    const api = archApi(arch(), {
      index: vi.fn((projectId: string) => (projectId === "p1" ? new Promise<Architecture>((resolve) => (slow.resolve = resolve)) : Promise.resolve(other))),
    });
    const { rerender } = render(<ArchitectureView api={api} projectId="p1" onOpenDoc={vi.fn()} renderMermaid={renderMermaid} />);
    expect(screen.getByText("Leyendo la arquitectura…")).toBeInTheDocument();
    rerender(<ArchitectureView api={api} projectId="p2" onOpenDoc={vi.fn()} renderMermaid={renderMermaid} />);
    expect(await screen.findByRole("button", { name: /^ADR-050 Del otro proyecto/ })).toBeInTheDocument();
    await act(async () => slow.resolve?.(arch()));
    expect(adrNames()).toEqual(["ADR-050 Del otro proyecto● accepted"]);
    expect(screen.queryByRole("button", { name: /^ADR-001/ })).not.toBeInTheDocument();
  });
});

describe("Arquitectura en la app (v3.4 REQ-005)", () => {
  const projects = [
    { id: "p1", name: "uno", path: "/repos/uno", available: true },
    { id: "p2", name: "dos", path: "/repos/dos", available: true },
  ];
  const projectsApi = (): ProjectsApi => ({ list: vi.fn(async () => projects), add: vi.fn(), remove: vi.fn(), pickFolder: vi.fn() });
  const docsApi = (): DocsApi => ({
    list: vi.fn(async () => [{ path: "docs/adr/0002-servicios.md", dir: "docs/adr", name: "0002-servicios.md" }]),
    read: vi.fn(async (_p: string, path: string) => ({ path, meta: null, body: `# Documento ${path}\n` })),
    openExternal: vi.fn(async () => {}),
  });
  const boardsApi = (): TaskboardsApi => ({
    list: vi.fn(async () => [{ path: "odd/tasks/reservas.md", title: "Feature: Reservas", approval: "approved", tasks: [], done: 0, active: 0 }]),
    check: vi.fn(async () => ({ status: "unchecked" as const, output: "", cause: "", profile: "" })),
  });

  it("la pestaña sólo existe con su servicio y va después de Trazabilidad", async () => {
    const { unmount } = render(<App api={projectsApi()} docsApi={docsApi()} boardsApi={boardsApi()} />);
    await screen.findByRole("tab", { name: "Tableros" });
    expect(screen.queryByRole("tab", { name: "Arquitectura" })).not.toBeInTheDocument();
    unmount();
    render(<App api={projectsApi()} docsApi={docsApi()} boardsApi={boardsApi()} architectureApi={archApi()} />);
    await screen.findByRole("tab", { name: "Arquitectura" });
    expect(within(screen.getByRole("tablist", { name: "Vista del proyecto" })).getAllByRole("tab").map((t) => t.textContent)).toEqual(["Documentos", "Tableros", "Arquitectura"]);
  });

  it("desde un ADR se salta a Documentos y a Tableros, y cada proyecto ve sólo lo suyo", async () => {
    const other = normalizeArchitecture({ adrs: [adr({ id: "ADR-050", title: "Del otro proyecto", status: "accepted", path: "docs/adr/0050.md" })], diagrams: [], problems: [], unclassified: [] });
    const api = archApi(arch(), { index: vi.fn(async (projectId: string) => (projectId === "p1" ? arch() : other)) });
    const docs = docsApi();
    render(<App api={projectsApi()} docsApi={docs} boardsApi={boardsApi()} architectureApi={api} />);
    await userEvent.click(await screen.findByRole("tab", { name: "Arquitectura" }));
    await userEvent.click(await pickADR(/^ADR-002/));
    await userEvent.click(await screen.findByRole("button", { name: "Abrir en Documentos" }));
    expect(screen.getByRole("tab", { name: "Documentos" })).toHaveAttribute("aria-selected", "true");
    await waitFor(() => expect(docs.read).toHaveBeenCalledWith("p1", "docs/adr/0002-servicios.md"));

    await userEvent.click(screen.getByRole("tab", { name: "Arquitectura" }));
    await userEvent.click(await pickADR(/^ADR-002/));
    await userEvent.click(await screen.findByRole("button", { name: "reservas#REQ-001" }));
    expect(screen.getByRole("tab", { name: "Tableros" })).toHaveAttribute("aria-selected", "true");

    await userEvent.click(screen.getByRole("tab", { name: "Arquitectura" }));
    await pickADR(/^ADR-002/);
    await userEvent.click(screen.getByRole("button", { name: /dos/ }));
    expect(await screen.findByRole("button", { name: /^ADR-050 Del otro proyecto/ })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^ADR-002/ })).not.toBeInTheDocument();
    expect(api.index).toHaveBeenLastCalledWith("p2");
  });
});
