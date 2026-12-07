import { render, screen } from "@testing-library/react";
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
