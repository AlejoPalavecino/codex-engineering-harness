import { useCallback, useEffect, useMemo, useRef, useState, type KeyboardEvent } from "react";
import {
  errorMessage,
  type Pipeline,
  type TraceApi,
  type TraceEvidence,
  type TraceGraph,
  type TraceItem,
  type TracePRs,
  type TraceRequirement,
  type TraceTask,
  type UnclassifiedDoc,
} from "./api";

/** Where the convention is explained; other projects don't have this file. */
export const conventionUrl =
  "https://github.com/AlejoPalavecino/codex-engineering-harness/blob/main/docs/specs/chuli-app-v3.1.md";

interface Props {
  api: TraceApi;
  projectId: string;
  onOpenDoc(path: string): void;
  onOpenBoard(path: string): void;
}

type Action = { doc: string } | { board: string } | { url: string } | null;

/** A row of the tree. Keys are tree paths: the same task can sit under several requirements. */
interface Node {
  key: string;
  label: string;
  detail?: string;
  chip?: string;
  /** Text the filter looks in when it is more than the label (a requirement's text). */
  search?: string;
  action: Action;
  children: Node[];
}

/** Same accent-insensitive rule as the document tree. */
function normalize(s: string): string {
  return s.normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();
}

const evidenceLabel: Record<TraceEvidence["status"], string> = {
  none: "sin evidencia",
  current: "evidencia vigente",
  stale: "evidencia desactualizada",
  unchecked: "evidencia sin comprobar",
};

function evidenceText(e: TraceEvidence): string {
  const cases = e.cases?.length ? ` · casos: ${e.cases.map((c) => `${c.name} ${c.status}`).join(", ")}` : "";
  return `${evidenceLabel[e.status]}${e.cause ? ` (${e.cause})` : ""}${cases}`;
}

/** Documents with problems still show: a missing id or title must not hide the row. */
const docLabel = (d: TraceItem) => `${d.id || "(sin id)"} ${d.title || d.path}`;

/**
 * Where a PR, a task or a story stands: the most advanced stage that every one of its
 * merged PRs is in, as StageOfAll in internal/app/pipeline.go. Null when none of the PRs
 * is in the pipeline (open, or not read). Stages after it that could not be checked are
 * named with their cause, so «sin comprobar» never passes for «sin etapa».
 */
export function stageText(p: Pipeline, numbers: number[]): string | null {
  const byNumber = new Map(p.pullRequests.map((pr) => [pr.number, pr]));
  const known = numbers.flatMap((n) => byNumber.get(n) ?? []);
  if (known.length === 0) return null;
  const all = known.length === numbers.length;
  let best = -1;
  p.stages.forEach((_, i) => {
    if (all && known.every((pr) => pr.stages[i]?.status === "present")) best = i;
  });
  const unchecked = all
    ? p.stages.filter(
        (_, i) => i > best && known.some((pr) => pr.stages[i]?.status === "unchecked") && known.every((pr) => pr.stages[i]?.status !== "absent"),
      )
    : [];
  const cause = unchecked.length ? `${unchecked.map((s) => s.name).join(", ")} sin comprobar: ${unchecked[0].cause ?? ""}` : "";
  if (best < 0) return unchecked.length ? `etapa sin comprobar: ${unchecked[0].cause ?? ""}` : "sin etapa";
  return `etapa: ${p.stages[best].name}${cause ? ` · ${cause}` : ""}`;
}

