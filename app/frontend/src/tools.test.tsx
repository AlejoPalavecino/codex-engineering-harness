import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { ProfileApi } from "./api";
import { ProfileView } from "./Profile";
import { profileApi, tools } from "./profileFixtures";

async function open(over: Partial<ProfileApi> = {}) {
  const api = profileApi(over);
  render(<ProfileView api={api} />);
  const summary = await screen.findByText("Conexiones y skills");
  expect(api.tools).not.toHaveBeenCalled();
  const panel = summary.closest("details")!;
  panel.open = true;
  panel.dispatchEvent(new Event("toggle"));
  return { api, panel };
}

describe("Conexiones y skills", () => {
  it("conecta sólo después de ver el plan y confirmarlo", async () => {
    const { api, panel } = await open();
    await userEvent.click(await within(panel).findByRole("button", { name: "Conectar Context7" }));
    expect(await within(panel).findByText("MCP: plan")).toBeInTheDocument();
    expect(within(panel).getByRole("region", { name: "configure context7" })).toHaveFocus();
    expect(api.applyTool).not.toHaveBeenCalled();
    await userEvent.click(within(panel).getByRole("button", { name: "Confirmar" }));
    expect(api.applyTool).toHaveBeenCalledWith("h1");
    expect(await screen.findByText("Conexión configurada.")).toBeInTheDocument();
    await waitFor(() => expect(api.tools).toHaveBeenCalledTimes(2));
  });

  it("quita sólo lo que agregó Chuli", async () => {
    const { api, panel } = await open();
    await userEvent.click(await within(panel).findByRole("button", { name: "Desconectar Exa" }));
    expect(api.prepareConnection).toHaveBeenCalledWith("codex", "exa", "undo");
    expect(within(panel).queryByRole("button", { name: /onectar Engram/ })).toBeNull();
    expect(within(panel).getByText("npx")).toBeInTheDocument();
    await userEvent.click(within(panel).getByRole("button", { name: "Cancelar" }));
    expect(api.applyTool).not.toHaveBeenCalled();
    expect(api.discard).toHaveBeenCalledWith("h1");
    expect(within(panel).getByRole("button", { name: "Desconectar Exa" })).toBeEnabled();
    expect(within(panel).getByRole("button", { name: "Desconectar Exa" })).toHaveFocus();
  });

  it("agregar una skill pide confirmación, y cancelar el selector no hace nada", async () => {
    const pickSkill = vi.fn().mockResolvedValueOnce({ token: "", client: "", title: "", preview: "" }).mockResolvedValueOnce({ token: "h2", client: "codex", title: "Agregar la skill notas", preview: "Skill: notas" });
    const { api, panel } = await open({ pickSkill, applyTool: vi.fn(async () => Promise.reject(new Error("la carpeta cambió"))) });
    const add = await within(panel).findByRole("button", { name: "Agregar una skill…" });
    await userEvent.click(add);
    expect(within(panel).queryByRole("button", { name: "Confirmar" })).toBeNull();
    await userEvent.click(add);
    await userEvent.click(await within(panel).findByRole("button", { name: "Confirmar" }));
    expect(api.applyTool).toHaveBeenCalledWith("h2");
    expect(await screen.findByText("la carpeta cambió")).toBeInTheDocument();
  });

  it("mientras relee no ofrece acciones sobre datos viejos", async () => {
    let answer = (_: ReturnType<typeof tools>) => {};
    const read = vi.fn().mockResolvedValueOnce(tools()).mockImplementationOnce(() => new Promise((r) => (answer = r)));
    const { panel } = await open({ tools: read });
    await userEvent.click(await within(panel).findByRole("button", { name: "Conectar Context7" }));
    await userEvent.click(await within(panel).findByRole("button", { name: "Confirmar" }));
    await waitFor(() => expect(read).toHaveBeenCalledTimes(2));
    expect(within(panel).getByRole("button", { name: "Conectar Context7" })).toBeDisabled();
    answer(tools());
    await waitFor(() => expect(within(panel).getByRole("button", { name: "Conectar Context7" })).toBeEnabled());
  });

  it("una lectura vieja que llega tarde no pisa a la nueva", async () => {
    let late = (_: ReturnType<typeof tools>) => {};
    const read = vi.fn().mockImplementationOnce(() => new Promise((r) => (late = r))).mockResolvedValue(tools());
    const { panel } = await open({ tools: read });
    await waitFor(() => expect(read).toHaveBeenCalledTimes(1));
    for (const now of [false, true]) {
      panel.open = now;
      panel.dispatchEvent(new Event("toggle"));
      await waitFor(() => expect(panel.open).toBe(now));
    }
    expect(await within(panel).findByText("Toma notas")).toBeInTheDocument();
    late(tools({ skills: [] }));
    await new Promise((r) => setTimeout(r, 20));
    expect(within(panel).getByText("Toma notas")).toBeInTheDocument();
  });

  it("si las conexiones no se pueden leer, las skills siguen", async () => {
    const { panel } = await open({ tools: vi.fn(async () => tools({ connections: [], others: [], connectionsError: "config.toml inválido" })) });
    expect(await within(panel).findByText(/config\.toml inválido/)).toBeInTheDocument();
    expect(within(panel).getByText("Toma notas")).toBeInTheDocument();
  });
});
