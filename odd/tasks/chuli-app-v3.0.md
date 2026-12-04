# Feature: Chuli App v3.0 · Visor

- **Spec:** docs/specs/chuli-app-v3.0.md
- **Design:** docs/specs/chuli-app-v3.0.md#4-diseño-técnico
- **Approval:** approved
- **Evidence mode:** quality-v1
- **Trace mode:** requirements-v1

> Visión aprobada el 2026-12-03 ([chuli-app-v3.md](../../docs/specs/chuli-app-v3.md)).
> Especificación y decisiones T1–T5 aprobadas, implementación autorizada (2026-12-03).
> Las tareas no iniciadas no incluyen la spec compartida en `Scope` (decisión del 2026-12-03): su huella cubre código y pruebas, y el criterio queda vinculado por `Requirements`. Así, documentar una tarea no reabre las demás.

> El código compartido de la interfaz (`App.tsx`, `Docs.tsx`, etc.) sí queda en el `Scope` de cada tarea que lo sostiene (decisión del 2026-12-03): si una tarea nueva lo cambia, se reabren y revalidan las tareas DONE que dependen de él antes de cerrarla.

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

- **Issue:** #90 (`status:approved`).
- **Rama:** `feat/chuli-app-v3.0` desde `main`; PR #89 (`Refs #90`).
- **Estrategia:** PRs encadenados, uno por tarea, ~400 líneas de autoría; generados y lockfiles informados aparte.
- **Primer PR:** visión, especificación y este tablero.
- **Checks del candidato:** TASK-001 verificada localmente en Windows; CI de la app pendiente (TASK-009).
- **Próximo paso:** revisión humana de #89; luego TASK-002/003/006/007 (dependen solo de TASK-001).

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
- **Evidence:** {"runs":{"projects":{"status":"passed","command":"go test -count=1 ./internal/app/ (dentro de go test -count=1 ./... desde la ra\u00edz)","result":"ok (153.9 s): 55 pruebas del paquete, incluidas proyectos, documentos, aislamiento, observador, tableros, GitHub, perfil y consola; 1 SKIP (symlink sin privilegio en Windows). Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"ui":{"status":"passed","command":"npx vitest run (app/frontend)","result":"7 archivos, 53 passed (App 6, markdown 12, projects 3, live 7, taskboards 7, github 7, profile 11); tsc --noEmit OK. Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T22:28:21Z"},"build":{"status":"passed","command":"gofmt -l; go vet ./... && go build ./... && go test -count=1 ./... (ra\u00edz); go vet . && go build (app/); npm run build","result":"gofmt sin diferencias; ra\u00edz vet, build y suite completa OK (cmd/chuli, app, eval, integrations, manager, tui); app vet+build OK; frontend build OK. Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"go1.27.1 windows/amd64, vite 7.3.8, wails v3.1.0","observed_at":"2026-12-03T22:28:21Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe recompilado en Windows 11 con CHULI_APP_PROJECTS y perfiles temporales, operada por computer-use","result":"la barra lateral lista gamma y harness; elegir gamma muestra su encabezado, pesta\u00f1as Documentos/Tableros/GitHub y el documento renderizado; ir a \u00abPerfil de Chuli\u00bb y volver al proyecto funciona, tambi\u00e9n mientras se aplica un cambio. Agregar/quitar con reinicio sin cambios desde la ronda anterior. Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T22:28:21Z"}},"candidate":"sha256:056bb68556e731c62f18677fbf6ed5eb09ba8b03639b7aa13ed0ee43b6f80187"}
- **Blocker:** none
- **Reopen reason:** Cambió la spec compartida (sección Seguridad de TASK-003); el código de TASK-001 no cambió; se repite la verificación
- **Reopen reason:** Re-revisión de TASK-003: isGitRepository pasa por gitCommand (projects.go) y la spec documenta el riesgo UNC; se repite la verificación
- **Reopen reason:** TASK-002 cambió App.tsx, Docs.tsx y projects_test.go (alcance compartido); se repite la verificación
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla

### TASK-002 — Cambiar entre varios proyectos sin mezclar datos
- **State:** DONE
- **Depends on:** TASK-001, TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Risk:** standard
- **Verification:** {"isolation":{"kind":"test","target":"internal/app/projects_test.go"},"ui-state":{"kind":"test","target":"app/frontend/src/projects.test.tsx"}}
- **Acceptance:** Con tres repositorios de fixture, cada vista muestra solo datos del proyecto seleccionado y volver a un proyecto conserva el documento abierto.
- **Scope:** ["internal/app/projects.go", "internal/app/projects_test.go", "app/frontend/src/App.tsx", "app/frontend/src/Docs.tsx", "app/frontend/src/projects.test.tsx"]
- **Evidence:** {"runs":{"isolation":{"status":"passed","command":"go test -count=1 ./internal/app/ (dentro de go test -count=1 ./... desde la ra\u00edz)","result":"ok (153.9 s): 55 pruebas del paquete, incluidas proyectos, documentos, aislamiento, observador, tableros, GitHub, perfil y consola; 1 SKIP (symlink sin privilegio en Windows). Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"ui-state":{"status":"passed","command":"npx vitest run (app/frontend)","result":"7 archivos, 53 passed (App 6, markdown 12, projects 3, live 7, taskboards 7, github 7, profile 11); tsc --noEmit OK. Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T22:28:21Z"}},"candidate":"sha256:228838f4341018ee9abfc1fc3d80fdcc74616f201fea9365ecfdbc91bc44630b"}
- **Blocker:** none
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla

### TASK-003 — Leer documentación renderizada con Mermaid y errores claros
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-003, REQ-004
- **Risk:** critical
- **Verification:** {"docs-index":{"kind":"test","target":"internal/app/docs_test.go"},"path-escape":{"kind":"negative","target":"internal/app/docs_test.go (.., absoluta, symlink, junction, fsmonitor, tamaño)"},"render":{"kind":"test","target":"app/frontend/src/markdown.test.tsx"},"unsafe-html":{"kind":"negative","target":"app/frontend/src/markdown.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: Mermaid válido e inválido, HTML con script, ficha, enlaces"},"security-review":{"kind":"review","target":"Revisión independiente: saneado de HTML, Mermaid strict, lectura acotada y apertura de enlaces"}}
- **Acceptance:** Markdown con GFM, código y Mermaid válido se renderiza; la ficha de frontmatter aparece cuando existe; los enlaces relativos navegan dentro de la app; un Mermaid inválido muestra su error sin ocultar el resto; HTML con script no se ejecuta.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/docs.go", "internal/app/docs_test.go", "internal/app/git.go", "app/frontend/index.html", "app/main.go", "app/services.go", "app/frontend/package.json", "app/frontend/package-lock.json", "app/frontend/src/api.ts", "app/frontend/src/Markdown.tsx", "app/frontend/src/Docs.tsx", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/markdown.test.tsx"]
- **Evidence:** {"runs":{"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe recompilado en Windows 11 con CHULI_APP_PROJECTS y perfiles temporales, operada por computer-use","result":"la barra lateral lista gamma y harness; elegir gamma muestra su encabezado, pesta\u00f1as Documentos/Tableros/GitHub y el documento renderizado; ir a \u00abPerfil de Chuli\u00bb y volver al proyecto funciona, tambi\u00e9n mientras se aplica un cambio. Agregar/quitar con reinicio sin cambios desde la ronda anterior. Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T22:28:21Z"},"docs-index":{"status":"passed","command":"go test -count=1 ./internal/app/ (dentro de go test -count=1 ./... desde la ra\u00edz)","result":"ok (153.9 s): 55 pruebas del paquete, incluidas proyectos, documentos, aislamiento, observador, tableros, GitHub, perfil y consola; 1 SKIP (symlink sin privilegio en Windows). Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"path-escape":{"status":"passed","command":"go test -count=1 ./internal/app/ (dentro de go test -count=1 ./... desde la ra\u00edz)","result":"ok (153.9 s): 55 pruebas del paquete, incluidas proyectos, documentos, aislamiento, observador, tableros, GitHub, perfil y consola; 1 SKIP (symlink sin privilegio en Windows). Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"render":{"status":"passed","command":"npx vitest run (app/frontend)","result":"7 archivos, 53 passed (App 6, markdown 12, projects 3, live 7, taskboards 7, github 7, profile 11); tsc --noEmit OK. Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T22:28:21Z"},"unsafe-html":{"status":"passed","command":"npx vitest run (app/frontend)","result":"7 archivos, 53 passed (App 6, markdown 12, projects 3, live 7, taskboards 7, github 7, profile 11); tsc --noEmit OK. Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T22:28:21Z"},"security-review":{"status":"passed","command":"Re-revisi\u00f3n independiente (quality_reviewer, agente ad91c34fd2aa826fd)","result":"APPROVED en la re-revisi\u00f3n de TASK-003. Cambios posteriores (TASK-002, TASK-004, TASK-005) no tocan saneado, CSP ni lectura de documentos; TASK-005 ejecuta solo el taskboard.py del perfil, con python -I y la ruta del tablero validada dentro de odd/tasks/ (No se repiti\u00f3 en la revalidaci\u00f3n tras TASK-007: ese cambio no toc\u00f3 este camino; las pruebas autom\u00e1ticas que lo cubren pasaron el 2026-12-03T22:28:21Z.)","version":"revisi\u00f3n 2026-12-03","observed_at":"2026-12-03T21:10:00Z"}},"candidate":"sha256:a8f683b3c769f7f70265ad0928bd84c7bba16b15c1643f458a12c86c8daefe89"}
- **Blocker:** none
- **Reopen reason:** TASK-002 cambió App.tsx, Docs.tsx y projects_test.go (alcance compartido); se repite la verificación
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla

### TASK-004 — Ver los cambios en disco sin reabrir
- **State:** DONE
- **Depends on:** TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Risk:** standard
- **Verification:** {"watch":{"kind":"test","target":"internal/app/watch_test.go"},"ui-live":{"kind":"test","target":"app/frontend/src/live.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: editar, crear y borrar un markdown con la app abierta"}}
- **Acceptance:** Modificar, crear o borrar un markdown se refleja en menos de 2 segundos; un documento abierto que se borra muestra su estado y permite volver.
- **Scope:** ["internal/app/watch.go", "internal/app/watch_test.go", "go.mod", "go.sum", "app/go.mod", "app/go.sum", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/Docs.tsx", "app/frontend/src/App.css", "app/frontend/src/live.test.tsx"]
- **Evidence:** {"runs":{"watch":{"status":"passed","command":"go test -count=1 ./internal/app/ (dentro de go test -count=1 ./... desde la ra\u00edz)","result":"ok (153.9 s): 55 pruebas del paquete, incluidas proyectos, documentos, aislamiento, observador, tableros, GitHub, perfil y consola; 1 SKIP (symlink sin privilegio en Windows). Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"ui-live":{"status":"passed","command":"npx vitest run (app/frontend)","result":"7 archivos, 53 passed (App 6, markdown 12, projects 3, live 7, taskboards 7, github 7, profile 11); tsc --noEmit OK. Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T22:28:21Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11, operada por computer-use","result":"Documentos de gamma se listan y abren; observador y DocsService.Watch sin cambios desde la verificaci\u00f3n en vivo anterior (editar, crear, borrar, anclaje de scroll). services.go solo suma TaskboardsService (No se repiti\u00f3 en la revalidaci\u00f3n tras TASK-007: ese cambio no toc\u00f3 este camino; las pruebas autom\u00e1ticas que lo cubren pasaron el 2026-12-03T22:28:21Z.)","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T21:10:00Z"}},"candidate":"sha256:269ff80fda54d28dcf07a450f5cd7c108d530a37405e7c2d95cbe605ddf41911"}
- **Blocker:** none
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla

### TASK-005 — Ver tableros TTP con validez comprobada
- **State:** DONE
- **Depends on:** TASK-001, TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"boards":{"kind":"test","target":"internal/app/taskboards_test.go"},"no-python":{"kind":"negative","target":"internal/app/taskboards_test.go"},"ui-boards":{"kind":"test","target":"app/frontend/src/taskboards.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: tablero válido, inválido con salida y sin Python"}}
- **Acceptance:** Cada tablero muestra tareas, estados y conteo DONE/activas; uno que falla taskboard.py check se marca inválido con la salida; sin Python o validador se muestra como no comprobado, nunca como válido.
- **Scope:** ["internal/app/taskboards.go", "internal/app/taskboards_test.go", "internal/app/proc_windows.go", "internal/app/proc_other.go", "app/main.go", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/Taskboards.tsx", "app/frontend/src/taskboards.test.tsx"]
- **Evidence:** {"runs":{"boards":{"status":"passed","command":"go test -count=1 ./internal/app/ (dentro de go test -count=1 ./... desde la ra\u00edz)","result":"ok (153.9 s): 55 pruebas del paquete, incluidas proyectos, documentos, aislamiento, observador, tableros, GitHub, perfil y consola; 1 SKIP (symlink sin privilegio en Windows). Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"no-python":{"status":"passed","command":"go test -count=1 ./internal/app/ (dentro de go test -count=1 ./... desde la ra\u00edz)","result":"ok (153.9 s): 55 pruebas del paquete, incluidas proyectos, documentos, aislamiento, observador, tableros, GitHub, perfil y consola; 1 SKIP (symlink sin privilegio en Windows). Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"ui-boards":{"status":"passed","command":"npx vitest run (app/frontend)","result":"7 archivos, 53 passed (App 6, markdown 12, projects 3, live 7, taskboards 7, github 7, profile 11); tsc --noEmit OK. Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T22:28:21Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11 con CHULI_APP_PROJECTS temporal (gamma y este repo), operada por computer-use","result":"gamma: bien.md 'V\u00e1lido \u00b7 comprobado con el perfil OpenAI Codex', 0 de 2; mal.md 'Inv\u00e1lido' con 'ERROR: TASK-001: DONE requiere evidencia' y tareas desplegables. Repo: 28 tableros v\u00e1lidos. Relanzada con PATH sin Python: ambos 'No comprobado: no se encontr\u00f3 Python (python, python3 o py)'. Flecha izquierda vuelve a Documentos. Revalidado tras TASK-006: la pesta\u00f1a Tableros sigue igual con la tercera pesta\u00f1a GitHub (No se repiti\u00f3 en la revalidaci\u00f3n tras TASK-007: ese cambio no toc\u00f3 este camino; las pruebas autom\u00e1ticas que lo cubren pasaron el 2026-12-03T22:28:21Z.)","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T21:10:00Z"}},"candidate":"sha256:f480fea7697b010639b993fece458410e64d38a9b5d767619761de1e8ae9c041"}
- **Blocker:** none
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla

### TASK-006 — Ver PRs e issues abiertos y entender por qué faltan
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-007, REQ-008
- **Risk:** standard
- **Verification:** {"gh-fake":{"kind":"test","target":"internal/app/github_test.go"},"gh-missing":{"kind":"negative","target":"internal/app/github_test.go"},"gh-real":{"kind":"review","target":"Comparación con gh pr list y gh issue list en un repositorio real"},"ui-github":{"kind":"test","target":"app/frontend/src/github.test.tsx"}}
- **Acceptance:** Con gh autenticado la lista coincide con gh pr list y gh issue list; sin gh, sin sesión, sin red o con remoto no GitHub se muestra la causa y las demás vistas siguen respondiendo.
- **Scope:** ["internal/app/github.go", "internal/app/github_test.go", "app/main.go", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/GitHub.tsx", "app/frontend/src/github.test.tsx"]
- **Evidence:** {"runs":{"gh-fake":{"status":"passed","command":"go test -count=1 ./internal/app/ (dentro de go test -count=1 ./... desde la ra\u00edz)","result":"ok (153.9 s): 55 pruebas del paquete, incluidas proyectos, documentos, aislamiento, observador, tableros, GitHub, perfil y consola; 1 SKIP (symlink sin privilegio en Windows). Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"gh-missing":{"status":"passed","command":"go test -count=1 ./internal/app/ (dentro de go test -count=1 ./... desde la ra\u00edz)","result":"ok (153.9 s): 55 pruebas del paquete, incluidas proyectos, documentos, aislamiento, observador, tableros, GitHub, perfil y consola; 1 SKIP (symlink sin privilegio en Windows). Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"ui-github":{"status":"passed","command":"npx vitest run (app/frontend)","result":"7 archivos, 53 passed (App 6, markdown 12, projects 3, live 7, taskboards 7, github 7, profile 11); tsc --noEmit OK. Revalidado tras TASK-007 (cambios aditivos en App.tsx, App.css, api.ts, main.tsx, main.go, services.go y go.mod).","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T22:28:21Z"},"gh-real":{"status":"passed","command":"gh pr list / gh issue list en este repo vs. pesta\u00f1a GitHub de chuli-app.exe (computer-use)","result":"coinciden: PR #89 y issue #90 con mismos t\u00edtulos, autor, etiquetas (type:feature, status:approved) y fecha; un clic en #90 abri\u00f3 'Issue #90' en Microsoft Edge. Relanzada con GH_CONFIG_DIR vac\u00edo: 'GitHub CLI no tiene una sesi\u00f3n iniciada' + gh auth login; con PATH sin gh: 'No se encontr\u00f3 GitHub CLI (gh)' + cli.github.com, y Documentos sigue funcionando; gamma sin remoto: 'El proyecto no tiene un remoto origin' (No se repiti\u00f3 en la revalidaci\u00f3n tras TASK-007: ese cambio no toc\u00f3 este camino; las pruebas autom\u00e1ticas que lo cubren pasaron el 2026-12-03T22:28:21Z.)","version":"gh 2.90.0; chuli-app (go build), WebView2","observed_at":"2026-12-03T21:10:00Z"}},"candidate":"sha256:6fa7d68d3e911e9c9af3a45619d9aa9bf30e62814a1c7e76abeb1630683a7f2e"}
- **Blocker:** none
- **Reopen reason:** CI en ubuntu/macos: la prueba sin gh encontraba el gh real junto a git; se corrigió la prueba y se repite la verificación

> Decisiones de la persona responsable para TASK-007 (2026-12-03): la app instala y actualiza solo desde releases oficiales (como `chuli install/update` sin `--source`; el checkout local se usa solo dentro de las pruebas de equivalencia); permite elegir el preset del cliente (como `--preset`); ante un orquestador de Gentle reconocido ofrece «Revisar plan con adopción», que prepara de nuevo con `--adopt-gentle-routing` y pide su propia confirmación.
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla

### TASK-007 — Administrar el perfil de Chuli desde la app
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-009
- **Risk:** critical
- **Verification:** {"parity":{"kind":"test","target":"internal/app/profile_test.go"},"no-confirm":{"kind":"negative","target":"internal/app/profile_test.go"},"console":{"kind":"test","target":"internal/app/console_test.go"},"ui-profile":{"kind":"test","target":"app/frontend/src/profile.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real sobre perfiles temporales: instalar, cancelar, diagnosticar y revertir"},"profile-review":{"kind":"review","target":"Revisión independiente de equivalencia con el CLI y confirmaciones"}}
- **Acceptance:** Sobre un perfil temporal, instalar y revertir desde la app deja los mismos archivos, manifiesto y hashes que el CLI; doctor devuelve el mismo informe; ninguna acción modificadora corre sin confirmación.
- **Scope:** ["internal/app/profile.go", "internal/app/profile_test.go", "internal/app/console.go", "internal/app/console_windows.go", "internal/app/console_other.go", "internal/app/console_test.go", "go.mod", "go.sum", "app/main.go", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/Profile.tsx", "app/frontend/src/profile.test.tsx"]
- **Evidence:** {"runs":{"parity":{"status":"passed","command":"go test -count=1 ./internal/app/ (TestProfileMatchesCLI, TestProfileGentleAdoptionNeedsItsOwnPlan)","result":"Sobre homes temporales: instalar y revertir desde la app deja el mismo \u00e1rbol de archivos, hashes y manifiesto (state.json sin installed_at y con la carpeta de respaldo normalizada) que chuli con --source; doctor da el mismo informe y la app lo muestra legible ('Versi\u00f3n registrada', sin \ufffd ni \u251c). codex sin preset con config.toml propio (gpt-mine/low) conserva esos modelos como la CLI; claude con --preset claude-balanced; adopci\u00f3n de Gentle igual a --adopt-gentle-routing. Mutaci\u00f3n: con la app mandando codex-balanced (UI anterior) falla en config.toml y state.json.","version":"go1.27.1 windows/amd64, Windows PowerShell 5.1","observed_at":"2026-12-03T22:28:21Z"},"no-confirm":{"status":"passed","command":"go test -count=1 ./internal/app/ (TestProfileNothingChangesWithoutConfirmation, ApplyRejectsUnknownPlans, PlansExpire, RequestValidation, OneOperationAtATime, CloseWaitsAndStops, CloseCancelsReadOnlyWork)","result":"Preparar no escribe en el perfil; un plan descartado, inventado, vac\u00edo, vencido (15 min) o ya aplicado se rechaza; rollback con preset o adopci\u00f3n y presets inexistentes se rechazan; una sola operaci\u00f3n del perfil a la vez (diagnosticar, preparar o aplicar durante otro cambio da 'en curso' sin gastar el plan); cerrar cancela preparar/diagnosticar, espera un Apply y nada corre despu\u00e9s. Mutaci\u00f3n: sin cancelar al cerrar, Close espera la lectura y la prueba falla.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"console":{"status":"passed","command":"go test -count=1 ./internal/app/ (TestConsoleText*)","result":"RED previo (s\u00edmbolos ausentes). Salida OEM cp850 de PowerShell decodificada ('Versi\\xa2n' \u2192 'Versi\u00f3n'); UTF-8 v\u00e1lido intacto; cada l\u00ednea se decodifica por separado (error de Go en UTF-8 + salida del script en cp850); una runa cortada al inicio de l\u00ednea se descarta solo si el resto es UTF-8 con no-ASCII ('\\xa2rbita OK' \u2192 '\u00f3rbita OK').","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T22:28:21Z"},"ui-profile":{"status":"passed","command":"npx vitest run src/profile.test.tsx (dentro de npx vitest run: 53 passed)","result":"11 passed: carpeta y versi\u00f3n por cliente; sin elegir preset manda '' (Conservar el actual / Predeterminado del cliente); preset elegido; nada se aplica sin confirmar; cancelar descarta; conflicto de Gentle sin Confirmar y plan de adopci\u00f3n aparte con su propia confirmaci\u00f3n; diagn\u00f3stico sin confirmaci\u00f3n; error al preparar; un doble clic aplica una vez y un fallo se anuncia como alerta; Aplicando\u2026 deshabilita todo; salir de la secci\u00f3n mientras aplica conserva el estado. Mutaciones: preset por defecto viejo, sin role=alert y desmontar al salir hacen fallar su prueba.","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T22:28:21Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11 con CODEX_HOME, CLAUDE_CONFIG_DIR y AGY_HOME en %TEMP%\\chuli-profiles (comprobado en las tres tarjetas antes de actuar), operada por computer-use","result":"Codex: preparar no escribi\u00f3 nada; Cancelar descart\u00f3; Instalar 2.1.7 \u2192 Confirmar \u2192 'Versi\u00f3n instalada: 2.1.7'; Diagnosticar \u2192 'Errores: 0' con acentos legibles (antes sal\u00edan rotos; se corrigi\u00f3); Revertir \u2192 'ROLLBACK OK', 'No instalado' y solo queda backups/. Con config.toml propio: instalar sin elegir preset conserv\u00f3 gpt-mine/low; Actualizar con la misma versi\u00f3n responde 'sin actualizaci\u00f3n: la versi\u00f3n 2.1.7 ya est\u00e1 instalada' como la CLI; ir a un proyecto durante Aplicando\u2026 y volver conserva el estado y el log. Los perfiles reales no cambiaron (state.json del 2026-11-26). No probado en la app real: adopci\u00f3n de Gentle (cubierta por prueba de paridad y de UI), agy, releases con red.","version":"chuli-app (go build), WebView2, Windows 11","observed_at":"2026-12-03T22:20:00Z"},"profile-review":{"status":"passed","command":"Revisi\u00f3n independiente (quality_reviewer, opus) en dos rondas sobre el candidato sin commit","result":"Ronda 1: CAMBIOS NECESARIOS \u2014 ALTA: la UI siempre mandaba preset y pisaba modelos propios (reproducido); MEDIA: navegar durante Apply, consoleText con texto mixto o cortado; BAJAS: carreras de Prepare/Close, timeout de Apply distinto a la CLI, role=alert. Todo corregido. Ronda 2: APROBADO sin bloqueantes; nuevos: N1 MEDIA (Close esperaba operaciones de lectura con la ventana cerrada) corregido con cancelaci\u00f3n al cerrar y prueba; N2 BAJA (mensaje de ocupado como problema del diagn\u00f3stico, inalcanzable desde la UI) aceptado; N3 binario app/app.exe sin trackear eliminado. L\u00edmites aceptados: un Apply en curso mantiene vivo el proceso al cerrar (como la CLI, no se corta un cambio a mitad); sin bloqueo entre dos instancias de la app (la CLI tampoco lo tiene).","version":"claude-opus-5-5","observed_at":"2026-12-03T22:28:21Z"}},"candidate":"sha256:a5afbd3974735758e1ecba0769209d57a1be6cbf078d8bbce21633f8a799bb29"}
- **Blocker:** none

### TASK-008 — Garantizar que la app no escribe en los proyectos
- **State:** PLANNED
- **Depends on:** TASK-003, TASK-004, TASK-005, TASK-006
- **Owner:** test_engineer
- **Requirements:** REQ-010
- **Risk:** critical
- **Verification:** {"readonly":{"kind":"test","target":"internal/app/readonly_test.go"},"path-escape":{"kind":"negative","target":"internal/app/readonly_test.go"},"readonly-review":{"kind":"review","target":"Revisión independiente de la superficie del backend"}}
- **Acceptance:** Ejercitar todos los servicios de lectura sobre un fixture deja idénticos la huella SHA-256 del árbol y git status; rutas con .. o enlaces simbólicos que salen del proyecto se rechazan.
- **Scope:** ["internal/app/readonly_test.go"]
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
- **Scope:** [".github/workflows/app.yml", "scripts/verify_release.py"]
- **Evidence:** none
- **Blocker:** none