function buildTree(g: TraceGraph, prs: TracePRs | null, pipeline: Pipeline | null): Node[] {
  const reqs = new Map(g.requirements.map((r) => [r.id, r]));
  const placedByNumber = new Map((pipeline?.pullRequests ?? []).map((pr) => [pr.number, pr]));
  const prsOf = (t: TraceTask) => (prs?.pullRequests ?? []).filter((p) => p.tasks.includes(t.id));
  const stage = (numbers: number[]) => (pipeline ? stageText(pipeline, numbers) : null) ?? undefined;
  const prNode = (prefix: string, t: TraceTask): Node[] =>
    prsOf(t).map((p) => {
      const placed = placedByNumber.get(p.number);
      const hotfix = placed?.hotfix ? `hotfix en ${placed.hotfix.stage}: ${placed.hotfix.reason}` : undefined;
      const detail = [hotfix, stage([p.number])].filter(Boolean).join(" · ") || undefined;
      return {
        key: `${prefix}/p:${p.number}`,
        label: `#${p.number} ${p.title}`,
        chip: p.state,
        detail,
        action: { url: p.url },
        children: [],
      };
    });
  const taskNode = (prefix: string, t: TraceTask): Node => {
    const key = `${prefix}/t:${t.id}`;
    const detail = [evidenceText(t.evidence), stage(prsOf(t).map((p) => p.number))].filter(Boolean).join(" · ");
    return { key, label: `${t.id} ${t.title}`, chip: t.state, detail, action: { board: t.path }, children: prNode(key, t) };
  };
  const reqNode = (prefix: string, r: TraceRequirement): Node => {
    const key = `${prefix}/r:${r.id}`;
    return { key, label: r.id, detail: r.text, search: `${r.id} ${r.text}`, action: null, children: g.tasks.filter((t) => t.requirements.includes(r.id)).map((t) => taskNode(key, t)) };
  };
  const storyNode = (prefix: string, s: TraceItem): Node => {
    // Keyed by path: two documents can share an id (reported as a problem).
    const key = `${prefix}/s:${s.path}`;
    const children = s.requirements.flatMap((id) => {
      const r = reqs.get(id);
      return r ? [reqNode(key, r)] : [];
    });
    const tasks = g.tasks.filter((t) => t.requirements.some((id) => s.requirements.includes(id)));
    const numbers = [...new Set(tasks.flatMap((t) => prsOf(t).map((p) => p.number)))];
    return { key, label: docLabel(s), chip: s.status, detail: stage(numbers), action: { doc: s.path }, children };
  };
  const byBoard = <T extends { board: string }>(prefix: string, items: T[], node: (p: string, it: T) => Node): Node[] =>
    g.boards
      .map((b) => ({ b, list: items.filter((it) => it.board === b.name) }))
      .filter(({ list }) => list.length > 0)
      .map(({ b, list }) => {
        const key = `${prefix}/b:${b.name}`;
        return { key, label: b.title || b.name, detail: b.traced ? b.path : `${b.path} · tablero sin trazabilidad`, action: null, children: list.map((it) => node(key, it)) };
      });

  const epicIds = new Set(g.epics.map((e) => e.id).filter(Boolean));
  const roots: Node[] = g.epics.map((e) => {
    const key = `e:${e.path}`;
    // Only a real id links: an epic without one must not adopt stories without one.
    const stories = e.id ? g.stories.filter((s) => s.epic === e.id) : [];
    return { key, label: docLabel(e), chip: e.status, action: { doc: e.path }, children: stories.map((s) => storyNode(key, s)) };
  });
  const orphanStories = g.stories.filter((s) => !epicIds.has(s.epic));
  if (orphanStories.length) roots.push({ key: "g:stories", label: "Historias sin épica", action: null, children: orphanStories.map((s) => storyNode("g:stories", s)) });
  const named = new Set(g.stories.flatMap((s) => s.requirements));
  const looseReqs = g.requirements.filter((r) => !named.has(r.id));
  if (looseReqs.length) roots.push({ key: "g:reqs", label: "Requisitos sin historia", action: null, children: byBoard("g:reqs", looseReqs, reqNode) });
  const looseTasks = g.tasks.filter((t) => t.requirements.length === 0);
  if (looseTasks.length) roots.push({ key: "g:tasks", label: "Tareas sin requisito", action: null, children: byBoard("g:tasks", looseTasks, taskNode) });
  return roots;
}

/** Rows that match, or that lead to one. A row with a match below is opened and keeps only
 * the way to it; a matching row with nothing below keeps all its children, closed. */
function filterTree(nodes: Node[], q: string, open: Set<string>): Node[] {
  return nodes.flatMap((n) => {
    const children = filterTree(n.children, q, open);
    if (children.length) {
      open.add(n.key);
      return [{ ...n, children }];
    }
    return normalize(n.search ?? n.label).includes(q) ? [n] : [];
  });
}

/** Keys from a root to the first row whose key matches. */
function findPath(nodes: Node[], match: (key: string) => boolean): string[] | null {
  for (const n of nodes) {
    if (match(n.key)) return [n.key];
    const below = findPath(n.children, match);
    if (below) return [n.key, ...below];
  }
  return null;
}

