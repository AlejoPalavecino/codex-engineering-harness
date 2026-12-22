import { useCallback, useEffect, useMemo, useRef, useState, type KeyboardEvent } from "react";
import {
  errorMessage,
  type ArchADR,
  type ArchDiagram,
  type ArchLink,
  type ArchRequirement,
  type Architecture,
  type ArchitectureApi,
  type DiagramAsset,
  type Doc,
  type UnclassifiedDoc,
} from "./api";
import { ExpandDiagram } from "./DiagramViewer";
import { Markdown, type MermaidRenderer } from "./Markdown";
import { normalize } from "./text";

interface Props {
  api: ArchitectureApi;
  projectId: string;
  onOpenDoc(path: string): void;
  /** Opens Tableros on a board; without it requirements are shown as text. */
  onOpenBoard?(path: string): void;
  renderMermaid?: MermaidRenderer;
}

type Sub = "adrs" | "diagrams";
const subs: { id: Sub; label: string }[] = [
  { id: "adrs", label: "ADRs" },
  { id: "diagrams", label: "Diagramas" },
];

/** Status is never colour alone: a symbol and the word travel together. */
const adrStatuses = ["proposed", "accepted", "superseded", "deprecated"] as const;
const statusSymbol: Record<string, string> = { proposed: "○", accepted: "●", superseded: "↷", deprecated: "✕" };
const statusText = (status: string) => `${statusSymbol[status] ?? "?"} ${status || "sin estado"}`;

const requirementNote: Record<ArchRequirement["state"], string> = {
  known: "",
  missing: "no existe en el tablero",
  invalid: "formato inválido",
  unchecked: "sin comprobar: el proyecto no tiene tableros",
};

const sourceLabel: Record<ArchDiagram["source"], string> = { markdown: "Mermaid en markdown", mermaid: "archivo .mmd", image: "imagen" };

const zoomSteps = [0.5, 0.75, 1, 1.25, 1.5, 2, 3];

