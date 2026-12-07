import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { ProfileView } from "./Profile";
import type { ProfileApi, ProfileClient, ProfilePlan, ProjectsApi } from "./api";

const clients: ProfileClient[] = [
  {
    id: "codex",
    name: "OpenAI Codex",
    home: "C:/Users/x/.codex",
    installed: "2.1.6",
    defaultPreset: "codex-balanced",
    presets: [
      { id: "codex-balanced", name: "Equilibrado", description: "" },
      { id: "codex-max", name: "Máximo", description: "" },
    ],
    error: "",
  },
  { id: "claude", name: "Claude Code", home: "C:/Users/x/.claude", installed: "", defaultPreset: "claude-balanced", presets: [{ id: "claude-balanced", name: "Equilibrado", description: "" }], error: "" },
];

const plan = (extra: Partial<ProfilePlan> = {}): ProfilePlan => ({
  token: "t1",
  client: "codex",
  action: "update",
  version: "2.1.7",
  preset: "codex-balanced",
  adopt: false,
  preview: "PLAN: copiar 12 archivos",
  gentleConflict: false,
  message: "",
  ...extra,
});

function profileApi(over: Partial<ProfileApi> = {}): ProfileApi {
  return {
    clients: vi.fn(async () => clients),
    doctor: vi.fn(async () => ({ output: "Errores: 0", error: "" })),
    prepare: vi.fn(async () => plan()),
    apply: vi.fn(async () => "Operación completada"),
    discard: vi.fn(async () => {}),
    ...over,
  };
}

async function card(name: string) {
  return screen.findByRole("region", { name });
}

