import type { ModelCatalog, RoleSpec, TeamRoles } from "./api";
import { byGroup, choices, effortFixed, effortsFor, sameRole, withEffort, withModel, type Choice } from "./teamRoles";

interface GridProps {
  roles: RoleSpec[];
  team: TeamRoles;
  /** What is installed today: rows that differ are marked. */
  base?: TeamRoles;
  catalog?: ModelCatalog;
  disabled?: boolean;
  onChange: (team: TeamRoles) => void;
}

function ModelOptionItem({ choice: c }: { choice: Choice }) {
  const note = c.older ? " (versión anterior)" : c.listed ? "" : " (no figura en la lista)";
  return <option value={c.id}>{c.name + note}</option>;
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
          const efforts = effortsFor(catalog, r.id, now.model);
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
                <select aria-label={`Modelo de ${r.name}`} value={now.model} title={now.model} disabled={disabled || !catalog} onChange={(e) => onChange(withModel(catalog, team, r.id, e.target.value))}>
                  {byGroup(choices(catalog, r.id, now.model)).map(({ group, items }) => {
                    const options = items.map((c) => <ModelOptionItem key={c.id} choice={c} />);
                    return group ? (
                      <optgroup key={group} label={group}>
                        {options}
                      </optgroup>
                    ) : (
                      options
                    );
                  })}
                </select>
              </td>
              <td>
                <select aria-label={`Esfuerzo de ${r.name}`} value={now.effort} title={fixed ? "El modelo ya define el esfuerzo" : undefined} disabled={disabled || !catalog || fixed} onChange={(e) => onChange(withEffort(catalog, team, r.id, e.target.value))}>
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
