import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Markdown, resolveDocLink } from "./Markdown";
import { DocsView } from "./Docs";
import type { Doc, DocsApi } from "./api";

const okMermaid = vi.fn(async (_id: string, code: string) => ({
  svg: `<svg data-testid="diagram"><text>${code.length}</text></svg>`,
}));

function renderMd(body: string, extra: Partial<Parameters<typeof Markdown>[0]> = {}) {
  const onNavigate = vi.fn();
  const onOpenExternal = vi.fn();
  render(
    <Markdown
      body={body}
      docPath="docs/specs/a.md"
      onNavigate={onNavigate}
      onOpenExternal={onOpenExternal}
      renderMermaid={okMermaid}
      {...extra}
    />,
  );
  return { onNavigate, onOpenExternal };
}

describe("Markdown · REQ-003", () => {
  it("renderiza encabezados, tablas GFM, listas y código resaltado", () => {
    renderMd("# Título\n\n| a | b |\n| - | - |\n| 1 | 2 |\n\n- uno\n- dos\n\n```go\nfunc main() {}\n```\n");
    expect(screen.getByRole("heading", { level: 1, name: "Título" })).toBeInTheDocument();
    expect(screen.getByRole("table")).toBeInTheDocument();
    expect(screen.getAllByRole("listitem")).toHaveLength(2);
    const code = document.querySelector("pre code")!;
    expect(code.className).toMatch(/hljs/);
    expect(code.querySelector("span[class^='hljs-']")).not.toBeNull();
  });

  it("dibuja un bloque Mermaid válido", async () => {
    renderMd("```mermaid\nflowchart LR\n  A --> B\n```\n");
    expect(await screen.findByTestId("diagram")).toBeInTheDocument();
    expect(okMermaid).toHaveBeenCalledWith(expect.any(String), "flowchart LR\n  A --> B");
  });

  it("los enlaces relativos .md navegan dentro de la app", async () => {
    const { onNavigate, onOpenExternal } = renderMd("[otro](../vision.md#seccion) y [ext](https://example.com)");
    await userEvent.click(screen.getByRole("link", { name: "otro" }));
    expect(onNavigate).toHaveBeenCalledWith("docs/vision.md");
    await userEvent.click(screen.getByRole("link", { name: "ext" }));
    expect(onOpenExternal).toHaveBeenCalledWith("https://example.com");
  });

  it("resuelve rutas relativas sin salir del proyecto", () => {
    expect(resolveDocLink("docs/specs/a.md", "b.md")).toBe("docs/specs/b.md");
    expect(resolveDocLink("docs/specs/a.md", "../../README.md")).toBe("README.md");
    expect(resolveDocLink("docs/a.md", "../../../etc/x.md")).toBeNull();
    expect(resolveDocLink("docs/a.md", "/abs.md")).toBeNull();
    expect(resolveDocLink("docs/a.md", "imagen.png")).toBeNull();
  });
});

describe("Markdown · REQ-004", () => {
  it("un Mermaid inválido muestra su error y el resto sigue visible", async () => {
    const failing = vi.fn(async (_id: string, code: string) => {
      if (code.includes("roto")) throw new Error("Parse error on line 2: ...roto");
      return { svg: '<svg data-testid="diagram"></svg>' };
    });
    renderMd("# Antes\n\n```mermaid\nflowchart\n roto -->\n```\n\nDespués\n\n```mermaid\nflowchart LR\n A-->B\n```\n", {
      renderMermaid: failing,
    });
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("No se pudo dibujar el diagrama");
    expect(alert).toHaveTextContent("Parse error on line 2");
    expect(screen.getByRole("heading", { name: "Antes" })).toBeInTheDocument();
    expect(screen.getByText("Después")).toBeInTheDocument();
    expect(await screen.findByTestId("diagram")).toBeInTheDocument();
  });
});

describe("Markdown · HTML no confiable (negativo)", () => {
  it("no ejecuta scripts ni manejadores embebidos y bloquea javascript:", () => {
    const spy = vi.fn();
    (window as unknown as { __pwned: () => void }).__pwned = spy;
    renderMd(
      '<script>window.__pwned()</script>\n\n<img src="x" onerror="window.__pwned()">\n\n<a href="javascript:window.__pwned()">trampa</a>\n\n<details><summary>Más</summary>ok</details>\n',
    );
    expect(document.querySelector("script")).toBeNull();
    expect(document.querySelector("[onerror]")).toBeNull();
    const trap = screen.getByText("trampa");
    expect(trap.getAttribute("href") ?? "").not.toMatch(/javascript:/i);
    expect(screen.getByText("Más")).toBeInTheDocument();
    expect(spy).not.toHaveBeenCalled();
  });
});

