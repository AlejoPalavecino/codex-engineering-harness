import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import type { ProfileApi } from "./api";
import { notice, profileApi } from "./profileFixtures";

const old = notice({ app: "3.0.0", appOutdated: true, profiles: [{ id: "codex", name: "OpenAI Codex", installed: "3.0.0" }] });
const project = { id: "p1", name: "tienda", path: "C:/tienda", available: true };

function open(over: Partial<ProfileApi>) {
  const api = profileApi(over);
  const projects = { list: async () => [project], add: vi.fn(), remove: vi.fn(), pickFolder: vi.fn() };
  render(<App api={projects} profileApi={api} />);
  return api;
}
const profileButton = () => screen.findByRole("button", { name: /Perfil de Chuli/ });
async function panel() {
  await userEvent.click(await profileButton());
  return (await screen.findByRole("heading", { name: /Versiones|versión nueva/ })).closest("section")!;
}

describe("Aviso de versión nueva", () => {
  beforeEach(() => window.localStorage.clear());

  it("avisa en la barra y dice qué quedó atrás", async () => {
    const api = open({ updates: vi.fn(async () => old) });
    await waitFor(async () => expect(await profileButton()).toHaveAccessibleName(/Hay una versión nueva/));
    const p = await panel();
    expect(within(p).getByRole("heading")).toHaveTextContent("Hay una versión nueva: 3.1.0");
    expect(within(p).getByText(/Chuli App 3\.0\.0/)).toBeInTheDocument();
    expect(within(p).getByText(/OpenAI Codex 3\.0\.0/)).toBeInTheDocument();
    await userEvent.click(within(p).getByRole("button", { name: "Abrir en GitHub" }));
    expect(api.openExternal).toHaveBeenCalledWith(old.url);
    expect(api.prepare).not.toHaveBeenCalled();
    expect(api.updates).toHaveBeenCalledTimes(1);
    expect(api.updates).toHaveBeenCalledWith(false);
  });

  it("posponer apaga la señal sólo para esa versión", async () => {
    open({ updates: vi.fn(async () => old) });
    const p = await panel();
    await userEvent.click(await within(p).findByRole("button", { name: "Avisarme en la próxima" }));
    expect(await profileButton()).not.toHaveAccessibleName(/versión nueva/);
    expect(within(p).getByRole("heading")).toHaveTextContent("3.1.0");
    expect(window.localStorage.getItem("chuli.updates.seen")).toBe("v3.1.0");
  });

  it("una versión posterior vuelve a avisar", async () => {
    window.localStorage.setItem("chuli.updates.seen", "v3.0.5");
    open({ updates: vi.fn(async () => old) });
    await waitFor(async () => expect(await profileButton()).toHaveAccessibleName(/versión nueva/));
  });

  it("no molesta si está al día o si falla la consulta automática", async () => {
    open({ updates: vi.fn(async () => Promise.reject(new Error("sin red"))) });
    const p = await panel();
    expect(within(p).queryByRole("alert")).toBeNull();
    expect(within(p).getByText(/Todavía no se consultó/)).toBeInTheDocument();
    await userEvent.click(within(p).getByRole("button", { name: "Buscar ahora" }));
    expect(await within(p).findByRole("alert")).toHaveTextContent("sin red");
  });

  it("apagada, no consulta al abrir", async () => {
    window.localStorage.setItem("chuli.updates.auto", "false");
    const api = open({});
    const p = await panel();
    expect(api.updates).not.toHaveBeenCalled();
    await userEvent.click(within(p).getByRole("button", { name: "Buscar ahora" }));
    expect(api.updates).toHaveBeenCalledWith(true);
    expect(await within(p).findByText("Lo instalado está al día.")).toBeInTheDocument();
  });

  it("una compilación local no dice que la app está al día", async () => {
    open({ updates: vi.fn(async () => notice({ app: "" })) });
    expect(await within(await panel()).findByText(/no tiene versión para comparar/)).toBeInTheDocument();
  });

  it("después de actualizar un perfil vuelve a comparar", async () => {
    const api = open({ updates: vi.fn(async () => old) });
    await panel();
    await userEvent.click(await screen.findByRole("tab", { name: "OpenAI Codex" }));
    await userEvent.click(await screen.findByRole("button", { name: "Actualizar" }));
    await userEvent.click(await screen.findByRole("button", { name: "Confirmar y aplicar" }));
    await waitFor(() => expect(api.updates).toHaveBeenCalledTimes(2));
  });
});
