import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent } from "react";
import { errorMessage, type EnvironmentsApi, type EnvironmentsView as View, type Gate, type LevelStep, type PipelinePR, type ProjectLevels, type StageHead } from "./api";

interface Props {
  api: EnvironmentsApi;
  projectId: string;
}

/** The file whose changes refresh the tab (REQ-007). */
const environmentsFile = ".chuli/environments.json";

/** Same accent-insensitive rule as the document tree and Trazabilidad. */
function normalize(s: string): string {
  return s.normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();
}

const gateLabel: Record<Gate["kind"], string> = { ci: "CI", evidence: "Evidencia", rules: "Reglas" };
const gateSource: Record<Gate["source"], string> = { github: "GitHub", tablero: "tablero" };
// The word carries the state; the icon and color only repeat it.
const gateStatus: Record<Gate["status"], { word: string; icon: string }> = {
  met: { word: "cumplida", icon: "✓" },
  pending: { word: "pendiente", icon: "…" },
  failed: { word: "falló", icon: "✕" },
  unchecked: { word: "sin comprobar", icon: "?" },
};
const stepStatus: Record<LevelStep["status"], { word: string; icon: string }> = {
  met: { word: "cumplido", icon: "✓" },
  missing: { word: "falta", icon: "✕" },
  unchecked: { word: "sin comprobar", icon: "?" },
};
const presence: Record<PipelinePR["stages"][number]["status"], string> = { present: "está", absent: "no está", unchecked: "sin comprobar" };

/** A column: «Sin etapa» first (key ""), then the stages in promotion order. */
interface Column {
  key: string;
  head: StageHead | null;
  all: PipelinePR[];
  shown: PipelinePR[];
}

type Target = { kind: "card"; pr: number } | { kind: "stage"; stage: string };

const plural = (n: number) => (n === 1 ? "PR" : "PRs");

