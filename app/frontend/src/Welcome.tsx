import { useCallback, useEffect, useRef, useState } from "react";
import { errorMessage, type ModelCatalog, type ProfileApi, type ProfileClient, type ProfilePlan, type ProfilePreflight, type RoleSpec, type SavedTeam, type TeamRoles } from "./api";
import { TeamGrid } from "./Team";
import { baseTeam, modelName, teamByKey, teamKey, teamLabel, teamRequest } from "./teamRoles";

interface Props {
  api: ProfileApi;
  onClose: () => void;
  onAddProject: () => void;
}

type Step = "tools" | "team" | "review" | "done";
const steps: { id: Step; label: string }[] = [
  { id: "tools", label: "Herramientas" },
  { id: "team", label: "Equipo" },
  { id: "review", label: "Revisar" },
  { id: "done", label: "Listo" },
];

interface Prepared {
  plan?: ProfilePlan;
  error?: string;
}

type Outcome = { state: "pending" | "running" | "ok" | "failed"; log?: string };

/** Guided installation: nothing is written until the plans are confirmed. */
export function Welcome({ api, onClose, onAddProject }: Props) {
  const [step, setStep] = useState<Step>("tools");
  const [clients, setClients] = useState<ProfileClient[] | null>(null);
  const [roles, setRoles] = useState<RoleSpec[]>([]);
  const [preflight, setPreflight] = useState<ProfilePreflight | null>(null);
  const [selected, setSelected] = useState<string[]>([]);
  const [teams, setTeams] = useState<Record<string, TeamRoles>>({});
  const [catalogs, setCatalogs] = useState<Record<string, ModelCatalog>>({});
  const [saved, setSaved] = useState<Record<string, SavedTeam[]>>({});
  const [teamIndex, setTeamIndex] = useState(0);
  const [plans, setPlans] = useState<Record<string, Prepared>>({});
  const [outcomes, setOutcomes] = useState<Record<string, Outcome>>({});
  const [working, setWorking] = useState("");
  const [stage, setStage] = useState("");
  const [error, setError] = useState("");
  const heading = useRef<HTMLHeadingElement>(null);
  // Plans not applied yet: dropped when the person leaves.
  const tokens = useRef(new Set<string>());
  // Only the latest round of plans may change the screen.
  const round = useRef(0);

  const checkRequirements = useCallback(() => {
    setPreflight(null);
    api
      .preflight()
      .then(setPreflight)
      .catch((err) => setError(errorMessage(err)));
  }, [api]);

  useEffect(() => {
    let current = true;
    Promise.all([api.clients(), api.roles()])
      .then(([list, specs]) => {
        if (!current) return;
        setClients(list);
        setRoles(specs);
        setSelected(list.filter((c) => c.detected && !c.installed && !c.error).map((c) => c.id));
      })
      .catch((err) => current && setError(errorMessage(err)));
    checkRequirements();
    const off = api.onProgress((p) => setStage(p.label));
    return () => {
      current = false;
      off();
    };
  }, [api, checkRequirements]);

  const dropPlans = useCallback(() => {
    round.current++;
    for (const t of tokens.current) void api.discard(t);
    tokens.current.clear();
  }, [api]);
  useEffect(() => dropPlans, [dropPlans]);

  // Each step starts at its title, for the keyboard and the screen reader.
  const place = `${step}:${teamIndex}`;
  const firstPlace = useRef(place);
  useEffect(() => {
    if (place === firstPlace.current) return;
    firstPlace.current = "";
    heading.current?.focus();
  }, [place]);

  const chosen = (clients ?? []).filter((c) => selected.includes(c.id));
  const current = chosen[teamIndex];
  const currentId = step === "team" ? current?.id : undefined;
  const teamOf = (c: ProfileClient) => teams[c.id] ?? baseTeam(c);

  useEffect(() => {
    if (!currentId) return;
    let live = true;
    api
      .models(currentId)
      .then((c) => live && setCatalogs((m) => ({ ...m, [currentId]: c })))
      .catch((err) => live && setError(errorMessage(err)));
    api
      .saved(currentId)
      .then((s) => live && setSaved((m) => ({ ...m, [currentId]: s })))
      .catch((err) => live && setError(errorMessage(err)));
    return () => {
      live = false;
    };
  }, [api, currentId]);

  const ready = preflight !== null && preflight.powerShellOK && preflight.pythonOK;

  function go(next: Step) {
    setError("");
    setStep(next);
  }

  async function prepareOne(c: ProfileClient, adoptGentle: boolean, mine: number) {
    setWorking(`Preparando el plan de ${c.name}…`);
    let result: Prepared;
    try {
      const plan = await api.prepare({ ...teamRequest(c, "install", teamOf(c)), adoptGentle });
      if (mine !== round.current) {
        if (plan.token) void api.discard(plan.token);
        return false;
      }
      if (plan.token) tokens.current.add(plan.token);
      result = { plan };
    } catch (err) {
      if (mine !== round.current) return false;
      result = { error: errorMessage(err) };
    }
    setPlans((m) => ({ ...m, [c.id]: result }));
    return true;
  }

  /** One plan per tool, one after another: the Manager runs one operation at a time. */
  async function prepareAll(list: ProfileClient[]) {
    dropPlans();
    const mine = round.current;
    setPlans({});
    go("review");
    for (const c of list) if (!(await prepareOne(c, false, mine))) return;
    setWorking("");
  }

  async function prepareAgain(c: ProfileClient, adoptGentle: boolean) {
    if (await prepareOne(c, adoptGentle, round.current)) setWorking("");
  }

  const pending = chosen.filter((c) => outcomes[c.id]?.state !== "ok");

  async function install() {
    const list = pending;
    setOutcomes((m) => ({ ...m, ...Object.fromEntries(list.map((c) => [c.id, { state: "pending" } as Outcome])) }));
    go("done");
    for (const c of list) {
      const token = plans[c.id]?.plan?.token;
      if (!token) break;
      setStage("");
      setWorking(`Instalando en ${c.name}…`);
      setOutcomes((m) => ({ ...m, [c.id]: { state: "running" } }));
      tokens.current.delete(token);
      try {
        const log = await api.apply(token);
        setOutcomes((m) => ({ ...m, [c.id]: { state: "ok", log } }));
      } catch (err) {
        setOutcomes((m) => ({ ...m, [c.id]: { state: "failed", log: errorMessage(err) } }));
        break; // the rest stays untouched until the person decides
      }
    }
    setWorking("");
    setStage("");
  }

  const stepIndex = steps.findIndex((s) => s.id === step);
  const failed = chosen.find((c) => outcomes[c.id]?.state === "failed");
  const allPlanned = pending.length > 0 && pending.every((c) => plans[c.id]?.plan?.token);

  return (
    <section className="welcome" aria-labelledby="welcome-title">
      <ol className="welcome-steps" aria-label="Pasos">
        {steps.map((s, i) => (
          <li key={s.id} aria-current={i === stepIndex ? "step" : undefined} className={i < stepIndex ? "past" : undefined}>
            {i + 1} {s.label}
          </li>
        ))}
      </ol>
      {error && (
        <div role="alert" className="alert">
          {error}
        </div>
      )}

      {step === "tools" && (
        <>
          <h1 id="welcome-title" ref={heading} tabIndex={-1}>
            ¿Con qué herramienta trabajás?
          </h1>
          <p className="welcome-lead">Chuli agrega un equipo de agentes con roles y una forma de trabajo a la herramienta de IA que ya usás.</p>
          {clients === null ? (
            !error && <p className="muted">Buscando herramientas…</p>
          ) : (
            <fieldset className="welcome-tools">
              <legend className="sr-only">Herramientas</legend>
              {clients.map((c) => {
                const off = c.installed !== "" || c.error !== "";
                return (
                  <label key={c.id} className={off ? "welcome-tool off" : "welcome-tool"}>
                    <input
                      type="checkbox"
                      checked={selected.includes(c.id)}
                      disabled={off}
                      onChange={(e) => setSelected((s) => (e.target.checked ? [...s, c.id] : s.filter((x) => x !== c.id)))}
                    />
                    <span className="welcome-tool-name">{c.name}</span>
                    <span className="welcome-tool-state">
                      {c.error
                        ? `No se pudo leer su perfil: ${c.error}`
                        : c.installed
                          ? `Ya tiene Chuli ${c.installed}. Podés cambiar su equipo desde Perfil de Chuli.`
                          : c.detected
                            ? "Encontrada en este equipo"
                            : "No la encontramos. Podés preparar el perfil igual."}
                    </span>
                  </label>
                );
              })}
            </fieldset>
          )}
          <Requirements preflight={preflight} onCheck={checkRequirements} />
          <div className="welcome-actions">
            <button
              type="button"
              className="primary"
              disabled={!ready || chosen.length === 0}
              onClick={() => {
                setTeamIndex(0);
                go("team");
              }}
            >
              Elegir el equipo
            </button>
            <button type="button" className="ghost" onClick={onClose}>
              Ahora no, ir a proyectos
            </button>
          </div>
        </>
      )}

      {step === "team" && current && (
        <>
          <h1 id="welcome-title" ref={heading} tabIndex={-1}>
            Equipo para {current.name}
            {chosen.length > 1 && <span className="welcome-count"> ({teamIndex + 1} de {chosen.length})</span>}
          </h1>
          <p className="welcome-lead">Cada rol usa un modelo. Los más capaces rinden en diseño y revisión; los rápidos alcanzan para explorar.</p>
          <TeamStep
            key={current.id}
            client={current}
            roles={roles}
            saved={saved[current.id] ?? []}
            catalog={catalogs[current.id]}
            team={teamOf(current)}
            onChange={(team) => setTeams((m) => ({ ...m, [current.id]: team }))}
          />
          <div className="welcome-actions">
            {teamIndex + 1 < chosen.length ? (
              <button type="button" className="primary" onClick={() => setTeamIndex(teamIndex + 1)}>
                Seguir con {chosen[teamIndex + 1].name}
              </button>
            ) : (
              <button type="button" className="primary" onClick={() => void prepareAll(chosen)}>
                Revisar la instalación
              </button>
            )}
            <button type="button" onClick={() => (teamIndex > 0 ? setTeamIndex(teamIndex - 1) : go("tools"))}>
              Atrás
            </button>
          </div>
        </>
      )}

      {step === "review" && (
        <>
          <h1 id="welcome-title" ref={heading} tabIndex={-1}>
            Revisá antes de instalar
          </h1>
          <p className="welcome-lead">Todavía no cambió nada. Chuli define estos modelos aunque ya hubieras elegido otros, y guarda un respaldo de lo que reemplaza.</p>
          {pending.map((c) => {
            const p = plans[c.id];
            return (
              <section key={c.id} aria-label={`Plan para ${c.name}`} className="profile-plan">
                <p>
                  <strong>{c.name}</strong>
                  {p?.plan?.token && ` · Chuli ${p.plan.version} · ${teamLabel(c, saved[c.id] ?? [], teamOf(c))}`}
                </p>
                <p className="path">{c.home}</p>
                {!p && <p className="muted">Preparando…</p>}
                {p?.error && (
                  <>
                    <p role="alert" className="welcome-error">
                      No se pudo preparar: {p.error}
                    </p>
                    <button type="button" disabled={working !== ""} onClick={() => void prepareAgain(c, false)}>
                      Reintentar
                    </button>
                  </>
                )}
                {p?.plan?.gentleConflict && (
                  <>
                    <p>{p.plan.message}</p>
                    <button type="button" disabled={working !== ""} onClick={() => void prepareAgain(c, true)}>
                      Respaldar Gentle y ver el plan
                    </button>
                  </>
                )}
                {p?.plan?.adopt && p.plan.token && <p className="notice">Este plan respalda el orquestador de Gentle y deja a Chuli en su lugar.</p>}
                {p?.plan && (
                  <details>
                    <summary>Detalle técnico</summary>
                    <pre>{p.plan.preview}</pre>
                  </details>
                )}
              </section>
            );
          })}
          <p role="status" className="profile-busy">
            {working}
          </p>
          <div className="welcome-actions">
            <button type="button" className="primary" disabled={!allPlanned || working !== ""} onClick={() => void install()}>
              Instalar en {pending.length === 1 ? pending[0].name : `${pending.length} herramientas`}
            </button>
            <button
              type="button"
              onClick={() => {
                dropPlans();
                setWorking("");
                go("team");
              }}
            >
              Atrás
            </button>
          </div>
        </>
      )}

      {step === "done" && (
        <>
          <h1 id="welcome-title" ref={heading} tabIndex={-1}>
            {working ? "Instalando" : failed ? "La instalación quedó incompleta" : "Tu equipo está listo"}
          </h1>
          <p role="status" className="profile-busy">
            {working}
            {working && stage && <span> {stage}</span>}
          </p>
          <ul className="welcome-results">
            {chosen.map((c) => {
              const o = outcomes[c.id];
              return (
                <li key={c.id}>
                  <strong>{c.name}</strong>
                  <span className={`welcome-${o?.state}`}>
                    {o?.state === "ok" ? "✓ Instalado" : o?.state === "failed" ? "✕ Falló" : o?.state === "running" ? "Instalando…" : working ? "En espera" : "No se intentó"}
                  </span>
                  {o?.log && (
                    <details open={o.state === "failed"}>
                      <summary>{o.state === "failed" ? "Motivo" : "Registro"}</summary>
                      <pre>{o.log}</pre>
                    </details>
                  )}
                </li>
              );
            })}
          </ul>
          {!working && !failed && <p>Abrí una sesión nueva en la herramienta para que tome los cambios. Después sumá un proyecto para ver sus documentos, tableros y sesiones.</p>}
          {!working && (
            <div className="welcome-actions">
              {failed ? (
                <button type="button" className="primary" onClick={() => void prepareAll(pending)}>
                  Revisar y reintentar
                </button>
              ) : (
                <button type="button" className="primary" onClick={onAddProject}>
                  Agregar un proyecto
                </button>
              )}
              <button type="button" onClick={onClose}>
                {failed ? "Seguir sin terminar" : "Cerrar la guía"}
              </button>
            </div>
          )}
        </>
      )}
    </section>
  );
}

