# Feature: Chuli App · Inicio y navegación

- **Spec:** docs/specs/app-inicio-y-navegacion.md
- **Design:** docs/specs/app-inicio-y-navegacion.md#decisiones-aprobadas
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

> El 2026-12-22 la persona responsable aprobó el diseño y las decisiones `N1`–`N5`, y autorizó implementarlo en una rama local. Después autorizó el commit local, aprobó el alcance en el issue #141 y pidió subir la rama y abrir el PR. Integrarlo requiere otra autorización.

## Especificacion

- **REQ-001:** docs/specs/app-inicio-y-navegacion.md#req-001--navegación
- **REQ-002:** docs/specs/app-inicio-y-navegacion.md#req-002--buscador
- **REQ-003:** docs/specs/app-inicio-y-navegacion.md#req-003--inicio
- **REQ-004:** docs/specs/app-inicio-y-navegacion.md#req-004--tableros
- **REQ-005:** docs/specs/app-inicio-y-navegacion.md#req-005--diagramas-ampliados
- **REQ-006:** docs/specs/app-inicio-y-navegacion.md#req-006--teclado-y-ventana-angosta

## Seguimiento Git

- **Issue:** #141, aprobado (`status:approved`).
- **Estado:** rama `feat/app-shell-home`, creada desde `main` (`707c7b7`).
- **Publicación:** subida y PR pedidos por la persona responsable; integración pendiente de autorización.

## Tasks

### TASK-001 — Moverse por el proyecto desde la barra lateral y el buscador
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002, REQ-006
- **Verification:** app/frontend/src/navigation.test.tsx
- **Acceptance:** La persona cambia de vista y de proyecto desde la barra, agrega y quita proyectos, y con Ctrl K llega a una tarea, un documento o una sesión sin usar el mouse; dentro de una terminal Ctrl K sigue siendo de la terminal; una fuente que falla no oculta las demás.
- **Scope:** ["app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/Sidebar.tsx", "app/frontend/src/Search.tsx", "app/frontend/src/Icon.tsx", "app/frontend/src/views.ts", "app/frontend/src/useModal.ts", "app/frontend/src/text.ts", "app/frontend/src/DocTree.tsx", "app/frontend/src/Trace.tsx", "app/frontend/src/Environments.tsx", "app/frontend/src/Sessions.tsx", "app/frontend/src/navigation.test.tsx", "app/frontend/src/testNav.ts", "app/frontend/src/test-setup.ts", "app/frontend/src/App.test.tsx", "app/frontend/src/projects.test.tsx", "app/frontend/src/sessions.test.tsx", "app/frontend/src/sessions_live.test.tsx", "app/frontend/src/trace.test.tsx", "app/frontend/src/github.test.tsx", "app/frontend/src/environments.test.tsx", "app/frontend/src/profile.test.tsx", "app/frontend/src/welcome.test.tsx", "docs/TRACEABILITY.md"]
- **Evidence:** {"command":"cd app/frontend && tsc --noEmit && vitest run","result":"tsc sin errores; 188 passed; app real en navegador: buscador, Ctrl K y Ctrl Shift K en una terminal, 1360x850, 1024x768, 900x600 y 884x520; sin probar en la ventana de escritorio ni en macOS","candidate":"sha256:2472711b8d8aea3919bdb12556e2889d5cf9bf53105e5f794f9cd96658e5eb8d"}
- **Blocker:** none

### TASK-002 — Ver al abrir un proyecto qué necesita atención
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-003
- **Verification:** app/frontend/src/home.test.tsx
- **Acceptance:** Inicio lista decisiones pendientes, tareas bloqueadas y tableros ilegibles, y cada una lleva a donde se resuelve; si GitHub falla, los otros bloques siguen disponibles; con tableros ilegibles o sin leer no afirma que no hay pendientes.
- **Scope:** ["app/frontend/src/Home.tsx", "app/frontend/src/boardState.ts", "app/frontend/src/home.test.tsx", "docs/APP.md", "CHANGELOG.md"]
- **Evidence:** {"command":"cd app/frontend && tsc --noEmit && vitest run","result":"tsc sin errores; 188 passed; app real en navegador: tarea bloqueada lleva a su tablero; PR y etapas s\u00f3lo con datos simulados","candidate":"sha256:f7a510dca1caffa0da93f00eefba3acfd5248b366a021d8fc78188841afc109c"}
- **Blocker:** none

### TASK-003 — Leer un tablero por estado sin recorrer los terminados
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** orchestrator
- **Requirements:** REQ-004
- **Verification:** app/frontend/src/taskboards.test.tsx
- **Acceptance:** Tableros abre en los activos, agrupa las tareas por estado y permite pasar a los terminados; un enlace a un tablero o una tarea lo abre aunque esté terminado; nunca muestra válido sin comprobación aprobada.
- **Scope:** ["app/frontend/src/Taskboards.tsx", "app/frontend/src/taskboards.test.tsx"]
- **Evidence:** {"command":"cd app/frontend && tsc --noEmit && vitest run","result":"tsc sin errores; 188 passed; app real en navegador: grupos, bloqueadas y foco en la tarea","candidate":"sha256:041b82dae44be802f6638b1c12ec656a9644609c0132b6f3d9cfbe1ec4dd3863"}
- **Blocker:** none

### TASK-004 — Ampliar un diagrama a toda la ventana
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-005
- **Verification:** app/frontend/src/diagram.test.tsx
- **Acceptance:** Un diagrama Mermaid o una imagen se abre a toda la ventana ajustado a su tamaño, admite zoom y se cierra con Escape devolviendo el foco.
- **Scope:** ["app/frontend/src/DiagramViewer.tsx", "app/frontend/src/Markdown.tsx", "app/frontend/src/Architecture.tsx", "app/frontend/src/useModal.ts", "app/frontend/src/diagram.test.tsx", "app/frontend/src/architecture.test.tsx"]
- **Evidence:** {"command":"cd app/frontend && tsc --noEmit && vitest run","result":"tsc sin errores; 188 passed; app real en navegador: ajuste, zoom, Escape y foco con Mermaid; imagen ampliada s\u00f3lo con prueba autom\u00e1tica","candidate":"sha256:1b506e7e7e686b1d7cfaa038b297b18cef48091573ee0c56bf1631072a273961"}
- **Blocker:** none
