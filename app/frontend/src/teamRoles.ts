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
