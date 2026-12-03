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
