import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { GitHubView } from "./GitHub";
import type { DocsApi, GitHubApi, GitHubData, ProjectsApi } from "./api";

const data: GitHubData = {
  repo: "acme/demo",
  pullRequests: [
    { number: 12, title: "Arreglar reservas", author: "ana", labels: ["type:bug"], updatedAt: "2026-12-01T10:00:00Z", url: "https://github.com/acme/demo/pull/12" },
  ],
  issues: [
    { number: 3, title: "Pagos", author: "beto", labels: [], updatedAt: "2026-11-30T09:00:00Z", url: "https://github.com/acme/demo/issues/3" },
    { number: 5, title: "Turnos dobles", author: "caro", labels: ["status:approved", "type:bug"], updatedAt: "2026-11-29T09:00:00Z", url: "https://github.com/acme/demo/issues/5" },
  ],
  problem: null,
};

function ghApi(result: GitHubData | (() => Promise<GitHubData>)) {
  const api: GitHubApi = {
    open: vi.fn(typeof result === "function" ? result : async () => result),
    openExternal: vi.fn(async () => {}),
  };
  return api;
}

describe("GitHubView (REQ-007 / REQ-008)", () => {
  it("lista PRs e issues con número, título, autor, etiquetas y fecha", async () => {
    const api = ghApi(data);
    render(<GitHubView api={api} projectId="p1" />);
    const prs = await screen.findByRole("region", { name: "Pull requests abiertos (1)" });
    const pr = within(prs).getByRole("listitem");
    expect(within(pr).getByText("#12")).toBeInTheDocument();
    expect(within(pr).getByText("Arreglar reservas")).toBeInTheDocument();
    expect(within(pr).getByText("ana")).toBeInTheDocument();
    expect(within(pr).getByText("type:bug")).toBeInTheDocument();
    expect(within(pr).getByText("2026-12-01")).toBeInTheDocument();

    const issues = screen.getByRole("region", { name: "Issues abiertos (2)" });
    expect(within(issues).getAllByRole("listitem")).toHaveLength(2);
    expect(screen.getByText("acme/demo")).toBeInTheDocument();
    expect(api.open).toHaveBeenCalledWith("p1");
  });

  it("un clic abre el elemento en el navegador", async () => {
    const api = ghApi(data);
    render(<GitHubView api={api} projectId="p1" />);
    await userEvent.click(await screen.findByRole("button", { name: /#5 Turnos dobles/ }));
    expect(api.openExternal).toHaveBeenCalledWith("https://github.com/acme/demo/issues/5");
  });

  it("explica la causa y cómo resolverla cuando no puede listar", async () => {
    const api = ghApi({
      repo: "acme/demo",
      pullRequests: [],
      issues: [],
      problem: { kind: "auth", message: "GitHub CLI no tiene una sesión iniciada.", hint: "Ejecutá gh auth login en una terminal y volvé a intentar.", detail: "To get started…" },
    });
    render(<GitHubView api={api} projectId="p1" />);
    const box = await screen.findByRole("status");
    expect(box).toHaveTextContent("GitHub CLI no tiene una sesión iniciada.");
    expect(box).toHaveTextContent("gh auth login");
    expect(screen.queryByRole("region", { name: /Pull requests/ })).toBeNull();
  });

  it("sin elementos abiertos lo dice", async () => {
    render(<GitHubView api={ghApi({ ...data, pullRequests: [], issues: [] })} projectId="p1" />);
    expect(await screen.findByText("No hay pull requests abiertos.")).toBeInTheDocument();
    expect(screen.getByText("No hay issues abiertos.")).toBeInTheDocument();
  });

  it("muestra que consulta y permite actualizar", async () => {
    let resolve: (d: GitHubData) => void = () => {};
    const api = ghApi(() => new Promise<GitHubData>((r) => (resolve = r)));
    render(<GitHubView api={api} projectId="p1" />);
    expect(screen.getByText("Consultando GitHub…")).toBeInTheDocument();
    resolve(data);
    expect(await screen.findByRole("region", { name: "Pull requests abiertos (1)" })).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Actualizar" }));
    expect(api.open).toHaveBeenCalledTimes(2);
  });

  it("si la llamada falla muestra el error", async () => {
    const api = ghApi(async () => {
      throw new Error("la carpeta de alfa no está disponible");
    });
    render(<GitHubView api={api} projectId="p1" />);
    expect(await screen.findByRole("alert")).toHaveTextContent("la carpeta de alfa no está disponible");
  });
});

describe("App · pestaña GitHub", () => {
  it("las otras vistas siguen respondiendo mientras gh tarda", async () => {
    const projects: ProjectsApi = {
      list: vi.fn(async () => [{ id: "p1", name: "alfa", path: "C:/alfa", available: true }]),
      add: vi.fn(),
      remove: vi.fn(),
      pickFolder: vi.fn(),
    };
    const docs: DocsApi = {
      list: vi.fn(async () => [{ path: "README.md", dir: "", name: "README.md" }]),
      read: vi.fn(async () => ({ path: "README.md", meta: null, body: "# Inicio" })),
      openExternal: vi.fn(),
    };
    const gh = ghApi(() => new Promise<GitHubData>(() => {})); // never answers
    render(<App api={projects} docsApi={docs} githubApi={gh} />);
    await screen.findByRole("heading", { name: "Inicio" });

    await userEvent.click(screen.getByRole("tab", { name: "GitHub" }));
    expect(screen.getByText("Consultando GitHub…")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("tab", { name: "Documentos" }));
    expect(await screen.findByRole("heading", { name: "Inicio" })).toBeInTheDocument();
  });
});
