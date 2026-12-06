import { useEffect, useId, useMemo, useState } from "react";
import type { DocEntry } from "./api";

interface Props {
  docs: DocEntry[];
  current: string | null;
  onOpen(path: string): void;
  /** Text to filter by, controlled from outside (e.g. the breadcrumb). */
  filter: string;
  onFilterChange(value: string): void;
}

function normalize(s: string): string {
  return s.normalize("NFD").replace(/[̀-ͯ]/g, "").toLowerCase();
}

/** Documents grouped by folder, with collapsible folders and a filter. */
export function DocTree({ docs, current, onOpen, filter, onFilterChange }: Props) {
  const filterId = useId();
  const currentDir = docs.find((d) => d.path === current)?.dir;
  // Folders the reader opened or closed by hand; the rest follow the default.
  const [toggled, setToggled] = useState<Record<string, boolean>>({});

  // Opening a document in a closed folder (e.g. from a link) reveals it.
  useEffect(() => {
    if (currentDir !== undefined) setToggled((t) => (t[currentDir] === false ? { ...t, [currentDir]: true } : t));
  }, [currentDir]);

  const query = normalize(filter.trim());
  const groups = useMemo(() => {
    const byDir = new Map<string, DocEntry[]>();
    for (const d of docs) {
      if (query && !normalize(d.path).includes(query)) continue;
      byDir.set(d.dir, [...(byDir.get(d.dir) ?? []), d]);
    }
    return [...byDir.entries()].sort(([a], [b]) => a.localeCompare(b));
  }, [docs, query]);

  const isOpen = (dir: string) => (query ? true : (toggled[dir] ?? true));

  return (
    <nav className="doc-tree" aria-label="Documentos">
      <div className="doc-filter">
        <label htmlFor={filterId} className="sr-only">
          Filtrar documentos
        </label>
        <input
          id={filterId}
          type="search"
          placeholder="Filtrar documentos…"
          value={filter}
          onChange={(e) => onFilterChange(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Escape") onFilterChange("");
          }}
        />
      </div>
      {groups.length === 0 && (
        <p className="muted doc-empty" role="status">
          Ningún documento coincide con «{filter.trim()}».
        </p>
      )}
      {groups.map(([dir, entries]) => {
        const open = isOpen(dir);
        const listId = `${filterId}-${dir || "raiz"}`;
        return (
          <section key={dir || "."} className="doc-group">
            <h2 className="doc-dir">
              <button
                type="button"
                className="doc-dir-toggle"
                aria-expanded={open}
                aria-controls={listId}
                onClick={() => setToggled((t) => ({ ...t, [dir]: !open }))}
              >
                <span className="chevron" aria-hidden="true">
                  {open ? "▾" : "▸"}
                </span>
                <span className="doc-dir-name">{dir || "raíz"}</span>
                <span className="doc-count" aria-label={`${entries.length} documentos`}>
                  {entries.length}
                </span>
              </button>
            </h2>
            <ul id={listId} hidden={!open}>
              {entries.map((d) => (
                <li key={d.path}>
                  <button
                    type="button"
                    className="doc-item"
                    aria-current={d.path === current ? "page" : undefined}
                    onClick={() => onOpen(d.path)}
                    title={d.path}
                  >
                    {d.name}
                  </button>
                </li>
              ))}
            </ul>
          </section>
        );
      })}
    </nav>
  );
}
