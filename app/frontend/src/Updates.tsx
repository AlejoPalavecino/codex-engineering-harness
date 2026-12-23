import { useCallback, useEffect, useRef, useState } from "react";
import { errorMessage, type ProfileApi, type UpdateNotice } from "./api";

const AUTO_KEY = "chuli.updates.auto";
const SEEN_KEY = "chuli.updates.seen";

function read(key: string): string | null {
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

function write(key: string, value: string) {
  try {
    window.localStorage.setItem(key, value);
  } catch {
    // Without storage the choice lasts while the app is open.
  }
}

export interface UpdatesState {
  notice: UpdateNotice | null;
  /** Something installed is older than the published version. */
  outdated: boolean;
  /** Outdated and not put off by the person. */
  unseen: boolean;
  auto: boolean;
  checking: boolean;
  error: string | null;
  check(force: boolean): Promise<void>;
  putOff(): void;
  setAuto(on: boolean): void;
}

/** Asks once when the app opens. A failure is only shown when the person asked. */
export function useUpdates(api?: ProfileApi): UpdatesState {
  const [notice, setNotice] = useState<UpdateNotice | null>(null);
  const [seen, setSeen] = useState(() => read(SEEN_KEY));
  const [auto, setAutoState] = useState(() => read(AUTO_KEY) !== "false");
  const [checking, setChecking] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const last = useRef(0);

  const check = useCallback(
    async (force: boolean) => {
      if (!api) return;
      const seq = ++last.current;
      if (force) setChecking(true);
      setError(null);
      try {
        const n = await api.updates(force);
        if (seq === last.current) setNotice(n);
      } catch (err) {
        if (force && seq === last.current) setError(errorMessage(err));
      } finally {
        if (seq === last.current) setChecking(false);
      }
    },
    [api],
  );

  const started = useRef(false);
  useEffect(() => {
    if (!auto || started.current) return;
    started.current = true;
    void check(false);
  }, [auto, check]);

  const outdated = notice !== null && (notice.appOutdated || notice.profiles.length > 0);
  return {
    notice,
    outdated,
    unseen: outdated && seen !== notice.latest,
    auto,
    checking,
    error,
    check,
    putOff: () => {
      if (!notice) return;
      write(SEEN_KEY, notice.latest);
      setSeen(notice.latest);
    },
    setAuto: (on) => {
      write(AUTO_KEY, String(on));
      setAutoState(on);
    },
  };
}

export function UpdatesPanel({ state, onOpen }: { state: UpdatesState; onOpen(url: string): Promise<void> }) {
  const { notice, outdated, unseen, auto, checking, error, check, putOff, setAuto } = state;
  const [openError, setOpenError] = useState<string | null>(null);
  return (
    <section aria-labelledby="updates-title" className={unseen ? "updates pending" : "updates"}>
      <h2 id="updates-title">{notice && outdated ? `Hay una versión nueva: ${notice.latest.replace(/^v/, "")}` : "Versiones"}</h2>
      {notice && outdated ? (
        <>
          <ul className="updates-list">
            {notice.appOutdated && <li>Chuli App {notice.app}: bajá la nueva desde GitHub.</li>}
            {notice.profiles.map((p) => (
              <li key={p.id}>
                {p.name} {p.installed}: usá «Actualizar» en su pestaña.
              </li>
            ))}
          </ul>
          {notice.notes && (
            <details>
              <summary>Qué cambió</summary>
              <pre className="updates-notes">{notice.notes}</pre>
            </details>
          )}
        </>
      ) : (
        <p className="muted">{!notice ? "Todavía no se consultó si hay una versión nueva." : notice.app ? "Lo instalado está al día." : "Ningún perfil quedó atrás. Esta compilación de la app no tiene versión para comparar."}</p>
      )}
      {(error ?? openError) && (
        <p role="alert" className="notice">
          {error ? `No se pudo consultar GitHub: ${error}` : openError}
        </p>
      )}
      <div className="updates-actions">
        {notice && outdated && (
          <button type="button" onClick={() => onOpen(notice.url).then(() => setOpenError(null), (err) => setOpenError(errorMessage(err)))}>
            Abrir en GitHub
          </button>
        )}
        {unseen && (
          <button type="button" className="ghost" onClick={putOff}>
            Avisarme en la próxima
          </button>
        )}
        <button type="button" className="ghost" disabled={checking} onClick={() => void check(true)}>
          {checking ? "Consultando…" : "Buscar ahora"}
        </button>
        <label>
          <input type="checkbox" checked={auto} onChange={(e) => setAuto(e.target.checked)} /> Consultar al abrir Chuli
        </label>
      </div>
    </section>
  );
}