export function EnvironmentsView({ api, projectId }: Props) {
  const [data, setData] = useState<View | null>(null);
  // The guided levels, read only when there is no pipeline (REQ-006).
  const [levels, setLevels] = useState<{ value: ProjectLevels } | { error: string } | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [watchError, setWatchError] = useState<string | null>(null);
  // A read in flight: «Actualizar» says so instead of looking dead while gh answers.
  const [busy, setBusy] = useState(false);
  const [filter, setFilter] = useState("");
  const [focus, setFocus] = useState<number | null>(null);
  const [expanded, setExpanded] = useState<Set<number>>(new Set());
  // An element to focus once it is rendered (after a gap cleared the filter).
  const [target, setTarget] = useState<Target | null>(null);
  const cards = useRef<Record<number, HTMLButtonElement | null>>({});
  const heads = useRef<Record<string, HTMLHeadingElement | null>>({});
  // At most one read in flight and one pending, whatever the burst of changes.
  const reads = useRef({ alive: true, inFlight: false, pending: false });

  const load = useCallback(() => {
    const r = reads.current;
    if (r.inFlight) {
      r.pending = true;
      return;
    }
    r.inFlight = true;
    setBusy(true);
    api
      .pipeline(projectId)
      .then((v) => {
        if (!r.alive) return;
        setData(v);
        setError(null);
        if (v.pipeline) return setLevels(null);
        return api
          .levels(projectId)
          .then((l) => r.alive && setLevels({ value: l }))
          .catch((err) => r.alive && setLevels({ error: errorMessage(err) }));
      })
      .catch((err) => r.alive && setError(errorMessage(err)))
      .finally(() => {
        r.inFlight = false;
        if (r.alive) setBusy(r.pending);
        if (r.alive && r.pending) {
          r.pending = false;
          load();
        }
      });
  }, [api, projectId]);

  useEffect(() => {
    const r = { alive: true, inFlight: false, pending: false };
    reads.current = r;
    load();
    // Remote data only changes with «Actualizar»; the file refreshes the tab by itself.
    api.watch?.(projectId).catch((err) => r.alive && setWatchError(errorMessage(err)));
    const off = api.onChanged?.((e) => e.projectId === projectId && e.paths.includes(environmentsFile) && load());
    return () => {
      r.alive = false;
      off?.();
    };
  }, [api, projectId, load]);

  const query = normalize(filter.trim());
  const columns = useMemo<Column[]>(() => {
    const p = data?.pipeline;
    if (!p) return [];
    const linked = data.linked;
    const matches = (pr: PipelinePR) =>
      !query || normalize(`#${pr.number} ${pr.title} ${(linked[pr.number] ?? []).join(" ")}`).includes(query);
    const keys: { key: string; head: StageHead | null }[] = [{ key: "", head: null }, ...p.stages.map((s) => ({ key: s.name, head: s }))];
    return keys.map(({ key, head }) => {
      const all = p.pullRequests.filter((pr) => pr.current === key);
      return { key, head, all, shown: all.filter(matches) };
    });
  }, [data, query]);

  const visible = useMemo(() => columns.flatMap((c) => c.shown.map((pr) => pr.number)), [columns]);
  const active = focus !== null && visible.includes(focus) ? focus : (visible[0] ?? null);

  useLayoutEffect(() => {
    if (!target) return;
    if (target.kind === "card") cards.current[target.pr]?.focus();
    else heads.current[target.stage]?.focus();
    setTarget(null);
  }, [target]);

  function go(t: Target) {
    setFilter("");
    if (t.kind === "card") {
      setFocus(t.pr);
      setExpanded((e) => new Set(e).add(t.pr));
    }
    setTarget(t);
  }

  function toggle(n: number) {
    setFocus(n);
    setExpanded((e) => {
      const next = new Set(e);
      if (!next.delete(n)) next.add(n);
      return next;
    });
  }

  // ←/→ move between columns that have cards, ↑/↓ within one; Enter is the button's own.
  function onCardKey(e: KeyboardEvent, col: number, row: number) {
    let to: number | undefined;
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      const list = columns[col].shown;
      to = list[Math.max(0, Math.min(list.length - 1, row + (e.key === "ArrowDown" ? 1 : -1)))].number;
    } else if (e.key === "ArrowRight" || e.key === "ArrowLeft") {
      const step = e.key === "ArrowRight" ? 1 : -1;
      let c = col + step;
      while (c >= 0 && c < columns.length && columns[c].shown.length === 0) c += step;
      if (c < 0 || c >= columns.length) return;
      const list = columns[c].shown;
      to = list[Math.min(row, list.length - 1)].number;
    } else {
      return;
    }
    e.preventDefault();
    setFocus(to);
    cards.current[to]?.focus();
  }

  const pipeline = data?.pipeline ?? null;
  const gaps = useMemo(() => {
    if (!data?.pipeline) return [];
    const p = data.pipeline;
    const hotfix = new Map(p.pullRequests.map((pr) => [pr.number, pr.hotfix?.stage ?? ""]));
    const items: { label: string; go?: Target; copy?: { text: string; label: string } }[] = [];
    for (const g of p.gaps)
      items.push({
        label: `#${g.pr} hotfix en ${hotfix.get(g.pr) || "?"} sin back-merge a ${g.stage}`,
        go: { kind: "card", pr: g.pr },
        copy: { text: g.task, label: `Copiar tarea de back-merge de #${g.pr}` },
      });
    for (const s of p.stages) if (!s.checked) items.push({ label: `${s.name} sin comprobar: ${s.cause ?? ""}`, go: { kind: "stage", stage: s.name } });
    for (const pr of p.problems) {
      const n = /^#(\d+)$/.exec(pr.id);
      const num = n ? Number(n[1]) : NaN;
      items.push({ label: `${pr.id}: ${pr.message}`, go: n && hotfix.has(num) ? { kind: "card", pr: num } : undefined });
    }
    for (const d of p.drift)
      items.push({ label: `${d.level === "problem" ? "Problema" : "Aviso"} en ${d.stage}: ${d.cause}`, go: { kind: "stage", stage: d.stage } });
    for (const f of data.file.problems) items.push({ label: `${data.file.path}${f.id ? ` ${f.id}` : ""}: ${f.message}` });
    return items;
  }, [data]);

  return (
    <div className="environments">
      <div className="boards-toolbar">
        <p className="muted">
          {data?.repo ? <span className="path">{data.repo}</span> : null} Etapas de <code>{environmentsFile}</code>
          {pipeline && data ? ` · ${data.read} PRs leídos (tope ${data.limit})` : ""}.
        </p>
        <button type="button" onClick={load} disabled={busy} aria-busy={busy}>
          {busy && data ? "Actualizando…" : "Actualizar"}
        </button>
      </div>
      {watchError && <p className="muted watch-notice">No se actualiza sola: {watchError}. Cambiá de proyecto y volvé para recargar.</p>}
      {error && (
        <div role="alert" className="alert">
          {error}
        </div>
      )}
      {!error && data === null && <p className="muted">Leyendo entornos…</p>}
      {data?.problem && (
        <div role="status" className="gh-problem">
          <p>
            <strong>{data.problem.message}</strong>
          </p>
          <p>{data.problem.hint}</p>
        </div>
      )}
      {data && !pipeline && (
        <section className="env-empty" aria-label="Sin pipeline">
          {data.file.found ? (
            <>
              <h2>El archivo de entornos no alcanza para un pipeline</h2>
              <p>
                Hacen falta al menos dos etapas válidas en <code>{data.file.path}</code>.
              </p>
              <ul>
                {data.file.problems.map((p, i) => (
                  <li key={i}>{p.id ? `${p.id}: ${p.message}` : p.message}</li>
                ))}
              </ul>
            </>
          ) : (
            <>
              <h2>Este proyecto no tiene archivo de entornos</h2>
              <p>
                Describí las etapas en <code>{environmentsFile}</code> para ver dónde está cada cambio.
              </p>
            </>
          )}
        </section>
      )}
      {data && !pipeline && levels && "error" in levels && <p className="alert">No se pudieron leer los niveles: {levels.error}</p>}
      {data && !pipeline && levels && "value" in levels && <Levels levels={levels.value} />}
      {pipeline && (
        <>
          <section className="trace-gaps" aria-label="Huecos">
            <h2 aria-live="polite">Huecos ({gaps.length})</h2>
            {gaps.length === 0 ? (
              <p className="muted">Sin huecos: las etapas se comprobaron y no hay hotfixes pendientes.</p>
            ) : (
              <ul>
                {gaps.map((g, i) => (
                  <li key={i} className="env-gap">
                    {g.go ? (
                      <button type="button" className="gap-item" onClick={() => go(g.go!)}>
                        {g.label}
                      </button>
                    ) : (
                      <span>{g.label}</span>
                    )}
                    {g.copy && <CopyButton text={g.copy.text} label={g.copy.label} />}
                  </li>
                ))}
              </ul>
            )}
          </section>
          <div className="doc-filter">
            <label htmlFor="env-filter" className="sr-only">
              Filtrar por número, título o tarea
            </label>
            <input
              id="env-filter"
              type="search"
              placeholder="Filtrar por número, título o tarea…"
              value={filter}
              onChange={(e) => setFilter(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Escape") setFilter("");
              }}
            />
          </div>
          <div className="env-columns">
            {columns.map((c, ci) => {
              const name = c.head?.name ?? "Sin etapa";
              const count = query ? `${c.shown.length} de ${c.all.length} ${plural(c.all.length)}` : `${c.all.length} ${plural(c.all.length)}`;
              return (
                <section key={c.key || "-"} className="env-column" aria-label={`${name} (${count})`}>
                  <header className="env-stage">
                    <h2
                      tabIndex={-1}
                      ref={(el) => {
                        heads.current[c.key] = el;
                      }}
                    >
                      {name}
                    </h2>
                    {c.head ? <StageState head={c.head} /> : <p className="muted">Mergeados que no llegaron a ninguna etapa.</p>}
                  </header>
                  {c.shown.length === 0 ? (
                    <p className="muted">{query && c.all.length ? "Ninguno coincide con el filtro." : "Sin PRs."}</p>
                  ) : (
                    <ul>
                      {c.shown.map((pr, ri) => (
                        <Card
                          key={pr.number}
                          pr={pr}
                          tasks={data?.linked[pr.number] ?? []}
                          open={expanded.has(pr.number)}
                          tabbable={pr.number === active}
                          setRef={(el) => {
                            cards.current[pr.number] = el;
                          }}
                          onToggle={() => toggle(pr.number)}
                          onKey={(e) => onCardKey(e, ci, ri)}
                          onOpen={() => api.openExternal(pr.url).catch((err) => setError(errorMessage(err)))}
                        />
                      ))}
                    </ul>
                  )}
                </section>
              );
            })}
          </div>
        </>
      )}
    </div>
  );
}

