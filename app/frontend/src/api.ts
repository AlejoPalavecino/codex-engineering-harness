import { Call, Events } from "@wailsio/runtime";

export interface Project {
  id: string;
  name: string;
  path: string;
  available: boolean;
}

export interface ProjectsApi {
  list(): Promise<Project[]>;
  add(path: string): Promise<Project>;
  remove(id: string): Promise<void>;
  pickFolder(): Promise<string>;
}

const service = "main.ProjectsService";

export const projectsApi: ProjectsApi = {
  list: async () => (await Call.ByName(`${service}.List`)) ?? [],
  add: (path) => Call.ByName(`${service}.Add`, path),
  remove: (id) => Call.ByName(`${service}.Remove`, id),
  pickFolder: async () => (await Call.ByName(`${service}.PickFolder`)) ?? "",
};

export function errorMessage(err: unknown): string {
  if (err instanceof Error && err.message) return err.message;
  if (typeof err === "string") return err;
  return "Ocurrió un error inesperado.";
}

export interface DocEntry {
  path: string;
  dir: string;
  name: string;
}

export interface DocMeta {
  id: string;
  type: string;
  title: string;
  status: string;
}

export interface Doc {
  path: string;
  meta: DocMeta | null;
  body: string;
}

/** Markdown files of a project that changed on disk. */
export interface DocsChanged {
  projectId: string;
  paths: string[];
}

export interface DocsApi {
  list(projectId: string): Promise<DocEntry[]>;
  read(projectId: string, path: string): Promise<Doc>;
  /** Reads an image referenced from docPath as a data: URL (inside the project only). */
  readImage?(projectId: string, docPath: string, src: string): Promise<string>;
  openExternal(url: string): Promise<void>;
  /** Starts observing the project's markdown files (stops the previous one). */
  watch?(projectId: string): Promise<void>;
  /** Subscribes to changes; returns the unsubscribe function. */
  onChanged?(cb: (e: DocsChanged) => void): () => void;
}

const docsService = "main.DocsService";

export const docsApi: DocsApi = {
  list: async (projectId) => (await Call.ByName(`${docsService}.List`, projectId)) ?? [],
  read: (projectId, path) => Call.ByName(`${docsService}.Read`, projectId, path),
  readImage: async (projectId, docPath, src) => (await Call.ByName(`${docsService}.ReadImage`, projectId, docPath, src)) ?? "",
  openExternal: (url) => Call.ByName(`${docsService}.OpenExternal`, url),
  watch: (projectId) => Call.ByName(`${docsService}.Watch`, projectId),
  onChanged: (cb) => Events.On("docs:changed", (ev) => cb(ev.data as DocsChanged)),
};

export interface BoardTask {
  id: string;
  title: string;
  state: string;
  dependsOn: string;
  owner: string;
  acceptance: string;
  evidence: string;
  blocker: string;
}

/** A TTP board (odd/tasks/*.md) parsed for display only. */
export interface Board {
  path: string;
  title: string;
  approval: string;
  tasks: BoardTask[];
  done: number;
  active: number;
  error?: string;
}

/** Result of the profile's taskboard.py check: never "valid" unless it ran and passed. */
export interface Validity {
  status: "valid" | "invalid" | "unchecked";
  output: string;
  cause: string;
  profile: string;
}

export interface TaskboardsApi {
  list(projectId: string): Promise<Board[]>;
  check(projectId: string, path: string): Promise<Validity>;
  /** Name Git signs with in the project; "" when unset. */
  user?(projectId: string): Promise<string>;
}

const boardsService = "main.TaskboardsService";

export const taskboardsApi: TaskboardsApi = {
  list: async (projectId) => (await Call.ByName(`${boardsService}.List`, projectId)) ?? [],
  check: (projectId, path) => Call.ByName(`${boardsService}.Check`, projectId, path),
  user: (projectId) => Call.ByName(`${boardsService}.User`, projectId),
};

export interface GitHubItem {
  number: number;
  title: string;
  author: string;
  labels: string[];
  updatedAt: string;
  url: string;
}

/** Why the GitHub lists are missing, and how to fix it (REQ-008). */
export interface GitHubProblem {
  kind: "no-remote" | "not-github" | "gh-missing" | "auth" | "network" | "error";
  message: string;
  hint: string;
  detail: string;
}

