import { Component, useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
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

export function DocsView({ api, projectId, renderMermaid, initialPath, onOpen }: Props) {
  const [docs, setDocs] = useState<DocEntry[] | null>(null);
  const [current, setCurrent] = useState<string | null>(null);
  const [doc, setDoc] = useState<Doc | null>(null);
  const [error, setError] = useState<string | null>(null);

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
      .then((d) => !cancelled && setDoc(d))
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [api, projectId, current]);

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

  if (docs === null && !error) return <p className="muted">Buscando documentos…</p>;
  if (docs && docs.length === 0) return <p className="muted">Este proyecto no tiene documentos markdown.</p>;

  return (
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
                    onClick={() => setCurrent(d.path)}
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
      <article className="doc-view" aria-label={current ?? "Documento"}>
        {error && (
          <div role="alert" className="alert">
            {error}
          </div>
        )}
        {doc && (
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
              />
            </DocErrorBoundary>
          </>
        )}
      </article>
    </div>
  );
}
