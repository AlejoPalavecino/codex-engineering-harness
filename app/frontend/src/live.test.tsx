import { act, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DocsView } from "./Docs";
import type { Doc, DocsApi, DocsChanged } from "./api";

const noMermaid = vi.fn(async () => ({ svg: "<svg></svg>" }));

/** A docs API backed by a mutable in-memory folder, with a change channel. */
function liveApi(initial: Record<string, string>) {
  const files = { ...initial };
  const listeners: ((e: DocsChanged) => void)[] = [];
  const api: DocsApi = {
    list: vi.fn(async () =>
      Object.keys(files).map((path) => ({
        path,
        dir: path.includes("/") ? path.slice(0, path.lastIndexOf("/")) : "",
        name: path.slice(path.lastIndexOf("/") + 1),
      })),
    ),
    read: vi.fn(async (_id: string, path: string): Promise<Doc> => {
      if (!(path in files)) throw new Error(`no se pudo abrir ${path}: el archivo no existe`);
      return { path, meta: null, body: files[path] };
    }),
    openExternal: vi.fn(async () => {}),
    watch: vi.fn(async () => {}),
    onChanged: (cb) => {
      listeners.push(cb);
      return () => listeners.splice(listeners.indexOf(cb), 1);
    },
  };
  const emit = async (projectId: string, paths: string[]) => {
    await act(async () => {
      for (const l of [...listeners]) l({ projectId, paths });
    });
  };
  return { api, files, emit };
}

afterEach(() => vi.restoreAllMocks());

describe("DocsView · cambios en disco (REQ-005)", () => {
  it("observa el proyecto al abrirse", async () => {
    const { api } = liveApi({ "README.md": "# Inicio" });
    render(<DocsView api={api} projectId="p1" renderMermaid={noMermaid} />);
    await screen.findByRole("heading", { name: "Inicio" });
    expect(api.watch).toHaveBeenCalledWith("p1");
  });

  it("actualiza el documento abierto sin reabrirlo", async () => {
    const { api, files, emit } = liveApi({ "README.md": "# Inicio", "docs/a.md": "# A uno" });
    render(<DocsView api={api} projectId="p1" renderMermaid={noMermaid} initialPath="docs/a.md" />);
    await screen.findByRole("heading", { name: "A uno" });

    files["docs/a.md"] = "# A dos";
    await emit("p1", ["docs/a.md"]);
    expect(await screen.findByRole("heading", { name: "A dos" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "a.md" })).toHaveAttribute("aria-current", "page");
  });

  it("agrega y quita documentos de la lista", async () => {
    const { api, files, emit } = liveApi({ "README.md": "# Inicio", "docs/viejo.md": "# Viejo" });
    render(<DocsView api={api} projectId="p1" renderMermaid={noMermaid} />);
    await screen.findByRole("heading", { name: "Inicio" });

    files["docs/nuevo.md"] = "# Nuevo";
    delete files["docs/viejo.md"];
    await emit("p1", ["docs/nuevo.md", "docs/viejo.md"]);
    const tree = screen.getByRole("navigation", { name: "Documentos" });
    expect(await within(tree).findByRole("button", { name: "nuevo.md" })).toBeInTheDocument();
    expect(within(tree).queryByRole("button", { name: "viejo.md" })).toBeNull();
    expect(screen.getByRole("heading", { name: "Inicio" })).toBeInTheDocument();
  });

  it("si se borra el documento abierto lo indica y permite volver", async () => {
    const { api, files, emit } = liveApi({ "README.md": "# Inicio", "docs/a.md": "# A uno" });
    render(<DocsView api={api} projectId="p1" renderMermaid={noMermaid} initialPath="docs/a.md" />);
    await screen.findByRole("heading", { name: "A uno" });

    delete files["docs/a.md"];
    await emit("p1", ["docs/a.md"]);
    const status = await screen.findByRole("status");
    expect(status).toHaveTextContent("docs/a.md se borró o se movió");
    expect(screen.queryByRole("heading", { name: "A uno" })).toBeNull();

    await userEvent.click(within(status).getByRole("button", { name: "Volver a la lista" }));
    expect(await screen.findByRole("heading", { name: "Inicio" })).toBeInTheDocument();
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("ignora los cambios de otro proyecto", async () => {
    const { api, emit } = liveApi({ "README.md": "# Inicio" });
    render(<DocsView api={api} projectId="p1" renderMermaid={noMermaid} />);
    await screen.findByRole("heading", { name: "Inicio" });
    const lists = vi.mocked(api.list).mock.calls.length;
    const reads = vi.mocked(api.read).mock.calls.length;
    await emit("p2", ["README.md"]);
    expect(api.list).toHaveBeenCalledTimes(lists);
    expect(api.read).toHaveBeenCalledTimes(reads);
  });

  it("conserva la posición si el encabezado visible sigue existiendo", async () => {
    const { api, files, emit } = liveApi({ "README.md": "# Inicio\n\ntexto\n\n## Diseño\n\nmás" });
    // jsdom has no layout: place headings by text. "Diseño" is the visible one,
    // and the paragraph inserted above it pushes it 120px down once rendered.
    const shift = () => (document.body.textContent?.includes("nuevo párrafo largo") ? 120 : 0);
    vi.spyOn(Element.prototype, "getBoundingClientRect").mockImplementation(function (this: Element) {
      const top = this.textContent === "Inicio" ? -400 : this.textContent === "Diseño" ? 40 + shift() : 900;
      return { top, bottom: top + 20, left: 0, right: 0, width: 0, height: 20, x: 0, y: top, toJSON() {} } as DOMRect;
    });
    // The document pane scrolls, not the window.
    const scrollBy = vi.fn();
    Element.prototype.scrollBy = scrollBy as unknown as typeof Element.prototype.scrollBy;
    render(<DocsView api={api} projectId="p1" renderMermaid={noMermaid} />);
    await screen.findByRole("heading", { name: "Diseño" });

    files["README.md"] = "# Inicio\n\ntexto\n\nnuevo párrafo largo\n\n## Diseño\n\nmás";
    await emit("p1", ["README.md"]);
    await screen.findByText("nuevo párrafo largo");
    await waitFor(() => expect(scrollBy).toHaveBeenCalledWith(0, 120));
  });

  it("si no puede observar avisa y el resto funciona", async () => {
    const { api } = liveApi({ "README.md": "# Inicio" });
    api.watch = vi.fn(async () => {
      throw new Error("el proyecto tiene demasiadas carpetas para observar cambios");
    });
    render(<DocsView api={api} projectId="p1" renderMermaid={noMermaid} />);
    expect(await screen.findByRole("heading", { name: "Inicio" })).toBeInTheDocument();
    expect(await screen.findByText(/No se actualiza solo: el proyecto tiene demasiadas carpetas/)).toBeInTheDocument();
  });
});
