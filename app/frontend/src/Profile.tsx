import { useCallback, useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { errorMessage, type DoctorReport, type ModelCatalog, type ProfileApi, type ProfileClient, type ProfilePlan, type ProfileRequest, type RoleSpec, type SavedTeam, type TeamRoles } from "./api";
import { TeamGrid } from "./Team";
import { ToolsPanel } from "./Tools";
import { baseTeam, changedRoles, modelName, teamByKey, teamFromText, teamKey, teamLabel, teamRequest, teamToText } from "./teamRoles";

interface Props {
  api: ProfileApi;
  /** Opens the first-run guide again. */
  onOpenGuide?: () => void;
  /** Changes when something else installed a profile. */
  reloadKey?: number;
  /** After a change was applied. */
  onApplied?: () => void;
}

interface Review {
  client: ProfileClient;
  req: ProfileRequest;
  plan: ProfilePlan;
  /** The roles this plan changes, in words. */
  changes: string[];
}

function summary(r: Review): string {
  switch (r.req.action) {
    case "rollback":
      return "Revertir a la instalación anterior del perfil.";
    case "models":
      return `Cambiar los modelos sin cambiar la versión (${r.plan.version}).`;
    case "update":
      return `Actualizar a ${r.plan.version} con los modelos que ya tenés.`;
    default:
      return `Instalar ${r.plan.version}.`;
  }
}

export function ProfileView({ api, onOpenGuide, reloadKey, onApplied }: Props) {
  const [clients, setClients] = useState<ProfileClient[] | null>(null);
  const [roles, setRoles] = useState<RoleSpec[]>([]);
  const [activeId, setActiveId] = useState<string | null>(null);
  const [catalogs, setCatalogs] = useState<Record<string, ModelCatalog>>({});
  const [saved, setSaved] = useState<Record<string, SavedTeam[]>>({});
  const [drafts, setDrafts] = useState<Record<string, TeamRoles>>({});
  const [busy, setBusy] = useState<string | null>(null);
  const [stage, setStage] = useState("");
  const [review, setReview] = useState<Review | null>(null);
  const [result, setResult] = useState<{ client: string; text: string; ok: boolean } | null>(null);
  const [doctor, setDoctor] = useState<{ client: ProfileClient; report: DoctorReport } | null>(null);
  const [error, setError] = useState<string | null>(null);
  const tabs = useRef<Record<string, HTMLButtonElement | null>>({});

  const load = useCallback(
    () =>
      api
        .clients()
        .then(setClients)
        .catch((err) => setError(errorMessage(err))),
    [api],
  );
  useEffect(() => {
    void load();
  }, [load, reloadKey]);
  useEffect(() => {
    api
      .roles()
      .then(setRoles)
      .catch((err) => setError(errorMessage(err)));
    return api.onProgress((p) => setStage(p.label));
  }, [api]);

  const active = clients?.find((c) => c.id === activeId) ?? clients?.[0] ?? null;
  const id = active?.id;

  const loadSaved = useCallback(
    async (client: string) => {
      const list = await api.saved(client);
      setSaved((m) => ({ ...m, [client]: list }));
    },
    [api],
  );
  useEffect(() => {
    if (!id) return;
    let current = true;
    api
      .models(id)
      .then((c) => current && setCatalogs((m) => ({ ...m, [id]: c })))
      .catch((err) => current && setError(errorMessage(err)));
    loadSaved(id).catch((err) => current && setError(errorMessage(err)));
    return () => {
      current = false;
    };
  }, [api, id, loadSaved]);

  function onTabKey(e: KeyboardEvent) {
    if (!clients || !active) return;
    const i = clients.indexOf(active);
    const next =
      e.key === "ArrowRight" ? (i + 1) % clients.length
      : e.key === "ArrowLeft" ? (i - 1 + clients.length) % clients.length
      : e.key === "Home" ? 0
      : e.key === "End" ? clients.length - 1
      : -1;
    if (next < 0) return;
    e.preventDefault();
    setActiveId(clients[next].id);
    tabs.current[clients[next].id]?.focus();
  }

  function setDraft(client: string, team: TeamRoles | null) {
    setDrafts(({ [client]: _old, ...rest }) => (team ? { ...rest, [client]: team } : rest));
  }

  async function prepare(client: ProfileClient, req: ProfileRequest, changes: string[]) {
    setError(null);
    setResult(null);
    setDoctor(null);
    setBusy("Preparando el plan…");
    try {
      const plan = await api.prepare(req);
      setReview({ client, req, plan, changes });
    } catch (err) {
      setReview(null);
      setError(errorMessage(err));
    } finally {
      setBusy(null);
    }
  }

  function start(client: ProfileClient, req: ProfileRequest, changes: string[] = []) {
    if (review?.plan.token) void api.discard(review.plan.token);
    void prepare(client, req, changes);
  }

  function cancel() {
    if (review?.plan.token) void api.discard(review.plan.token);
    setReview(null);
  }

  async function confirm() {
    if (!review?.plan.token) return;
    const { client, plan, req } = review;
    setReview(null);
    setStage("");
    setBusy("Aplicando…");
    try {
      const log = await api.apply(plan.token);
      // Read the new state first: dropping the draft would show the old team.
      await load();
      if (req.action !== "update") setDraft(client.id, null);
      setResult({ client: client.id, text: log, ok: true });
      onApplied?.();
    } catch (err) {
      await load();
      setResult({ client: client.id, text: errorMessage(err), ok: false });
    } finally {
      setBusy(null);
      setStage("");
    }
  }

  async function applyTool(client: string, token: string) {
    setError(null);
    setResult(null);
    setDoctor(null);
    setStage("");
    setBusy("Aplicando…");
    try {
      setResult({ client, text: await api.applyTool(token), ok: true });
    } catch (err) {
      setResult({ client, text: errorMessage(err), ok: false });
    } finally {
      setBusy(null);
    }
  }

  async function diagnose(client: ProfileClient) {
    setError(null);
    setResult(null);
    cancel();
    setBusy("Diagnosticando…");
    try {
      setDoctor({ client, report: await api.doctor(client.id) });
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(null);
    }
  }

  if (clients === null && !error) return <p className="muted">Leyendo los perfiles…</p>;

  return (
    <div className="profile">
      <div className="profile-intro">
        <p className="muted">Elegí qué modelo usa cada rol. Antes de cambiar una herramienta vas a ver el plan y confirmarlo.</p>
        {onOpenGuide && (
          <button type="button" className="ghost" onClick={onOpenGuide}>
            Abrir la guía
          </button>
        )}
      </div>
      {busy && (
        <p role="status" className="profile-busy">
          {busy}
          {stage && <span> {stage}</span>}
        </p>
      )}
      {error && (
        <div role="alert" className="alert">
          {error}
        </div>
      )}
      {result && active && result.client !== active.id && (
        <p role={result.ok ? "status" : "alert"} className={result.ok ? "notice-elsewhere" : "notice-elsewhere alert"}>
          {clients?.find((c) => c.id === result.client)?.name}: {result.ok ? "los cambios quedaron aplicados." : "la acción falló."}
          <button type="button" onClick={() => setActiveId(result.client)}>
            Ver resultado
          </button>
        </p>
      )}
      {clients && active && (
        <>
          <div role="tablist" aria-label="Herramienta" className="tabs" onKeyDown={onTabKey}>
            {clients.map((c) => (
              <button
                key={c.id}
                ref={(el) => {
                  tabs.current[c.id] = el;
                }}
                type="button"
                role="tab"
                id={`profile-tab-${c.id}`}
                aria-selected={c.id === active.id}
                aria-controls="profile-panel"
                tabIndex={c.id === active.id ? 0 : -1}
                onClick={() => setActiveId(c.id)}
              >
                {c.name}
              </button>
            ))}
          </div>
          <div role="tabpanel" id="profile-panel" aria-labelledby={`profile-tab-${active.id}`}>
            <ClientPanel
              key={active.id}
              client={active}
              clients={clients.map((c) => c.id)}
              roles={roles}
              catalog={catalogs[active.id]}
              saved={saved[active.id] ?? []}
              draft={drafts[active.id]}
              onDraft={(team) => setDraft(active.id, team)}
              busy={busy !== null}
              review={review?.client.id === active.id ? review : null}
              onStart={(req, changes) => start(active, req, changes)}
              onAdopt={(r) => void prepare(active, { ...r.req, adoptGentle: true }, r.changes)}
              onConfirm={() => void confirm()}
              onCancel={cancel}
              onDiagnose={() => void diagnose(active)}
              onSave={async (name, team, replace) => {
                await api.saveTeam(active.id, name, team, replace);
                await loadSaved(active.id);
              }}
              onDelete={async (name) => {
                await api.deleteTeam(active.id, name);
                await loadSaved(active.id);
              }}
              tools={(locked) => <ToolsPanel api={api} client={active} disabled={locked} onApply={(token) => applyTool(active.id, token)} />}
            >
              {result?.client === active.id && (
                <div className={result.ok ? "profile-result" : "profile-result alert"} role={result.ok ? "status" : "alert"}>
                  <p>{result.ok ? "Listo. Abrí una sesión nueva en la herramienta para usar los cambios." : "La acción falló:"}</p>
                  <details open={!result.ok}>
                    <summary>Registro</summary>
                    <pre>{result.text}</pre>
                  </details>
                </div>
              )}
              {doctor?.client.id === active.id && (
                <section aria-label={`Diagnóstico de ${active.name}`} className="profile-plan">
                  {doctor.report.error && <p className="notice">El diagnóstico encontró problemas: {doctor.report.error}</p>}
                  <pre>{doctor.report.output}</pre>
                </section>
              )}
            </ClientPanel>
          </div>
        </>
      )}
    </div>
  );
}

interface PanelProps {
  client: ProfileClient;
  clients: string[];
  roles: RoleSpec[];
  catalog?: ModelCatalog;
  saved: SavedTeam[];
  draft?: TeamRoles;
  onDraft: (team: TeamRoles | null) => void;
  busy: boolean;
  review: Review | null;
  onStart: (req: ProfileRequest, changes?: string[]) => void;
  onAdopt: (review: Review) => void;
  onConfirm: () => void;
  onCancel: () => void;
  onDiagnose: () => void;
  onSave: (name: string, team: TeamRoles, replace: boolean) => Promise<void>;
  onDelete: (name: string) => Promise<void>;
  /** Connections and skills; locked while something else is going on. */
  tools: (locked: boolean) => React.ReactNode;
  children?: React.ReactNode;
}

function ClientPanel({ client: c, clients, roles, catalog, saved, draft, onDraft, busy, review, onStart, onAdopt, onConfirm, onCancel, onDiagnose, onSave, onDelete, tools, children }: PanelProps) {
  const base = baseTeam(c);
  const team = draft ?? base;
  const changed = changedRoles(roles, base, team);
  const key = teamKey(c, saved, team);
  // The plan on screen describes this team: editing it needs a new plan.
  const locked = busy || review !== null;

  function apply() {
    const lines = changed.map((r) => `${r.name}: ${modelName(catalog, r.id, team[r.id].model)} · ${team[r.id].effort}`);
    onStart(teamRequest(c, c.installed ? "models" : "install", team), lines);
  }

  return (
    <section aria-label={c.name} className="profile-client">
      <header>
        <h2>{c.name}</h2>
        <p className="path">{c.home}</p>
        <p className={c.installed ? "profile-version" : "profile-version muted"}>{c.installed ? `Versión instalada: ${c.installed}` : "No instalado"}</p>
        {c.error && <p className="notice">{c.error}</p>}
      </header>

      <div className="team-head">
        <label>
          Equipo
          <select
            value={key}
            disabled={locked}
            onChange={(e) => {
              const next = teamByKey(c, saved, e.target.value);
              if (next) onDraft(next);
            }}
          >
            {key === "" && <option value="">Equipo propio</option>}
            <optgroup label="Incluidos">
              {c.presets.map((p) => (
                <option key={p.id} value={`preset:${p.id}`}>
                  {p.name}
                </option>
              ))}
            </optgroup>
            {saved.length > 0 && (
              <optgroup label="Tus perfiles">
                {saved.map((s) => (
                  <option key={s.name} value={`saved:${s.name}`}>
                    {s.name}
                  </option>
                ))}
              </optgroup>
            )}
          </select>
        </label>
        <p className="muted">{catalog ? `Lista de modelos: ${catalog.source}.` : "Leyendo la lista de modelos…"}</p>
      </div>
      {roles.length > 0 && <TeamGrid roles={roles} team={team} base={c.installed ? base : undefined} catalog={catalog} disabled={locked} onChange={onDraft} />}
      {c.installed && (
        <p className="team-note">
          {Object.keys(c.roles).length > 0
            ? "Es lo que Chuli registró al instalar. Si cambiaste un modelo a mano en la herramienta, puede diferir."
            : "Esta instalación no registró modelos por rol. Se muestra el equipo predeterminado."}
        </p>
      )}

      <div className="profile-actions">
        {c.installed ? (
          <button type="button" className={changed.length > 0 ? "primary" : undefined} disabled={locked || changed.length === 0} onClick={apply}>
            {changed.length === 0 ? "Sin cambios" : changed.length === 1 ? "Revisar 1 cambio" : `Revisar ${changed.length} cambios`}
          </button>
        ) : (
          <button type="button" className="primary" disabled={locked} onClick={apply}>
            Instalar
          </button>
        )}
        {draft && changed.length > 0 && (
          <button type="button" disabled={locked} onClick={() => onDraft(null)}>
            Descartar
          </button>
        )}
        <SavedActions key={key} current={key} team={team} saved={saved} disabled={locked} onSave={onSave} onDelete={onDelete} />
      </div>
      {roles.length > 0 && (
        <TeamText key={`text-${c.id}`} text={teamToText(c.id, roles, team)} disabled={locked} onUse={(text) => onDraft(teamFromText(text, c, clients, roles))} />
      )}

      {review && (
        <PlanReview client={c} review={review} team={teamLabel(c, saved, team)} disabled={busy} onAdopt={() => onAdopt(review)} onConfirm={onConfirm} onCancel={onCancel} />
      )}
      {children}

      {tools(locked)}

      <section aria-label={`Mantenimiento de ${c.name}`} className="profile-maintenance">
        <h3>Mantenimiento</h3>
        <div className="profile-actions">
          {c.installed && (
            <button type="button" className={changed.length > 0 ? undefined : "primary"} disabled={busy} onClick={() => onStart({ client: c.id, action: "update", preset: "", adoptGentle: false })}>
              Actualizar
            </button>
          )}
          <button type="button" disabled={busy || !c.installed} onClick={onDiagnose}>
            Diagnosticar
          </button>
          {c.installed && (
            <button type="button" className="danger" disabled={busy} onClick={() => onStart({ client: c.id, action: "rollback", preset: "", adoptGentle: false })}>
              Revertir
            </button>
          )}
        </div>
      </section>
    </section>
  );
}

/** Passes a team between people as text. Using one only fills the grid: applying or saving it is still a separate step. */
function TeamText({ text, disabled, onUse }: { text: string; disabled: boolean; onUse: (text: string) => void }) {
  const [pasted, setPasted] = useState("");
  const [note, setNote] = useState<{ ok: boolean; text: string } | null>(null);
  const shown = useRef<HTMLTextAreaElement>(null);

  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      setNote({ ok: true, text: "Copiado. Quien lo reciba lo pega en este mismo lugar." });
    } catch {
      shown.current?.select();
      setNote({ ok: false, text: "No se pudo copiar solo: el texto quedó seleccionado, copialo con Ctrl C." });
    }
  }

  function use() {
    try {
      onUse(pasted);
      setPasted("");
      setNote({ ok: true, text: "El equipo quedó en la grilla. Revisalo antes de aplicarlo o guardarlo." });
    } catch (err) {
      setNote({ ok: false, text: errorMessage(err) });
    }
  }

  return (
    <details className="team-text">
      <summary>Compartir o traer un equipo</summary>
      <div className="team-text-sides">
        <div>
          <label>
            Equipo que se ve arriba
            <textarea ref={shown} readOnly rows={6} value={text} />
          </label>
          <button type="button" disabled={disabled} onClick={() => void copy()}>
            Copiar equipo
          </button>
        </div>
        <div>
          <label>
            Equipo recibido
            <textarea rows={6} value={pasted} disabled={disabled} spellCheck={false} placeholder="Pegá acá el texto que te pasaron" onChange={(e) => setPasted(e.target.value)} />
          </label>
          <button type="button" disabled={disabled || !pasted.trim()} onClick={use}>
            Usar este equipo
          </button>
        </div>
      </div>
      {note && <p role={note.ok ? "status" : "alert"}>{note.text}</p>}
    </details>
  );
}

