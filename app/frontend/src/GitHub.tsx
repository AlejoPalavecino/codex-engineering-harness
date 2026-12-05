import { useCallback, useEffect, useState } from "react";
import { errorMessage, type GitHubApi, type GitHubData, type GitHubItem } from "./api";

interface Props {
  api: GitHubApi;
  projectId: string;
}

function ItemList({ title, empty, items, onOpen }: { title: string; empty: string; items: GitHubItem[]; onOpen: (url: string) => void }) {
  const label = `${title} (${items.length})`;
  return (
    <section aria-label={label} className="gh-section">
      <h2>{label}</h2>
      {items.length === 0 ? (
        <p className="muted">{empty}</p>
      ) : (
        <ul className="gh-list">
          {items.map((it) => (
            <li key={it.number} className="gh-item">
              <button type="button" className="gh-open" onClick={() => onOpen(it.url)} title={it.url}>
                <span className="gh-number">#{it.number}</span> <span>{it.title}</span>
              </button>
              <p className="gh-meta">
                <span>{it.author}</span>
                <time dateTime={it.updatedAt}>{it.updatedAt.slice(0, 10)}</time>
                {it.labels.map((l) => (
                  <span key={l} className="gh-label">
                    {l}
                  </span>
                ))}
              </p>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

export function GitHubView({ api, projectId }: Props) {
  const [data, setData] = useState<GitHubData | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [round, setRound] = useState(0);

  useEffect(() => {
    let cancelled = false;
    setData(null);
    setError(null);
    api
      .open(projectId)
      .then((d) => !cancelled && setData(d))
      .catch((err) => !cancelled && setError(errorMessage(err)));
    return () => {
      cancelled = true;
    };
  }, [api, projectId, round]);

  const openItem = useCallback(
    (url: string) => {
      api.openExternal(url).catch((err) => setError(errorMessage(err)));
    },
    [api],
  );

  return (
    <div className="github">
      <div className="boards-toolbar">
        <p className="muted">
          {data?.repo ? <span className="path">{data.repo}</span> : null} Elementos abiertos según gh, con tu sesión de GitHub CLI.
        </p>
        <button type="button" onClick={() => setRound((r) => r + 1)}>
          Actualizar
        </button>
      </div>
      {error && (
        <div role="alert" className="alert">
          {error}
        </div>
      )}
      {!error && data === null && <p className="muted">Consultando GitHub…</p>}
      {data?.problem && (
        <div role="status" className="gh-problem">
          <p>
            <strong>{data.problem.message}</strong>
          </p>
          <p>{data.problem.hint}</p>
          {data.problem.detail && (
            <details>
              <summary>Detalle</summary>
              <pre>{data.problem.detail}</pre>
            </details>
          )}
        </div>
      )}
      {data && !data.problem && (
        <>
          <ItemList title="Pull requests abiertos" empty="No hay pull requests abiertos." items={data.pullRequests} onOpen={openItem} />
          <ItemList title="Issues abiertos" empty="No hay issues abiertos." items={data.issues} onOpen={openItem} />
        </>
      )}
    </div>
  );
}
