import { useCallback, useEffect, useMemo, useState } from "react";
import { errorMessage, type DocsApi, type Project, type ProjectsApi } from "./api";
import { DocsView } from "./Docs";

interface Props {
  api: ProjectsApi;
  docsApi?: DocsApi;
}

export function App({ api, docsApi }: Props) {
  const [projects, setProjects] = useState<Project[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [pendingRemove, setPendingRemove] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  // Last document opened in each project, so coming back resumes the reading.
  const [openDocs, setOpenDocs] = useState<Record<string, string>>({});

  const rememberDoc = useCallback(
    (projectId: string, path: string) =>
      setOpenDocs((m) => (m[projectId] === path ? m : { ...m, [projectId]: path })),
    [],
  );
  const onOpenDoc = useMemo(
    () => (selectedId ? (path: string) => rememberDoc(selectedId, path) : undefined),
    [selectedId, rememberDoc],
  );

  const refresh = useCallback(async () => {
    try {
      const list = await api.list();
      setProjects(list);
      setSelectedId((current) =>
        current && list.some((p) => p.id === current) ? current : list[0]?.id ?? null,
      );
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }, [api]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  async function addProject() {
    setError(null);
    try {
      const path = await api.pickFolder();
      if (!path) return;
      const project = await api.add(path);
      await refresh();
      setSelectedId(project.id);
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  async function confirmRemove(id: string) {
    setError(null);
    try {
      await api.remove(id);
      setPendingRemove(null);
      setOpenDocs(({ [id]: _dropped, ...rest }) => rest);
      await refresh();
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  const selected = projects.find((p) => p.id === selectedId) ?? null;

  return (
    <div className="shell">
      <nav className="sidebar" aria-label="Proyectos">
        <header className="sidebar-header">
          <span className="brand">Chuli</span>
          <button type="button" className="primary" onClick={addProject}>
            Agregar proyecto
          </button>
        </header>
        {loading ? (
          <p className="muted">Cargando proyectos…</p>
        ) : projects.length === 0 ? (
          <p className="muted">Todavía no agregaste proyectos.</p>
        ) : (
          <ul className="project-list">
            {projects.map((p) => (
              <li key={p.id}>
                <button
                  type="button"
                  className="project-item"
                  aria-current={p.id === selectedId ? "page" : undefined}
                  onClick={() => setSelectedId(p.id)}
                  title={p.path}
                >
                  <span className="project-name">{p.name}</span>
                  {!p.available && <span className="badge warn">no disponible</span>}
                </button>
              </li>
            ))}
          </ul>
        )}
      </nav>

      <main className="content">
        {error && (
          <div role="alert" className="alert">
            {error}
          </div>
        )}
        {selected ? (
          <section aria-labelledby="project-title" className="project">
            <header className="project-header">
            <h1 id="project-title">{selected.name}</h1>
            <p className="path">{selected.path}</p>
            {!selected.available && (
              <p role="status" className="notice">
                La carpeta ya no existe o no se puede abrir. Podés quitar el proyecto de la lista.
              </p>
            )}
            {pendingRemove === selected.id ? (
              <div className="confirm" role="group" aria-label="Confirmar quitar proyecto">
                <p>
                  Se quita <strong>{selected.name}</strong> de la lista. No se borra ni se mueve ningún
                  archivo de su carpeta.
                </p>
                <button type="button" className="danger" onClick={() => confirmRemove(selected.id)}>
                  Quitar de la lista
                </button>
                <button type="button" onClick={() => setPendingRemove(null)}>
                  Cancelar
                </button>
              </div>
            ) : (
              <button type="button" onClick={() => setPendingRemove(selected.id)}>
                Quitar proyecto…
              </button>
            )}
            </header>
            {selected.available && docsApi && (
              // Keyed by project: switching remounts the view, so nothing from the
              // previous project (including in-flight reads) can leak into this one.
              <DocsView
                key={selected.id}
                api={docsApi}
                projectId={selected.id}
                initialPath={openDocs[selected.id]}
                onOpen={onOpenDoc}
              />
            )}
          </section>
        ) : (
          !loading && (
            <section className="empty">
              <h1>Tus proyectos, en un solo lugar</h1>
              <p>Agregá la carpeta de un repositorio Git para empezar.</p>
            </section>
          )
        )}
      </main>
    </div>
  );
}
