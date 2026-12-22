import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import type { ProfileApi, ProfileClient, ProfileRequest, Project, ProjectsApi } from "./api";
import { clients as installedClients, plan, profileApi, team } from "./profileFixtures";
import { Welcome } from "./Welcome";

const fresh: ProfileClient[] = installedClients.map((c) => ({ ...c, installed: "", preset: "", roles: {} }));

/** An API whose plans carry the client in their token. */
function freshApi(over: Partial<ProfileApi> = {}) {
  return profileApi({
    clients: vi.fn(async () => fresh),
    prepare: vi.fn(async (r: ProfileRequest) => plan({ token: `plan-${r.client}`, client: r.client, action: "install", version: "3.0.0" })),
    ...over,
  });
}
const click = async (name: string | RegExp) => userEvent.click(await screen.findByRole("button", { name }));
const show = (api: ProfileApi) => {
  const onClose = vi.fn();
  const onAddProject = vi.fn();
  const view = render(<Welcome api={api} onClose={onClose} onAddProject={onAddProject} />);
  return { onClose, onAddProject, ...view };
};
async function toReview() {
  await screen.findByText(/tiene lo necesario/);
  await click("Elegir el equipo");
  await click("Seguir con Claude Code");
  await click("Revisar la instalación");
}

describe("Guía de primera vez", () => {
  it("instala las dos herramientas sólo después de confirmar", async () => {
    const api = freshApi();
    const { onAddProject } = show(api);
    await screen.findByText(/tiene lo necesario/);
    expect(screen.getByRole("checkbox", { name: /OpenAI Codex/ })).toBeChecked();
    await click("Elegir el equipo");
    expect(screen.getByRole("heading", { name: "Equipo para OpenAI Codex (1 de 2)" })).toHaveFocus();
    expect(screen.getByRole("radio", { name: /Equilibrado/ })).toBeChecked();
    await userEvent.click(screen.getByRole("radio", { name: /Máximo/ }));
    await click("Seguir con Claude Code");
    await userEvent.click(screen.getByRole("radio", { name: /Armar el mío/ }));
    await waitFor(() => expect(screen.getByLabelText("Modelo de Implementación")).toBeEnabled());
    await userEvent.selectOptions(screen.getByLabelText("Modelo de Implementación"), "opus");
    await click("Revisar la instalación");

    const confirm = await screen.findByRole("button", { name: "Instalar en 2 herramientas" });
    await waitFor(() => expect(confirm).toBeEnabled());
    expect(api.prepare).toHaveBeenNthCalledWith(1, { client: "codex", action: "install", preset: "codex-max", roles: team("gpt-a", "gpt-a", "high"), adoptGentle: false });
    expect(api.prepare).toHaveBeenNthCalledWith(2, { client: "claude", action: "install", preset: "", roles: team("opus", "opus"), adoptGentle: false });
    expect(api.apply).not.toHaveBeenCalled();
    await userEvent.click(confirm);
    expect(await screen.findByRole("heading", { name: "Tu equipo está listo" })).toBeInTheDocument();
    expect(vi.mocked(api.apply).mock.calls).toEqual([["plan-codex"], ["plan-claude"]]);
    expect(screen.getAllByText("✓ Instalado")).toHaveLength(2);
    await click("Agregar un proyecto");
    expect(onAddProject).toHaveBeenCalled();
  });

  it("con un requisito faltante explica cuál y no prepara nada", async () => {
    const preflight = vi.fn().mockResolvedValueOnce({ powerShellOK: true, pythonOK: false, detail: "" }).mockResolvedValue({ powerShellOK: true, pythonOK: true, detail: "" });
    const api = freshApi({ preflight });
    show(api);
    expect(await screen.findByRole("alert")).toHaveTextContent("Python 3.11");
    expect(screen.getByRole("alert")).not.toHaveTextContent("PowerShell");
    expect(screen.getByRole("button", { name: "Elegir el equipo" })).toBeDisabled();
    await click("Volver a comprobar");
    await screen.findByText(/tiene lo necesario/);
    expect(screen.getByRole("button", { name: "Elegir el equipo" })).toBeEnabled();
    expect(api.prepare).not.toHaveBeenCalled();
  });

  it("no marca una herramienta que no encontró, pero permite elegirla", async () => {
    show(freshApi({ clients: vi.fn(async () => [fresh[0], { ...fresh[1], detected: false }]) }));
    const claude = await screen.findByRole("checkbox", { name: /Claude Code/ });
    expect(claude).not.toBeChecked();
    expect(screen.getByText("No la encontramos. Podés preparar el perfil igual.")).toBeInTheDocument();
    await userEvent.click(claude);
    expect(claude).toBeChecked();
  });

  it("si falla la segunda, informa que la primera quedó y reintenta sólo la que falta", async () => {
    const apply = vi.fn().mockResolvedValueOnce("ok").mockRejectedValueOnce(new Error("el plan venció")).mockResolvedValue("ok");
    const api = freshApi({ apply });
    show(api);
    await toReview();
    await waitFor(() => expect(screen.getByRole("button", { name: "Instalar en 2 herramientas" })).toBeEnabled());
    await click("Instalar en 2 herramientas");
    expect(await screen.findByRole("heading", { name: "La instalación quedó incompleta" })).toBeInTheDocument();
    expect(screen.getByText("✓ Instalado")).toBeInTheDocument();
    expect(screen.getByText("el plan venció")).toBeInTheDocument();
    await click("Revisar y reintentar");
    await waitFor(() => expect(screen.getByRole("button", { name: "Instalar en Claude Code" })).toBeEnabled());
    expect(screen.queryByRole("region", { name: "Plan para OpenAI Codex" })).toBeNull();
    await click("Instalar en Claude Code");
    expect(await screen.findByRole("heading", { name: "Tu equipo está listo" })).toBeInTheDocument();
    expect(apply).toHaveBeenCalledTimes(3);
  });

  it("si falla la primera no toca la segunda", async () => {
    const apply = vi.fn().mockRejectedValue(new Error("falló"));
    show(freshApi({ apply }));
    await toReview();
    await waitFor(() => expect(screen.getByRole("button", { name: "Instalar en 2 herramientas" })).toBeEnabled());
    await click("Instalar en 2 herramientas");
    expect(await screen.findByText("No se intentó")).toBeInTheDocument();
    expect(apply).toHaveBeenCalledTimes(1);
  });

  it("un conflicto de Gentle exige aceptar su plan antes de instalar", async () => {
    const prepare = vi.fn(async (r: ProfileRequest) =>
      r.client === "codex" && !r.adoptGentle
        ? plan({ token: "", gentleConflict: true, message: "Hay un orquestador de Gentle." })
        : plan({ token: `plan-${r.client}`, version: "3.0.0", adopt: r.adoptGentle }),
    );
    show(freshApi({ prepare }));
    await toReview();
    const codex = await screen.findByRole("region", { name: "Plan para OpenAI Codex" });
    expect(await within(codex).findByText("Hay un orquestador de Gentle.")).toBeInTheDocument();
    await waitFor(() => expect(within(codex).getByRole("button", { name: "Respaldar Gentle y ver el plan" })).toBeEnabled());
    expect(screen.getByRole("button", { name: "Instalar en 2 herramientas" })).toBeDisabled();
    await click("Respaldar Gentle y ver el plan");
    await waitFor(() => expect(screen.getByRole("button", { name: "Instalar en 2 herramientas" })).toBeEnabled());
    expect(within(codex).getByText(/deja a Chuli en su lugar/)).toBeInTheDocument();
  });

  it("volver o salir descarta los planes, también el que estaba en camino", async () => {
    let finish: () => void = () => {};
    const prepare = vi.fn(async (r: ProfileRequest) => {
      if (r.client === "claude") await new Promise<void>((ok) => (finish = ok));
      return plan({ token: `plan-${r.client}`, version: "3.0.0" });
    });
    const api = freshApi({ prepare });
    const { unmount } = show(api);
    await toReview();
    await waitFor(() => expect(prepare).toHaveBeenCalledTimes(2));
    unmount();
    expect(api.discard).toHaveBeenCalledWith("plan-codex");
    finish();
    await waitFor(() => expect(api.discard).toHaveBeenCalledWith("plan-claude"));
    expect(api.apply).not.toHaveBeenCalled();
  });
});