export interface GitHubData {
  repo: string;
  pullRequests: GitHubItem[];
  issues: GitHubItem[];
  problem: GitHubProblem | null;
}

export interface GitHubApi {
  open(projectId: string): Promise<GitHubData>;
  openExternal(url: string): Promise<void>;
}

export const githubApi: GitHubApi = {
  open: (projectId) => Call.ByName("main.GitHubService.Open", projectId),
  openExternal: (url) => Call.ByName(`${docsService}.OpenExternal`, url),
};

/** An epic or a story read from a document's frontmatter (v3.1 REQ-001). */
export interface TraceItem {
  id: string;
  type: string;
  title: string;
  status: string;
  path: string;
  epic: string;
  requirements: string[];
}

export interface TraceProblem {
  path: string;
  id: string;
  message: string;
}

export interface TraceBoard {
  name: string;
  path: string;
  title: string;
  traced: boolean;
}

/** IDs are qualified by board: "<board>#REQ-001". */
export interface TraceRequirement {
  id: string;
  board: string;
  text: string;
}

export interface TraceCase {
  name: string;
  kind: string;
  status: string;
}

/** Never "current" unless the profile's validator confirmed it (REQ-004). */
export interface TraceEvidence {
  status: "none" | "current" | "stale" | "unchecked";
  cause?: string;
  cases?: TraceCase[];
}

export interface TraceTask {
  id: string;
  board: string;
  path: string;
  title: string;
  state: string;
  requirements: string[];
  evidence: TraceEvidence;
}

/** A markdown file without type and the frontmatter proposed for it (v3.1 REQ-006). */
export interface UnclassifiedDoc {
  path: string;
  type: string;
  id: string;
  title: string;
  /** The exact text that Copiar puts on the clipboard. */
  block: string;
}

export interface TraceGraph {
  epics: TraceItem[];
  stories: TraceItem[];
  problems: TraceProblem[];
  boards: TraceBoard[];
  requirements: TraceRequirement[];
  tasks: TraceTask[];
  unclassified: UnclassifiedDoc[];
}

export interface TracePullRequest {
  number: number;
  title: string;
  state: string;
  url: string;
  mergedAt?: string;
  tasks: string[];
  requirements: string[];
}

export interface TracePRs {
  repo: string;
  read: number;
  limit: number;
  pullRequests: TracePullRequest[];
  problems: TraceProblem[];
  problem: GitHubProblem | null;
}

export interface TraceApi {
  graph(projectId: string): Promise<TraceGraph>;
  pullRequests(projectId: string): Promise<TracePRs>;
  /** The environments pipeline, for the stage of each PR, task and story (v3.1 Corte 2 REQ-007). */
  pipeline?(projectId: string): Promise<EnvironmentsView>;
  openExternal(url: string): Promise<void>;
  /** Same observer as DocsApi: boards are markdown too. */
  watch?(projectId: string): Promise<void>;
  onChanged?(cb: (e: DocsChanged) => void): () => void;
}

// Go sends empty slices as null and omits empty optional fields.
const items = (list: TraceItem[] | null) => (list ?? []).map((i) => ({ ...i, epic: i.epic ?? "", requirements: i.requirements ?? [] }));

export function normalizeGraph(g: TraceGraph): TraceGraph {
  return {
    epics: items(g.epics),
    stories: items(g.stories),
    problems: g.problems ?? [],
    boards: g.boards ?? [],
    requirements: g.requirements ?? [],
    tasks: (g.tasks ?? []).map((t) => ({ ...t, requirements: t.requirements ?? [] })),
    unclassified: g.unclassified ?? [],
  };
}

export function normalizePRs(p: TracePRs): TracePRs {
  return {
    ...p,
    pullRequests: (p.pullRequests ?? []).map((pr) => ({ ...pr, tasks: pr.tasks ?? [], requirements: pr.requirements ?? [] })),
    problems: p.problems ?? [],
    problem: p.problem ?? null,
  };
}

const traceService = "main.TraceService";

export const traceApi: TraceApi = {
  graph: async (projectId) => normalizeGraph(await Call.ByName(`${traceService}.Graph`, projectId)),
  pullRequests: async (projectId) => normalizePRs(await Call.ByName(`${traceService}.PullRequests`, projectId)),
  pipeline: (projectId) => environmentsApi.pipeline(projectId),
  openExternal: (url) => Call.ByName(`${docsService}.OpenExternal`, url),
  watch: docsApi.watch,
  onChanged: docsApi.onChanged,
};

