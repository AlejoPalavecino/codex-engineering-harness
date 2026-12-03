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
- **Evidence:** {"runs":{"projects":{"status":"passed","command":"go test -count=1 -v ./internal/app/","result":"40 PASS, 1 SKIP (symlink sin privilegio en Windows): proyectos, documentos, aislamiento, observador, tableros y GitHub","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T21:10:00Z"},"ui":{"status":"passed","command":"npx vitest run (app/frontend)","result":"42 passed (App 6, markdown 12, projects 3, live 7, taskboards 7, github 7)","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T21:10:00Z"},"build":{"status":"passed","command":"npm run build; go vet . && go build (app/); go vet ./... && go build ./... && go test ./... (ra\u00edz); gofmt","result":"frontend OK; app vet+build OK (Windows); ra\u00edz vet, build y suite completa OK; gofmt sin diferencias","version":"go1.27.1, vite 7.3.8, wails v3.1.0, fsnotify v1.10.1","observed_at":"2026-12-03T21:10:00Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11 con CHULI_APP_PROJECTS temporal (gamma y harness), operada por computer-use","result":"la lista muestra gamma y harness; seleccionar cada uno cambia encabezado y vista. Pesta\u00f1as Documentos/Tableros/GitHub con clic; con gh lento o ausente, Documentos sigue respondiendo. Agregar/quitar sin cambios desde rondas anteriores (verificados con reinicio)","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T21:10:00Z"}},"candidate":"sha256:9cec0b01956a7e800ae28c09f71cb284efdbb3acbe9536d22577ce0143cb6a06"}
- **Blocker:** none
- **Reopen reason:** Cambió la spec compartida (sección Seguridad de TASK-003); el código de TASK-001 no cambió; se repite la verificación
- **Reopen reason:** Re-revisión de TASK-003: isGitRepository pasa por gitCommand (projects.go) y la spec documenta el riesgo UNC; se repite la verificación
- **Reopen reason:** TASK-002 cambió App.tsx, Docs.tsx y projects_test.go (alcance compartido); se repite la verificación
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación

### TASK-002 — Cambiar entre varios proyectos sin mezclar datos
- **State:** DONE
- **Depends on:** TASK-001, TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Risk:** standard
- **Verification:** {"isolation":{"kind":"test","target":"internal/app/projects_test.go"},"ui-state":{"kind":"test","target":"app/frontend/src/projects.test.tsx"}}
- **Acceptance:** Con tres repositorios de fixture, cada vista muestra solo datos del proyecto seleccionado y volver a un proyecto conserva el documento abierto.
- **Scope:** ["internal/app/projects.go", "internal/app/projects_test.go", "app/frontend/src/App.tsx", "app/frontend/src/Docs.tsx", "app/frontend/src/projects.test.tsx"]
- **Evidence:** {"runs":{"isolation":{"status":"passed","command":"go test -count=1 -v ./internal/app/ (TestThreeProjectsDoNotMixDocuments)","result":"TestThreeProjectsDoNotMixDocuments PASS (40 PASS en el paquete)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T21:10:00Z"},"ui-state":{"status":"passed","command":"npx vitest run (app/frontend)","result":"42 passed; projects.test.tsx 3 (sin mezclar, documento conservado, lectura lenta no se filtra) con la vista ahora dentro del panel de pesta\u00f1as, que sigue usando key por proyecto. App real: gamma muestra bien.md y harness sus 28 tableros, sin mezclarse","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T21:10:00Z"}},"candidate":"sha256:f24ba4a5a1402ef19e1856c219667ed9c898a0da9c2046fbbd8c0e84b7911d50"}
- **Blocker:** none
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación

