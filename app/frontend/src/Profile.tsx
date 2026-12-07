import { useCallback, useEffect, useState } from "react";
import { errorMessage, type DoctorReport, type ProfileApi, type ProfileClient, type ProfilePlan, type ProfileRequest } from "./api";

interface Props {
  api: ProfileApi;
}

interface Review {
  client: ProfileClient;
  req: ProfileRequest;
  plan: ProfilePlan;
}

function summary(r: Review): string {
  if (r.req.action === "rollback") return "Revertir a la instalación anterior del perfil.";
  const verb = r.req.action === "update" ? "Actualizar" : "Instalar";
  const preset = r.plan.preset ? ` con el preset ${r.plan.preset}` : "";
  return `${verb} a ${r.plan.version}${preset}.`;
}

export function ProfileView({ api }: Props) {
  const [clients, setClients] = useState<ProfileClient[] | null>(null);
  const [presets, setPresets] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState<string | null>(null);
  const [review, setReview] = useState<Review | null>(null);
  const [result, setResult] = useState<{ client: string; text: string; ok: boolean } | null>(null);
  const [doctor, setDoctor] = useState<{ client: ProfileClient; report: DoctorReport } | null>(null);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(() => {
    api
      .clients()
      .then(setClients)
      .catch((err) => setError(errorMessage(err)));
  }, [api]);
  useEffect(load, [load]);

  // "" is `chuli` without --preset: an installed profile keeps its preset and
  // models; a new one gets the client's default.
  const presetFor = (c: ProfileClient) => presets[c.id] ?? "";

  async function prepare(client: ProfileClient, req: ProfileRequest) {
    setError(null);
    setResult(null);
    setDoctor(null);
    setBusy("Preparando el plan…");
    try {
      const plan = await api.prepare(req);
      setReview({ client, req, plan });
    } catch (err) {
      setReview(null);
      setError(errorMessage(err));
    } finally {
      setBusy(null);
    }
  }

  function start(client: ProfileClient, action: ProfileRequest["action"]) {
    if (review?.plan.token) void api.discard(review.plan.token);
    void prepare(client, { client: client.id, action, preset: action === "rollback" ? "" : presetFor(client), adoptGentle: false });
  }

  function cancel() {
    if (review?.plan.token) void api.discard(review.plan.token);
    setReview(null);
  }

  async function confirm() {
    if (!review?.plan.token) return;
    const { client, plan } = review;
    setReview(null);
    setBusy("Aplicando…");
    try {
      const log = await api.apply(plan.token);
      setResult({ client: client.id, text: log, ok: true });
    } catch (err) {
      setResult({ client: client.id, text: errorMessage(err), ok: false });
    } finally {
      setBusy(null);
      load();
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
      <p className="muted">
        Las mismas acciones que <code>chuli</code>: cada cambio muestra primero su plan y se aplica solo cuando lo confirmás. Instala y
        actualiza desde las releases oficiales.
      </p>
      {busy && (
        <p role="status" className="profile-busy">
          {busy}
        </p>
      )}
      {error && (
        <div role="alert" className="alert">
          {error}
        </div>
      )}
      {(clients ?? []).map((c) => {
        const disabled = busy !== null;
        const mine = review?.client.id === c.id ? review : null;
        return (
          <section key={c.id} aria-label={c.name} className="profile-client">
            <header>
              <h2>{c.name}</h2>
              <p className="path">{c.home}</p>
              <p className={c.installed ? "profile-version" : "profile-version muted"}>{c.installed ? `Versión instalada: ${c.installed}` : "No instalado"}</p>
              {c.error && <p className="notice">{c.error}</p>}
            </header>
            <div className="profile-actions">
              <label>
                Preset
                <select value={presetFor(c)} disabled={disabled} onChange={(e) => setPresets((m) => ({ ...m, [c.id]: e.target.value }))}>
                  <option value="">{c.installed ? "Conservar el actual" : "Predeterminado del cliente"}</option>
                  {c.presets.map((p) => (
                    <option key={p.id} value={p.id} title={p.description}>
                      {p.name}
                    </option>
                  ))}
                </select>
              </label>
              <button type="button" className="primary" disabled={disabled} onClick={() => start(c, c.installed ? "update" : "install")}>
                {c.installed ? "Actualizar" : "Instalar"}
              </button>
              <button type="button" disabled={disabled} onClick={() => void diagnose(c)}>
                Diagnosticar
              </button>
              {c.installed && (
                <button type="button" className="danger" disabled={disabled} onClick={() => start(c, "rollback")}>
                  Revertir
                </button>
              )}
            </div>

            {mine && (
              <section aria-label={`Plan para ${c.name}`} className={mine.req.action === "rollback" ? "profile-plan risk" : "profile-plan"}>
                {mine.plan.gentleConflict ? (
                  <>
                    <p>
                      <strong>{mine.plan.message}</strong>
                    </p>
                    <pre>{mine.plan.preview}</pre>
                    <button type="button" disabled={disabled} onClick={() => void prepare(c, { ...mine.req, adoptGentle: true })}>
                      Revisar plan con adopción
                    </button>
                    <button type="button" onClick={cancel}>
                      Cancelar
                    </button>
                  </>
                ) : (
                  <>
                    <p>
                      <strong>{summary(mine)}</strong> Nada cambia hasta que confirmes.
                    </p>
                    {mine.req.action === "rollback" && (
                      <p className="notice">Revertir reemplaza el perfil actual por la instalación anterior.</p>
                    )}
                    {mine.plan.adopt && <p className="notice">Este plan respalda el orquestador de Gentle y deja a Chuli en su lugar.</p>}
                    <pre>{mine.plan.preview}</pre>
                    <button
                      type="button"
                      className={mine.req.action === "rollback" ? "danger" : "primary"}
                      disabled={disabled}
                      onClick={() => void confirm()}
                    >
                      Confirmar y aplicar
                    </button>
                    <button type="button" onClick={cancel}>
                      Cancelar
                    </button>
                  </>
                )}
              </section>
            )}

            {result?.client === c.id && (
              <div className={result.ok ? "profile-result" : "profile-result alert"} role={result.ok ? undefined : "alert"}>
                <p>{result.ok ? "Listo." : "La acción falló:"}</p>
                <pre>{result.text}</pre>
              </div>
            )}

            {doctor?.client.id === c.id && (
              <section aria-label={`Diagnóstico de ${c.name}`} className="profile-plan">
                {doctor.report.error && <p className="notice">El diagnóstico encontró problemas: {doctor.report.error}</p>}
                <pre>{doctor.report.output}</pre>
              </section>
            )}
          </section>
        );
      })}
    </div>
  );
}
