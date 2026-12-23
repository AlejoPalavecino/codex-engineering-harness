import { useEffect, useRef, useState } from "react";
import type { Project } from "./api";
import { Icon, type IconName } from "./Icon";
import type { View, ViewEntry } from "./views";

interface Props {
  projects: Project[];
  loading: boolean;
  selected: Project | null;
  views: ViewEntry[];
  /** The view on screen, or null while a global section is. */
  view: View | null;
  section: string;
  /** Sessions of this project waiting for an answer. */
  waiting: number;
  /** Decisions of every project; undefined without sessions. */
  decisions?: number;
  hasProfile: boolean;
  /** A published version is newer than something installed. */
  updateReady?: boolean;
  onSelectProject(id: string): void;
  onAddProject(): void;
  onSelectView(v: View): void;
  onSearch(): void;
  onDecisions(): void;
  onProfile(): void;
}

export const searchKeys = /Mac/i.test(navigator.platform) ? "⌘ K" : "Ctrl K";

function NavItem({ icon, label, current, badge, badgeLabel, onClick }: { icon: IconName; label: string; current: boolean; badge?: number | string; badgeLabel?: string; onClick(): void }) {
  return (
    <button type="button" className="nav-item" aria-current={current ? "page" : undefined} title={label} onClick={onClick}>
      <Icon name={icon} />
      <span className="nav-text">{label}</span>
      {badge !== undefined && (
        <span className={badge === 0 ? "badge" : typeof badge === "string" ? "badge warn mark" : "badge warn"} aria-label={badgeLabel}>
          {badge}
        </span>
      )}
    </button>
  );
}

function ProjectPicker({ projects, selected, onSelectProject, onAddProject }: Pick<Props, "projects" | "selected" | "onSelectProject" | "onAddProject">) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const toggle = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) return;
    const outside = (e: Event) => !root.current?.contains(e.target as Node) && setOpen(false);
    document.addEventListener("pointerdown", outside);
    document.addEventListener("focusin", outside);
    return () => {
      document.removeEventListener("pointerdown", outside);
      document.removeEventListener("focusin", outside);
    };
  }, [open]);

  const close = () => {
    setOpen(false);
    toggle.current?.focus();
  };

  return (
    <div
      ref={root}
      className="project-picker"
      onKeyDown={(e) => {
        if (e.key === "Escape" && open) {
          e.preventDefault();
          close();
        }
      }}
    >
      <button
        ref={toggle}
        type="button"
        className="project-toggle"
        aria-expanded={open}
        aria-controls="project-panel"
        aria-label={`Proyecto: ${selected?.name ?? "ninguno"}`}
        title={selected?.path}
        onClick={() => setOpen((v) => !v)}
      >
        <Icon name="project" />
        <span className="project-name">{selected?.name ?? "Elegí un proyecto"}</span>
        <span className="chevron" aria-hidden="true">
          ▾
        </span>
      </button>
      {open && (
        <div id="project-panel" className="project-panel">
          <ul className="project-list" aria-label="Proyectos">
            {projects.map((p) => (
              <li key={p.id}>
                <button
                  type="button"
                  className="project-item"
                  aria-current={p.id === selected?.id ? "true" : undefined}
                  title={p.path}
                  onClick={() => {
                    close();
                    onSelectProject(p.id);
                  }}
                >
                  <span className="project-name">{p.name}</span>
                  {!p.available && <span className="badge warn">no disponible</span>}
                </button>
              </li>
            ))}
          </ul>
          <AddProject
            onClick={() => {
              close();
              onAddProject();
            }}
          />
        </div>
      )}
    </div>
  );
}

function AddProject({ onClick }: { onClick(): void }) {
  return (
    <button type="button" className="add-project" title="Agregar proyecto" onClick={onClick}>
      <span aria-hidden="true">+ </span>
      <span className="nav-text">Agregar proyecto</span>
    </button>
  );
}

export function Sidebar(p: Props) {
  const grouped = (group?: string) =>
    p.views
      .filter((v) => v.group === group)
      .map((v) => (
        <li key={v.id}>
          <NavItem
            icon={v.id}
            label={v.label}
            current={p.view === v.id}
            badge={v.id === "sessions" && p.waiting > 0 ? p.waiting : undefined}
            badgeLabel={p.waiting === 1 ? "1 sesión te espera" : `${p.waiting} sesiones te esperan`}
            onClick={() => p.onSelectView(v.id)}
          />
        </li>
      ));

  return (
    <div className="sidebar">
      <span className="brand" aria-label="Chuli">
        <span aria-hidden="true">
          C<span className="nav-text">HULI</span>
        </span>
        <span className="cursor" aria-hidden="true" />
      </span>
      {p.loading ? (
        <p className="muted nav-text">Cargando proyectos…</p>
      ) : p.projects.length === 0 ? (
        <>
          <p className="muted nav-text">Todavía no agregaste proyectos.</p>
          <AddProject onClick={p.onAddProject} />
        </>
      ) : (
        <ProjectPicker projects={p.projects} selected={p.selected} onSelectProject={p.onSelectProject} onAddProject={p.onAddProject} />
      )}
      <button type="button" className="search-open" aria-haspopup="dialog" title={`Buscar (${searchKeys})`} onClick={p.onSearch}>
        <Icon name="search" />
        <span className="nav-text">Buscar</span>
        <kbd className="nav-text" aria-hidden="true">
          {searchKeys}
        </kbd>
      </button>
      {p.selected?.available && (
        <nav aria-label="Vistas del proyecto" className="nav-views">
          <ul>{grouped()}</ul>
          {["Trabajo", "Conocimiento"].map(
            (g) =>
              p.views.some((v) => v.group === g) && (
                <div key={g}>
                  <p className="sidebar-label" id={`nav-${g}`}>
                    <span className="nav-text">{g}</span>
                  </p>
                  <ul aria-labelledby={`nav-${g}`}>{grouped(g)}</ul>
                </div>
              ),
          )}
        </nav>
      )}
      {(p.decisions !== undefined || p.hasProfile) && (
        <nav aria-label="Todos los proyectos" className="nav-global">
          {p.decisions !== undefined && (
            <NavItem
              icon="decisions"
              label="Decisiones"
              current={p.section === "decisions"}
              badge={p.decisions}
              badgeLabel={`${p.decisions} ${p.decisions === 1 ? "decisión pendiente" : "decisiones pendientes"}`}
              onClick={p.onDecisions}
            />
          )}
          {p.hasProfile && (
            <NavItem
              icon="profile"
              label="Perfil de Chuli"
              current={p.section === "profile"}
              badge={p.updateReady ? "nueva" : undefined}
              badgeLabel="Hay una versión nueva"
              onClick={p.onProfile}
            />
          )}
        </nav>
      )}
    </div>
  );
}