function fakeDocsApi(docs: Record<string, Doc>): DocsApi {
  return {
    list: vi.fn(async () =>
      Object.keys(docs).map((path) => ({
        path,
        dir: path.includes("/") ? path.slice(0, path.lastIndexOf("/")) : "",
        name: path.slice(path.lastIndexOf("/") + 1),
      })),
    ),
    read: vi.fn(async (_id: string, path: string) => {
      const d = docs[path];
      if (!d) throw new Error(`no se pudo abrir ${path}`);
      return d;
    }),
    openExternal: vi.fn(async () => {}),
  };
}

describe("DocsView", () => {
  it("lista documentos agrupados por carpeta y muestra la ficha del frontmatter", async () => {
    const api = fakeDocsApi({
      "README.md": { path: "README.md", meta: null, body: "# Inicio\n\n[US](docs/product/US-012.md)" },
      "docs/product/US-012.md": {
        path: "docs/product/US-012.md",
        meta: { id: "US-012", type: "story", title: "Promover un cambio", status: "in_progress" },
        body: "# Historia",
      },
    });
    render(<DocsView api={api} projectId="p1" renderMermaid={okMermaid} />);
    const nav = await screen.findByRole("navigation", { name: "Documentos" });
    expect(within(nav).getByText("docs/product")).toBeInTheDocument();
    expect(await screen.findByRole("heading", { name: "Inicio" })).toBeInTheDocument();
    expect(screen.queryByLabelText("Ficha del documento")).toBeNull();

    await userEvent.click(screen.getByRole("link", { name: "US" }));
    const card = await screen.findByLabelText("Ficha del documento");
    expect(card).toHaveTextContent("US-012");
    expect(card).toHaveTextContent("Promover un cambio");
    expect(card).toHaveTextContent("in_progress");
    expect(api.read).toHaveBeenLastCalledWith("p1", "docs/product/US-012.md");
  });

  it("muestra el error si un documento no se puede abrir", async () => {
    const api = fakeDocsApi({ "README.md": { path: "README.md", meta: null, body: "[roto](falta.md)" } });
    render(<DocsView api={api} projectId="p1" renderMermaid={okMermaid} />);
    await userEvent.click(await screen.findByRole("link", { name: "roto" }));
    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent("no se pudo abrir falta.md"));
  });

  it("sin documentos lo dice", async () => {
    render(<DocsView api={fakeDocsApi({})} projectId="p1" renderMermaid={okMermaid} />);
    expect(await screen.findByText("Este proyecto no tiene documentos markdown.")).toBeInTheDocument();
  });
});

describe("Markdown · entradas hostiles (negativo)", () => {
  it("un enlace con percent-encoding inválido no rompe el render", () => {
    expect(resolveDocLink("README.md", "%E0%A4.md")).toBeNull();
    renderMd('[malo](%E0%A4.md) y <a href="%E0%A4%A.md">crudo</a>\n\nsigue');
    expect(screen.getByText("sigue")).toBeInTheDocument();
  });

  it("el clic medio sobre un enlace no navega fuera de la app", () => {
    renderMd("[ext](https://example.com)");
    const link = screen.getByRole("link", { name: "ext" });
    const ev = new MouseEvent("auxclick", { bubbles: true, cancelable: true, button: 1 });
    link.dispatchEvent(ev);
    expect(ev.defaultPrevented).toBe(true);
  });
});

describe("DocsView · error de render", () => {
  it("muestra el error en lugar de dejar la vista en blanco", async () => {
    const consoleError = vi.spyOn(console, "error").mockImplementation(() => {});
    const exploding: MermaidRendererThatThrows = () => {
      throw new Error("explosión sincrónica");
    };
    const api = fakeDocsApi({ "README.md": { path: "README.md", meta: null, body: "```mermaid\nx\n```" } });
    render(<DocsView api={api} projectId="p1" renderMermaid={exploding as never} />);
    expect(await screen.findByRole("alert")).toHaveTextContent("No se pudo mostrar este documento");
    expect(screen.getByRole("navigation", { name: "Documentos" })).toBeInTheDocument();
    consoleError.mockRestore();
  });
});

