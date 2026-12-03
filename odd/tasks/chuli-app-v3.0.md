# Feature: Chuli App v3.0 · Visor

- **Spec:** docs/specs/chuli-app-v3.0.md
- **Design:** docs/specs/chuli-app-v3.0.md#4-diseño-técnico
- **Approval:** approved
- **Evidence mode:** quality-v1
- **Trace mode:** requirements-v1

> Visión aprobada el 2026-12-03 ([chuli-app-v3.md](../../docs/specs/chuli-app-v3.md)).
> Especificación y decisiones T1–T5 aprobadas, implementación autorizada (2026-12-03).

## Especificacion

- **REQ-001:** docs/specs/chuli-app-v3.0.md#req-001--agregar-y-quitar-proyectos-app-01
- **REQ-002:** docs/specs/chuli-app-v3.0.md#req-002--varios-proyectos-sin-mezclar-datos-app-02
- **REQ-003:** docs/specs/chuli-app-v3.0.md#req-003--documentación-renderizada-app-03
- **REQ-004:** docs/specs/chuli-app-v3.0.md#req-004--diagramas-inválidos-app-04
- **REQ-005:** docs/specs/chuli-app-v3.0.md#req-005--cambios-en-disco-app-05
- **REQ-006:** docs/specs/chuli-app-v3.0.md#req-006--tableros-ttp-app-06
- **REQ-007:** docs/specs/chuli-app-v3.0.md#req-007--prs-e-issues-abiertos-app-07
- **REQ-008:** docs/specs/chuli-app-v3.0.md#req-008--sin-github-app-08
- **REQ-009:** docs/specs/chuli-app-v3.0.md#req-009--perfil-de-chuli-desde-la-app-app-09
- **REQ-010:** docs/specs/chuli-app-v3.0.md#req-010--sin-escrituras-en-el-proyecto-app-10
- **REQ-011:** docs/specs/chuli-app-v3.0.md#req-011--compilación-y-distribución-separada

## Seguimiento Git

- **Issue:** #90 (sin `status:approved` todavía).
- **Rama:** `feat/chuli-app-v3.0` desde `main`; PR #89 (`Refs #90`).
- **Estrategia:** PRs encadenados, uno por tarea, ~400 líneas de autoría; generados y lockfiles informados aparte.
- **Primer PR:** visión, especificación y este tablero.
- **Checks del candidato:** TASK-001 verificada localmente en Windows; CI de la app pendiente (TASK-009).
- **Próximo paso:** aprobación de #90 y revisión de #89; luego TASK-002/003/006/007 (dependen solo de TASK-001).

## Tasks

### TASK-001 — Agregar y quitar proyectos locales en una app que abre
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Risk:** standard
- **Verification:** {"projects":{"kind":"test","target":"internal/app/projects_test.go"},"ui":{"kind":"test","target":"app/frontend/src/App.test.tsx"},"build":{"kind":"static","target":"go vet + go build del módulo app/ y npm run build"},"app-run":{"kind":"review","target":"Ejecución real: agregar, reiniciar y quitar un proyecto"}}
- **Acceptance:** La app compila y abre; agregar un repositorio Git lo muestra y persiste tras reiniciar; una carpeta sin Git se rechaza con su motivo; no hay duplicados; quitar no modifica la carpeta; una ruta inexistente se muestra como no disponible.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/projects.go", "internal/app/projects_test.go", "app/go.mod", "app/go.sum", "app/main.go", "app/services.go", "app/frontend/package.json", "app/frontend/package-lock.json", "app/frontend/vite.config.ts", "app/frontend/tsconfig.json", "app/frontend/index.html", "app/frontend/src/api.ts", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/App.test.tsx", "app/frontend/src/test-setup.ts"]
- **Evidence:** {"candidate":"sha256:4b725bdfbdfffc507b969d9b4177b16428a5e17ca50430601c7d3a5b919d3403","runs":{"projects":{"status":"passed","command":"go test -count=1 -v ./internal/app/","result":"9 PASS (alta, rechazo sin Git, carpeta inexistente, sin duplicados, persistencia, quitar sin tocar la carpeta, no disponible, lista da\u00f1ada, override CHULI_APP_PROJECTS)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T15:55:00Z"},"ui":{"status":"passed","command":"npx vitest run (app/frontend)","result":"6 passed: estado vac\u00edo y alta, cancelar selector, motivo sin Git, no disponible, confirmaci\u00f3n al quitar, teclado","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T15:55:00Z"},"build":{"status":"passed","command":"npm run build; go vet . && go build (app/); go vet ./... && go test ./... (m\u00f3dulo ra\u00edz)","result":"frontend tsc+vite OK; app vet+build OK (Windows); m\u00f3dulo ra\u00edz vet OK y 6 paquetes ok, sin recorrer app/","version":"go1.27.1, vite 7.3.8, wails v3.1.0","observed_at":"2026-12-03T15:55:00Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11 con CHULI_APP_PROJECTS temporal, operada por computer-use","result":"Chuli-Harness (sin Git) rechazado con motivo; repo agregado; persiste tras cerrar y reabrir; quitar pide confirmaci\u00f3n y vac\u00eda la lista; git status del repo id\u00e9ntico (sha256 a2f09897...). Ejecutado sobre el mismo c\u00f3digo; despu\u00e9s solo cambiaron texto de la spec y el Scope del tablero","version":"inspecci\u00f3n manual con capturas","observed_at":"2026-12-03T15:38:00Z"}}}
- **Blocker:** none