/** The environments file as read (v3.1 Corte 2 REQ-001). */
export interface Stage {
  name: string;
  signal: "branch" | "tag" | "deployment";
  branch?: string;
  tag?: string;
  deployment?: string;
}

export interface EnvironmentsFile {
  path: string;
  found: boolean;
  stages: Stage[];
  problems: TraceProblem[];
}

/** The commit that represents a stage, or why it could not be compared. */
export interface StageHead {
  name: string;
  signal: string;
  ref: string;
  commit?: string;
  checked: boolean;
  cause?: string;
  hint?: string;
}

export type GateStatus = "met" | "pending" | "failed" | "unchecked";

/** What a PR needs to reach its next stage (REQ-003). */
export interface Gate {
  kind: "ci" | "evidence" | "rules";
  source: "github" | "tablero";
  status: GateStatus;
  details: string[];
  cause?: string;
}

export interface HotfixLine {
  stage: string;
  reason: string;
}

export interface PipelinePR {
  number: number;
  title: string;
  url: string;
  mergedAt: string;
  mergeCommit: string;
  base: string;
  stages: { stage: string; status: "present" | "absent" | "unchecked" }[];
  current: string;
  named: string[];
  hotfix?: HotfixLine;
  next?: string;
  gates: Gate[];
}

export interface PipelineGap {
  kind: string;
  pr: number;
  stage: string;
  /** The back-merge task that Copiar puts on the clipboard. */
  task: string;
}

/** A difference between the environments file and the remote (REQ-005). */
export interface PipelineDrift {
  kind: string;
  level: "problem" | "warning";
  stage: string;
  ref: string;
  cause: string;
  hint: string;
}

export interface Pipeline {
  stages: StageHead[];
  pullRequests: PipelinePR[];
  gaps: PipelineGap[];
  problems: TraceProblem[];
  drift: PipelineDrift[];
}

export interface EnvironmentsView {
  file: EnvironmentsFile;
  pipeline: Pipeline | null;
  repo: string;
  read: number;
  limit: number;
  /** Task IDs each PR names, keyed by PR number. */
  linked: Record<number, string[]>;
  tasks: TraceTask[];
  problem: GitHubProblem | null;
}

/** One step of the guided levels (REQ-006). */
export interface LevelStep {
  level: number;
  title: string;
  status: "met" | "missing" | "unchecked";
  cause?: string;
}

export interface Proposal {
  from: number;
  to: number;
  gain: string;
  files: { path: string; content: string }[];
  command?: string;
  notes: string[];
}

export interface ProjectLevels {
  level: number;
  atLeast: boolean;
  cause?: string;
  steps: LevelStep[];
  next: Proposal | null;
}

export interface EnvironmentsApi {
  pipeline(projectId: string): Promise<EnvironmentsView>;
  levels(projectId: string): Promise<ProjectLevels>;
  openExternal(url: string): Promise<void>;
  /** Same observer as DocsApi: it also reports the environments file. */
  watch?(projectId: string): Promise<void>;
  onChanged?(cb: (e: DocsChanged) => void): () => void;
}

export function normalizeEnvironments(v: EnvironmentsView): EnvironmentsView {
  const p = v.pipeline;
  return {
    ...v,
    file: { ...v.file, stages: v.file.stages ?? [], problems: v.file.problems ?? [] },
    pipeline: p
      ? {
          stages: p.stages ?? [],
          pullRequests: (p.pullRequests ?? []).map((pr) => ({
            ...pr,
            stages: pr.stages ?? [],
            named: pr.named ?? [],
            gates: (pr.gates ?? []).map((g) => ({ ...g, details: g.details ?? [] })),
          })),
          gaps: p.gaps ?? [],
          problems: p.problems ?? [],
          drift: p.drift ?? [],
        }
      : null,
    linked: v.linked ?? {},
    tasks: (v.tasks ?? []).map((t) => ({ ...t, requirements: t.requirements ?? [] })),
    problem: v.problem ?? null,
  };
}

export function normalizeLevels(l: ProjectLevels): ProjectLevels {
  return {
    ...l,
    steps: l.steps ?? [],
    next: l.next ? { ...l.next, files: l.next.files ?? [], notes: l.next.notes ?? [] } : null,
  };
}

const environmentsService = "main.EnvironmentsService";

