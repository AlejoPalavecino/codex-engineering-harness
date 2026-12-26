import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { SavedTeam, TeamRoles } from "./api";
import { ProfileView } from "./Profile";
import { TeamGrid } from "./Team";
import { catalog, clients, option, plan, profileApi, team } from "./profileFixtures";
import { choices, effortFixed, effortsFor, teamRequest, withEffort, withModel, withRole } from "./teamRoles";

async function codexPanel() {
  const panel = await screen.findByRole("region", { name: "OpenAI Codex" });
  await within(panel).findByText("Lista de modelos: caché de Codex.");
  return panel;
}
const model = (role: string) => screen.getByLabelText(`Modelo de ${role}`) as HTMLSelectElement;

describe("equipo por rol", () => {
  it("conserva y señala un modelo que la herramienta ya no lista", () => {
    expect(choices(catalog, "chuli_worker", "gpt-viejo")[0]).toMatchObject({ id: "gpt-viejo", listed: false });
    expect(choices({ ...catalog, names: { "gpt-viejo": "GPT Viejo" } }, "chuli_worker", "gpt-viejo")[0]).toMatchObject({ name: "GPT Viejo", listed: false });
    expect(choices(catalog, "chuli_worker", "gpt-a").every((c) => c.listed)).toBe(true);
    expect(choices(undefined, "chuli_worker", "gpt-a")).toMatchObject([{ id: "gpt-a", listed: true }]);
  });

  it("oculta las versiones anteriores, salvo la que está en uso", () => {
    const opus = (id: string, name: string, older = false) => option(id, { name, group: "Opus", older });
    const claude = { ...catalog, specialists: [opus("claude-opus-5-6", "Opus 5.6"), opus("claude-opus-5-5", "Opus 5.5"), opus("claude-opus-5", "Opus 5", true)] };
    expect(choices(claude, "chuli_worker", "claude-opus-5-6").map((c) => c.name)).toEqual(["Opus 5.6", "Opus 5.5"]);
    render(<TeamGrid roles={[{ id: "chuli_worker", name: "Implementación", summary: "" }]} team={{ chuli_worker: { model: "claude-opus-5", effort: "high" } }} catalog={claude} onChange={() => {}} />);
    expect(within(model("Implementación")).getByRole("group", { name: "Opus" })).toBeInTheDocument();
    expect(model("Implementación").selectedOptions[0]).toHaveTextContent("Opus 5 (versión anterior)");
  });

  it("al cambiar el modelo descarta la etiqueta de AGY del anterior", () => {
    const agy: TeamRoles = { orchestrator: { model: "uno", effort: "high", label: "Uno (High)" } };
    expect(withRole(agy, "orchestrator", { model: "dos" }).orchestrator).toEqual({ model: "dos", effort: "high" });
    expect(withRole(agy, "orchestrator", { effort: "low" }).orchestrator.label).toBe("Uno (High)");
  });

  it("en AGY muestra un modelo por línea y el esfuerzo elige la variante exacta", () => {
    const neon = option("neon-high", { name: "Gemini Neon", variants: { high: "neon-high", low: "neon-low" } });
    const agy = { source: "AGY CLI", orchestrator: [option("orquestador"), neon], specialists: [option("pro")], efforts: ["low", "medium", "high", "xhigh"], exactOrchestrator: true };
    const next = withModel(agy, team("viejo", "pro"), "orchestrator", "neon-high");
    expect(next.orchestrator).toEqual({ model: "neon-high", effort: "high" });
    expect(effortFixed(agy, "orchestrator", next.orchestrator)).toBe(false);
    expect(effortsFor(agy, "orchestrator", "neon-high")).toEqual(["low", "high"]);
    const low = withEffort(agy, { orchestrator: { ...next.orchestrator, label: "Gemini Neon (High)" } }, "orchestrator", "low");
    expect(low.orchestrator).toEqual({ model: "neon-low", effort: "low" });
    expect(choices(agy, "orchestrator", "neon-low").map((c) => c.id)).toEqual(["orquestador", "neon-low"]);
    expect(effortFixed(agy, "orchestrator", { model: "orquestador", effort: "low" })).toBe(true);
    expect(effortFixed(agy, "orchestrator", { model: "viejo", effort: "low" })).toBe(false);
    expect(effortFixed(agy, "chuli_worker", { model: "pro", effort: "low" })).toBe(false);
  });

  it("pide siempre los roles que se ven, y nombra el equipo incluido", () => {
    const max = team("gpt-a", "gpt-a", "high");
    expect(teamRequest(clients[0], "models", max)).toEqual({ client: "codex", action: "models", preset: "codex-max", roles: max, adoptGentle: false });
    const own = team("gpt-c", "gpt-b");
    expect(teamRequest(clients[0], "models", own)).toEqual({ client: "codex", action: "models", preset: "", roles: own, adoptGentle: false });
  });
});