### TASK-002 — Cambiar entre varios proyectos sin mezclar datos
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Risk:** standard
- **Verification:** {"isolation":{"kind":"test","target":"internal/app/projects_test.go"},"ui-state":{"kind":"test","target":"app/frontend/src/projects.test.tsx"}}
- **Acceptance:** Con tres repositorios de fixture, cada vista muestra solo datos del proyecto seleccionado y volver a un proyecto conserva el documento abierto.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/projects.go", "internal/app/projects_test.go", "app/frontend/src/App.tsx", "app/frontend/src/projects.test.tsx"]
- **Evidence:** none
- **Blocker:** none

### TASK-003 — Leer documentación renderizada con Mermaid y errores claros
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-003, REQ-004
- **Risk:** critical
- **Verification:** {"docs-index":{"kind":"test","target":"internal/app/docs_test.go"},"render":{"kind":"test","target":"app/frontend/src/markdown.test.tsx"},"unsafe-html":{"kind":"negative","target":"app/frontend/src/markdown.test.tsx"},"security-review":{"kind":"review","target":"Saneado de HTML, Mermaid strict y apertura de enlaces"}}
- **Acceptance:** Markdown con GFM, código y Mermaid válido se renderiza; la ficha de frontmatter aparece cuando existe; los enlaces relativos navegan dentro de la app; un Mermaid inválido muestra su error sin ocultar el resto; HTML con script no se ejecuta.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/docs.go", "internal/app/docs_test.go", "app/frontend/src/Markdown.tsx", "app/frontend/src/markdown.test.tsx"]
- **Evidence:** none
- **Blocker:** none

### TASK-004 — Ver los cambios en disco sin reabrir
- **State:** PLANNED
- **Depends on:** TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Risk:** standard
- **Verification:** {"watch":{"kind":"test","target":"internal/app/watch_test.go"}}
- **Acceptance:** Modificar, crear o borrar un markdown se refleja en menos de 2 segundos; un documento abierto que se borra muestra su estado y permite volver.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/watch.go", "internal/app/watch_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-005 — Ver tableros TTP con validez comprobada
- **State:** PLANNED
- **Depends on:** TASK-001, TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"boards":{"kind":"test","target":"internal/app/taskboards_test.go"},"no-python":{"kind":"negative","target":"internal/app/taskboards_test.go"}}
- **Acceptance:** Cada tablero muestra tareas, estados y conteo DONE/activas; uno que falla taskboard.py check se marca inválido con la salida; sin Python o validador se muestra como no comprobado, nunca como válido.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/taskboards.go", "internal/app/taskboards_test.go", "app/frontend/src/Taskboards.tsx"]
- **Evidence:** none
- **Blocker:** none

### TASK-006 — Ver PRs e issues abiertos y entender por qué faltan
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-007, REQ-008
- **Risk:** standard
- **Verification:** {"gh-fake":{"kind":"test","target":"internal/app/github_test.go"},"gh-missing":{"kind":"negative","target":"internal/app/github_test.go"},"gh-real":{"kind":"review","target":"Comparación con gh pr list y gh issue list en un repositorio real"}}
- **Acceptance:** Con gh autenticado la lista coincide con gh pr list y gh issue list; sin gh, sin sesión, sin red o con remoto no GitHub se muestra la causa y las demás vistas siguen respondiendo.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/github.go", "internal/app/github_test.go", "app/frontend/src/GitHub.tsx"]
- **Evidence:** none
- **Blocker:** none

### TASK-007 — Administrar el perfil de Chuli desde la app
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-009
- **Risk:** critical
- **Verification:** {"parity":{"kind":"test","target":"internal/app/profile_test.go"},"no-confirm":{"kind":"negative","target":"internal/app/profile_test.go"},"profile-review":{"kind":"review","target":"Revisión independiente de equivalencia con el CLI y confirmaciones"}}
- **Acceptance:** Sobre un perfil temporal, instalar y revertir desde la app deja los mismos archivos, manifiesto y hashes que el CLI; doctor devuelve el mismo informe; ninguna acción modificadora corre sin confirmación.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/profile.go", "internal/app/profile_test.go", "app/frontend/src/Profile.tsx"]
- **Evidence:** none
- **Blocker:** none

### TASK-008 — Garantizar que la app no escribe en los proyectos
- **State:** PLANNED
- **Depends on:** TASK-003, TASK-004, TASK-005, TASK-006
- **Owner:** test_engineer
- **Requirements:** REQ-010
- **Risk:** critical
- **Verification:** {"readonly":{"kind":"test","target":"internal/app/readonly_test.go"},"path-escape":{"kind":"negative","target":"internal/app/readonly_test.go"},"readonly-review":{"kind":"review","target":"Revisión independiente de la superficie del backend"}}
- **Acceptance:** Ejercitar todos los servicios de lectura sobre un fixture deja idénticos la huella SHA-256 del árbol y git status; rutas con .. o enlaces simbólicos que salen del proyecto se rechazan.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/readonly_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-009 — Compilar la app en CI sin tocar el paquete del perfil
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-011
- **Risk:** standard
- **Verification:** {"ci-build":{"kind":"test","target":"CI: compilación Windows, Linux y macOS con pruebas de backend y frontend"},"package-budget":{"kind":"test","target":"python scripts/verify_release.py"}}
- **Acceptance:** CI compila la app en los tres sistemas y ejecuta sus pruebas; verify_release.py pasa sin archivos de la app en el paquete del perfil.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", ".github/workflows/app.yml", "scripts/verify_release.py"]
- **Evidence:** none
- **Blocker:** none
