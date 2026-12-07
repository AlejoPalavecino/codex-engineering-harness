import { useCallback, useEffect, useMemo, useRef, useState, type KeyboardEvent } from "react";
import {
  errorMessage,
  type TraceApi,
  type TraceEvidence,
  type TraceGraph,
  type TraceItem,
  type TracePRs,
  type TraceRequirement,
  type TraceTask,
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
  action: Action;
  children: Node[];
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

function buildTree(g: TraceGraph, prs: TracePRs | null): Node[] {
  const reqs = new Map(g.requirements.map((r) => [r.id, r]));
  const prNode = (prefix: string, t: TraceTask): Node[] =>
    (prs?.pullRequests ?? [])
      .filter((p) => p.tasks.includes(t.id))
      .map((p) => ({
        key: `${prefix}/p:${p.number}`,
        label: `#${p.number} ${p.title}`,
        chip: p.state,
        action: { url: p.url },
        children: [],
      }));
  const taskNode = (prefix: string, t: TraceTask): Node => {
    const key = `${prefix}/t:${t.id}`;
    return { key, label: `${t.id} ${t.title}`, chip: t.state, detail: evidenceText(t.evidence), action: { board: t.path }, children: prNode(key, t) };
  };
  const reqNode = (prefix: string, r: TraceRequirement): Node => {
    const key = `${prefix}/r:${r.id}`;
    return { key, label: r.id, detail: r.text, action: null, children: g.tasks.filter((t) => t.requirements.includes(r.id)).map((t) => taskNode(key, t)) };
  };
  const storyNode = (prefix: string, s: TraceItem): Node => {
    // Keyed by path: two documents can share an id (reported as a problem).
    const key = `${prefix}/s:${s.path}`;
    const children = s.requirements.flatMap((id) => {
      const r = reqs.get(id);
      return r ? [reqNode(key, r)] : [];
    });
    return { key, label: docLabel(s), chip: s.status, action: { doc: s.path }, children };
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
  const [error, setError] = useState<string | null>(null);
  const [open, setOpen] = useState<Set<string> | null>(null);
  const [focus, setFocus] = useState<string | null>(null);
  const rows = useRef<Record<string, HTMLLIElement | null>>({});

  useEffect(() => {
    let cancelled = false;
    api
      .graph(projectId)
      .then((g) => !cancelled && setGraph(g))
      .catch((err) => !cancelled && setError(errorMessage(err)));
    // PRs come later and never block the tree.
    api
      .pullRequests(projectId)
      .then((p) => !cancelled && setPrs(p))
      .catch((err) => !cancelled && setPrs({ repo: "", read: 0, limit: 0, pullRequests: [], problems: [], problem: { kind: "error", message: "No se pudieron leer los PRs.", hint: errorMessage(err), detail: "" } }));
    return () => {
      cancelled = true;
    };
  }, [api, projectId]);

  const tree = useMemo(() => (graph ? buildTree(graph, prs) : []), [graph, prs]);
  // Top-level rows start open; the rest, closed.
  const expanded = useMemo(() => open ?? new Set(tree.map((n) => n.key)), [open, tree]);
  const visible = useMemo(() => flatten(tree, expanded), [tree, expanded]);
  const current = visible.some((r) => r.node.key === focus) ? focus : visible[0]?.node.key ?? null;

  const toggle = useCallback((key: string, to?: boolean) => {
    setOpen((prev) => {
      const next = new Set(prev ?? tree.map((n) => n.key));
      if (to ?? !next.has(key)) next.add(key);
      else next.delete(key);
      return next;
    });
  }, [tree]);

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
      {tree.length > 0 && (
        <ul role="tree" aria-label="Trazabilidad" className="trace-tree" onKeyDown={onKey}>
          {tree.map((n) => renderNode(n, 1))}
        </ul>
      )}
    </div>
  );
}
