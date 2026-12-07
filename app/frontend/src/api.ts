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
}

const boardsService = "main.TaskboardsService";

export const taskboardsApi: TaskboardsApi = {
  list: async (projectId) => (await Call.ByName(`${boardsService}.List`, projectId)) ?? [],
  check: (projectId, path) => Call.ByName(`${boardsService}.Check`, projectId, path),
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

export interface ProfilePreset {
  id: string;
  name: string;
  description: string;
}

/** A supported client and the state of its Chuli profile. */
export interface ProfileClient {
  id: string;
  name: string;
  home: string;
  installed: string;
  presets: ProfilePreset[];
  defaultPreset: string;
  error: string;
}

export interface ProfileRequest {
  client: string;
  action: "install" | "update" | "rollback";
  preset: string;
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

export interface ProfileApi {
  clients(): Promise<ProfileClient[]>;
  doctor(client: string): Promise<DoctorReport>;
  prepare(req: ProfileRequest): Promise<ProfilePlan>;
  apply(token: string): Promise<string>;
  discard(token: string): Promise<void>;
}

const profileService = "main.ProfileService";

export const profileApi: ProfileApi = {
  clients: async () => (await Call.ByName(`${profileService}.Clients`)) ?? [],
  doctor: (client) => Call.ByName(`${profileService}.Doctor`, client),
  prepare: (req) => Call.ByName(`${profileService}.Prepare`, req),
  apply: async (token) => (await Call.ByName(`${profileService}.Apply`, token)) ?? "",
  discard: (token) => Call.ByName(`${profileService}.Discard`, token),
};