describe("App · primera vez", () => {
  const projectsApi = (list: Project[] = []): ProjectsApi => ({ list: vi.fn(async () => list), add: vi.fn(), remove: vi.fn(), pickFolder: vi.fn(async () => "") });
  const title = "¿Con qué herramienta trabajás?";

  it("aparece sin instalaciones ni proyectos, se saltea y se vuelve a abrir desde Perfil", async () => {
    render(<App api={projectsApi()} profileApi={freshApi()} />);
    expect(await screen.findByRole("heading", { name: title })).toBeInTheDocument();
    await click("Ahora no, ir a proyectos");
    expect(screen.getByRole("heading", { name: "Tus proyectos, en un solo lugar" })).toBeInTheDocument();
    await click("Perfil de Chuli");
    await click("Abrir la guía");
    expect(await screen.findByRole("heading", { name: title })).toBeInTheDocument();
  });

  it("no aparece si alguna herramienta ya tiene Chuli", async () => {
    const api = profileApi();
    render(<App api={projectsApi()} profileApi={api} />);
    await waitFor(() => expect(api.clients).toHaveBeenCalled());
    expect(await screen.findByRole("heading", { name: "Tus proyectos, en un solo lugar" })).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: title })).toBeNull();
  });

  it("no aparece si ya hay proyectos", async () => {
    const api = freshApi();
    render(<App api={projectsApi([{ id: "p", name: "alfa", path: "C:/alfa", available: true }])} profileApi={api} />);
    expect(await screen.findByRole("heading", { name: "alfa" })).toBeInTheDocument();
    expect(api.clients).not.toHaveBeenCalled();
  });
});