function StageState({ head }: { head: StageHead }) {
  return (
    <>
      <p className="env-ref">
        {head.signal === "branch" ? "rama" : head.signal === "tag" ? "tag" : "Environment"} <code>{head.ref}</code>
        {head.checked && head.commit ? (
          <>
            {" · "}
            <code>{head.commit.slice(0, 7)}</code>
          </>
        ) : null}
      </p>
      {!head.checked && (
        <>
          <p className="env-unchecked">
            <strong>sin comprobar</strong>: {head.cause}
          </p>
          {head.hint && <p className="muted">{head.hint}</p>}
        </>
      )}
    </>
  );
}

interface CardProps {
  pr: PipelinePR;
  tasks: string[];
  open: boolean;
  tabbable: boolean;
  setRef(el: HTMLButtonElement | null): void;
  onToggle(): void;
  onKey(e: KeyboardEvent): void;
  onOpen(): void;
}

function Card({ pr, tasks, open, tabbable, setRef, onToggle, onKey, onOpen }: CardProps) {
  const detail = `env-pr-${pr.number}`;
  return (
    <li className="env-card">
      <button type="button" ref={setRef} tabIndex={tabbable ? 0 : -1} aria-expanded={open} aria-controls={detail} onClick={onToggle} onKeyDown={onKey}>
        <span className="env-card-title">
          <span className="gh-number">#{pr.number}</span> <span>{pr.title}</span>
        </span>
        {tasks.length > 0 && (
          <span className="env-tasks">
            {tasks.map((t) => (
              <span key={t} className="gh-label">
                {t}
              </span>
            ))}
          </span>
        )}
        {pr.hotfix && (
          <span className="env-hotfix">
            hotfix en {pr.hotfix.stage}: {pr.hotfix.reason}
          </span>
        )}
        {pr.next ? (
          <span className="env-gates">
            <span className="muted">Puertas hacia {pr.next}</span>
            {pr.gates.map((g) => (
              <span key={g.kind} className={`gate gate-${g.status}`}>
                <span aria-hidden="true">{gateStatus[g.status].icon}</span> <span>{`${gateLabel[g.kind]}: ${gateStatus[g.status].word}`}</span>
              </span>
            ))}
          </span>
        ) : (
          <span className="muted">Última etapa</span>
        )}
      </button>
      {open && (
        <div id={detail} className="env-detail">
          {pr.gates.map((g) => (
            <div key={g.kind} className="env-gate-detail">
              <h3>
                {gateLabel[g.kind]} ({gateSource[g.source]}): {gateStatus[g.status].word}
              </h3>
              {g.cause && <p>{g.cause}</p>}
              {g.details.length > 0 && (
                <ul>
                  {g.details.map((d, i) => (
                    <li key={i}>{d}</li>
                  ))}
                </ul>
              )}
            </div>
          ))}
          <h3>Etapas</h3>
          <ul className="env-presence">
            {pr.stages.map((s) => (
              <li key={s.stage} className={`presence-${s.status}`}>{`${s.stage}: ${presence[s.status]}`}</li>
            ))}
          </ul>
          <button type="button" onClick={onOpen}>
            Abrir en GitHub
          </button>
        </div>
      )}
    </li>
  );
}