/** Wraps mermaid source in a fence longer than any backtick run inside it. */
function fenced(code: string): string {
  const longest = Math.max(0, ...(code.match(/`+/g) ?? []).map((run) => run.length));
  const fence = "`".repeat(Math.max(3, longest + 1));
  return `${fence}mermaid\n${code}\n${fence}\n`;
}

const adrLabel = (a: { id: string; title: string; path: string }) => `${a.id || "(sin id)"} ${a.title || a.path}`;

export function ArchitectureView({ api, projectId, onOpenDoc, onOpenBoard, renderMermaid }: Props) {
  const [arch, setArch] = useState<Architecture | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [watchError, setWatchError] = useState<string | null>(null);
  const [sub, setSub] = useState<Sub>("adrs");
  const [status, setStatus] = useState("todos");
  const [query, setQuery] = useState("");
  const [adrPath, setAdrPath] = useState<string | null>(null);
  const [diagramPath, setDiagramPath] = useState<string | null>(null);
  // Bumped on every change on disk, so the open ADR and diagram are read again.
  const [revision, setRevision] = useState(0);
  const subRefs = useRef<Record<Sub, HTMLButtonElement | null>>({ adrs: null, diagrams: null });

  // Load, and reload when the project's files change. A response that arrives
  // after the project changed or the view unmounted is dropped.
  useEffect(() => {
    const r = { alive: true };
    setArch(null);
    setError(null);
    setWatchError(null);
    setAdrPath(null);
    setDiagramPath(null);
    const load = () =>
      api
        .index(projectId)
        .then((a) => {
          if (!r.alive) return;
          setArch(a);
          setError(null);
          setRevision((n) => n + 1);
        })
        .catch((err) => r.alive && setError(errorMessage(err)));
    void load();
    api.watch?.(projectId).catch((err) => r.alive && setWatchError(errorMessage(err)));
    const off = api.onChanged?.((e) => {
      if (e.projectId === projectId) void load();
    });
    return () => {
      r.alive = false;
      off?.();
    };
  }, [api, projectId]);

  const adrs = useMemo(() => {
    if (!arch) return [];
    const q = normalize(query.trim());
    return arch.adrs.filter((a) => (status === "todos" || a.status === status) && (!q || normalize(`${a.id} ${a.title} ${a.path}`).includes(q)));
  }, [arch, status, query]);

  // A selection the filters hide gives way to the first visible ADR.
  const adr = adrs.find((a) => a.path === adrPath) ?? adrs[0] ?? null;
  const diagram = arch?.diagrams.find((d) => d.path === diagramPath) ?? arch?.diagrams[0] ?? null;

  /** Shows an ADR even when the current filters would hide it. */
  const openADR = useCallback((path: string) => {
    setStatus("todos");
    setQuery("");
    setAdrPath(path);
    setSub("adrs");
  }, []);

  // A path named by a problem or a markdown link: an ADR or a diagram of the
  // index opens here; anything else goes to Documentos.
  const openPath = useCallback(
    (path: string) => {
      if (arch?.adrs.some((a) => a.path === path)) openADR(path);
      else if (arch?.diagrams.some((d) => d.path === path)) {
        setDiagramPath(path);
        setSub("diagrams");
      } else onOpenDoc(path);
    },
    [arch, openADR, onOpenDoc],
  );

  const openExternal = useCallback(
    (url: string) => {
      api.openExternal(url).catch((err) => setError(errorMessage(err)));
    },
    [api],
  );

  // Subtabs follow the ARIA pattern: arrows (and Home/End) move and select.
  function onSubKey(e: KeyboardEvent) {
    const i = subs.findIndex((s) => s.id === sub);
    const next =
      e.key === "ArrowRight" ? (i + 1) % subs.length
      : e.key === "ArrowLeft" ? (i - 1 + subs.length) % subs.length
      : e.key === "Home" ? 0
      : e.key === "End" ? subs.length - 1
      : -1;
    if (next < 0) return;
    e.preventDefault();
    setSub(subs[next].id);
    subRefs.current[subs[next].id]?.focus();
  }

  if (error && !arch)
    return (
      <div role="alert" className="alert">
        {error}
      </div>
    );
  if (!arch) return <p className="muted">Leyendo la arquitectura…</p>;

  const empty = arch.adrs.length === 0 && arch.diagrams.length === 0 && arch.unclassified.length === 0;
  return (
    <div className="arch">
      {watchError && <p className="muted watch-notice">No se actualiza sola: {watchError}. Cambiá de proyecto y volvé para recargar.</p>}
      {error && (
        <div role="alert" className="alert">
          {error}
        </div>
      )}
      <div role="tablist" aria-label="Vista de arquitectura" className="tabs arch-tabs" onKeyDown={onSubKey}>
        {subs.map((s) => (
          <button
            key={s.id}
            ref={(el) => {
              subRefs.current[s.id] = el;
            }}
            type="button"
            role="tab"
            id={`arch-tab-${s.id}`}
            aria-selected={sub === s.id}
            aria-controls="arch-panel"
            tabIndex={sub === s.id ? 0 : -1}
            onClick={() => setSub(s.id)}
          >
            {s.label}
          </button>
        ))}
      </div>
      {empty && (
        <section className="trace-empty" aria-label="Sin arquitectura">
          <h2>Este proyecto todavía no tiene ADRs ni diagramas</h2>
          <p>
            Sumá decisiones con frontmatter (<code>type: adr</code>, <code>id: ADR-001</code>) en <code>docs/adr/</code> y diagramas Mermaid,{" "}
            <code>.mmd</code> o imágenes en <code>docs/diagrams/</code>. La app solo lee: nunca escribe en el proyecto.
          </p>
        </section>
      )}
      {arch.problems.length > 0 && (
        <section className="trace-gaps" aria-label="Avisos">
          <h2 aria-live="polite">Avisos ({arch.problems.length})</h2>
          <details open={arch.problems.length <= 10 || undefined}>
            <summary>Lo que no sigue la convención ({arch.problems.length})</summary>
            <ul>
              {arch.problems.map((p, i) => (
                <li key={i}>
                  {p.path ? (
                    <button type="button" className="gap-item" onClick={() => openPath(p.path)}>
                      {p.id ? `${p.id} · ` : ""}
                      {p.message} · {p.path}
                    </button>
                  ) : (
                    <span className="gap-item">{p.message}</span>
                  )}
                </li>
              ))}
            </ul>
          </details>
        </section>
      )}
      <div id="arch-panel" role="tabpanel" aria-labelledby={`arch-tab-${sub}`}>
        {sub === "adrs" ? (
          <div className="arch-split">
            <div className="arch-list">
              <div className="arch-filters">
                <label htmlFor="arch-status">Estado</label>
                <select id="arch-status" value={status} onChange={(e) => setStatus(e.target.value)}>
                  <option value="todos">todos</option>
                  {adrStatuses.map((s) => (
                    <option key={s} value={s}>
                      {s}
                    </option>
                  ))}
                </select>
                <label htmlFor="arch-search" className="sr-only">
                  Buscar por ID, título o ruta
                </label>
                <input
                  id="arch-search"
                  type="search"
                  placeholder="Buscar por ID, título o ruta…"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Escape") setQuery("");
                  }}
                />
              </div>
              <p className="muted arch-count" role="status">
                {adrs.length} de {arch.adrs.length} ADRs
              </p>
              {arch.adrs.length === 0 ? (
                <p className="muted">No hay documentos con <code>type: adr</code>.</p>
              ) : adrs.length === 0 ? (
                <p className="muted">Ningún ADR coincide con el filtro.</p>
              ) : (
                <ul aria-label="ADRs" className="arch-items">
                  {adrs.map((a) => (
                    <li key={a.path}>
                      <button type="button" className="arch-item" aria-current={a.path === adr?.path ? "true" : undefined} onClick={() => setAdrPath(a.path)}>
                        <span className="arch-item-title">{adrLabel(a)}</span>
                        <span className={`state state-adr-${a.status.replace(/[^a-z]/g, "")}`}>{statusText(a.status)}</span>
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
            <div className="arch-detail">
              {adr ? (
                <ADRDetail
                  key={adr.path}
                  api={api}
                  projectId={projectId}
                  adr={adr}
                  problems={arch.problems.filter((p) => p.path === adr.path).map((p) => p.message)}
                  revision={revision}
                  onOpenADR={openADR}
                  onOpenPath={openPath}
                  onOpenDoc={onOpenDoc}
                  onOpenBoard={onOpenBoard}
                  onOpenExternal={openExternal}
                  renderMermaid={renderMermaid}
                />
              ) : (
                arch.adrs.length > 0 && <p className="muted">Elegí un ADR de la lista.</p>
              )}
            </div>
          </div>
        ) : (
          <div className="arch-split">
            <div className="arch-list">
              <p className="muted arch-count" role="status">
                {arch.diagrams.length} {arch.diagrams.length === 1 ? "diagrama" : "diagramas"}
              </p>
              {arch.diagrams.length === 0 ? (
                <p className="muted">
                  No hay diagramas: se buscan <code>type: diagram</code>, Mermaid en <code>docs/diagrams/</code> y <code>docs/architecture/</code>, y archivos{" "}
                  <code>.mmd</code> o imágenes en <code>docs/diagrams/</code>.
                </p>
              ) : (
                <ul aria-label="Diagramas" className="arch-items">
                  {arch.diagrams.map((d) => (
                    <li key={d.path}>
                      <button type="button" className="arch-item" aria-current={d.path === diagram?.path ? "true" : undefined} onClick={() => setDiagramPath(d.path)}>
                        <span className="arch-item-title">{d.id ? `${d.id} ${d.title}` : d.title}</span>
                        <span className="state">{d.kind || sourceLabel[d.source]}</span>
                        <span className="arch-item-path">{d.path}</span>
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
            <div className="arch-detail">
              {diagram && (
                <DiagramDetail
                  key={diagram.path}
                  api={api}
                  projectId={projectId}
                  diagram={diagram}
                  problems={arch.problems.filter((p) => p.path === diagram.path).map((p) => p.message)}
                  revision={revision}
                  onOpenDoc={onOpenDoc}
                  onOpenBoard={onOpenBoard}
                  onOpenExternal={openExternal}
                  renderMermaid={renderMermaid}
                />
              )}
            </div>
          </div>
        )}
      </div>
      {arch.unclassified.length > 0 && (
        <section className="trace-unclassified" aria-label="Sin clasificar">
          <h2>Sin clasificar ({arch.unclassified.length})</h2>
          <p className="muted">
            Markdown de las carpetas de arquitectura sin <code>type</code>. Cada uno trae una propuesta de frontmatter para pegar al principio del archivo; la
            app no lo escribe.
          </p>
          <details open={arch.unclassified.length <= 10 || undefined}>
            <summary>Propuestas ({arch.unclassified.length})</summary>
            <ul>
              {arch.unclassified.map((u) => (
                <Proposal key={u.path} doc={u} onOpen={() => onOpenDoc(u.path)} />
              ))}
            </ul>
          </details>
        </section>
      )}
    </div>
  );
}

function Alerts({ label, messages }: { label: string; messages: string[] }) {
  if (messages.length === 0) return null;
  return (
    <ul className="arch-alerts" aria-label={label}>
      {messages.map((m, i) => (
        <li key={i}>
          <span aria-hidden="true">⚠ </span>
          {m}
        </li>
      ))}
    </ul>
  );
}

function Requirements({ items, onOpenBoard }: { items: ArchRequirement[]; onOpenBoard?(path: string): void }) {
  if (items.length === 0) return null;
  return (
    <div className="arch-chain">
      <span className="arch-chain-label">Requisitos</span>
      <ul aria-label="Requisitos vinculados">
        {items.map((r) => {
          const note = requirementNote[r.state];
          return (
            <li key={r.id}>
              {r.boardPath && onOpenBoard ? (
                <button type="button" className="arch-link" onClick={() => onOpenBoard(r.boardPath)} title={`Abrir ${r.boardPath} en Tableros`}>
                  {r.id}
                </button>
              ) : (
                <code>{r.id}</code>
              )}
              {note && <span className="arch-note"> ⚠ {note}</span>}
            </li>
          );
        })}
      </ul>
    </div>
  );
}

function Chain({ label, links, onOpen }: { label: string; links: ArchLink[]; onOpen(path: string): void }) {
  if (links.length === 0) return null;
  return (
    <div className="arch-chain">
      <span className="arch-chain-label">{label}</span>
      <ul aria-label={label}>
        {links.map((l, i) => (
          <li key={`${l.ref}:${i}`}>
            {l.found ? (
              <button type="button" className="arch-link" onClick={() => onOpen(l.path)}>
                {adrLabel(l)} · {statusText(l.status)}
              </button>
            ) : (
              <span className="arch-note">
                <code>{l.ref}</code> ⚠ no se encontró ese ADR
              </span>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}

interface ADRDetailProps {
  api: ArchitectureApi;
  projectId: string;
  adr: ArchADR;
  problems: string[];
  revision: number;
  onOpenADR(path: string): void;
  onOpenPath(path: string): void;
  onOpenDoc(path: string): void;
  onOpenBoard?(path: string): void;
  onOpenExternal(url: string): void;
  renderMermaid?: MermaidRenderer;
}

function ADRDetail({ api, projectId, adr, problems, revision, onOpenADR, onOpenPath, onOpenDoc, onOpenBoard, onOpenExternal, renderMermaid }: ADRDetailProps) {
  const [doc, setDoc] = useState<Doc | null>(null);
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    let cancelled = false;
    api
      .readDoc(projectId, adr.path)
      .then((d) => {
        if (cancelled) return;
        setDoc(d);
        setError(null);
      })
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [api, projectId, adr.path, revision]);

  const loadImage = useMemo(() => {
    const cache = new Map<string, Promise<string>>();
    return (src: string) => {
      if (!api.readImage) return Promise.reject(new Error("no se puede leer en esta vista"));
      let p = cache.get(src);
      if (!p) {
        p = api.readImage(projectId, adr.path, src);
        cache.set(src, p);
      }
      return p;
    };
    // doc changes on every re-read, so an edited ADR reloads its images.
  }, [api, projectId, adr.path, doc]);

  return (
    <article aria-label={adrLabel(adr)} className="arch-article">
      <Alerts label="Avisos de este ADR" messages={problems} />
      <dl className="doc-meta" aria-label="Ficha del ADR">
        <div className="meta-title">
          <dt>Título</dt>
          <dd>{adr.title || adr.path}</dd>
        </div>
        <div>
          <dt>ID</dt>
          <dd>{adr.id || "sin id"}</dd>
        </div>
        <div className={`meta-status status-adr-${adr.status.replace(/[^a-z]/g, "")}`}>
          <dt>Estado</dt>
          <dd>{statusText(adr.status)}</dd>
        </div>
        {adr.date && (
          <div>
            <dt>Fecha</dt>
            <dd>{adr.date}</dd>
          </div>
        )}
      </dl>
      <Chain label="Reemplaza a" links={adr.supersedes} onOpen={onOpenADR} />
      <Chain label="Reemplazado por" links={adr.supersededBy} onOpen={onOpenADR} />
      <Requirements items={adr.requirements} onOpenBoard={onOpenBoard} />
      <p className="arch-actions">
        <code>{adr.path}</code>
        <button type="button" onClick={() => onOpenDoc(adr.path)}>
          Abrir en Documentos
        </button>
      </p>
      {error ? (
        <div role="alert" className="alert">
          {error}
        </div>
      ) : !doc ? (
        <p className="muted">Abriendo el ADR…</p>
      ) : (
        <Markdown body={doc.body} docPath={adr.path} onNavigate={onOpenPath} onOpenExternal={onOpenExternal} renderMermaid={renderMermaid} loadImage={loadImage} />
      )}
    </article>
  );
}

interface DiagramDetailProps {
  api: ArchitectureApi;
  projectId: string;
  diagram: ArchDiagram;
  problems: string[];
  revision: number;
  onOpenDoc(path: string): void;
  onOpenBoard?(path: string): void;
  onOpenExternal(url: string): void;
  renderMermaid?: MermaidRenderer;
}

function DiagramDetail({ api, projectId, diagram, problems, revision, onOpenDoc, onOpenBoard, onOpenExternal, renderMermaid }: DiagramDetailProps) {
  const [asset, setAsset] = useState<DiagramAsset | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [block, setBlock] = useState(0);
  const [zoom, setZoom] = useState(1);
  const [showSource, setShowSource] = useState(false);
  const needsFile = diagram.source !== "markdown";

  useEffect(() => {
    if (!needsFile) return;
    let cancelled = false;
    api
      .readDiagram(projectId, diagram.path)
      .then((a) => {
        if (cancelled) return;
        setAsset(a);
        setError(null);
      })
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [api, projectId, diagram.path, needsFile, revision]);

  const current = diagram.blocks[Math.min(block, diagram.blocks.length - 1)];
  const code = diagram.source === "markdown" ? current?.code ?? null : diagram.source === "mermaid" ? asset?.text ?? null : null;
  // Only an image data: URL ever reaches <img>; anything else is not shown.
  const image = diagram.source === "image" && asset && /^data:image\/[a-z0-9.+-]+;base64,/i.test(asset.dataUrl) ? asset.dataUrl : null;
  const step = (delta: number) => {
    const i = zoomSteps.indexOf(zoom);
    setZoom(zoomSteps[Math.max(0, Math.min(zoomSteps.length - 1, i + delta))]);
  };
  const percent = `${Math.round(zoom * 100)}%`;

  return (
    <article aria-label={diagram.title} className="arch-article">
      <Alerts label="Avisos de este diagrama" messages={problems} />
      <dl className="doc-meta" aria-label="Ficha del diagrama">
        <div className="meta-title">
          <dt>Título</dt>
          <dd>{diagram.title}</dd>
        </div>
        {diagram.id && (
          <div>
            <dt>ID</dt>
            <dd>{diagram.id}</dd>
          </div>
        )}
        <div>
          <dt>Origen</dt>
          <dd>{sourceLabel[diagram.source]}</dd>
        </div>
        {diagram.kind && (
          <div>
            <dt>Tipo</dt>
            <dd>{diagram.kind}</dd>
          </div>
        )}
        {diagram.status && (
          <div className="meta-status">
            <dt>Estado</dt>
            <dd>{diagram.status}</dd>
          </div>
        )}
      </dl>
      <Requirements items={diagram.requirements} onOpenBoard={onOpenBoard} />
      <div className="arch-toolbar">
        {diagram.blocks.length > 1 && (
          <>
            <label htmlFor="arch-block">Bloque</label>
            <select id="arch-block" value={block} onChange={(e) => setBlock(Number(e.target.value))}>
              {diagram.blocks.map((b) => (
                <option key={b.index} value={b.index}>
                  {b.index + 1} · {b.kind || "mermaid"}
                </option>
              ))}
            </select>
          </>
        )}
        <div role="group" aria-label="Zoom" className="arch-zoom">
          <button type="button" aria-label="Alejar" onClick={() => step(-1)} disabled={zoom === zoomSteps[0]}>
            −
          </button>
          <button type="button" aria-label="Restablecer zoom al 100%" onClick={() => setZoom(1)} disabled={zoom === 1}>
            100%
          </button>
          <button type="button" aria-label="Acercar" onClick={() => step(1)} disabled={zoom === zoomSteps[zoomSteps.length - 1]}>
            +
          </button>
          <span role="status" aria-label="Zoom actual" className="arch-zoom-value">
            {percent}
          </span>
        </div>
        {image && <ExpandDiagram title={diagram.title} content={{ image }} />}
        {code !== null && (
          <>
            <button type="button" aria-pressed={showSource} onClick={() => setShowSource((v) => !v)}>
              {showSource ? "Ocultar fuente" : "Ver fuente"}
            </button>
            <CopyButton text={code} label="Copiar fuente Mermaid" />
          </>
        )}
        {diagram.source === "markdown" && (
          <button type="button" onClick={() => onOpenDoc(diagram.path)}>
            Abrir en Documentos
          </button>
        )}
      </div>
      <p className="arch-actions">
        <code>{diagram.path}</code>
      </p>
      {error ? (
        <div role="alert" className="alert">
          No se pudo abrir el diagrama: {error}
        </div>
      ) : needsFile && !asset ? (
        <p className="muted">Abriendo el diagrama…</p>
      ) : diagram.source === "image" ? (
        image ? (
          <div className="arch-canvas">
            <img src={image} alt={diagram.title} style={{ zoom }} data-zoom={percent} />
          </div>
        ) : (
          <div role="alert" className="alert">
            El archivo no se pudo mostrar como imagen.
          </div>
        )
      ) : code === null ? (
        <p className="muted">Este documento no tiene bloques Mermaid para dibujar.</p>
      ) : code.trim() === "" ? (
        <p className="muted">El diagrama está vacío.</p>
      ) : (
        <div className="arch-canvas">
          <div style={{ zoom }} data-zoom={percent} data-testid="arch-zoomed">
            <Markdown body={fenced(code)} docPath={diagram.path} onNavigate={onOpenDoc} onOpenExternal={onOpenExternal} renderMermaid={renderMermaid} diagramTitle={diagram.title} />
          </div>
        </div>
      )}
      {showSource && code !== null && (
        <pre className="arch-source" aria-label="Fuente Mermaid">
          {code}
        </pre>
      )}
    </article>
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
      <button type="button" className="code-copy" onClick={copy} aria-label={label}>
        Copiar
      </button>
      <span role="status" className="code-status">
        {status}
      </span>
    </>
  );
}

/** One unclassified document: its path opens it, Copiar puts its proposal on the clipboard. */
function Proposal({ doc, onOpen }: { doc: UnclassifiedDoc; onOpen(): void }) {
  return (
    <li className="proposal">
      <div className="proposal-head">
        <button type="button" className="gap-item" onClick={onOpen}>
          {doc.path}
        </button>
        <CopyButton text={doc.block} label={`Copiar la propuesta para ${doc.path}`} />
      </div>
      <pre>{doc.block}</pre>
    </li>
  );
}