export const environmentsApi: EnvironmentsApi = {
  pipeline: async (projectId) => normalizeEnvironments(await Call.ByName(`${environmentsService}.Pipeline`, projectId)),
  levels: async (projectId) => normalizeLevels(await Call.ByName(`${environmentsService}.Levels`, projectId)),
  openExternal: (url) => Call.ByName(`${docsService}.OpenExternal`, url),
  watch: docsApi.watch,
  onChanged: docsApi.onChanged,
};

/** The model and effort of a role. label is AGY's exact name for the model. */
export interface RoleModel {
  model: string;
  effort: string;
  label?: string;
}

export type TeamRoles = Record<string, RoleModel>;

export interface RoleSpec {
  id: string;
  name: string;
  summary: string;
}

export interface ProfilePreset {
  id: string;
  name: string;
  description: string;
  roles: TeamRoles;
}

/** One line of a model selector. */
export interface ModelOption {
  id: string;
  name: string;
  group: string;
  /** There are at least two newer versions of the same family. */
  older: boolean;
  /** Effort to exact ID, for AGY models that carry the effort in the ID. */
  variants?: Record<string, string>;
}

/** What a client accepts per role, and where that list came from. */
export interface ModelCatalog {
  source: string;
  orchestrator: ModelOption[];
  specialists: ModelOption[];
  efforts: string[];
  /** Readable names of the models the teams use, listed or not. */
  names?: Record<string, string>;
  /** A listed orchestrator model without variants already fixes its effort (AGY). */
  exactOrchestrator?: boolean;
}

export interface ProfilePreflight {
  powerShellOK: boolean;
  pythonOK: boolean;
  detail: string;
}

export interface SavedTeam {
  name: string;
  roles: TeamRoles;
}

export interface ProfileProgress {
  token: string;
  stage: string;
  label: string;
}

/** A supported client and the state of its Chuli profile. */
export interface ProfileClient {
  id: string;
  name: string;
  home: string;
  installed: string;
  presets: ProfilePreset[];
  defaultPreset: string;
  detected: boolean;
  /** What the installer recorded; a session may use something else. */
  preset: string;
  roles: TeamRoles;
  error: string;
}

export interface ProfileRequest {
  client: string;
  action: "install" | "update" | "models" | "rollback";
  preset: string;
  roles?: TeamRoles;
  adoptGentle: boolean;
}

/** A reviewed plan. Only a plan with a token can be applied, after confirming. */
export interface ProfilePlan {
  token: string;
  client: string;
  action: string;
  version: string;
  preset: string;
  adopt: boolean;
  preview: string;
  gentleConflict: boolean;
  message: string;
}

export interface DoctorReport {
  output: string;
  error: string;
}

export interface UpdateNotice {
  latest: string;
  title: string;
  url: string;
  notes: string;
  /** Running version; "" in a local build. */
  app: string;
  appOutdated: boolean;
  profiles: { id: string; name: string; installed: string }[];
}

export interface Connection {
  id: string;
  name: string;
  purpose: string;
  guideURL: string;
  instructions: string;
  state: "none" | "managed" | "external";
  /** Variable the server reads its key from, and whether the app sees it. */
  tokenEnv: string;
  tokenSet: boolean;
  error: string;
}

export interface ToolsView {
  connections: Connection[];
  others: { id: string; where: string }[];
  connectionsError: string;
  skills: { name: string; description: string; own: boolean; enabled: boolean }[];
  skillsError: string;
}

/** Without a token nothing was chosen. */
export interface ToolPlan {
  token: string;
  client: string;
  title: string;
  preview: string;
}

export interface ProfileApi {
  tools(client: string): Promise<ToolsView>;
  prepareConnection(client: string, id: string, action: "configure" | "undo"): Promise<ToolPlan>;
  pickSkill(client: string): Promise<ToolPlan>;
  applyTool(token: string): Promise<string>;
  updates(force: boolean): Promise<UpdateNotice>;
  openExternal(url: string): Promise<void>;
  clients(): Promise<ProfileClient[]>;
  doctor(client: string): Promise<DoctorReport>;
  prepare(req: ProfileRequest): Promise<ProfilePlan>;
  apply(token: string): Promise<string>;
  discard(token: string): Promise<void>;
  roles(): Promise<RoleSpec[]>;
  models(client: string): Promise<ModelCatalog>;
  preflight(): Promise<ProfilePreflight>;
  saved(client: string): Promise<SavedTeam[]>;
  saveTeam(client: string, name: string, roles: TeamRoles, replace: boolean): Promise<void>;
  deleteTeam(client: string, name: string): Promise<void>;
  onProgress(cb: (p: ProfileProgress) => void): () => void;
}