describe("ProfileView (REQ-009)", () => {
  it("muestra cada cliente con su carpeta y versión", async () => {
    render(<ProfileView api={profileApi()} />);
    const codex = await card("OpenAI Codex");
    expect(within(codex).getByText("C:/Users/x/.codex")).toBeInTheDocument();
    expect(within(codex).getByText("Versión instalada: 2.1.6")).toBeInTheDocument();
    expect(within(codex).getByRole("button", { name: "Actualizar" })).toBeInTheDocument();
    expect(within(codex).getByRole("button", { name: "Revertir" })).toBeInTheDocument();
    const claude = await card("Claude Code");
    expect(within(claude).getByText("No instalado")).toBeInTheDocument();
    expect(within(claude).getByRole("button", { name: "Instalar" })).toBeInTheDocument();
    expect(within(claude).queryByRole("button", { name: "Revertir" })).toBeNull();
  });

  it("distingue la acción principal de Revertir, que queda como acción de riesgo con confirmación", async () => {
    const api = profileApi({ prepare: vi.fn(async () => plan({ action: "rollback", version: "", preset: "" })) });
    render(<ProfileView api={api} />);
    const codex = await card("OpenAI Codex");
    expect(within(codex).getByRole("button", { name: "Actualizar" })).toHaveClass("primary");
    expect(within(codex).getByRole("button", { name: "Diagnosticar" })).not.toHaveClass("primary");
    const revert = within(codex).getByRole("button", { name: "Revertir" });
    expect(revert).toHaveClass("danger");
    expect(revert).not.toHaveClass("primary");

    await userEvent.click(revert);
    const review = await screen.findByRole("region", { name: "Plan para OpenAI Codex" });
    expect(review).toHaveClass("risk");
    expect(within(review).getByText(/reemplaza el perfil actual por la instalación anterior/)).toBeInTheDocument();
    expect(within(review).getByRole("button", { name: "Confirmar y aplicar" })).toHaveClass("danger");
    expect(api.apply).not.toHaveBeenCalled();
  });

  it("prepara el plan con el preset elegido y no aplica sin confirmar", async () => {
    const api = profileApi();
    render(<ProfileView api={api} />);
    const codex = await card("OpenAI Codex");
    await userEvent.selectOptions(within(codex).getByLabelText("Preset"), "codex-max");
    await userEvent.click(within(codex).getByRole("button", { name: "Actualizar" }));
    expect(api.prepare).toHaveBeenCalledWith({ client: "codex", action: "update", preset: "codex-max", adoptGentle: false });

    const review = await screen.findByRole("region", { name: "Plan para OpenAI Codex" });
    expect(within(review).getByText("PLAN: copiar 12 archivos")).toBeInTheDocument();
    expect(within(review).getByText(/Actualizar a 2\.1\.7/)).toBeInTheDocument();
    expect(api.apply).not.toHaveBeenCalled();

    await userEvent.click(within(review).getByRole("button", { name: "Confirmar y aplicar" }));
    expect(api.apply).toHaveBeenCalledWith("t1");
    expect(await screen.findByText("Operación completada")).toBeInTheDocument();
    await waitFor(() => expect(api.clients).toHaveBeenCalledTimes(2));
  });

  it("sin elegir preset actúa como chuli sin --preset: conserva el actual", async () => {
    const api = profileApi();
    render(<ProfileView api={api} />);
    const codex = await card("OpenAI Codex");
    const select = within(codex).getByLabelText("Preset") as HTMLSelectElement;
    expect(select.value).toBe("");
    expect(within(select).getByRole("option", { name: "Conservar el actual" })).toBeInTheDocument();
    const claude = await card("Claude Code");
    expect(within(within(claude).getByLabelText("Preset")).getByRole("option", { name: "Predeterminado del cliente" })).toBeInTheDocument();

    await userEvent.click(within(codex).getByRole("button", { name: "Actualizar" }));
    expect(api.prepare).toHaveBeenCalledWith({ client: "codex", action: "update", preset: "", adoptGentle: false });
    await userEvent.click(within(claude).getByRole("button", { name: "Instalar" }));
    expect(api.prepare).toHaveBeenLastCalledWith({ client: "claude", action: "install", preset: "", adoptGentle: false });
  });

  it("un doble clic en confirmar aplica una sola vez y un fallo se anuncia", async () => {
    let fail: (e: Error) => void = () => {};
    const api = profileApi({ apply: vi.fn(() => new Promise<string>((_, rej) => (fail = rej))) });
    render(<ProfileView api={api} />);
    await userEvent.click(within(await card("OpenAI Codex")).getByRole("button", { name: "Actualizar" }));
    const confirm = within(await screen.findByRole("region", { name: "Plan para OpenAI Codex" })).getByRole("button", { name: "Confirmar y aplicar" });
    // Two clicks in a row: React removes the plan after the first one.
    fireEvent.click(confirm);
    fireEvent.click(confirm);
    expect(api.apply).toHaveBeenCalledTimes(1);
    fail(new Error("install.ps1 falló"));
    expect(await screen.findByRole("alert")).toHaveTextContent("install.ps1 falló");
  });

  it("cancelar descarta el plan sin aplicarlo", async () => {
    const api = profileApi();
    render(<ProfileView api={api} />);
    await userEvent.click(within(await card("OpenAI Codex")).getByRole("button", { name: "Revertir" }));
    const review = await screen.findByRole("region", { name: "Plan para OpenAI Codex" });
    await userEvent.click(within(review).getByRole("button", { name: "Cancelar" }));
    expect(api.discard).toHaveBeenCalledWith("t1");
    expect(api.apply).not.toHaveBeenCalled();
    expect(screen.queryByRole("region", { name: "Plan para OpenAI Codex" })).toBeNull();
  });

  it("un conflicto de Gentle ofrece un plan de adopción aparte, que también se confirma", async () => {
    const prepare = vi
      .fn()
      .mockResolvedValueOnce(plan({ token: "", gentleConflict: true, message: "El perfil tiene un orquestador de Gentle.", preview: "CHULI_GENTLE_CONFLICT" }))
      .mockResolvedValueOnce(plan({ token: "t2", adopt: true, preview: "PLAN: respaldar Gentle" }));
    const api = profileApi({ prepare });
    render(<ProfileView api={api} />);
    await userEvent.click(within(await card("OpenAI Codex")).getByRole("button", { name: "Actualizar" }));
    const review = await screen.findByRole("region", { name: "Plan para OpenAI Codex" });
    expect(within(review).getByText("El perfil tiene un orquestador de Gentle.")).toBeInTheDocument();
    expect(within(review).queryByRole("button", { name: "Confirmar y aplicar" })).toBeNull();

    await userEvent.click(within(review).getByRole("button", { name: "Revisar plan con adopción" }));
    expect(prepare).toHaveBeenLastCalledWith({ client: "codex", action: "update", preset: "", adoptGentle: true });
    const adopt = await screen.findByRole("region", { name: "Plan para OpenAI Codex" });
    expect(await within(adopt).findByText("PLAN: respaldar Gentle")).toBeInTheDocument();
    expect(within(adopt).getByText(/respalda el orquestador de Gentle/)).toBeInTheDocument();
    expect(api.apply).not.toHaveBeenCalled();
    await userEvent.click(within(adopt).getByRole("button", { name: "Confirmar y aplicar" }));
    expect(api.apply).toHaveBeenCalledWith("t2");
  });

  it("diagnosticar muestra el informe sin pedir confirmación", async () => {
    const api = profileApi({ doctor: vi.fn(async () => ({ output: "Errores: 1", error: "verify.ps1 falló" })) });
    render(<ProfileView api={api} />);
    await userEvent.click(within(await card("OpenAI Codex")).getByRole("button", { name: "Diagnosticar" }));
    const report = await screen.findByRole("region", { name: "Diagnóstico de OpenAI Codex" });
    expect(within(report).getByText("Errores: 1")).toBeInTheDocument();
    expect(within(report).getByText(/verify\.ps1 falló/)).toBeInTheDocument();
    expect(api.prepare).not.toHaveBeenCalled();
    expect(api.apply).not.toHaveBeenCalled();
  });

  it("si preparar falla muestra el motivo", async () => {
    const api = profileApi({
      prepare: vi.fn(async () => {
        throw new Error("sin actualización: la versión 2.1.7 ya está instalada");
      }),
    });
    render(<ProfileView api={api} />);
    await userEvent.click(within(await card("OpenAI Codex")).getByRole("button", { name: "Actualizar" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("ya está instalada");
    expect(api.apply).not.toHaveBeenCalled();
  });

  it("mientras aplica no permite otra acción", async () => {
    let finish: (s: string) => void = () => {};
    const api = profileApi({ apply: vi.fn(() => new Promise<string>((r) => (finish = r))) });
    render(<ProfileView api={api} />);
    const codex = await card("OpenAI Codex");
    await userEvent.click(within(codex).getByRole("button", { name: "Actualizar" }));
    await userEvent.click(within(await screen.findByRole("region", { name: "Plan para OpenAI Codex" })).getByRole("button", { name: "Confirmar y aplicar" }));
    expect(await screen.findByText("Aplicando…")).toBeInTheDocument();
    for (const b of within(await card("Claude Code")).getAllByRole("button")) expect(b).toBeDisabled();
    finish("listo");
    expect(await screen.findByText("listo")).toBeInTheDocument();
  });
});

describe("App · sección Perfil", () => {
  it("se abre desde la barra lateral y vuelve a los proyectos", async () => {
    const projects: ProjectsApi = {
      list: vi.fn(async () => [{ id: "p1", name: "alfa", path: "C:/alfa", available: true }]),
      add: vi.fn(),
      remove: vi.fn(),
      pickFolder: vi.fn(),
    };
    render(<App api={projects} profileApi={profileApi()} />);
    await screen.findByRole("heading", { name: "alfa" });
    await userEvent.click(screen.getByRole("button", { name: "Perfil de Chuli" }));
    expect(await screen.findByRole("heading", { name: "Perfil de Chuli" })).toBeInTheDocument();
    expect(await card("OpenAI Codex")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "alfa" }));
    expect(await screen.findByRole("heading", { name: "alfa" })).toBeInTheDocument();
  });

  it("salir mientras aplica no pierde el estado ni rehabilita las acciones", async () => {
    let finish: (s: string) => void = () => {};
    const api = profileApi({ apply: vi.fn(() => new Promise<string>((r) => (finish = r))) });
    const projects: ProjectsApi = {
      list: vi.fn(async () => [{ id: "p1", name: "alfa", path: "C:/alfa", available: true }]),
      add: vi.fn(),
      remove: vi.fn(),
      pickFolder: vi.fn(),
    };
    render(<App api={projects} profileApi={api} />);
    await userEvent.click(await screen.findByRole("button", { name: "Perfil de Chuli" }));
    await userEvent.click(within(await card("OpenAI Codex")).getByRole("button", { name: "Actualizar" }));
    await userEvent.click(within(await screen.findByRole("region", { name: "Plan para OpenAI Codex" })).getByRole("button", { name: "Confirmar y aplicar" }));
    expect(await screen.findByText("Aplicando…")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "alfa" }));
    expect(await screen.findByRole("heading", { name: "alfa" })).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: "OpenAI Codex" })).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Perfil de Chuli" }));
    expect(screen.getByText("Aplicando…")).toBeInTheDocument();
    for (const b of within(await card("Claude Code")).getAllByRole("button")) expect(b).toBeDisabled();
    finish("listo tras volver");
    expect(await screen.findByText("listo tras volver")).toBeInTheDocument();
    expect(api.apply).toHaveBeenCalledTimes(1);
  });
});