interface SavedProps {
  current: string;
  team: TeamRoles;
  saved: SavedTeam[];
  disabled: boolean;
  onSave: (name: string, team: TeamRoles, replace: boolean) => Promise<void>;
  onDelete: (name: string) => Promise<void>;
}

/** Saving a team only writes Chuli's own list; replacing or deleting asks first. */
function SavedActions({ current, team, saved, disabled, onSave, onDelete }: SavedProps) {
  const [mode, setMode] = useState<"" | "name" | "replace" | "delete">("");
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [working, setWorking] = useState(false);
  const own = current.startsWith("saved:") ? current.slice("saved:".length) : "";

  async function run(action: () => Promise<void>) {
    setWorking(true);
    setError("");
    try {
      await action();
      setMode("");
      setName("");
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setWorking(false);
    }
  }

  function submit(e: FormEvent) {
    e.preventDefault();
    const clean = name.trim();
    if (!clean) return;
    if (mode !== "replace" && saved.some((s) => s.name.toLowerCase() === clean.toLowerCase())) {
      setMode("replace");
      return;
    }
    void run(() => onSave(clean, team, mode === "replace"));
  }

  if (mode === "delete")
    return (
      <div className="confirm" role="group" aria-label="Confirmar borrar perfil">
        <p>
          Se borra <strong>{own}</strong> de tus perfiles. La herramienta conserva los modelos que tiene.
        </p>
        <button type="button" className="danger" disabled={working} onClick={() => void run(() => onDelete(own))}>
          Borrar perfil
        </button>
        <button type="button" onClick={() => setMode("")}>
          Cancelar
        </button>
        {error && <p role="alert">{error}</p>}
      </div>
    );
  if (mode)
    return (
      <form className="team-save" onSubmit={submit}>
        <label>
          Nombre del perfil
          <input
            autoFocus
            type="text"
            maxLength={49}
            value={name}
            onChange={(e) => {
              setName(e.target.value);
              setMode("name");
            }}
          />
        </label>
        <button type="submit" disabled={working || !name.trim()}>
          {mode === "replace" ? "Reemplazar" : "Guardar"}
        </button>
        <button
          type="button"
          onClick={() => {
            setMode("");
            setError("");
          }}
        >
          Cancelar
        </button>
        {mode === "replace" && <p role="alert">Ya tenés un perfil con ese nombre. Reemplazarlo pierde el equipo anterior.</p>}
        {error && <p role="alert">{error}</p>}
      </form>
    );
  return own ? (
    <button type="button" disabled={disabled} onClick={() => setMode("delete")}>
      Borrar perfil…
    </button>
  ) : current === "" ? (
    <button type="button" disabled={disabled} onClick={() => setMode("name")}>
      Guardar como perfil propio
    </button>
  ) : null;
}