const profileService = "main.ProfileService";

export const profileApi: ProfileApi = {
  tools: (client) => Call.ByName(`${profileService}.Tools`, client),
  prepareConnection: (client, id, action) => Call.ByName(`${profileService}.PrepareConnection`, client, id, action),
  pickSkill: (client) => Call.ByName(`${profileService}.PickSkill`, client),
  applyTool: (token) => Call.ByName(`${profileService}.ApplyTool`, token),
  updates: async (force) => {
    const n = await Call.ByName(`${profileService}.Updates`, force);
    return { ...n, profiles: n.profiles ?? [] };
  },
  openExternal: (url) => Call.ByName(`${docsService}.OpenExternal`, url),
  // Go encodes an empty map or list as null.
  clients: async () =>
    ((await Call.ByName(`${profileService}.Clients`)) ?? []).map((c: ProfileClient) => ({ ...c, roles: c.roles ?? {}, presets: c.presets ?? [] })),
  doctor: (client) => Call.ByName(`${profileService}.Doctor`, client),
  prepare: (req) => Call.ByName(`${profileService}.Prepare`, req),
  apply: async (token) => (await Call.ByName(`${profileService}.Apply`, token)) ?? "",
  discard: (token) => Call.ByName(`${profileService}.Discard`, token),
  roles: async () => (await Call.ByName(`${profileService}.Roles`)) ?? [],
  models: async (client) => {
    const c = await Call.ByName(`${profileService}.Models`, client);
    return { ...c, orchestrator: c.orchestrator ?? [], specialists: c.specialists ?? [], efforts: c.efforts ?? [] };
  },
  preflight: () => Call.ByName(`${profileService}.Preflight`),
  saved: async (client) => (await Call.ByName(`${profileService}.Saved`, client)) ?? [],
  saveTeam: (client, name, roles, replace) => Call.ByName(`${profileService}.SaveTeam`, client, name, roles, replace),
  deleteTeam: (client, name) => Call.ByName(`${profileService}.DeleteTeam`, client, name),
  onProgress: (cb) => Events.On("profile:progress", (ev) => cb(ev.data as ProfileProgress)),
};

export interface AgentClient {
  id: string;
  label: string;
  binary: string;
  path?: string;
  available: boolean;
  cause?: string;
  hint?: string;
}

export interface WorktreeStatus {
  exists: boolean;
  branch?: string;
  dirty: boolean;
  changedFiles: number;
  aheadCommits: number;
  cause?: string;
}

export type SessionState = "running" | "stopped" | "missing";

export interface SessionView {
  id: string;
  projectID: string;
  title: string;
  client: string;
  branch: string;
  baseRef: string;
  worktreePath: string;
  createdAt: string;
  lastActiveAt: string;
  state: SessionState;
  worktree: WorktreeStatus;
  exitCode?: number;
  /** Board task the session works on. */
  boardPath?: string;
  taskID?: string;
}

export interface CreateSessionRequest {
  projectID: string;
  title: string;
  slug?: string;
  client: string;
  baseRef?: string;
  cols?: number;
  rows?: number;
  boardPath?: string;
  taskID?: string;
}

export interface SessionRemoveSummary {
  sessionID: string;
  projectID: string;
  title: string;
  branch: string;
  baseRef: string;
  worktreePath: string;
  running: boolean;
  worktree: WorktreeStatus;
  dirty: boolean;
  changedFiles: number;
  aheadCommits: number;
  requiresForce: boolean;
}

export interface RemoveSessionOptions {
  confirm: boolean;
  force: boolean;
  deleteBranch: boolean;
}

export interface SessionOutputEvent {
  sessionID: string;
  data: string;
}

export interface SessionExitEvent {
  sessionID: string;
  exitCode: number;
  error?: string;
}

export interface SessionCloseRequestedEvent {
  runningCount: number;
}

export type AdapterSourceStatus = "active" | "degraded" | "unavailable";

export interface LivePlanStep {
  id?: string;
  title: string;
  status: "pending" | "in_progress" | "done" | "blocked" | "skipped" | string;
}

export interface WorktreeFileChange {
  path: string;
  status: string;
  additions: number;
  deletions: number;
  binary?: boolean;
}

