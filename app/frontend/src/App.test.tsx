import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import type { Project, ProjectsApi } from "./api";
import { expectProject, expectView } from "./testNav";

function fakeApi(initial: Project[] = [], overrides: Partial<ProjectsApi> = {}): ProjectsApi {
  let projects = [...initial];
  return {
    list: vi.fn(async () => [...projects]),
    add: vi.fn(async (path: string) => {
      const p = { id: "new", name: path.split("/").pop()!, path, available: true };
      projects.push(p);
      return p;
    }),
    remove: vi.fn(async (id: string) => {
      projects = projects.filter((p) => p.id !== id);
    }),
    pickFolder: vi.fn(async () => "/repos/demo"),
    ...overrides,
  };
}

const alpha: Project = { id: "a", name: "alpha", path: "/repos/alpha", available: true };
const gone: Project = { id: "g", name: "gone", path: "/repos/gone", available: false };

describe("App · proyectos", () => {
  it("muestra el estado vacío y agrega un proyecto elegido", async () => {
    const api = fakeApi();
    render(<App api={api} />);
    expect(await screen.findByText("Todavía no agregaste proyectos.")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Agregar proyecto" }));
    expect(api.add).toHaveBeenCalledWith("/repos/demo");
    await expectProject("demo");
    await expectView("Inicio");
  });

  it("no llama a add si se cancela el selector", async () => {
    const api = fakeApi([], { pickFolder: vi.fn(async () => "") });
    render(<App api={api} />);
    await userEvent.click(await screen.findByRole("button", { name: "Agregar proyecto" }));
    expect(api.add).not.toHaveBeenCalled();
  });

  it("muestra el motivo cuando la carpeta no es un repositorio Git", async () => {
    const api = fakeApi([], {
      add: vi.fn(async () => {
        throw new Error("/repos/demo: no es un repositorio Git");
      }),
    });
    render(<App api={api} />);
    await userEvent.click(await screen.findByRole("button", { name: "Agregar proyecto" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("no es un repositorio Git");
  });

  it("marca un proyecto cuya carpeta no existe como no disponible", async () => {
    render(<App api={fakeApi([gone])} />);
    await userEvent.click(await screen.findByRole("button", { name: "Proyecto: gone" }));
    expect(screen.getByText("no disponible")).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent("La carpeta ya no existe");
  });

  it("pide confirmación antes de quitar y aclara que no borra archivos", async () => {
    const api = fakeApi([alpha]);
    render(<App api={api} />);
    await userEvent.click(await screen.findByRole("button", { name: "Quitar proyecto…" }));
    expect(api.remove).not.toHaveBeenCalled();
    expect(screen.getByRole("group", { name: "Confirmar quitar proyecto" })).toHaveTextContent(
      "No se borra ni se mueve ningún archivo",
    );
    await userEvent.click(screen.getByRole("button", { name: "Cancelar" }));
    expect(api.remove).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole("button", { name: "Quitar proyecto…" }));
    await userEvent.click(screen.getByRole("button", { name: "Quitar de la lista" }));
    expect(api.remove).toHaveBeenCalledWith("a");
    expect(await screen.findByText("Todavía no agregaste proyectos.")).toBeInTheDocument();
  });

  it("se opera con teclado", async () => {
    const api = fakeApi([alpha]);
    render(<App api={api} />);
    await expectProject("alpha");
    await userEvent.tab();
    expect(screen.getByRole("button", { name: "Contraer la barra lateral" })).toHaveFocus();
    await userEvent.tab();
    await userEvent.keyboard("{Enter}");
    expect(screen.getByRole("button", { name: "Proyecto: alpha" })).toHaveAttribute("aria-expanded", "true");
    await userEvent.tab();
    expect(screen.getByRole("button", { name: "alpha" })).toHaveFocus();
    await userEvent.tab();
    expect(screen.getByRole("button", { name: "Agregar proyecto" })).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    expect(api.pickFolder).toHaveBeenCalled();
  });
});
