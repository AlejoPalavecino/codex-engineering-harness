import { vi } from "vitest";
import type { Connection, ModelCatalog, ModelOption, ProfileApi, ProfileClient, ProfilePlan, RoleSpec, TeamRoles, ToolsView, UpdateNotice } from "./api";

export const roles: RoleSpec[] = [
  { id: "orchestrator", name: "Orquestador", summary: "Coordina" },
  { id: "chuli_worker", name: "Implementación", summary: "Escribe código" },
];

export const team = (orchestrator: string, worker: string, effort = "medium"): TeamRoles => ({
  orchestrator: { model: orchestrator, effort },
  chuli_worker: { model: worker, effort },
});

export const clients: ProfileClient[] = [
  {
    id: "codex",
    name: "OpenAI Codex",
    home: "C:/Users/x/.codex",
    installed: "2.1.6",
    defaultPreset: "codex-balanced",
    presets: [
      { id: "codex-balanced", name: "Equilibrado", description: "", roles: team("gpt-a", "gpt-b") },
      { id: "codex-max", name: "Máximo", description: "", roles: team("gpt-a", "gpt-a", "high") },
    ],
    detected: true,
    preset: "codex-balanced",
    roles: team("gpt-a", "gpt-b"),
    error: "",
  },
  {
    id: "claude",
    name: "Claude Code",
    home: "C:/Users/x/.claude",
    installed: "",
    defaultPreset: "claude-balanced",
    presets: [{ id: "claude-balanced", name: "Equilibrado", description: "", roles: team("opus", "sonnet") }],
    detected: true,
    preset: "",
    roles: {},
    error: "",
  },
];

export const option = (id: string, extra: Partial<ModelOption> = {}): ModelOption => ({ id, name: id, group: "", older: false, ...extra });

export const catalog: ModelCatalog = {
  source: "caché de Codex",
  orchestrator: ["gpt-a", "gpt-b", "gpt-c", "opus", "sonnet"].map((id) => option(id)),
  specialists: ["gpt-a", "gpt-b", "gpt-c", "opus", "sonnet"].map((id) => option(id)),
  efforts: ["low", "medium", "high"],
};

export const plan = (extra: Partial<ProfilePlan> = {}): ProfilePlan => ({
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

const connection = (id: string, name: string, extra: Partial<Connection> = {}): Connection => ({ id, name, purpose: `Para ${name}`, guideURL: `https://example.com/${id}`, instructions: "Pasos", state: "none", tokenEnv: "", tokenSet: false, error: "", ...extra });
export const tools = (extra: Partial<ToolsView> = {}): ToolsView => ({
  connections: [connection("context7", "Context7", { tokenEnv: "CONTEXT7_API_KEY" }), connection("engram", "Engram", { state: "external" }), connection("exa", "Exa", { state: "managed" })],
  others: [{ id: "propio", where: "npx" }],
  connectionsError: "",
  skills: [{ name: "harness-ux-ui", description: "Diseña", own: false, enabled: true }, { name: "notas", description: "Toma notas", own: true, enabled: true }],
  skillsError: "",
  ...extra,
});

/** Up to date unless told otherwise. */
export const notice = (extra: Partial<UpdateNotice> = {}): UpdateNotice => ({
  latest: "v3.1.0",
  title: "Chuli v3.1.0",
  url: "https://github.com/AlejoPalavecino/codex-engineering-harness/releases/tag/v3.1.0",
  notes: "Barra lateral nueva",
  app: "3.1.0",
  appOutdated: false,
  profiles: [],
  ...extra,
});

export function profileApi(over: Partial<ProfileApi> = {}): ProfileApi {
  return {
    clients: vi.fn(async () => clients),
    doctor: vi.fn(async () => ({ output: "Errores: 0", error: "" })),
    prepare: vi.fn(async () => plan()),
    apply: vi.fn(async () => "Operación completada"),
    discard: vi.fn(async () => {}),
    roles: vi.fn(async () => roles),
    models: vi.fn(async () => catalog),
    preflight: vi.fn(async () => ({ powerShellOK: true, pythonOK: true, detail: "" })),
    saved: vi.fn(async () => []),
    saveTeam: vi.fn(async () => {}),
    deleteTeam: vi.fn(async () => {}),
    onProgress: vi.fn(() => () => {}),
    updates: vi.fn(async () => notice()),
    tools: vi.fn(async () => tools()),
    prepareConnection: vi.fn(async (client: string, id: string, action: string) => ({ token: "h1", client, title: `${action} ${id}`, preview: "MCP: plan" })),
    pickSkill: vi.fn(async (client: string) => ({ token: "h2", client, title: "Agregar la skill notas", preview: "Skill: notas" })),
    applyTool: vi.fn(async () => "Conexión configurada."),
    openExternal: vi.fn(async () => {}),
    ...over,
  };
}
