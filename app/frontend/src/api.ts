import { Call } from "@wailsio/runtime";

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

export interface DocsApi {
  list(projectId: string): Promise<DocEntry[]>;
  read(projectId: string, path: string): Promise<Doc>;
  openExternal(url: string): Promise<void>;
}

const docsService = "main.DocsService";

export const docsApi: DocsApi = {
  list: async (projectId) => (await Call.ByName(`${docsService}.List`, projectId)) ?? [],
  read: (projectId, path) => Call.ByName(`${docsService}.Read`, projectId, path),
  openExternal: (url) => Call.ByName(`${docsService}.OpenExternal`, url),
};
