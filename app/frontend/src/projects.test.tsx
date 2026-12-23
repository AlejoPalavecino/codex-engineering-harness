import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import type { Doc, DocsApi, Project, ProjectsApi } from "./api";
import { openView, selectProject } from "./testNav";

// Three fixture projects whose documents never share a title.
const fixtures: Record<string, Record<string, string>> = {
  a: { "README.md": "# Inicio Alfa", "docs/plan-alfa.md": "# Plan Alfa" },
  b: { "README.md": "# Inicio Beta", "docs/plan-beta.md": "# Plan Beta" },
  c: { "README.md": "# Inicio Gamma", "docs/plan-gamma.md": "# Plan Gamma" },
};
const titles = ["Inicio Alfa", "Plan Alfa", "Inicio Beta", "Plan Beta", "Inicio Gamma", "Plan Gamma"];

const projects: Project[] = [
  { id: "a", name: "alfa", path: "/repos/alfa", available: true },
  { id: "b", name: "beta", path: "/repos/beta", available: true },
  { id: "c", name: "gamma", path: "/repos/gamma", available: true },
];

function projectsApi(): ProjectsApi {
  return {
    list: vi.fn(async () => [...projects]),
    add: vi.fn(),
    remove: vi.fn(),
    pickFolder: vi.fn(),
  };
}

function docsApi(delays: Record<string, Promise<void>> = {}): DocsApi {
  return {
    list: vi.fn(async (id: string) =>
      Object.keys(fixtures[id]).map((path) => ({
        path,
        dir: path.includes("/") ? path.slice(0, path.lastIndexOf("/")) : "",
        name: path.slice(path.lastIndexOf("/") + 1),
      })),
    ),
    read: vi.fn(async (id: string, path: string): Promise<Doc> => {
      await delays[`${id}:${path}`];
      return { path, meta: null, body: fixtures[id][path] };
    }),
    openExternal: vi.fn(async () => {}),
  };
}

function expectOnlyTitlesOf(id: string) {
  const own = Object.values(fixtures[id]).map((b) => b.slice(2));
  for (const t of titles) {
    if (own.includes(t)) continue;
    expect(screen.queryByText(t)).toBeNull();
  }
}

describe("App · varios proyectos (REQ-002)", () => {
  it("cada proyecto muestra solo sus documentos", async () => {
    render(<App api={projectsApi()} docsApi={docsApi()} />);
    for (const [id, name, readme] of [
      ["a", "alfa", "Inicio Alfa"],
      ["b", "beta", "Inicio Beta"],
      ["c", "gamma", "Inicio Gamma"],
    ]) {
      await selectProject(name);
      await openView("Documentos");
      expect(await screen.findByRole("heading", { name: readme })).toBeInTheDocument();
      const tree = screen.getByRole("navigation", { name: "Documentos" });
      // Folder toggles (aria-expanded) are not documents.
      const listed = within(tree)
        .getAllByRole("button")
        .filter((b) => !b.hasAttribute("aria-expanded"))
        .map((b) => b.textContent)
        .sort();
      const own = Object.keys(fixtures[id]).map((p) => p.slice(p.lastIndexOf("/") + 1)).sort();
      expect(listed).toEqual(own);
      expectOnlyTitlesOf(id);
    }
  });

  it("volver a un proyecto conserva el documento abierto", async () => {
    render(<App api={projectsApi()} docsApi={docsApi()} />);
    await openView("Documentos");
    await screen.findByRole("heading", { name: "Inicio Alfa" });
    await userEvent.click(screen.getByRole("button", { name: "plan-alfa.md" }));
    expect(await screen.findByRole("heading", { name: "Plan Alfa" })).toBeInTheDocument();

    await selectProject("beta");
    await openView("Documentos");
    expect(await screen.findByRole("heading", { name: "Inicio Beta" })).toBeInTheDocument();
    expectOnlyTitlesOf("b");

    await selectProject("alfa");
    expect(await screen.findByRole("heading", { name: "Plan Alfa" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "plan-alfa.md" })).toHaveAttribute("aria-current", "page");
    expectOnlyTitlesOf("a");
  });

  it("una lectura lenta del proyecto anterior no aparece en el nuevo", async () => {
    let release!: () => void;
    const slow = new Promise<void>((r) => (release = r));
    render(<App api={projectsApi()} docsApi={docsApi({ "a:docs/plan-alfa.md": slow })} />);
    await openView("Documentos");
    await screen.findByRole("heading", { name: "Inicio Alfa" });
    await userEvent.click(screen.getByRole("button", { name: "plan-alfa.md" }));

    await selectProject("beta");
    await openView("Documentos");
    expect(await screen.findByRole("heading", { name: "Inicio Beta" })).toBeInTheDocument();
    release();
    await new Promise((r) => setTimeout(r, 20));
    expectOnlyTitlesOf("b");
    await waitFor(() => expect(screen.getByRole("heading", { name: "Inicio Beta" })).toBeInTheDocument());
  });
});
