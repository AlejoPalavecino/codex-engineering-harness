import type { ModelCatalog, RoleSpec, TeamRoles } from "./api";
import { choices, effortFixed, sameRole, withModel, withRole } from "./teamRoles";

interface GridProps {
  roles: RoleSpec[];
  team: TeamRoles;
  /** What is installed today: rows that differ are marked. */
  base?: TeamRoles;
  catalog?: ModelCatalog;
  disabled?: boolean;
  onChange: (team: TeamRoles) => void;
}

/** One row per role, with its model and effort. */
export function TeamGrid({ roles, team, base, catalog, disabled, onChange }: GridProps) {
  return (
    <table className="team-grid">
      <thead>
        <tr>
          <th scope="col">Rol</th>
          <th scope="col">Modelo configurado</th>
          <th scope="col">Esfuerzo</th>
        </tr>
      </thead>
      <tbody>
        {roles.map((r) => {
          const now = team[r.id] ?? { model: "", effort: "" };
          const changed = base !== undefined && !sameRole(base[r.id], now);
          const efforts = catalog?.efforts ?? [];
          const fixed = effortFixed(catalog, r.id, now);
          return (
            <tr key={r.id} className={changed ? "changed" : undefined}>
              <th scope="row">
                <span className="team-role">
                  {r.name}
                  {changed && <span className="badge">cambiado</span>}
                </span>
                <span className="team-role-summary">{r.summary}</span>
              </th>
              <td>
                <select aria-label={`Modelo de ${r.name}`} value={now.model} disabled={disabled || !catalog} onChange={(e) => onChange(withModel(catalog, team, r.id, e.target.value))}>
                  {choices(catalog, r.id, now.model).map((m) => (
                    <option key={m.id} value={m.id}>
                      {m.listed ? m.id : `${m.id} (no figura en la lista)`}
                    </option>
                  ))}
                </select>
              </td>
              <td>
                <select aria-label={`Esfuerzo de ${r.name}`} value={now.effort} title={fixed ? "El modelo ya define el esfuerzo" : undefined} disabled={disabled || !catalog || fixed} onChange={(e) => onChange(withRole(team, r.id, { effort: e.target.value }))}>
                  {(efforts.includes(now.effort) ? efforts : [now.effort, ...efforts]).map((v) => (
                    <option key={v} value={v}>
                      {v}
                    </option>
                  ))}
                </select>
              </td>
            </tr>
          );
        })}
      </tbody>
    </table>
  );
}