export interface WorktreeFileDiff {
  path: string;
  status: string;
  diff: string;
  truncated?: boolean;
  binary?: boolean;
}

export interface PendingDecision {
  id?: string;
  sessionID: string;
  projectID: string;
  projectName: string;
  sessionTitle: string;
  client: string;
  branch: string;
  source: string;
  kind: string;
  summary: string;
  detectedAt: string;
}

export interface LiveSnapshot {
  sessionID: string;
  projectID: string;
  planSource: string;
  sourceStatus: AdapterSourceStatus;
  sourceCause?: string;
  focus?: string;
  boardPath?: string;
  steps: LivePlanStep[];
  files: WorktreeFileChange[];
  /** Why the changed files could not be read. While set, an empty list does not mean "no changes". */
  filesError?: string;
  pendingDecision?: PendingDecision | null;
  updatedAt: string;
}

export interface LiveEventPayload {
  snapshots: LiveSnapshot[];
  pendingDecisions: PendingDecision[];
  removedSessionIDs?: string[];
}

export function normalizeLiveSnapshot(s: LiveSnapshot): LiveSnapshot {
  return {
    ...s,
    steps: s.steps ?? [],
    files: s.files ?? [],
    pendingDecision: s.pendingDecision ?? null,
  };
}

export function normalizeLiveEvent(ev: LiveEventPayload): LiveEventPayload {
  return {
    snapshots: (ev.snapshots ?? []).map(normalizeLiveSnapshot),
    pendingDecisions: ev.pendingDecisions ?? [],
    removedSessionIDs: ev.removedSessionIDs ?? [],
  };
}

export interface SessionsApi {
  clients(): Promise<AgentClient[]>;
  list(projectId: string): Promise<SessionView[]>;
  create(req: CreateSessionRequest): Promise<SessionView>;
  open(sessionId: string, cols: number, rows: number): Promise<SessionView>;
  write(sessionId: string, data: string): Promise<void>;
  resize(sessionId: string, cols: number, rows: number): Promise<void>;
  history(sessionId: string): Promise<string>;
  stop(sessionId: string): Promise<void>;
  removeSummary(sessionId: string): Promise<SessionRemoveSummary>;
  remove(sessionId: string, opts: RemoveSessionOptions): Promise<void>;
  onOutput(cb: (ev: SessionOutputEvent) => void): () => void;
  onExit(cb: (ev: SessionExitEvent) => void): () => void;
  confirmClose(): Promise<void>;
  onCloseRequested(cb: (ev: SessionCloseRequestedEvent) => void): () => void;
  liveSnapshot?(sessionId: string): Promise<LiveSnapshot>;
  worktreeFileDiff?(sessionId: string, relPath: string): Promise<WorktreeFileDiff>;
  pendingDecisions?(): Promise<PendingDecision[]>;
  onLive?(cb: (ev: LiveEventPayload) => void): () => void;
}

const sessionsService = "main.SessionsService";

export const sessionsApi: SessionsApi = {
  clients: async () => (await Call.ByName(`${sessionsService}.Clients`)) ?? [],
  list: async (projectId) => (await Call.ByName(`${sessionsService}.List`, projectId)) ?? [],
  create: (req) => Call.ByName(`${sessionsService}.Create`, req),
  open: (sessionId, cols, rows) => Call.ByName(`${sessionsService}.Open`, sessionId, cols, rows),
  write: (sessionId, data) => Call.ByName(`${sessionsService}.Write`, sessionId, data),
  resize: (sessionId, cols, rows) => Call.ByName(`${sessionsService}.Resize`, sessionId, cols, rows),
  history: async (sessionId) => (await Call.ByName(`${sessionsService}.History`, sessionId)) ?? "",
  stop: (sessionId) => Call.ByName(`${sessionsService}.Stop`, sessionId),
  removeSummary: (sessionId) => Call.ByName(`${sessionsService}.RemoveSummary`, sessionId),
  remove: (sessionId, opts) => Call.ByName(`${sessionsService}.Remove`, sessionId, opts),
  onOutput: (cb) => Events.On("sessions:output", (ev) => cb(ev.data as SessionOutputEvent)),
  onExit: (cb) => Events.On("sessions:exit", (ev) => cb(ev.data as SessionExitEvent)),
  confirmClose: () => Call.ByName(`${sessionsService}.ConfirmClose`),
  onCloseRequested: (cb) => Events.On("sessions:close-requested", (ev) => cb(ev.data as SessionCloseRequestedEvent)),
  liveSnapshot: async (sessionId) =>
    normalizeLiveSnapshot(await Call.ByName(`${sessionsService}.LiveSnapshot`, sessionId)),
  worktreeFileDiff: (sessionId, relPath) =>
    Call.ByName(`${sessionsService}.WorktreeFileDiff`, sessionId, relPath),
  pendingDecisions: async () =>
    (await Call.ByName(`${sessionsService}.PendingDecisions`)) ?? [],
  onLive: (cb) => Events.On("sessions:live", (ev) => cb(normalizeLiveEvent(ev.data as LiveEventPayload))),
};

