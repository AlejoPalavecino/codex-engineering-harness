import type { ModelCatalog, ProfileClient, ProfileRequest, RoleModel, RoleSpec, SavedTeam, TeamRoles } from "./api";

export function sameRole(a?: RoleModel, b?: RoleModel): boolean {
  return a?.model === b?.model && a?.effort === b?.effort;
}

export function sameTeam(a: TeamRoles, b: TeamRoles): boolean {
  return [...new Set([...Object.keys(a), ...Object.keys(b)])].every((id) => sameRole(a[id], b[id]));
}

export function changedRoles(roles: RoleSpec[], from: TeamRoles, to: TeamRoles): RoleSpec[] {
  return roles.filter((r) => !sameRole(from[r.id], to[r.id]));
}

/** The team the installer recorded, or the client's default one. */
export function baseTeam(c: ProfileClient): TeamRoles {
  if (Object.keys(c.roles).length > 0) return c.roles;
  return c.presets.find((p) => p.id === (c.preset || c.defaultPreset))?.roles ?? {};
}

/** The option of the team selector a team corresponds to; "" is a custom one. */
export function teamKey(c: ProfileClient, saved: SavedTeam[], team: TeamRoles): string {
  const preset = c.presets.find((p) => sameTeam(p.roles, team));
  if (preset) return `preset:${preset.id}`;
  const own = saved.find((s) => sameTeam(s.roles, team));
  return own ? `saved:${own.name}` : "";
}

export function teamByKey(c: ProfileClient, saved: SavedTeam[], key: string): TeamRoles | undefined {
  return key.startsWith("preset:")
    ? c.presets.find((p) => `preset:${p.id}` === key)?.roles
    : saved.find((s) => `saved:${s.name}` === key)?.roles;
}

export function teamLabel(c: ProfileClient, saved: SavedTeam[], team: TeamRoles): string {
  const key = teamKey(c, saved, team);
  if (!key) return "Equipo propio";
  return key.startsWith("preset:") ? c.presets.find((p) => `preset:${p.id}` === key)!.name : key.slice("saved:".length);
}

/** Changing the model drops AGY's label, which names the previous one. */
export function withRole(team: TeamRoles, role: string, change: Partial<Pick<RoleModel, "model" | "effort">>): TeamRoles {
  const now = team[role] ?? { model: "", effort: "" };
  const next: RoleModel = { ...now, ...change };
  if (change.model !== undefined && change.model !== now.model) delete next.label;
  return { ...team, [role]: next };
}

/** AGY's exact models carry their effort: changing it alone would do nothing. */
export function effortFixed(catalog: ModelCatalog | undefined, role: string, now: RoleModel): boolean {
  return role === "orchestrator" && (!!now.label || (!!catalog?.exactOrchestrator && catalog.orchestrator.includes(now.model)));
}

export function withModel(catalog: ModelCatalog | undefined, team: TeamRoles, role: string, model: string): TeamRoles {
  const own = catalog?.exactOrchestrator && role === "orchestrator" ? catalog.efforts.find((e) => model.endsWith(`-${e}`)) : undefined;
  return withRole(team, role, own ? { model, effort: own } : { model });
}

/** The values a role accepts. The current one stays even when it is not listed. */
export function choices(catalog: ModelCatalog | undefined, role: string, current: string): { id: string; listed: boolean }[] {
  const ids = (role === "orchestrator" ? catalog?.orchestrator : catalog?.specialists) ?? [];
  const list = ids.map((id) => ({ id, listed: true }));
  // Without a catalog yet there is nothing to compare the value with.
  return !current || ids.includes(current) ? list : [{ id: current, listed: !catalog }, ...list];
}

/**
 * Asks for the roles on screen. A preset also goes by name, so the profile
 * records it; alone it would take the models of the downloaded version, which
 * may be older than the ones shown here.
 */
export function teamRequest(c: ProfileClient, action: "install" | "models", team: TeamRoles): ProfileRequest {
  const preset = c.presets.find((p) => sameTeam(p.roles, team));
  return { client: c.id, action, preset: preset?.id ?? "", roles: team, adoptGentle: false };
}

/** A team as text, to pass it to someone else. AGY's label is left out: it names a model of this account. */
export function teamToText(client: string, roles: RoleSpec[], team: TeamRoles): string {
  const out = Object.fromEntries(roles.filter((r) => team[r.id]).map((r) => [r.id, { model: team[r.id].model, effort: team[r.id].effort }]));
  return JSON.stringify({ chuliTeam: 1, client, roles: out }, null, 2);
}

/** Reads teamToText. It only checks the shape: the models are checked again when the plan is prepared or the team is saved. */
export function teamFromText(text: string, client: ProfileClient, clients: string[], roles: RoleSpec[]): TeamRoles {
  let data: { chuliTeam?: unknown; client?: unknown; roles?: Record<string, { model?: unknown; effort?: unknown } | undefined> } | null;
  try {
    data = JSON.parse(text);
  } catch {
    throw new Error("El texto no es un equipo de Chuli: pegalo completo, desde la primera llave hasta la última.");
  }
  if (typeof data !== "object" || data === null || typeof data.roles !== "object" || data.roles === null || data.chuliTeam === undefined)
    throw new Error("El texto no es un equipo de Chuli.");
  if (data.chuliTeam !== 1) throw new Error("Este equipo se creó con una versión más nueva de Chuli. Actualizá la app para usarlo.");
  if (data.client !== client.id)
    throw new Error(clients.includes(String(data.client)) ? `Este equipo es para otra herramienta (${data.client}). Elegí su pestaña y volvé a pegarlo.` : "Este equipo es para una herramienta que esta app no conoce.");
  const team: TeamRoles = {};
  const valid = (v: unknown): v is string => typeof v === "string" && /^[\w.:/ ()+-]{1,120}$/.test(v);
  for (const r of roles) {
    const role = data.roles[r.id];
    if (!valid(role?.model) || !valid(role?.effort)) throw new Error(`Al equipo le falta un modelo o un esfuerzo válido para ${r.name}.`);
    team[r.id] = { model: role.model, effort: role.effort };
  }
  return team;
}
