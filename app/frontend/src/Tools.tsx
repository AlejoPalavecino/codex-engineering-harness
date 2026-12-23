import { useCallback, useEffect, useRef, useState } from "react";
import { errorMessage, type Connection, type ProfileApi, type ProfileClient, type ToolPlan, type ToolsView } from "./api";

interface Props {
  api: ProfileApi;
  client: ProfileClient;
  disabled: boolean;
  /** Runs a confirmed plan; the view reports its result. */
  onApply: (token: string) => Promise<void>;
}

const stateText: Record<Connection["state"], string> = { none: "Sin conectar", managed: "Conectada por Chuli", external: "Ya estaba configurada" };

/** MCP connections and skills of a client. Closed until asked: reading them runs Python. */
export function ToolsPanel({ api, client, disabled, onApply }: Props) {
  const [open, setOpen] = useState(false);
  const [view, setView] = useState<ToolsView | null>(null);
  const [plan, setPlan] = useState<ToolPlan | null>(null);
  const [working, setWorking] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const alive = useRef(true);
  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
    };
  }, []);

  // The plan opens above the list: bring it into view and to the keyboard.
  const planRef = useRef<HTMLElement>(null);
  useEffect(() => {
    if (!plan) return;
    planRef.current?.scrollIntoView?.({ block: "nearest" });
    planRef.current?.focus();
  }, [plan]);

  const reads = useRef(0);
  const load = useCallback(async () => {
    const read = ++reads.current;
    const latest = () => alive.current && read === reads.current;
    setLoading(true);
    setError(null);
    try {
      const v = await api.tools(client.id);
      if (latest()) setView(v);
    } catch (err) {
      if (latest()) setError(errorMessage(err));
    } finally {
      if (latest()) setLoading(false);
    }
  }, [api, client.id]);
  useEffect(() => {
    if (open) void load();
    // A new client object means that its profile was read again after a change.
  }, [open, load, client]);

  async function prepare(ask: () => Promise<ToolPlan>) {
    setError(null);
    setPlan(null);
    opener.current = document.activeElement as HTMLElement | null;
    setWorking(true);
    try {
      const p = await ask();
      if (alive.current && p.token) setPlan(p);
    } catch (err) {
      if (alive.current) setError(errorMessage(err));
    } finally {
      if (alive.current) setWorking(false);
    }
  }

  async function confirm(p: ToolPlan) {
    setPlan(null);
    await onApply(p.token);
    if (alive.current) await load();
  }

  function cancel(p: ToolPlan) {
    setPlan(null);
    void api.discard(p.token);
  }

  const locked = disabled || working || loading || plan !== null;

  // Closing the plan leaves the keyboard nowhere: back to its button, or to
  // the panel when the change replaced that button.
  const opener = useRef<HTMLElement | null>(null);
  const summary = useRef<HTMLElement>(null);
  useEffect(() => {
    if (locked || !opener.current) return;
    if (document.activeElement === document.body) (opener.current.isConnected ? opener.current : summary.current)?.focus();
    opener.current = null;
  }, [locked]);

  return (
    <details className="tools" onToggle={(e) => setOpen(e.currentTarget.open)}>
      <summary ref={summary}>Conexiones y skills</summary>
      {error && (
        <p role="alert" className="notice">
          {error}
        </p>
      )}
      {plan && (
        <section ref={planRef} tabIndex={-1} aria-label={plan.title} className="profile-plan">
          <p>
            <strong>{plan.title}</strong> en {client.name}
          </p>
          <pre>{plan.preview}</pre>
          <div className="profile-actions">
            <button type="button" className="primary" disabled={disabled} onClick={() => void confirm(plan)}>
              Confirmar
            </button>
            <button type="button" disabled={disabled} onClick={() => cancel(plan)}>
              Cancelar
            </button>
          </div>
        </section>
      )}
      {!view ? (
        !error && <p className="muted">Leyendo la configuración…</p>
      ) : (
        <>
          <h4>Conexiones MCP</h4>
          <p className="muted">Le dan al agente acceso a otros servicios. Chuli sólo quita las que agregó.</p>
          {view.connectionsError && <p className="notice">No se pudieron leer las conexiones: {view.connectionsError}</p>}
          <ul className="tools-list" aria-label="Conexiones MCP">
            {view.connections.map((c) => (
              <li key={c.id}>
                <div>
                  <p>
                    <strong>{c.name}</strong> <span className={c.state === "none" ? "muted" : "home-ok"}>{c.error ? "Sin comprobar" : stateText[c.state]}</span>
                  </p>
                  <p className="muted">{c.purpose}</p>
                  {c.error && <p className="notice">{c.error}</p>}
                  {c.state === "managed" && c.tokenEnv && !c.tokenSet && (
                    <p className="notice">
                      La app no ve la variable <code>{c.tokenEnv}</code>: sin ella la conexión puede fallar.
                    </p>
                  )}
                </div>
                {!c.error && c.state === "none" && (
                  <button type="button" aria-label={`Conectar ${c.name}`} disabled={locked} onClick={() => void prepare(() => api.prepareConnection(client.id, c.id, "configure"))}>
                    Conectar…
                  </button>
                )}
                {!c.error && c.state === "managed" && (
                  <button type="button" aria-label={`Desconectar ${c.name}`} disabled={locked} onClick={() => void prepare(() => api.prepareConnection(client.id, c.id, "undo"))}>
                    Desconectar…
                  </button>
                )}
                <details>
                  <summary>Qué necesita</summary>
                  <p>{c.instructions}</p>
                  <button type="button" className="ghost" disabled={disabled} onClick={() => api.openExternal(c.guideURL).catch((err) => setError(errorMessage(err)))}>
                    Abrir la guía de {c.name}
                  </button>
                </details>
              </li>
            ))}
            {view.others.map((o, i) => (
              <li key={`otra-${i}`}>
                <div>
                  <p>
                    <strong>{o.id}</strong> <span className="home-ok">Configurada fuera de este catálogo</span>
                  </p>
                  <p className="muted">{o.where}</p>
                </div>
              </li>
            ))}
          </ul>

          <h4>Skills ({view.skills.length})</h4>
          <p className="muted">Instrucciones que el agente sigue para un tipo de tarea.</p>
          {view.skillsError && <p className="notice">No se pudieron leer las skills: {view.skillsError}</p>}
          <button type="button" disabled={locked} onClick={() => void prepare(() => api.pickSkill(client.id))}>
            Agregar una skill…
          </button>
          <ul className="tools-list" aria-label="Skills">
            {view.skills.map((s) => (
              <li key={s.name}>
                <div>
                  <p>
                    <strong>{s.name}</strong> <span className="muted">{s.own ? "Propia" : s.enabled ? "De Chuli" : "De Chuli, desactivada"}</span>
                  </p>
                  <p className="muted">{s.description}</p>
                </div>
              </li>
            ))}
          </ul>
        </>
      )}
    </details>
  );
}
