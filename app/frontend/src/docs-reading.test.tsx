import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { DocsView } from "./Docs";
import type { Doc, DocsApi } from "./api";

const noMermaid = vi.fn(async () => ({ svg: "<svg></svg>" }));

function api(docs: Record<string, Doc>): DocsApi {
  return {
    list: vi.fn(async () =>
      Object.keys(docs).map((path) => ({
        path,
        dir: path.includes("/") ? path.slice(0, path.lastIndexOf("/")) : "",
        name: path.slice(path.lastIndexOf("/") + 1),
      })),
    ),
    read: vi.fn(async (_id: string, path: string) => docs[path]),
    openExternal: vi.fn(async () => {}),
  };
}

const doc = (path: string, body: string, meta: Doc["meta"] = null): Doc => ({ path, meta, body });

const fixture = {
  "README.md": doc("README.md", "# Inicio\n\n## Instalación\n\nTexto.\n\n### Windows\n\nMás.\n\n## Uso\n\nFin."),
  "docs/specs/app.md": doc("docs/specs/app.md", "# Spec\n\ncuerpo", {
    id: "US-001",
    type: "story",
    title: "Leer documentos sin perderse",
    status: "approved",
  }),
  "docs/specs/otra.md": doc("docs/specs/otra.md", "# Otra"),
  "docs/guía-rápida.md": doc("docs/guía-rápida.md", "# Guía"),
};

describe("DocsView · árbol y filtro (REQ-004)", () => {
  it("pliega una carpeta, lo anuncia y la vuelve a abrir", async () => {
    const user = userEvent.setup();
    render(<DocsView api={api(fixture)} projectId="p" renderMermaid={noMermaid} />);
    const tree = await screen.findByRole("navigation", { name: "Documentos" });
    const folder = await within(tree).findByRole("button", { name: /docs\/specs/ });
    expect(folder).toHaveAttribute("aria-expanded", "true");
    expect(within(tree).getByRole("button", { name: "app.md" })).toBeVisible();

    await user.click(folder);
    expect(folder).toHaveAttribute("aria-expanded", "false");
    expect(within(tree).queryByRole("button", { name: "app.md" })).toBeNull();

    await user.keyboard("{Enter}");
    expect(folder).toHaveAttribute("aria-expanded", "true");
    expect(within(tree).getByRole("button", { name: "app.md" })).toBeVisible();
  });

  it("filtra por nombre o ruta, sin distinguir acentos, y avisa si no hay coincidencias", async () => {
    const user = userEvent.setup();
    render(<DocsView api={api(fixture)} projectId="p" renderMermaid={noMermaid} />);
    const tree = await screen.findByRole("navigation", { name: "Documentos" });
    const input = within(tree).getByRole("searchbox", { name: "Filtrar documentos" });

    await user.type(input, "guia-rap");
    expect(within(tree).getByRole("button", { name: "guía-rápida.md" })).toBeVisible();
    expect(within(tree).queryByRole("button", { name: "README.md" })).toBeNull();

    await user.clear(input);
    await user.type(input, "specs/");
    expect(within(tree).getByRole("button", { name: "app.md" })).toBeVisible();
    expect(within(tree).getByRole("button", { name: "otra.md" })).toBeVisible();
    expect(within(tree).queryByRole("button", { name: "guía-rápida.md" })).toBeNull();

    await user.clear(input);
    await user.type(input, "zzz");
    expect(within(tree).getByRole("status")).toHaveTextContent("Ningún documento coincide con «zzz».");

    await user.keyboard("{Escape}");
    expect(input).toHaveValue("");
    expect(within(tree).getByRole("button", { name: "README.md" })).toBeVisible();
  });

  it("marca el documento abierto con aria-current", async () => {
    const user = userEvent.setup();
    render(<DocsView api={api(fixture)} projectId="p" renderMermaid={noMermaid} />);
    const tree = await screen.findByRole("navigation", { name: "Documentos" });
    expect(await within(tree).findByRole("button", { name: "README.md" })).toHaveAttribute("aria-current", "page");
    await user.click(within(tree).getByRole("button", { name: "otra.md" }));
    expect(within(tree).getByRole("button", { name: "otra.md" })).toHaveAttribute("aria-current", "page");
    expect(within(tree).getByRole("button", { name: "README.md" })).not.toHaveAttribute("aria-current");
  });
});

