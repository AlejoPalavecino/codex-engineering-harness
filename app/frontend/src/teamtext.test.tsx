import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { ProfileView } from "./Profile";
import { clients, profileApi, roles, team } from "./profileFixtures";
import { teamFromText, teamToText } from "./teamRoles";

const ids = clients.map((c) => c.id);
const read = (text: string) => teamFromText(text, clients[0], ids, roles);

describe("Equipo como texto", () => {
  it("va y vuelve igual, sin la etiqueta de la cuenta", () => {
    const own = { ...team("gpt-a", "gpt-c"), orchestrator: { model: "gpt-a", effort: "high", label: "Mi cuenta" } };
    const text = teamToText("codex", roles, own);
    expect(text).not.toContain("Mi cuenta");
    expect(read(text)).toEqual({ orchestrator: { model: "gpt-a", effort: "high" }, chuli_worker: { model: "gpt-c", effort: "medium" } });
  });

  it.each([
    ["hola", /pegalo completo/],
    ["null", /no es un equipo/],
    ['{"roles":{}}', /no es un equipo/],
    ['{"chuliTeam":2,"client":"codex","roles":{}}', /versión más nueva/],
    [teamToText("claude", roles, team("opus", "sonnet")), /otra herramienta \(claude\)/],
    [teamToText("otra", roles, team("a", "b")), /no conoce/],
    [teamToText("codex", roles, { orchestrator: { model: "a", effort: "low" } }), /Implementación/],
    [teamToText("codex", roles, team('x"\n[mcp_servers]', "b")), /Orquestador/],
  ])("rechaza %s", (text, message) => {
    expect(() => read(text)).toThrow(message);
  });

  it("traer un equipo sólo llena la grilla; aplicarlo sigue siendo aparte", async () => {
    const api = profileApi();
    render(<ProfileView api={api} />);
    await userEvent.click(await screen.findByText("Compartir o traer un equipo"));
    await userEvent.click(screen.getByLabelText("Equipo recibido"));
    await userEvent.paste(teamToText("codex", roles, team("gpt-a", "gpt-c")));
    await userEvent.click(screen.getByRole("button", { name: "Usar este equipo" }));
    expect(await screen.findByText(/quedó en la grilla/)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Revisar 1 cambio" })).toBeEnabled();
    expect(api.prepare).not.toHaveBeenCalled();
    expect(api.saveTeam).not.toHaveBeenCalled();
    await userEvent.click(screen.getByLabelText("Equipo recibido"));
    await userEvent.paste("cualquier cosa");
    await userEvent.click(screen.getByRole("button", { name: "Usar este equipo" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("no es un equipo de Chuli");
    expect(screen.getByRole("button", { name: "Revisar 1 cambio" })).toBeEnabled();
  });

  it("copia lo que se ve y, si no puede, lo deja seleccionado", async () => {
    const user = userEvent.setup();
    const write = vi.spyOn(navigator.clipboard, "writeText").mockResolvedValueOnce().mockRejectedValueOnce(new Error("no"));
    render(<ProfileView api={profileApi()} />);
    await user.click(await screen.findByText("Compartir o traer un equipo"));
    await user.click(screen.getByRole("button", { name: "Copiar equipo" }));
    expect(read(write.mock.calls[0][0])).toEqual(team("gpt-a", "gpt-b"));
    expect(await screen.findByText(/Copiado/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Copiar equipo" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("Ctrl C");
  });
});