/** Where the project stands and what to copy to climb one level; nothing here runs or writes. */
function Levels({ levels }: { levels: ProjectLevels }) {
  const title = levels.level === 0 ? "Sin CI" : (levels.steps.find((s) => s.level === levels.level)?.title ?? "");
  const next = levels.next;
  return (
    <section className="env-levels" aria-label="Niveles">
      <h2>
        {levels.atLeast ? "Al menos nivel" : "Nivel"} {levels.level} · {title}
      </h2>
      {levels.atLeast && levels.cause && <p className="muted">No se pudo comprobar más: {levels.cause}</p>}
      <ol className="env-steps">
        {levels.steps.map((s) => (
          <li key={s.level} className={`env-step env-step-${s.status}`}>
            <span aria-hidden="true">{stepStatus[s.status].icon}</span> {s.level} · {s.title}: {stepStatus[s.status].word}
            {s.cause && <span className="muted"> ({s.cause})</span>}
          </li>
        ))}
      </ol>
      {next && (
        <div className="env-proposal">
          <h3>
            Para subir al nivel {next.to}
          </h3>
          <p>{next.gain}</p>
          <p className="muted">La app no aplica nada: copiá cada bloque y revisalo antes de usarlo.</p>
          {next.files.map((f) => (
            <figure key={f.path}>
              <figcaption>
                <code>{f.path}</code> <CopyButton text={f.content} label={`Copiar ${f.path}`} />
              </figcaption>
              <pre>
                <code>{f.content}</code>
              </pre>
            </figure>
          ))}
          {next.command && (
            <figure>
              <figcaption>
                Comando <CopyButton text={next.command} label="Copiar comando" />
              </figcaption>
              <pre>
                <code>{next.command}</code>
              </pre>
            </figure>
          )}
          {next.notes.length > 0 && (
            <ul>
              {next.notes.map((n, i) => (
                <li key={i}>{n}</li>
              ))}
            </ul>
          )}
        </div>
      )}
    </section>
  );
}

function CopyButton({ text, label }: { text: string; label: string }) {
  const [status, setStatus] = useState("");
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);
  const copy = async () => {
    clearTimeout(timer.current);
    try {
      if (!navigator.clipboard) throw new Error("sin portapapeles");
      await navigator.clipboard.writeText(text);
      setStatus("Copiado");
    } catch {
      setStatus("No se pudo copiar");
    }
    timer.current = setTimeout(() => setStatus(""), 2500);
  };
  return (
    <>
      <button type="button" aria-label={label} onClick={copy}>
        Copiar
      </button>
      <span role="status" className="muted">
        {status}
      </span>
    </>
  );
}