describe("DocsView · lectura (REQ-003)", () => {
  it("muestra la ruta navegable y el título del frontmatter", async () => {
    const user = userEvent.setup();
    render(<DocsView api={api(fixture)} projectId="p" renderMermaid={noMermaid} initialPath="docs/specs/app.md" />);
    const crumbs = await screen.findByRole("navigation", { name: "Ubicación del documento" });
    expect(within(crumbs).getByText("app.md")).toHaveAttribute("aria-current", "page");
    expect(screen.getByLabelText("Ficha del documento")).toHaveTextContent("Leer documentos sin perderse");

    await user.click(within(crumbs).getByRole("button", { name: "specs" }));
    const tree = screen.getByRole("navigation", { name: "Documentos" });
    expect(within(tree).getByRole("searchbox")).toHaveValue("docs/specs/");
    expect(within(tree).queryByRole("button", { name: "README.md" })).toBeNull();
  });

  it("el índice lista ## y ###, salta a la sección y la marca", async () => {
    const user = userEvent.setup();
    const scrollIntoView = vi.fn();
    Element.prototype.scrollIntoView = scrollIntoView;
    render(<DocsView api={api(fixture)} projectId="p" renderMermaid={noMermaid} />);
    const outline = await screen.findByRole("navigation", { name: "En este documento" });
    const items = within(outline).getAllByRole("button").map((b) => b.textContent);
    expect(items).toEqual(["Instalación", "Windows", "Uso"]);
    expect(within(outline).getByRole("button", { name: "Instalación" })).toHaveAttribute("aria-current", "location");

    await user.click(within(outline).getByRole("button", { name: "Uso" }));
    expect(within(outline).getByRole("button", { name: "Uso" })).toHaveAttribute("aria-current", "location");
    expect(within(outline).getByRole("button", { name: "Instalación" })).not.toHaveAttribute("aria-current");
    const heading = screen.getByRole("heading", { name: "Uso" });
    expect(scrollIntoView).toHaveBeenCalled();
    expect(heading).toHaveFocus();
  });

  it("al final de un documento corto conserva marcada la sección elegida mientras siga visible", async () => {
    const user = userEvent.setup();
    Element.prototype.scrollIntoView = vi.fn();
    render(<DocsView api={api(fixture)} projectId="p" renderMermaid={noMermaid} />);
    const outline = await screen.findByRole("navigation", { name: "En este documento" });
    const scroller = document.querySelector(".doc-view") as HTMLElement;
    const at = (el: Element, top: number) =>
      vi.spyOn(el, "getBoundingClientRect").mockReturnValue({ top, bottom: top + 20, left: 0, right: 0, width: 0, height: 20, x: 0, y: top, toJSON: () => ({}) });
    at(scroller, 0).mockReturnValue({ top: 0, bottom: 600, left: 0, right: 0, width: 0, height: 600, x: 0, y: 0, toJSON: () => ({}) });
    // The document cannot scroll further: «Uso» stays low in the pane, «Windows» passed the top.
    at(screen.getByRole("heading", { name: "Instalación" }), -400);
    at(screen.getByRole("heading", { name: "Windows" }), 40);
    const uso = screen.getByRole("heading", { name: "Uso" });
    const usoAt = at(uso, 300);

    await user.click(within(outline).getByRole("button", { name: "Uso" }));
    fireEvent.scroll(scroller);
    expect(within(outline).getByRole("button", { name: "Uso" })).toHaveAttribute("aria-current", "location");

    // Once the chosen section leaves the pane, the position decides again.
    usoAt.mockReturnValue({ top: 900, bottom: 920, left: 0, right: 0, width: 0, height: 20, x: 0, y: 900, toJSON: () => ({}) });
    fireEvent.scroll(scroller);
    expect(within(outline).getByRole("button", { name: "Windows" })).toHaveAttribute("aria-current", "location");
  });

  it("sin al menos dos secciones no muestra índice", async () => {
    render(<DocsView api={api({ "README.md": doc("README.md", "# Solo\n\n## Una") })} projectId="p" renderMermaid={noMermaid} />);
    await screen.findByRole("heading", { name: "Una" });
    expect(screen.queryByRole("navigation", { name: "En este documento" })).toBeNull();
  });
});

describe("DocsView · imágenes (REQ-001)", () => {
  it("lee una sola vez la imagen repetida y la pide relativa al documento abierto", async () => {
    const a = api({ "docs/a.md": doc("docs/a.md", "![uno](../img/x.png)\n\n![dos](../img/x.png)\n\n![tres](../img/x.png)") });
    a.readImage = vi.fn(async () => "data:image/png;base64,AAAA");
    render(<DocsView api={a} projectId="p" renderMermaid={noMermaid} />);
    expect(await screen.findAllByRole("img")).toHaveLength(3);
    expect(a.readImage).toHaveBeenCalledTimes(1);
    expect(a.readImage).toHaveBeenCalledWith("p", "docs/a.md", "../img/x.png");
  });
});

describe("DocsView · imágenes al cambiar el documento (REQ-001)", () => {
  it("vuelve a leer las imágenes cuando el documento cambia en disco", async () => {
    let notify: ((e: { projectId: string; paths: string[] }) => void) | undefined;
    const a = api({ "docs/a.md": doc("docs/a.md", "![uno](../img/x.png)") });
    a.readImage = vi.fn(async () => "data:image/png;base64,AAAA");
    // Like the backend, every read returns a new document object.
    const read = a.read;
    a.read = vi.fn(async (id: string, path: string) => ({ ...(await read(id, path)) }));
    a.onChanged = (cb) => {
      notify = cb;
      return () => {};
    };
    render(<DocsView api={a} projectId="p" renderMermaid={noMermaid} />);
    await screen.findByRole("img", { name: "uno" });
    expect(a.readImage).toHaveBeenCalledTimes(1);
    notify?.({ projectId: "p", paths: ["docs/a.md"] });
    await vi.waitFor(() => expect(a.readImage).toHaveBeenCalledTimes(2));
  });
});
