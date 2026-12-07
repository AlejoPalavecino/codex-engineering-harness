import { Component, useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { errorMessage, type Doc, type DocEntry, type DocsApi } from "./api";
import { Markdown, type MermaidRenderer } from "./Markdown";

interface Props {
  api: DocsApi;
  projectId: string;
  renderMermaid?: MermaidRenderer;
  /** Document to reopen when it still exists (e.g. when coming back to a project). */
  initialPath?: string;
  /** Called with the path of every document that gets opened. */
  onOpen?: (path: string) => void;
}

/** Keeps a document that fails to render from blanking the whole app. */
class DocErrorBoundary extends Component<{ resetKey: string; children: ReactNode }, { error: string | null; key: string }> {
  state = { error: null as string | null, key: this.props.resetKey };

  static getDerivedStateFromError(err: unknown) {
    return { error: err instanceof Error ? err.message : String(err) };
  }

  static getDerivedStateFromProps(props: { resetKey: string }, state: { key: string }) {
    return props.resetKey !== state.key ? { error: null, key: props.resetKey } : null;
  }

  render() {
    if (this.state.error) {
      return (
        <div role="alert" className="alert">
          No se pudo mostrar este documento: {this.state.error}
        </div>
      );
    }
    return this.props.children;
  }
}

function preferredDoc(docs: DocEntry[]): string | null {
  return docs.find((d) => /^readme\.md$/i.test(d.path))?.path ?? docs[0]?.path ?? null;
}

/** The heading the reader is looking at and where it sits on screen. */
interface ScrollAnchor {
  text: string;
  occurrence: number;
  top: number;
}

function headings(root: HTMLElement): HTMLElement[] {
  return Array.from(root.querySelectorAll<HTMLElement>("h1, h2, h3, h4, h5, h6"));
}

function findHeading(root: HTMLElement, text: string, occurrence: number): HTMLElement | null {
  return headings(root).filter((h) => h.textContent === text)[occurrence] ?? null;
}

// First heading inside the viewport, or the last one already scrolled past.
function captureAnchor(root: HTMLElement | null): ScrollAnchor | null {
  if (!root) return null;
  const hs = headings(root);
  let pick: HTMLElement | null = null;
  for (const h of hs) {
    pick = h;
    if (h.getBoundingClientRect().top >= 0) break;
  }
  if (!pick) return null;
  const text = pick.textContent ?? "";
  const occurrence = hs.filter((h) => h.textContent === text).indexOf(pick);
  return { text, occurrence, top: pick.getBoundingClientRect().top };
}

export function DocsView({ api, projectId, renderMermaid, initialPath, onOpen }: Props) {
  const [docs, setDocs] = useState<DocEntry[] | null>(null);
  const [current, setCurrent] = useState<string | null>(null);
  const [doc, setDoc] = useState<Doc | null>(null);
  const [error, setError] = useState<string | null>(null);
  // Path of the open document after it disappeared from disk.
  const [deleted, setDeleted] = useState<string | null>(null);
  const [watchError, setWatchError] = useState<string | null>(null);
  // Bumped to re-read the open document after it changed on disk.
  const [revision, setRevision] = useState(0);

  const articleRef = useRef<HTMLElement>(null);
  const anchorRef = useRef<ScrollAnchor | null>(null);
  const currentRef = useRef(current);
  currentRef.current = current;
  const docRef = useRef(doc);
  docRef.current = doc;

  // Only the first value matters: it restores where the reader was.
  const [restore] = useState(initialPath);
  useEffect(() => {
    let cancelled = false;
    api
      .list(projectId)
      .then((list) => {
        if (cancelled) return;
        setDocs(list);
        setCurrent(restore && list.some((d) => d.path === restore) ? restore : preferredDoc(list));
      })
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [api, projectId, restore]);

  useEffect(() => {
    if (current) onOpen?.(current);
  }, [current, onOpen]);

  useEffect(() => {
    if (!current) return;
    let cancelled = false;
    setError(null);
    api
      .read(projectId, current)
      .then((d) => {
        if (cancelled) return;
        // Same document re-read after a change: keep the reader's place.
        if (docRef.current?.path === d.path) anchorRef.current = captureAnchor(articleRef.current);
        setDoc(d);
      })
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [api, projectId, current, revision]);

  useLayoutEffect(() => {
    const anchor = anchorRef.current;
    anchorRef.current = null;
    if (!anchor || !articleRef.current) return;
    const h = findHeading(articleRef.current, anchor.text, anchor.occurrence);
    if (!h) return; // the heading is gone: leave the scroll where it is
    const delta = h.getBoundingClientRect().top - anchor.top;
    if (delta !== 0) window.scrollBy(0, delta);
  }, [doc]);

  // One read per image and document version, however many times it appears.
  const docPath = doc?.path;
  const loadImage = useMemo(() => {
    const cache = new Map<string, Promise<string>>();
    return (src: string) => {
      if (!api.readImage || !docPath) return Promise.reject(new Error("no se puede leer en esta vista"));
      let p = cache.get(src);
      if (!p) {
        p = api.readImage(projectId, docPath, src);
        cache.set(src, p);
      }
      return p;
    };
    // doc changes on every re-read, so an edited document reloads its images.
  }, [api, projectId, docPath, doc]);

  // Live updates: observe this project and refresh what changed (REQ-005).
  useEffect(() => {
    let cancelled = false;
    setWatchError(null);
    api.watch?.(projectId).catch((err) => !cancelled && setWatchError(errorMessage(err)));
    const off = api.onChanged?.((e) => {
      if (e.projectId !== projectId) return;
      api
        .list(projectId)
        .then((list) => {
          if (cancelled) return;
          setDocs(list);
          const cur = currentRef.current;
          if (!cur) {
            setCurrent(preferredDoc(list));
            return;
          }
          if (!list.some((d) => d.path === cur)) {
            if (docRef.current?.path === cur) setDeleted(cur);
            return;
          }
          if (e.paths.includes(cur)) {
            setDeleted(null);
            setRevision((r) => r + 1);
          }
        })
        .catch((err) => !cancelled && setError(errorMessage(err)));
    });
    return () => {
      cancelled = true;
      off?.();
    };
  }, [api, projectId]);

  const backToList = useCallback(() => {
    setDeleted(null);
    setDoc(null);
    setCurrent(preferredDoc(docs ?? []));
  }, [docs]);

  const groups = useMemo(() => {
    const byDir = new Map<string, DocEntry[]>();
    for (const d of docs ?? []) byDir.set(d.dir, [...(byDir.get(d.dir) ?? []), d]);
    return [...byDir.entries()].sort(([a], [b]) => a.localeCompare(b));
  }, [docs]);

  const openExternal = useCallback(
    (url: string) => {
      api.openExternal(url).catch((err) => setError(errorMessage(err)));
    },
    [api],
  );

  const watchNotice = watchError && (
    <p className="muted watch-notice">No se actualiza solo: {watchError}. Cambiá de proyecto y volvé para recargar.</p>
  );

  if (docs === null && !error) return <p className="muted">Buscando documentos…</p>;
  if (docs && docs.length === 0)
    return (
      <>
        {watchNotice}
        <p className="muted">Este proyecto no tiene documentos markdown.</p>
      </>
    );

  return (
    <>
    {watchNotice}
    <div className="docs">
      <nav className="doc-tree" aria-label="Documentos">
        {groups.map(([dir, entries]) => (
          <section key={dir || "."}>
            <h2 className="doc-dir">{dir || "raíz"}</h2>
            <ul>
              {entries.map((d) => (
                <li key={d.path}>
                  <button
                    type="button"
                    className="doc-item"
                    aria-current={d.path === current ? "page" : undefined}
                    onClick={() => {
                      setDeleted(null);
                      setCurrent(d.path);
                    }}
                    title={d.path}
                  >
                    {d.name}
                  </button>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </nav>
      <article className="doc-view" aria-label={current ?? "Documento"} ref={articleRef}>
        {error && (
          <div role="alert" className="alert">
            {error}
          </div>
        )}
        {deleted && (
          <div role="status" className="notice deleted">
            <p>{deleted} se borró o se movió.</p>
            <button type="button" onClick={backToList}>
              Volver a la lista
            </button>
          </div>
        )}
        {doc && !deleted && (
          <>
            <p className="path">{doc.path}</p>
            {doc.meta && (
              <dl className="doc-meta" aria-label="Ficha del documento">
                {doc.meta.id && (
                  <div>
                    <dt>ID</dt>
                    <dd>{doc.meta.id}</dd>
                  </div>
                )}
                {doc.meta.type && (
                  <div>
                    <dt>Tipo</dt>
                    <dd>{doc.meta.type}</dd>
                  </div>
                )}
                {doc.meta.title && (
                  <div>
                    <dt>Título</dt>
                    <dd>{doc.meta.title}</dd>
                  </div>
                )}
                {doc.meta.status && (
                  <div>
                    <dt>Estado</dt>
                    <dd>{doc.meta.status}</dd>
                  </div>
                )}
              </dl>
            )}
            <DocErrorBoundary resetKey={doc.path}>
              <Markdown
                body={doc.body}
                docPath={doc.path}
                onNavigate={setCurrent}
                onOpenExternal={openExternal}
                renderMermaid={renderMermaid}
                loadImage={loadImage}
              />
            </DocErrorBoundary>
          </>
        )}
      </article>
    </div>
    </>
  );
}
