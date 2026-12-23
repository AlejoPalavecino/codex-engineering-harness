import { useEffect, useId, useMemo, useState, type KeyboardEvent } from "react";
import type { DocsApi, Project, SessionsApi, TaskboardsApi } from "./api";
import { boardName } from "./boardState";
import { normalize } from "./text";
import { useModal } from "./useModal";
import type { ViewEntry } from "./views";

export type SearchTarget =
  | { kind: "view"; view: ViewEntry["id"] }
  | { kind: "decisions" }
  | { kind: "profile" }
  | { kind: "board"; path: string; task?: string }
  | { kind: "doc"; path: string }
  | { kind: "session"; id: string }
  | { kind: "project"; id: string };

interface Item {
  label: string;
  detail: string;
  target: SearchTarget;
}

interface Props {
  project: Project | null;
  projects: Project[];
  views: ViewEntry[];
  docsApi?: DocsApi;
  boardsApi?: TaskboardsApi;
  sessionsApi?: SessionsApi;
  hasProfile: boolean;
  onClose(): void;
  onOpen(t: SearchTarget): void;
}

/** Results shown per group; the rest is reachable by typing more. */
const perGroup = 6;

type Source = "Tareas" | "Documentos" | "Sesiones";

export function SearchDialog({ project, projects, views, docsApi, boardsApi, sessionsApi, hasProfile, onClose, onOpen }: Props) {
  const dialog = useModal();
  const id = useId();
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const [found, setFound] = useState<Partial<Record<Source, Item[]>>>({});
  const [failed, setFailed] = useState<Source[]>([]);
  const projectId = project?.available ? project.id : null;

  // Read once per opening: the dialog is short-lived.
  useEffect(() => {
    if (!projectId) return;
    let cancelled = false;
    const read = (source: Source, items: Promise<Item[]> | undefined) =>
      items
        ?.then((list) => !cancelled && setFound((f) => ({ ...f, [source]: list })))
        .catch(() => !cancelled && setFailed((f) => [...f, source]));
    setFound({});
    setFailed([]);
    void read(
      "Tareas",
      boardsApi?.list(projectId).then((boards) =>
        boards.flatMap((b) => [
          { label: boardName(b), detail: "Tablero", target: { kind: "board" as const, path: b.path } },
          ...b.tasks.map((t) => ({ label: `${t.id} · ${t.title}`, detail: `${boardName(b)} · ${t.state}`, target: { kind: "board" as const, path: b.path, task: t.id } })),
        ]),
      ),
    );
    void read("Documentos", docsApi?.list(projectId).then((docs) => docs.map((d) => ({ label: d.name, detail: d.dir, target: { kind: "doc", path: d.path } }))));
    void read("Sesiones", sessionsApi?.list(projectId).then((list) => list.map((s) => ({ label: s.title, detail: `${s.client} · ${s.branch}`, target: { kind: "session", id: s.id } }))));
    return () => {
      cancelled = true;
    };
  }, [projectId, boardsApi, docsApi, sessionsApi]);

  const pending = projectId !== null && [boardsApi && "Tareas", docsApi && "Documentos", sessionsApi && "Sesiones"].some((s) => s && !found[s as Source] && !failed.includes(s as Source));

  const groups = useMemo(() => {
    const words = normalize(query).split(/\s+/).filter(Boolean);
    const matches = (items: Item[]) => {
      const hits = items.filter((i) => {
        const text = normalize(`${i.label} ${i.detail}`);
        return words.every((w) => text.includes(w));
      });
      // What the name says goes before what only the path or the board says.
      const inLabel = (i: Item) => Number(!words.every((w) => normalize(i.label).includes(w)));
      return hits.sort((a, b) => inLabel(a) - inLabel(b));
    };
    const screens: Item[] = [
      ...(projectId ? views.map((v): Item => ({ label: v.label, detail: "", target: { kind: "view", view: v.id } })) : []),
      ...(sessionsApi ? [{ label: "Decisiones", detail: "Todos los proyectos", target: { kind: "decisions" as const } }] : []),
      ...(hasProfile ? [{ label: "Perfil de Chuli", detail: "Todos los proyectos", target: { kind: "profile" as const } }] : []),
    ];
    const others = projects.filter((p) => p.id !== project?.id).map((p): Item => ({ label: p.name, detail: p.path, target: { kind: "project", id: p.id } }));
    const all: { name: string; items: Item[]; limit: number }[] = [
      { name: "Ir a", items: screens, limit: screens.length },
      // Without a query, project contents would only be an arbitrary sample.
      ...(words.length > 0 ? (["Tareas", "Sesiones", "Documentos"] as const).map((s) => ({ name: s, items: found[s] ?? [], limit: perGroup })) : []),
      { name: "Proyectos", items: others, limit: perGroup },
    ];
    return all
      .map((g) => {
        const hits = matches(g.items);
        return { name: g.name, items: hits.slice(0, g.limit), more: Math.max(0, hits.length - g.limit) };
      })
      .filter((g) => g.items.length > 0);
  }, [query, found, views, projects, project?.id, projectId, sessionsApi, hasProfile]);

  const flat = groups.flatMap((g) => g.items);
  const current = Math.min(active, flat.length - 1);
  const optionId = (i: number) => `${id}-option-${i}`;

  useEffect(() => {
    document.getElementById(optionId(current))?.scrollIntoView?.({ block: "nearest" });
  });

  function onKeyDown(e: KeyboardEvent) {
    if (e.key === "Escape") {
      e.preventDefault();
      onClose();
    } else if (e.key === "ArrowDown" && flat.length > 0) {
      e.preventDefault();
      setActive((current + 1) % flat.length);
    } else if (e.key === "ArrowUp" && flat.length > 0) {
      e.preventDefault();
      setActive((current - 1 + flat.length) % flat.length);
    } else if (e.key === "Enter" && !e.nativeEvent.isComposing) {
      e.preventDefault();
      if (flat[current]) onOpen(flat[current].target);
    }
  }

  let index = -1;
  return (
    <dialog
      ref={dialog}
      className="search"
      aria-label="Buscar"
      onKeyDown={onKeyDown}
      onCancel={(e) => {
        e.preventDefault();
        onClose();
      }}
      onMouseDown={(e) => e.target === e.currentTarget && onClose()}
    >
      <input
        type="search"
        role="combobox"
        aria-label={project ? `Buscar en ${project.name}` : "Buscar"}
        aria-expanded={flat.length > 0}
        aria-controls={`${id}-list`}
        aria-activedescendant={flat.length > 0 ? optionId(current) : undefined}
        aria-autocomplete="list"
        autoComplete="off"
        spellCheck={false}
        data-autofocus
        placeholder="Tarea, documento, sesión o vista"
        value={query}
        onChange={(e) => {
          setQuery(e.target.value);
          setActive(0);
        }}
      />
      <div id={`${id}-list`} role="listbox" aria-label="Resultados" className="search-results">
        {groups.map((g) => (
          <div key={g.name} role="group" aria-label={g.name}>
            <p className="sidebar-label" aria-hidden="true">
              {g.name}
              {g.more > 0 && ` · ${g.more} más, escribí para acotar`}
            </p>
            {g.items.map((item) => {
              const i = ++index;
              return (
                <div
                  key={JSON.stringify(item.target)}
                  id={optionId(i)}
                  role="option"
                  aria-selected={i === current}
                  className="search-option"
                  onMouseMove={() => i !== current && setActive(i)}
                  onClick={() => onOpen(item.target)}
                >
                  <span>{item.label}</span>
                  <span className="search-detail">{item.detail}</span>
                </div>
              );
            })}
          </div>
        ))}
      </div>
      <p role="status" className="search-status">
        {failed.length > 0 && <span className="notice">No se pudo leer: {failed.join(", ").toLowerCase()}. </span>}
        {pending ? "Buscando…" : flat.length === 0 ? "Nada coincide con la búsqueda." : ""}
      </p>
      <p className="search-help" aria-hidden="true">
        ↑ ↓ moverse · Enter abrir · Esc cerrar
      </p>
    </dialog>
  );
}