interface ReviewProps {
  client: ProfileClient;
  review: Review;
  team: string;
  disabled: boolean;
  onAdopt: () => void;
  onConfirm: () => void;
  onCancel: () => void;
}

function PlanReview({ client, review, team, disabled, onAdopt, onConfirm, onCancel }: ReviewProps) {
  const { req, plan, changes } = review;
  const risk = req.action === "rollback";
  return (
    <section aria-label={`Plan para ${client.name}`} className={risk ? "profile-plan risk" : "profile-plan"}>
      {plan.gentleConflict ? (
        <p>
          <strong>{plan.message}</strong>
        </p>
      ) : (
        <>
          <p>
            <strong>{summary(review)}</strong> Nada cambia hasta que confirmes.
          </p>
          {req.action === "models" && (
            <ul className="team-changes">
              {changes.map((line) => (
                <li key={line}>{line}</li>
              ))}
            </ul>
          )}
          {req.action === "models" && <p>Chuli vuelve a escribir sus agentes. Si editaste alguno a mano, esa edición queda sólo en el respaldo.</p>}
          {req.action === "install" && <p>Equipo: {team}. Define estos modelos aunque ya hubieras elegido otros en la herramienta; queda un respaldo.</p>}
          {risk && <p className="notice">Revertir reemplaza el perfil actual por la instalación anterior.</p>}
          {plan.adopt && <p className="notice">Este plan respalda el orquestador de Gentle y deja a Chuli en su lugar.</p>}
        </>
      )}
      <details>
        <summary>Detalle técnico</summary>
        <pre>{plan.preview}</pre>
      </details>
      {plan.gentleConflict ? (
        <button type="button" disabled={disabled} onClick={onAdopt}>
          Revisar plan con adopción
        </button>
      ) : (
        <button type="button" className={risk ? "danger" : "primary"} disabled={disabled} onClick={onConfirm}>
          Confirmar y aplicar
        </button>
      )}
      <button type="button" disabled={disabled} onClick={onCancel}>
        Cancelar
      </button>
    </section>
  );
}