function Requirements({ preflight: p, onCheck }: { preflight: ProfilePreflight | null; onCheck: () => void }) {
  if (!p)
    return (
      <p role="status" className="muted">
        Comprobando requisitos…
      </p>
    );
  if (p.powerShellOK && p.pythonOK) return <p className="welcome-ready">✓ Este equipo tiene lo necesario para instalar.</p>;
  return (
    <div role="alert" className="welcome-missing">
      <p>
        <strong>Falta algo para poder instalar</strong>
      </p>
      <ul>
        {!p.powerShellOK && <li>PowerShell: Chuli lo usa para copiar y respaldar archivos. En Linux y macOS se instala aparte.</li>}
        {!p.pythonOK && <li>Python 3.11 o posterior: se descarga desde python.org.</li>}
      </ul>
      {p.detail && <p className="muted">{p.detail}</p>}
      <button type="button" onClick={onCheck}>
        Volver a comprobar
      </button>
    </div>
  );
}

interface TeamStepProps {
  client: ProfileClient;
  roles: RoleSpec[];
  saved: SavedTeam[];
  catalog?: ModelCatalog;
  team: TeamRoles;
  onChange: (team: TeamRoles) => void;
}

function TeamStep({ client: c, roles, saved, catalog, team, onChange }: TeamStepProps) {
  const key = teamKey(c, saved, team);
  const [custom, setCustom] = useState(key === "");
  const options = [
    ...c.presets.map((p) => ({ key: `preset:${p.id}`, name: p.name, about: p.description, roles: p.roles })),
    ...saved.map((s) => ({ key: `saved:${s.name}`, name: s.name, about: "Perfil propio", roles: s.roles })),
  ];
  return (
    <>
      <fieldset className="team-cards">
        <legend className="sr-only">Equipo</legend>
        {options.map((o) => (
          <label key={o.key} className="team-card">
            <span className="team-card-name">
              <input
                type="radio"
                name={`team-${c.id}`}
                checked={!custom && key === o.key}
                onChange={() => {
                  setCustom(false);
                  onChange(teamByKey(c, saved, o.key) ?? team);
                }}
              />
              {o.name}
            </span>
            {o.about && <span className="team-card-about">{o.about}</span>}
            <span className="team-card-roles">
              {roles.map((r) => (
                <span key={r.id}>
                  <span>{r.name.split(" · ")[0]}</span> <span title={o.roles[r.id]?.model}>{modelName(catalog, r.id, o.roles[r.id]?.model ?? "")}</span>
                </span>
              ))}
            </span>
          </label>
        ))}
        <label className="team-card">
          <span className="team-card-name">
            <input type="radio" name={`team-${c.id}`} checked={custom} onChange={() => setCustom(true)} />
            Armar el mío
          </span>
          <span className="team-card-about">Elegís modelo y esfuerzo de cada rol, partiendo del equipo marcado.</span>
        </label>
      </fieldset>
      {custom && (
        <>
          <TeamGrid roles={roles} team={team} catalog={catalog} onChange={onChange} />
          <p className="team-note">{catalog ? `Lista de modelos: ${catalog.source}.` : "Leyendo la lista de modelos…"}</p>
        </>
      )}
    </>
  );
}