interface Gap {
  label: string;
  go(): void;
}

/** Visible rows in order, with their level and parent, for keyboard moves. */
function flatten(nodes: Node[], open: Set<string>, level = 1, parent: string | null = null): { node: Node; level: number; parent: string | null }[] {
  return nodes.flatMap((node) => [
    { node, level, parent },
    ...(open.has(node.key) ? flatten(node.children, open, level + 1, node.key) : []),
  ]);
}

export function TraceView({ api, projectId, onOpenDoc, onOpenBoard }: Props) {
  const [graph, setGraph] = useState<TraceGraph | null>(null);
  const [prs, setPrs] = useState<TracePRs | null>(null);
  // Read apart from the PRs and never blocking the tree; without it no stage shows.
  const [pipeline, setPipeline] = useState<Pipeline | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [open, setOpen] = useState<Set<string> | null>(null);
  const [focus, setFocus] = useState<string | null>(null);
  const [filter, setFilter] = useState("");
  const [watchError, setWatchError] = useState<string | null>(null);
  const rows = useRef<Record<string, HTMLLIElement | null>>({});
  // A row to focus once it is rendered (after a gap opened its ancestors).
  const pendingFocus = useRef<string | null>(null);
  // At most one graph read in flight and one pending, whatever the burst of changes.
  const reads = useRef({ alive: true, inFlight: false, pending: false });

  const loadGraph = useCallback(() => {
    const r = reads.current;
    if (r.inFlight) {
      r.pending = true;
      return;
    }
    r.inFlight = true;
    api
      .graph(projectId)
      .then((g) => r.alive && setGraph(g))
      .catch((err) => r.alive && setError(errorMessage(err)))
      .finally(() => {
        r.inFlight = false;
        if (r.alive && r.pending) {
          r.pending = false;
          loadGraph();
        }
      });
  }, [api, projectId]);

  const loadPipeline = useCallback(() => {
    const r = reads.current;
    api
      .pipeline?.(projectId)
      .then((v) => r.alive && setPipeline(v.pipeline))
      .catch(() => r.alive && setPipeline(null));
  }, [api, projectId]);

  const loadPRs = useCallback(() => {
    const r = reads.current;
    setPrs(null);
    api
      .pullRequests(projectId)
      .then((p) => r.alive && setPrs(p))
      .catch((err) => r.alive && setPrs({ repo: "", read: 0, limit: 0, pullRequests: [], problems: [], problem: { kind: "error", message: "No se pudieron leer los PRs.", hint: errorMessage(err), detail: "" } }));
    loadPipeline();
  }, [api, projectId, loadPipeline]);

  useEffect(() => {
    const r = { alive: true, inFlight: false, pending: false };
    reads.current = r;
    loadGraph();
    // PRs come later and never block the tree; only «Actualizar PRs» reads them again.
    loadPRs();
    // Documents and boards are markdown: the same observer as Documentos refreshes the graph.
    api.watch?.(projectId).catch((err) => r.alive && setWatchError(errorMessage(err)));
    const off = api.onChanged?.((e) => {
      if (e.projectId !== projectId) return;
      loadGraph();
      if (e.paths.includes(".chuli/environments.json")) loadPipeline();
    });
    return () => {
      r.alive = false;
      off?.();
    };
  }, [api, projectId, loadGraph, loadPRs, loadPipeline]);

  const fullTree = useMemo(() => (graph ? buildTree(graph, prs, pipeline) : []), [graph, prs, pipeline]);
  const query = normalize(filter.trim());
  const filtered = useMemo(() => {
    if (!query) return null;
    const open = new Set<string>();
    return { tree: filterTree(fullTree, query, open), open };
  }, [fullTree, query]);
  const tree = filtered?.tree ?? fullTree;
  // Rows opened or closed by hand while filtering; they last until the query changes.
  const [filterToggles, setFilterToggles] = useState<{ query: string; open: Map<string, boolean> }>({ query: "", open: new Map() });
  // Top-level rows start open; the rest, closed. A filter opens the way to each match.
  const expanded = useMemo(() => {
    if (!filtered) return open ?? new Set(fullTree.map((n) => n.key));
    const next = new Set(filtered.open);
    if (filterToggles.query === query) filterToggles.open.forEach((isOpen, key) => (isOpen ? next.add(key) : next.delete(key)));
    return next;
  }, [filtered, filterToggles, query, open, fullTree]);
  const visible = useMemo(() => flatten(tree, expanded), [tree, expanded]);

  useEffect(() => {
    const key = pendingFocus.current;
    if (!key || !rows.current[key]) return;
    pendingFocus.current = null;
    rows.current[key]?.scrollIntoView?.({ block: "nearest" });
    rows.current[key]?.focus();
  });

  /** Brings a row into view: clears the filter and opens its ancestors. */
  const goTo = useCallback(
    (match: (key: string) => boolean): boolean => {
      const path = findPath(fullTree, match);
      if (!path) return false;
      setFilter("");
      setOpen((prev) => {
        const next = new Set(prev ?? fullTree.map((n) => n.key));
        path.slice(0, -1).forEach((k) => next.add(k));
        return next;
      });
      const key = path[path.length - 1];
      setFocus(key);
      pendingFocus.current = key;
      return true;
    },
    [fullTree],
  );

  const gaps = useMemo(() => {
    if (!graph) return null;
    const done = graph.tasks.filter((t) => t.state === "DONE");
    const linked = new Set((prs?.pullRequests ?? []).flatMap((p) => p.tasks));
    const toTask = (id: string) => () => goTo((k) => k.endsWith(`/t:${id}`));
    const groups: { title: string; items: Gap[] }[] = [
      {
        title: "Historias sin requisitos",
        items: graph.stories.filter((s) => s.requirements.length === 0).map((s) => ({ label: docLabel(s), go: () => goTo((k) => k.endsWith(`/s:${s.path}`)) })),
      },
      {
        title: "Requisitos sin tareas",
        items: graph.requirements
          .filter((r) => !graph.tasks.some((t) => t.requirements.includes(r.id)))
          .map((r) => ({ label: `${r.id} · ${r.text}`, go: () => goTo((k) => k.endsWith(`/r:${r.id}`)) })),
      },
    ];
    // Without PRs read, every DONE task would look unlinked: say it can't be checked.
    let prNote: string | null = null;
    if (prs === null) prNote = "Tareas DONE sin PR vinculado: esperando los PRs…";
    else if (prs.problem) prNote = `Tareas DONE sin PR vinculado: no se puede comprobar (${prs.problem.message})`;
    else groups.push({ title: "Tareas DONE sin PR vinculado", items: done.filter((t) => !linked.has(t.id)).map((t) => ({ label: `${t.id} ${t.title}`, go: toTask(t.id) })) });
    groups.push({
      title: "Tareas DONE con evidencia desactualizada o sin evidencia",
      items: done
        .filter((t) => t.evidence.status === "stale" || t.evidence.status === "none")
        .map((t) => ({ label: `${t.id} ${t.title} · ${evidenceLabel[t.evidence.status]}`, go: toTask(t.id) })),
    });
    const problems = [...graph.problems, ...(prs?.problems ?? [])];
    groups.push({
      title: "Problemas",
      items: problems.map((p) => ({
        label: `${p.id || p.path} · ${p.message}`,
        go: () => {
          // A PR problem points to the PR; the rest, to its row or else to its file.
          if (/^https?:\/\//.test(p.path)) return void api.openExternal(p.path).catch((err) => setError(errorMessage(err)));
          if (goTo((k) => k.endsWith(`:${p.path}`) || (!!p.id && k.endsWith(`/t:${p.id}`)))) return;
          if (p.path.startsWith("odd/tasks/")) onOpenBoard(p.path);
          else onOpenDoc(p.path);
        },
      })),
    });
    const shown = groups.filter((g) => g.items.length > 0);
    return { groups: shown, total: shown.reduce((n, g) => n + g.items.length, 0), prNote };
  }, [graph, prs, goTo, api, onOpenBoard, onOpenDoc]);
  const current = visible.some((r) => r.node.key === focus) ? focus : visible[0]?.node.key ?? null;

  const toggle = useCallback(
    (key: string, to?: boolean) => {
      if (filtered) {
        // Kept apart from the unfiltered state: clearing the filter restores the tree as it was.
        setFilterToggles((prev) => {
          const next = new Map(prev.query === query ? prev.open : []);
          next.set(key, to ?? !expanded.has(key));
          return { query, open: next };
        });
        return;
      }
      setOpen((prev) => {
        const next = new Set(prev ?? fullTree.map((n) => n.key));
        if (to ?? !next.has(key)) next.add(key);
        else next.delete(key);
        return next;
      });
    },
    [fullTree, filtered, query, expanded],
  );

  const activate = useCallback(
    (node: Node) => {
      const a = node.action;
      if (!a) {
        if (node.children.length) toggle(node.key);
      } else if ("doc" in a) onOpenDoc(a.doc);
      else if ("board" in a) onOpenBoard(a.board);
      else api.openExternal(a.url).catch((err) => setError(errorMessage(err)));
    },
    [api, onOpenDoc, onOpenBoard, toggle],
  );

  function move(key: string | null) {
    if (!key) return;
    setFocus(key);
    rows.current[key]?.focus();
  }

  function onKey(e: KeyboardEvent) {
    const i = visible.findIndex((r) => r.node.key === current);
    if (i < 0) return;
    const { node, parent } = visible[i];
    const isOpen = expanded.has(node.key);
    switch (e.key) {
      case "ArrowDown":
        move(visible[i + 1]?.node.key ?? null);
        break;
      case "ArrowUp":
        move(visible[i - 1]?.node.key ?? null);
        break;
      case "Home":
        move(visible[0].node.key);
        break;
      case "End":
        move(visible[visible.length - 1].node.key);
        break;
      case "ArrowRight":
        if (!node.children.length) break;
        if (isOpen) move(node.children[0].key);
        else toggle(node.key, true);
        break;
      case "ArrowLeft":
        if (isOpen && node.children.length) toggle(node.key, false);
        else move(parent);
        break;
      case "Enter":
        activate(node);
        break;
      default:
        return;
    }
    e.preventDefault();
  }

  function renderNode(node: Node, level: number) {
    const isOpen = expanded.has(node.key);
    const label = [node.label, node.chip, node.detail].filter(Boolean).join(" · ");
    return (
      // The treeitem itself takes focus (roving tabindex), as the ARIA tree pattern asks.
      <li
        key={node.key}
        ref={(el) => {
          rows.current[node.key] = el;
        }}
        role="treeitem"
        aria-label={label}
        aria-level={level}
        aria-expanded={node.children.length ? isOpen : undefined}
        className="trace-item"
        tabIndex={node.key === current ? 0 : -1}
        onFocus={(e) => e.target === e.currentTarget && setFocus(node.key)}
      >
        <div
          className="trace-row"
          onClick={() => {
            setFocus(node.key);
            activate(node);
          }}
        >
          <span
            className="chevron"
            aria-hidden="true"
            onClick={(e) => {
              // Mouse shortcut: fold without opening the row's target.
              if (!node.children.length) return;
              e.stopPropagation();
              setFocus(node.key);
              toggle(node.key);
            }}
          >
            {node.children.length ? (isOpen ? "▾" : "▸") : " "}
          </span>
          <span className="trace-label">{node.label}</span>
          {node.chip && <span className={`state state-${node.chip.toLowerCase()}`}>{node.chip}</span>}
          {node.detail && <span className="trace-detail">{node.detail}</span>}
        </div>
        {node.children.length > 0 && isOpen && <ul role="group">{node.children.map((c) => renderNode(c, level + 1))}</ul>}
      </li>
    );
  }

  if (error)
    return (
      <div role="alert" className="alert">
        {error}
      </div>
    );
  if (!graph) return <p className="muted">Armando la trazabilidad…</p>;

  const empty = graph.epics.length === 0 && graph.stories.length === 0 && !graph.boards.some((b) => b.traced);
  return (
    <div className="trace">
      {watchError && <p className="muted watch-notice">No se actualiza sola: {watchError}. Cambiá de proyecto y volvé para recargar.</p>}
      <div className="boards-toolbar">
        {prs === null ? (
          <p className="muted">Consultando PRs…</p>
        ) : prs.problem ? (
          <div role="status" className="gh-problem">
            <p>
              <strong>{prs.problem.message}</strong> Sin PRs vinculados.
            </p>
            <p>{prs.problem.hint}</p>
          </div>
        ) : (
          <p className="muted">
            {prs.read} PRs leídos (tope {prs.limit}); {prs.pullRequests.length} con sección de trazabilidad.
          </p>
        )}
        <button type="button" onClick={loadPRs} disabled={prs === null}>
          Actualizar PRs
        </button>
      </div>
      {empty ? (
        <section className="trace-empty" aria-label="Sin trazabilidad">
          <h2>Este proyecto todavía no tiene trazabilidad</h2>
          <p>
            Sumá épicas e historias con frontmatter (<code>type: epic</code> o <code>type: story</code>) y tableros con{" "}
            <code>Trace mode: requirements-v1</code>. Los PRs se vinculan con la sección <code>## Trazabilidad</code>.
          </p>
          <button type="button" onClick={() => api.openExternal(conventionUrl).catch((err) => setError(errorMessage(err)))}>
            Ver la convención
          </button>
        </section>
      ) : null}
      {gaps && !empty && (
        <section className="trace-gaps" aria-label="Huecos">
          <h2 aria-live="polite">Huecos ({gaps.total})</h2>
          {gaps.total === 0 && !gaps.prNote && <p className="muted">Sin huecos: todo está vinculado y con evidencia.</p>}
          {gaps.prNote && <p className="muted">{gaps.prNote}</p>}
          {gaps.groups.map((g) => (
            <details key={g.title} open={g.items.length <= 10 || undefined}>
              <summary>
                {g.title} ({g.items.length})
              </summary>
              <ul>
                {g.items.map((it, i) => (
                  <li key={i}>
                    <button type="button" className="gap-item" onClick={it.go}>
                      {it.label}
                    </button>
                  </li>
                ))}
              </ul>
            </details>
          ))}
        </section>
      )}
      {fullTree.length > 0 && (
        <div className="doc-filter">
          <label htmlFor="trace-filter" className="sr-only">
            Filtrar por ID o título
          </label>
          <input
            id="trace-filter"
            type="search"
            placeholder="Filtrar por ID o título…"
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Escape") setFilter("");
            }}
          />
        </div>
      )}
      {filtered && tree.length === 0 && <p className="muted">Nada coincide con «{filter.trim()}».</p>}
      {tree.length > 0 && (
        <ul role="tree" aria-label="Trazabilidad" className="trace-tree" onKeyDown={onKey}>
          {tree.map((n) => renderNode(n, 1))}
        </ul>
      )}
      {graph.unclassified.length > 0 && (
        <section className="trace-unclassified" aria-label="Sin clasificar">
          <h2>Sin clasificar ({graph.unclassified.length})</h2>
          <p className="muted">
            Markdown sin <code>type</code>. Cada uno trae una propuesta de frontmatter para pegar al principio del archivo; la app no lo
            escribe. Con <code>type: doc</code> queda como documento de referencia, fuera del árbol.
          </p>
          <details open={graph.unclassified.length <= 10 || undefined}>
            <summary>Propuestas ({graph.unclassified.length})</summary>
            <ul>
              {graph.unclassified.map((u) => (
                <Proposal key={u.path} doc={u} onOpen={() => onOpenDoc(u.path)} />
              ))}
            </ul>
          </details>
        </section>
      )}
    </div>
  );
}

/** One unclassified document: its path opens it, Copiar puts its proposal on the clipboard. */
function Proposal({ doc, onOpen }: { doc: UnclassifiedDoc; onOpen(): void }) {
  const [status, setStatus] = useState("");
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);
  const copy = async () => {
    clearTimeout(timer.current);
    try {
      if (!navigator.clipboard) throw new Error("sin portapapeles");
      await navigator.clipboard.writeText(doc.block);
      setStatus("Copiado");
    } catch {
      setStatus("No se pudo copiar");
    }
    timer.current = setTimeout(() => setStatus(""), 2500);
  };
  return (
    <li className="proposal">
      <div className="proposal-head">
        <button type="button" className="gap-item" onClick={onOpen}>
          {doc.path}
        </button>
        <span role="status" className="code-status">
          {status}
        </span>
        <button type="button" className="code-copy" onClick={copy} aria-label={`Copiar la propuesta para ${doc.path}`}>
          Copiar
        </button>
      </div>
      <pre>{doc.block}</pre>
    </li>
  );
}