/** One end of a supersedes relation: ref is the value as written; the rest is set when found. */
export interface ArchLink {
  ref: string;
  id: string;
  path: string;
  title: string;
  status: string;
  found: boolean;
}

/** A requirement an ADR or diagram names, checked against the project's boards. */
export interface ArchRequirement {
  id: string;
  board: string;
  boardPath: string;
  state: "known" | "missing" | "invalid" | "unchecked";
}

export interface ArchADR {
  id: string;
  title: string;
  status: string;
  date: string;
  path: string;
  supersedes: ArchLink[];
  supersededBy: ArchLink[];
  requirements: ArchRequirement[];
}

export interface ArchMermaidBlock {
  index: number;
  kind: string;
  code: string;
}

/** A diagram: mermaid blocks of a markdown file, a .mmd file or an image. */
export interface ArchDiagram {
  id: string;
  title: string;
  status: string;
  kind: string;
  path: string;
  source: "markdown" | "mermaid" | "image";
  blocks: ArchMermaidBlock[];
  requirements: ArchRequirement[];
}

/** The index behind the Arquitectura tab (v3.4); read-only. */
export interface Architecture {
  adrs: ArchADR[];
  diagrams: ArchDiagram[];
  problems: TraceProblem[];
  /** Markdown of an architecture folder without a type, with the frontmatter to copy. */
  unclassified: UnclassifiedDoc[];
}

/** A diagram file: a .mmd as text, an image as a data: URL for <img>. */
export interface DiagramAsset {
  path: string;
  source: "mermaid" | "image";
  text: string;
  dataUrl: string;
}

export interface ArchitectureApi {
  index(projectId: string): Promise<Architecture>;
  readDiagram(projectId: string, path: string): Promise<DiagramAsset>;
  /** The body of an ADR, read like any other document. */
  readDoc(projectId: string, path: string): Promise<Doc>;
  readImage?(projectId: string, docPath: string, src: string): Promise<string>;
  openExternal(url: string): Promise<void>;
  /** Same observer as DocsApi. */
  watch?(projectId: string): Promise<void>;
  onChanged?(cb: (e: DocsChanged) => void): () => void;
}

// Go sends empty slices as null.
const archLinks = (list: ArchLink[] | null) => list ?? [];

export function normalizeArchitecture(a: Architecture): Architecture {
  return {
    adrs: (a.adrs ?? []).map((d) => ({ ...d, supersedes: archLinks(d.supersedes), supersededBy: archLinks(d.supersededBy), requirements: d.requirements ?? [] })),
    diagrams: (a.diagrams ?? []).map((d) => ({ ...d, blocks: d.blocks ?? [], requirements: d.requirements ?? [] })),
    problems: a.problems ?? [],
    unclassified: a.unclassified ?? [],
  };
}

const architectureService = "main.ArchitectureService";

export const architectureApi: ArchitectureApi = {
  index: async (projectId) => normalizeArchitecture(await Call.ByName(`${architectureService}.Index`, projectId)),
  readDiagram: (projectId, path) => Call.ByName(`${architectureService}.ReadDiagram`, projectId, path),
  readDoc: (projectId, path) => Call.ByName(`${docsService}.Read`, projectId, path),
  readImage: async (projectId, docPath, src) => (await Call.ByName(`${docsService}.ReadImage`, projectId, docPath, src)) ?? "",
  openExternal: (url) => Call.ByName(`${docsService}.OpenExternal`, url),
  watch: (projectId) => Call.ByName(`${docsService}.Watch`, projectId),
  onChanged: (cb) => Events.On("docs:changed", (ev) => cb(ev.data as DocsChanged)),
};
