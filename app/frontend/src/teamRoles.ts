import type { ModelCatalog, ModelOption, ProfileClient, ProfileRequest, RoleModel, RoleSpec, SavedTeam, TeamRoles } from "./api";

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

function optionsFor(catalog: ModelCatalog | undefined, role: string): ModelOption[] {
  return (role === "orchestrator" ? catalog?.orchestrator : catalog?.specialists) ?? [];
}

/** The selector line a model belongs to: its own, or the one that groups its efforts. */
export function optionOf(catalog: ModelCatalog | undefined, role: string, model: string): ModelOption | undefined {
  return optionsFor(catalog, role).find((o) => o.id === model || Object.values(o.variants ?? {}).includes(model));
}

/** The readable name of a model, or its ID when the catalog does not know it. */
export function modelName(catalog: ModelCatalog | undefined, role: string, model: string): string {
  return optionOf(catalog, role, model)?.name ?? catalog?.names?.[model] ?? model;
}

/** The efforts a role can take with its current model. */
export function effortsFor(catalog: ModelCatalog | undefined, role: string, model: string): string[] {
  const variants = optionOf(catalog, role, model)?.variants;
  const all = catalog?.efforts ?? [];
  return variants ? all.filter((e) => variants[e]) : all;
}

/** AGY's exact models without variants carry their effort: changing it alone would do nothing. */
export function effortFixed(catalog: ModelCatalog | undefined, role: string, now: RoleModel): boolean {
  if (role !== "orchestrator") return false;
  const option = optionOf(catalog, role, now.model);
  return !option?.variants && (!!now.label || (!!catalog?.exactOrchestrator && !!option));
}

/** Picks a selector line. If its efforts are separate models, it keeps the current effort when there is one for it. */
export function withModel(catalog: ModelCatalog | undefined, team: TeamRoles, role: string, model: string): TeamRoles {
  const variants = optionOf(catalog, role, model)?.variants;
  if (!variants) return withRole(team, role, { model });
  const exact = variants[team[role]?.effort] ?? model;
  const effort = Object.keys(variants).find((e) => variants[e] === exact);
  return withRole(team, role, effort ? { model: exact, effort } : { model: exact });
}

/** Changes the effort, and with it the exact model where each effort is another one. */
export function withEffort(catalog: ModelCatalog | undefined, team: TeamRoles, role: string, effort: string): TeamRoles {
  const exact = optionOf(catalog, role, team[role]?.model ?? "")?.variants?.[effort];
  return withRole(team, role, exact ? { model: exact, effort } : { effort });
}

export interface Choice {
  id: string;
  name: string;
  group: string;
  listed: boolean;
  older: boolean;
}

/** The lines a role's selector shows, without older versions. The current value always stays. */
export function choices(catalog: ModelCatalog | undefined, role: string, current: string): Choice[] {
  const now = optionOf(catalog, role, current);
  const list = optionsFor(catalog, role)
    .filter((o) => !o.older || o === now)
    .map((o) => ({ id: o === now ? current : o.id, name: o.name, group: o.group, listed: true, older: o.older }));
  // Without a catalog yet there is nothing to compare the value with.
  return !current || now ? list : [{ id: current, name: modelName(catalog, role, current), group: "", listed: !catalog, older: false }, ...list];
}

/** Consecutive choices of the same family together, for the selector's headings. */
export function byGroup(list: Choice[]): { group: string; items: Choice[] }[] {
  const out: { group: string; items: Choice[] }[] = [];
  for (const c of list) {
    const last = out[out.length - 1];
    if (last && last.group === c.group) last.items.push(c);
    else out.push({ group: c.group, items: [c] });
  }
  return out;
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
