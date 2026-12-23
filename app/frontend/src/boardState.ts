import type { Board, BoardTask } from "./api";

/** Nothing left to do. A board that could not be read is never finished. */
export function isFinished(b: Board): boolean {
  return !b.error && b.tasks.length + b.active > 0 && b.done >= b.active;
}

/** Boards are titled "Feature: …" by the template; lists drop the prefix. */
export function boardName(b: Board): string {
  return b.title.replace(/^Feature:\s*/i, "") || b.path;
}

export interface TaskGroup {
  id: string;
  label: string;
  tasks: BoardTask[];
  /** Closed work starts folded. */
  closed: boolean;
}

const groups: { id: string; label: string; states: string[]; closed: boolean }[] = [
  { id: "blocked", label: "Bloqueadas", states: ["BLOCKED"], closed: false },
  { id: "doing", label: "En curso", states: ["IN_PROGRESS", "VERIFYING"], closed: false },
  { id: "ready", label: "Listas para empezar", states: ["READY"], closed: false },
  { id: "planned", label: "Pendientes", states: ["PLANNED"], closed: false },
  { id: "other", label: "Con otro estado", states: [], closed: false },
  { id: "done", label: "Hechas", states: ["DONE"], closed: true },
  { id: "cancelled", label: "Canceladas", states: ["CANCELLED"], closed: true },
];
const known = new Set(groups.flatMap((g) => g.states));

/** Tasks by state, skipping empty groups. A state the template does not define keeps its own group. */
export function groupTasks(tasks: BoardTask[]): TaskGroup[] {
  return groups
    .map(({ states, ...g }) => ({ ...g, tasks: tasks.filter((t) => (g.id === "other" ? !known.has(t.state) : states.includes(t.state))) }))
    .filter((g) => g.tasks.length > 0);
}

/** One line on where an unfinished board stands. */
export function nextStep(b: Board): string {
  const by = new Map(groupTasks(b.tasks).map((g) => [g.id, g.tasks]));
  const name = (t: BoardTask) => `${t.id} · ${t.title}`;
  const doing = by.get("doing");
  if (doing) return doing.map(name).join(", ");
  const ready = by.get("ready");
  if (ready) return `Lista para empezar: ${name(ready[0])}`;
  const blocked = by.get("blocked")?.length ?? 0;
  if (blocked) return blocked === 1 ? "Sin avance: hay una tarea bloqueada" : `Sin avance: hay ${blocked} tareas bloqueadas`;
  return "Ninguna tarea está lista para empezar";
}

/** A task to work on in a session. */
export interface TaskRef {
  boardPath: string;
  taskID: string;
  title: string;
}

/** Short name of a session's task: the board title is not stored with it. */
export function taskLabel(t: { boardPath?: string; taskID?: string }): string {
  return `${t.taskID} · ${(t.boardPath ?? "").replace(/^.*\//, "").replace(/\.md$/i, "")}`;
}

/**
 * First message for the agent. The board is the project's text and goes to a
 * terminal: a control character there could press Enter or move the cursor.
 */
export function taskBrief(t: { boardPath?: string; taskID?: string }): string {
  return `Trabajá la tarea ${t.taskID} del tablero ${t.boardPath}. Leé primero el tablero y su especificación.`.replace(/\p{C}/gu, "");
}

/** People and roles named in Owner. */
export function owners(t: BoardTask): string[] {
  const names = t.owner.split(/[,;]/).map((n) => n.trim().replace(/^@/, ""));
  return names.filter((n) => n && n.toLowerCase() !== "none");
}

const plain = (s: string) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase().trim();

export interface OwnedTask {
  board: Board;
  task: BoardTask;
}

/** Open tasks of the active boards: the ones of user, and the rest by owner. */
export function openByOwner(boards: Board[], user: string): { mine: OwnedTask[]; others: { owner: string; tasks: OwnedTask[] }[] } {
  const mine: OwnedTask[] = [];
  const others = new Map<string, { owner: string; tasks: OwnedTask[] }>();
  for (const board of boards) {
    if (board.error || isFinished(board)) continue;
    for (const task of board.tasks) {
      if (task.state === "DONE" || task.state === "CANCELLED") continue;
      const names = owners(task);
      if (user && names.some((n) => plain(n) === plain(user))) {
        mine.push({ board, task });
        continue;
      }
      for (const owner of names.length > 0 ? names : ["Sin responsable"]) {
        const entry = others.get(plain(owner)) ?? { owner, tasks: [] };
        entry.tasks.push({ board, task });
        others.set(plain(owner), entry);
      }
    }
  }
  return { mine, others: [...others.values()].sort((a, b) => b.tasks.length - a.tasks.length || a.owner.localeCompare(b.owner)) };
}