### TASK-003 — Leer documentación renderizada con Mermaid y errores claros
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-003, REQ-004
- **Risk:** critical
- **Verification:** {"docs-index":{"kind":"test","target":"internal/app/docs_test.go"},"path-escape":{"kind":"negative","target":"internal/app/docs_test.go (.., absoluta, symlink, junction, fsmonitor, tamaño)"},"render":{"kind":"test","target":"app/frontend/src/markdown.test.tsx"},"unsafe-html":{"kind":"negative","target":"app/frontend/src/markdown.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: Mermaid válido e inválido, HTML con script, ficha, enlaces"},"security-review":{"kind":"review","target":"Revisión independiente: saneado de HTML, Mermaid strict, lectura acotada y apertura de enlaces"}}
- **Acceptance:** Markdown con GFM, código y Mermaid válido se renderiza; la ficha de frontmatter aparece cuando existe; los enlaces relativos navegan dentro de la app; un Mermaid inválido muestra su error sin ocultar el resto; HTML con script no se ejecuta.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/docs.go", "internal/app/docs_test.go", "internal/app/git.go", "app/frontend/index.html", "app/main.go", "app/services.go", "app/frontend/package.json", "app/frontend/package-lock.json", "app/frontend/src/api.ts", "app/frontend/src/Markdown.tsx", "app/frontend/src/Docs.tsx", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/markdown.test.tsx"]
- **Evidence:** {"runs":{"docs-index":{"status":"passed","command":"go test -count=1 -v ./internal/app/","result":"40 PASS, 1 SKIP (symlink sin privilegio en Windows): proyectos, documentos, aislamiento, observador, tableros y GitHub","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T21:10:00Z"},"path-escape":{"status":"passed","command":"go test -count=1 -v ./internal/app/","result":"40 PASS, 1 SKIP (symlink sin privilegio en Windows): proyectos, documentos, aislamiento, observador, tableros y GitHub","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T21:10:00Z"},"render":{"status":"passed","command":"npx vitest run (app/frontend)","result":"42 passed (App 6, markdown 12, projects 3, live 7, taskboards 7, github 7)","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T21:10:00Z"},"unsafe-html":{"status":"passed","command":"npx vitest run (markdown.test.tsx, casos negativos)","result":"script, onerror y javascript: neutralizados; Markdown.tsx sin cambios","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T21:10:00Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11, operada por computer-use","result":"la pesta\u00f1a Documentos de gamma renderiza bien.md (encabezados, listas) y vuelve a mostrarse tras pasar por Tableros. Casos hostiles verificados en rondas anteriores; Markdown.tsx, index.html y docs.go no cambiaron","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T21:10:00Z"},"security-review":{"status":"passed","command":"Re-revisi\u00f3n independiente (quality_reviewer, agente ad91c34fd2aa826fd)","result":"APPROVED en la re-revisi\u00f3n de TASK-003. Cambios posteriores (TASK-002, TASK-004, TASK-005) no tocan saneado, CSP ni lectura de documentos; TASK-005 ejecuta solo el taskboard.py del perfil, con python -I y la ruta del tablero validada dentro de odd/tasks/","version":"revisi\u00f3n 2026-12-03","observed_at":"2026-12-03T21:10:00Z"}},"candidate":"sha256:a26c73ea1803d1972e38951c7f73f10366ff8d3ad71c6f0caf162bf818a243bd"}
- **Blocker:** none
- **Reopen reason:** TASK-002 cambió App.tsx, Docs.tsx y projects_test.go (alcance compartido); se repite la verificación
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación

### TASK-004 — Ver los cambios en disco sin reabrir
- **State:** DONE
- **Depends on:** TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Risk:** standard
- **Verification:** {"watch":{"kind":"test","target":"internal/app/watch_test.go"},"ui-live":{"kind":"test","target":"app/frontend/src/live.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: editar, crear y borrar un markdown con la app abierta"}}
- **Acceptance:** Modificar, crear o borrar un markdown se refleja en menos de 2 segundos; un documento abierto que se borra muestra su estado y permite volver.
- **Scope:** ["internal/app/watch.go", "internal/app/watch_test.go", "go.mod", "go.sum", "app/go.mod", "app/go.sum", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/Docs.tsx", "app/frontend/src/App.css", "app/frontend/src/live.test.tsx"]
- **Evidence:** {"runs":{"watch":{"status":"passed","command":"go test -count=1 -v ./internal/app/","result":"7 tests del observador PASS (40 PASS en el paquete); watch.go sin cambios","version":"go1.27.1 windows/amd64, fsnotify v1.10.1","observed_at":"2026-12-03T21:10:00Z"},"ui-live":{"status":"passed","command":"npx vitest run src/live.test.tsx","result":"7 passed (42 en total)","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T21:10:00Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11, operada por computer-use","result":"Documentos de gamma se listan y abren; observador y DocsService.Watch sin cambios desde la verificaci\u00f3n en vivo anterior (editar, crear, borrar, anclaje de scroll). services.go solo suma TaskboardsService","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T21:10:00Z"}},"candidate":"sha256:6249134c316856634ab82f217fd65d69a827aecefa44835760dfb13e20ca6363"}
- **Blocker:** none
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación

### TASK-005 — Ver tableros TTP con validez comprobada
- **State:** DONE
- **Depends on:** TASK-001, TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"boards":{"kind":"test","target":"internal/app/taskboards_test.go"},"no-python":{"kind":"negative","target":"internal/app/taskboards_test.go"},"ui-boards":{"kind":"test","target":"app/frontend/src/taskboards.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: tablero válido, inválido con salida y sin Python"}}
- **Acceptance:** Cada tablero muestra tareas, estados y conteo DONE/activas; uno que falla taskboard.py check se marca inválido con la salida; sin Python o validador se muestra como no comprobado, nunca como válido.
- **Scope:** ["internal/app/taskboards.go", "internal/app/taskboards_test.go", "internal/app/proc_windows.go", "internal/app/proc_other.go", "app/main.go", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/Taskboards.tsx", "app/frontend/src/taskboards.test.tsx"]
- **Evidence:** {"runs":{"boards":{"status":"passed","command":"go test -count=1 -v ./internal/app/ (Board|Classify|Validator|Check|DefaultProfiles)","result":"RED previo (s\u00edmbolos ausentes); 10 PASS: parseo y conteo DONE/activas sin CANCELLED, solo odd/tasks/*.md, clasificaci\u00f3n v\u00e1lido/inv\u00e1lido/no comprobado, primer perfil con validador, rutas fuera de odd/tasks rechazadas, taskboard.py real (v\u00e1lido e inv\u00e1lido con ERROR), l\u00edmite de tiempo","version":"go1.27.1 windows/amd64, Python 3.12","observed_at":"2026-12-03T21:10:00Z"},"no-python":{"status":"passed","command":"go test -count=1 -v ./internal/app/ (TestLocateValidatorWithout*)","result":"sin Python y sin taskboard.py: estado unchecked con causa, nunca valid; stub 9009, Traceback y error de argparse tambi\u00e9n quedan sin comprobar","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T21:10:00Z"},"ui-boards":{"status":"passed","command":"npx vitest run src/taskboards.test.tsx","result":"RED previo (m\u00f3dulo ausente); 7 passed: t\u00edtulo, aprobaci\u00f3n, conteo y tareas; inv\u00e1lido con salida; sin Python no comprobado; error de llamada no comprobado; Comprobando\u2026 y Volver a comprobar; sin tableros; pesta\u00f1as con clic y flechas","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T21:10:00Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11 con CHULI_APP_PROJECTS temporal (gamma y este repo), operada por computer-use","result":"gamma: bien.md 'V\u00e1lido \u00b7 comprobado con el perfil OpenAI Codex', 0 de 2; mal.md 'Inv\u00e1lido' con 'ERROR: TASK-001: DONE requiere evidencia' y tareas desplegables. Repo: 28 tableros v\u00e1lidos. Relanzada con PATH sin Python: ambos 'No comprobado: no se encontr\u00f3 Python (python, python3 o py)'. Flecha izquierda vuelve a Documentos. Revalidado tras TASK-006: la pesta\u00f1a Tableros sigue igual con la tercera pesta\u00f1a GitHub","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T21:10:00Z"}},"candidate":"sha256:6464a2e426be6d8bbec9f4ea39a5d51d4bb74ecac48595b029f8fac7868ca13d"}
- **Blocker:** none
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación

### TASK-006 — Ver PRs e issues abiertos y entender por qué faltan
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-007, REQ-008
- **Risk:** standard
- **Verification:** {"gh-fake":{"kind":"test","target":"internal/app/github_test.go"},"gh-missing":{"kind":"negative","target":"internal/app/github_test.go"},"gh-real":{"kind":"review","target":"Comparación con gh pr list y gh issue list en un repositorio real"},"ui-github":{"kind":"test","target":"app/frontend/src/github.test.tsx"}}
- **Acceptance:** Con gh autenticado la lista coincide con gh pr list y gh issue list; sin gh, sin sesión, sin red o con remoto no GitHub se muestra la causa y las demás vistas siguen respondiendo.
- **Scope:** ["internal/app/github.go", "internal/app/github_test.go", "app/main.go", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/GitHub.tsx", "app/frontend/src/github.test.tsx"]
- **Evidence:** {"runs":{"gh-fake":{"status":"passed","command":"go test -count=1 -v ./internal/app/ (TestGitHub*)","result":"RED previo (s\u00edmbolos ausentes; y quitar core.fsmonitor=false del entorno de gh hace fallar la prueba). Con gh falso en PATH: lista PRs e issues con n\u00famero, t\u00edtulo, autor, etiquetas y fecha; gh corre en la carpeta del proyecto sin --limit ni -R; el repo se muestra sin credenciales del remoto; l\u00edmite de 15 s (300 ms en la prueba) como sin red","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T21:23:10Z"},"gh-missing":{"status":"passed","command":"go test -count=1 -v ./internal/app/ (Windows) y binario de prueba GOOS=linux corrido en WSL Ubuntu desde internal/app","result":"Falla de CI en ubuntu/macos: gh estaba junto a git, as\u00ed que el PATH 'solo git' encontraba el gh real. Reproducido en Linux con un gh falso junto a git (prueba anterior FAIL con Kind auth; nueva PASS). La prueba ahora enlaza git solo en una carpeta vac\u00eda en Unix. Paquete completo en Linux: 40 PASS, 1 SKIP (junction solo Windows); en Windows tambi\u00e9n 40 PASS","version":"go1.27.1 windows/amd64 y linux/amd64 (WSL)","observed_at":"2026-12-03T21:23:10Z"},"gh-real":{"status":"passed","command":"gh pr list / gh issue list en este repo vs. pesta\u00f1a GitHub de chuli-app.exe (computer-use)","result":"coinciden: PR #89 y issue #90 con mismos t\u00edtulos, autor, etiquetas (type:feature, status:approved) y fecha; un clic en #90 abri\u00f3 'Issue #90' en Microsoft Edge. Relanzada con GH_CONFIG_DIR vac\u00edo: 'GitHub CLI no tiene una sesi\u00f3n iniciada' + gh auth login; con PATH sin gh: 'No se encontr\u00f3 GitHub CLI (gh)' + cli.github.com, y Documentos sigue funcionando; gamma sin remoto: 'El proyecto no tiene un remoto origin'","version":"gh 2.90.0; chuli-app (go build), WebView2","observed_at":"2026-12-03T21:10:00Z"},"ui-github":{"status":"passed","command":"npx vitest run src/github.test.tsx","result":"RED previo (m\u00f3dulo ausente); 7 passed: listas con n\u00famero/t\u00edtulo/autor/etiquetas/fecha; clic abre en el navegador; problema con causa y soluci\u00f3n; listas vac\u00edas; Consultando\u2026 y Actualizar; error de llamada; Documentos responde mientras gh no contesta","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T21:10:00Z"}},"candidate":"sha256:8b94107d286853c3d177e23844778796df7dec14478187128f2956b11168808f"}
- **Blocker:** none
- **Reopen reason:** CI en ubuntu/macos: la prueba sin gh encontraba el gh real junto a git; se corrigió la prueba y se repite la verificación

### TASK-007 — Administrar el perfil de Chuli desde la app
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-009
- **Risk:** critical
- **Verification:** {"parity":{"kind":"test","target":"internal/app/profile_test.go"},"no-confirm":{"kind":"negative","target":"internal/app/profile_test.go"},"profile-review":{"kind":"review","target":"Revisión independiente de equivalencia con el CLI y confirmaciones"}}
- **Acceptance:** Sobre un perfil temporal, instalar y revertir desde la app deja los mismos archivos, manifiesto y hashes que el CLI; doctor devuelve el mismo informe; ninguna acción modificadora corre sin confirmación.
- **Scope:** ["internal/app/profile.go", "internal/app/profile_test.go", "app/frontend/src/Profile.tsx"]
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
