import type { PendingDecision } from "./api";

interface DecisionsInboxProps {
  decisions: PendingDecision[];
  onSelectDecision: (decision: PendingDecision) => void;
  onRefresh?: () => void;
}

function sourceLabel(source: string): string {
  return source === "adapter" ? "adaptador" : "heurística PTY";
}

function kindLabel(kind: string): string {
  switch (kind) {
    case "approval":
      return "aprobación";
    case "question":
      return "pregunta";
    case "input":
      return "entrada";
    default:
      return kind || "decisión";
  }
}

function formatElapsed(detectedAt: string): string {
  const ts = Date.parse(detectedAt);
  if (Number.isNaN(ts)) return "";
  const secs = Math.max(0, Math.floor((Date.now() - ts) / 1000));
  if (secs < 60) return `hace ${secs} s`;
  const mins = Math.floor(secs / 60);
  if (mins < 60) return `hace ${mins} min`;
  const hours = Math.floor(mins / 60);
  return `hace ${hours} h`;
}

export function DecisionsInbox({ decisions, onSelectDecision, onRefresh }: DecisionsInboxProps) {
  return (
    <section aria-labelledby="decisions-title" className="project">
      <header className="project-header">
        <div className="project-title">
          <h1 id="decisions-title">Decisiones pendientes</h1>
          <p className="path">
            Solo observación: al elegir una sesión saltás directo a su terminal para responder.
          </p>
        </div>
        {onRefresh && (
          <button type="button" className="ghost" onClick={onRefresh}>
            Actualizar
          </button>
        )}
      </header>

      {decisions.length === 0 ? (
        <div className="sessions-empty">
          <p className="muted">
            No hay sesiones esperando confirmación ni respuesta humana en este momento.
          </p>
        </div>
      ) : (
        <ul className="session-list" aria-label="Decisiones pendientes por sesión">
          {decisions.map((d) => {
            const elapsed = formatElapsed(d.detectedAt);
            return (
              <li key={`${d.sessionID}:${d.id ?? d.detectedAt}`}>
                <button
                  type="button"
                  className="session-item"
                  onClick={() => onSelectDecision(d)}
                >
                  <span className="session-item-top">
                    <strong>
                      {d.projectName} · {d.sessionTitle}
                    </strong>
                    <span className="badge warn">
                      {kindLabel(d.kind)} · {sourceLabel(d.source)}
                    </span>
                  </span>
                  <span className="session-item-meta">
                    <span>{d.client}</span>
                    <span>{d.branch}</span>
                    {elapsed && <span>{elapsed}</span>}
                  </span>
                  <span className="live-focus-text">{d.summary}</span>
                </button>
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