type MermaidRendererThatThrows = (id: string, code: string) => never;

describe("Markdown · imágenes locales (REQ-001)", () => {
  it("pide la imagen relativa al documento y la muestra con su texto alternativo", async () => {
    const loadImage = vi.fn(async () => "data:image/png;base64,AAAA");
    renderMd('![Logo de Chuli](../../assets/logo.png)\n\n<img src="assets/x.svg" alt="Crudo" width="320">', { loadImage });
    const img = await screen.findByRole("img", { name: "Logo de Chuli" });
    expect(img).toHaveAttribute("src", "data:image/png;base64,AAAA");
    expect(loadImage).toHaveBeenCalledWith("../../assets/logo.png");
    const raw = await screen.findByRole("img", { name: "Crudo" });
    expect(raw).toHaveStyle({ width: "320px" });
  });

  it("si la imagen no se puede leer muestra una tarjeta con el texto alternativo y el motivo", async () => {
    const loadImage = vi.fn(async (src: string) => {
      throw new Error(src.includes("fuera") ? "la ruta sale de la carpeta del proyecto" : "no se pudo abrir falta.png: no existe");
    });
    renderMd("![Secreto](../../../fuera.png)\n\n![Falta](falta.png)", { loadImage });
    expect(await screen.findByRole("img", { name: "Imagen no disponible: Secreto" })).toHaveTextContent("está fuera del proyecto");
    expect(await screen.findByRole("img", { name: "Imagen no disponible: Falta" })).toHaveTextContent("no se encontró el archivo");
    expect(document.querySelector("img")).toBeNull();
  });

  it("no descarga imágenes remotas", async () => {
    const loadImage = vi.fn(async () => "data:image/png;base64,AAAA");
    renderMd("![Badge](https://example.com/b.svg)", { loadImage });
    expect(await screen.findByRole("img", { name: "Imagen no disponible: Badge" })).toHaveTextContent("imagen remota");
    expect(loadImage).not.toHaveBeenCalled();
    expect(document.querySelector("img")).toBeNull();
  });
});

describe("Markdown · código y avisos (REQ-005)", () => {
  it("muestra el lenguaje y copia el código anunciándolo", async () => {
    const user = userEvent.setup();
    const writeText = vi.spyOn(navigator.clipboard, "writeText").mockResolvedValue();
    renderMd("```go\nfunc main() {}\n```\n");
    expect(screen.getByText("go", { selector: ".code-lang" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Copiar código go" }));
    expect(writeText).toHaveBeenCalledWith("func main() {}");
    expect(await screen.findByRole("status")).toHaveTextContent("Copiado");
  });

  it("anuncia si no pudo copiar", async () => {
    const user = userEvent.setup();
    vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new Error("denegado"));
    renderMd("```\nhola\n```\n");
    await user.click(screen.getByRole("button", { name: "Copiar código" }));
    expect(await screen.findByRole("status")).toHaveTextContent("No se pudo copiar");
  });

  it("convierte los avisos de GitHub en recuadros con título", () => {
    renderMd("> [!WARNING]\n> Esto borra datos.\n\n> [!NOTE]\n> Dato útil.\n\n> Cita común.\n");
    const warning = screen.getByText("Advertencia").closest("blockquote");
    expect(warning).toHaveClass("callout", "callout-warning");
    expect(warning).toHaveTextContent("Esto borra datos.");
    expect(warning).not.toHaveTextContent("[!WARNING]");
    expect(screen.getByText("Nota").closest("blockquote")).toHaveClass("callout-note");
    expect(screen.getByText("Cita común.").closest("blockquote")).not.toHaveClass("callout");
  });

  it("ignora marcadores desconocidos, incluso nombres heredados de Object", () => {
    renderMd("> [!constructor]\n> texto\n\n> [!FOO]\n> otro\n");
    for (const q of document.querySelectorAll("blockquote")) expect(q).not.toHaveClass("callout");
    expect(document.querySelector(".callout-title")).toBeNull();
  });
});
