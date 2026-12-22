export type View = "home" | "boards" | "sessions" | "github" | "environments" | "docs" | "architecture" | "trace";

/** The views of a project, in sidebar order. Inicio stands alone; the rest are grouped. */
export const allViews: { id: View; label: string; group?: "Trabajo" | "Conocimiento" }[] = [
  { id: "home", label: "Inicio" },
  { id: "boards", label: "Tableros", group: "Trabajo" },
  { id: "sessions", label: "Sesiones", group: "Trabajo" },
  { id: "github", label: "GitHub", group: "Trabajo" },
  { id: "environments", label: "Entornos", group: "Trabajo" },
  { id: "docs", label: "Documentos", group: "Conocimiento" },
  { id: "architecture", label: "Arquitectura", group: "Conocimiento" },
  { id: "trace", label: "Trazabilidad", group: "Conocimiento" },
];

export type ViewEntry = (typeof allViews)[number];