describe("ProfileView · equipo", () => {
  it("marca el cambio, muestra qué cambia y lo aplica al confirmar", async () => {
    const api = profileApi({ prepare: vi.fn(async () => plan({ action: "models", version: "2.1.6" })) });
    render(<ProfileView api={api} />);
    const panel = await codexPanel();
    expect(within(panel).getByRole("button", { name: "Sin cambios" })).toBeDisabled();
    await userEvent.selectOptions(model("Implementación"), "gpt-c");
    expect(within(panel).getByText("cambiado")).toBeInTheDocument();
    expect((within(panel).getByLabelText("Equipo") as HTMLSelectElement).selectedOptions[0]).toHaveTextContent("Equipo propio");

    await userEvent.click(within(panel).getByRole("button", { name: "Revisar 1 cambio" }));
    expect(api.prepare).toHaveBeenCalledWith({
      client: "codex",
      action: "models",
      preset: "",
      roles: { orchestrator: { model: "gpt-a", effort: "medium" }, chuli_worker: { model: "gpt-c", effort: "medium" } },
      adoptGentle: false,
    });
    const review = await screen.findByRole("region", { name: "Plan para OpenAI Codex" });
    expect(within(review).getByText("Implementación: gpt-c · medium")).toBeInTheDocument();
    expect(within(review).getByText(/sin cambiar la versión \(2\.1\.6\)/)).toBeInTheDocument();
    expect(model("Implementación")).toBeDisabled();
    expect(api.apply).not.toHaveBeenCalled();
    await userEvent.click(within(review).getByRole("button", { name: "Confirmar y aplicar" }));
    expect(api.apply).toHaveBeenCalledWith("t1");
  });

  it("al terminar no vuelve a mostrar el equipo anterior", async () => {
    let refresh: () => void = () => {};
    const after = [{ ...clients[0], roles: team("gpt-a", "gpt-c"), preset: "custom" }, clients[1]];
    const api = profileApi({
      clients: vi
        .fn()
        .mockResolvedValueOnce(clients)
        .mockImplementationOnce(() => new Promise((ok) => (refresh = () => ok(after)))),
    });
    render(<ProfileView api={api} />);
    await codexPanel();
    await userEvent.selectOptions(model("Implementación"), "gpt-c");
    await userEvent.click(screen.getByRole("button", { name: "Revisar 1 cambio" }));
    await userEvent.click(await screen.findByRole("button", { name: "Confirmar y aplicar" }));
    expect(model("Implementación").value).toBe("gpt-c");
    refresh();
    expect(await screen.findByText(/^Listo\./)).toBeInTheDocument();
    expect(model("Implementación").value).toBe("gpt-c");
    expect(screen.getByRole("button", { name: "Sin cambios" })).toBeDisabled();
  });

  it("si aplicar falla conserva los cambios para reintentar", async () => {
    const api = profileApi({
      apply: vi.fn(async () => {
        throw new Error("el plan venció");
      }),
    });
    render(<ProfileView api={api} />);
    const panel = await codexPanel();
    await userEvent.selectOptions(model("Implementación"), "gpt-c");
    await userEvent.click(within(panel).getByRole("button", { name: "Revisar 1 cambio" }));
    await userEvent.click(await screen.findByRole("button", { name: "Confirmar y aplicar" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("el plan venció");
    expect(model("Implementación").value).toBe("gpt-c");
    expect(within(panel).getByRole("button", { name: "Revisar 1 cambio" })).toBeEnabled();
  });

  it("descartar vuelve a lo instalado", async () => {
    render(<ProfileView api={profileApi()} />);
    const panel = await codexPanel();
    await userEvent.selectOptions(within(panel).getByLabelText("Equipo"), "Máximo");
    expect(within(panel).getByRole("button", { name: "Revisar 2 cambios" })).toBeEnabled();
    await userEvent.click(within(panel).getByRole("button", { name: "Descartar" }));
    expect(model("Implementación").value).toBe("gpt-b");
    expect(within(panel).queryByText("cambiado")).toBeNull();
  });

  it("guarda, reemplaza sólo tras confirmar y borra un perfil propio", async () => {
    let list: SavedTeam[] = [{ name: "Noche", roles: team("gpt-c", "gpt-c") }];
    const api = profileApi({
      saved: vi.fn(async () => list),
      saveTeam: vi.fn(async (_c, name, roles) => {
        list = [{ name, roles }];
      }),
      deleteTeam: vi.fn(async () => {
        list = [];
      }),
    });
    render(<ProfileView api={api} />);
    const panel = await codexPanel();
    await userEvent.selectOptions(model("Implementación"), "gpt-c");
    await userEvent.click(within(panel).getByRole("button", { name: "Guardar como perfil propio" }));
    await userEvent.type(within(panel).getByLabelText("Nombre del perfil"), "noche{Enter}");
    expect(api.saveTeam).not.toHaveBeenCalled();
    expect(within(panel).getByRole("alert")).toHaveTextContent("Ya tenés un perfil con ese nombre");
    await userEvent.click(within(panel).getByRole("button", { name: "Reemplazar" }));
    expect(api.saveTeam).toHaveBeenCalledWith("codex", "noche", team("gpt-a", "gpt-c"), true);
    expect(api.prepare).not.toHaveBeenCalled();

    await userEvent.click(await within(panel).findByRole("button", { name: "Borrar perfil…" }));
    expect(api.deleteTeam).not.toHaveBeenCalled();
    await userEvent.click(within(panel).getByRole("button", { name: "Borrar perfil" }));
    expect(api.deleteTeam).toHaveBeenCalledWith("codex", "noche");
    expect(await within(panel).findByRole("button", { name: "Guardar como perfil propio" })).toBeInTheDocument();
  });

  it("recorre las herramientas con las flechas", async () => {
    render(<ProfileView api={profileApi()} />);
    await codexPanel();
    screen.getByRole("tab", { name: "OpenAI Codex" }).focus();
    await userEvent.keyboard("{ArrowRight}");
    expect(screen.getByRole("tab", { name: "Claude Code" })).toHaveFocus();
    expect(screen.getByRole("region", { name: "Claude Code" })).toBeInTheDocument();
    await userEvent.keyboard("{ArrowRight}");
    expect(screen.getByRole("region", { name: "OpenAI Codex" })).toBeInTheDocument();
  });
});
