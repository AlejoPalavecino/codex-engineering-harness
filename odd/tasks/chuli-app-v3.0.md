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
- **Evidence:** {"candidate":"sha256:cd68374e668d42c6f5494b3a8fb0f59fda3c419af7bf39591e06b67f260015f8","runs":{"projects":{"status":"passed","command":"go test -count=1 -v ./internal/app/","result":"25 PASS, 1 SKIP (symlink sin privilegio en Windows): proyectos, documentos, aislamiento y observador","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T20:20:00Z"},"ui":{"status":"passed","command":"npx vitest run (app/frontend)","result":"28 passed (App 6, markdown 12, projects 3, live 7)","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T20:20:00Z"},"build":{"status":"passed","command":"npm run build; go vet . && go build (app/); go vet ./... && go build ./... && go test ./... (ra\u00edz); gofmt","result":"frontend OK; app vet+build OK (Windows); ra\u00edz vet, build y suite completa OK; gofmt sin diferencias","version":"go1.27.1, vite 7.3.8, wails v3.1.0, fsnotify v1.10.1","observed_at":"2026-12-03T20:20:00Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11 con CHULI_APP_PROJECTS temporal (alfa y beta), operada por computer-use","result":"quitar beta pide confirmaci\u00f3n y la quita; tras reiniciar queda solo alfa; la carpeta de beta sigue intacta. Alta por selector y rechazo sin Git verificados en rondas anteriores; addProject y el alta del backend no cambiaron","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T20:20:00Z"}}}
- **Blocker:** none
- **Reopen reason:** Cambió la spec compartida (sección Seguridad de TASK-003); el código de TASK-001 no cambió; se repite la verificación
- **Reopen reason:** Re-revisión de TASK-003: isGitRepository pasa por gitCommand (projects.go) y la spec documenta el riesgo UNC; se repite la verificación
- **Reopen reason:** TASK-002 cambió App.tsx, Docs.tsx y projects_test.go (alcance compartido); se repite la verificación
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación

### TASK-002 — Cambiar entre varios proyectos sin mezclar datos
- **State:** DONE
- **Depends on:** TASK-001, TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Risk:** standard
- **Verification:** {"isolation":{"kind":"test","target":"internal/app/projects_test.go"},"ui-state":{"kind":"test","target":"app/frontend/src/projects.test.tsx"}}
- **Acceptance:** Con tres repositorios de fixture, cada vista muestra solo datos del proyecto seleccionado y volver a un proyecto conserva el documento abierto.
- **Scope:** ["internal/app/projects.go", "internal/app/projects_test.go", "app/frontend/src/App.tsx", "app/frontend/src/Docs.tsx", "app/frontend/src/projects.test.tsx"]
- **Evidence:** {"candidate":"sha256:d072b8c42150adce0685f9039d2ea01aa3208cf362fd06148dc2defdbbb412b6","runs":{"isolation":{"status":"passed","command":"go test -count=1 -v ./internal/app/ (TestThreeProjectsDoNotMixDocuments)","result":"TestThreeProjectsDoNotMixDocuments PASS (25 PASS en el paquete)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T20:20:00Z"},"ui-state":{"status":"passed","command":"npx vitest run (app/frontend)","result":"28 passed; projects.test.tsx 3 (sin mezclar, documento conservado, lectura lenta no se filtra). App real: nota.md abierto en alfa, paso a beta, al volver reaparece nota.md; cambios de alfa no afectan la vista de beta","version":"vitest 3.2.7, node v24.20.0; chuli-app (go build), WebView2","observed_at":"2026-12-03T20:20:00Z"}}}
- **Blocker:** none
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación

### TASK-003 — Leer documentación renderizada con Mermaid y errores claros
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-003, REQ-004
- **Risk:** critical
- **Verification:** {"docs-index":{"kind":"test","target":"internal/app/docs_test.go"},"path-escape":{"kind":"negative","target":"internal/app/docs_test.go (.., absoluta, symlink, junction, fsmonitor, tamaño)"},"render":{"kind":"test","target":"app/frontend/src/markdown.test.tsx"},"unsafe-html":{"kind":"negative","target":"app/frontend/src/markdown.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: Mermaid válido e inválido, HTML con script, ficha, enlaces"},"security-review":{"kind":"review","target":"Revisión independiente: saneado de HTML, Mermaid strict, lectura acotada y apertura de enlaces"}}
- **Acceptance:** Markdown con GFM, código y Mermaid válido se renderiza; la ficha de frontmatter aparece cuando existe; los enlaces relativos navegan dentro de la app; un Mermaid inválido muestra su error sin ocultar el resto; HTML con script no se ejecuta.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/docs.go", "internal/app/docs_test.go", "internal/app/git.go", "app/frontend/index.html", "app/main.go", "app/services.go", "app/frontend/package.json", "app/frontend/package-lock.json", "app/frontend/src/api.ts", "app/frontend/src/Markdown.tsx", "app/frontend/src/Docs.tsx", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/markdown.test.tsx"]
- **Evidence:** {"candidate":"sha256:2a109a32140ade3f254204bba469c3beea5480a83bf1b1ff74e6b2a9c2fa3103","runs":{"docs-index":{"status":"passed","command":"go test -count=1 -v ./internal/app/ (TestListDocs*)","result":"lista respeta .gitignore y excluye .git, node_modules y vendor; no ejecuta core.fsmonitor del repo (25 PASS en el paquete)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T20:20:00Z"},"path-escape":{"status":"passed","command":"go test -count=1 -v ./internal/app/ (TestReadDocRejects*)","result":"rechaza '..', absoluta, docs/../../, no-.md, junction (Windows) y >5 MB; symlink SKIP en Windows sin privilegio (cubierto por el recorrido Lstat y por la junction); fsmonitor sin marcador","version":"go1.27.1 windows/amd64","observed_at":"2026-12-03T20:20:00Z"},"render":{"status":"passed","command":"npx vitest run (app/frontend)","result":"28 passed (markdown.test.tsx 12 sin cambios): GFM, Mermaid v\u00e1lido e inv\u00e1lido, enlaces, ficha, estado vac\u00edo, error al abrir, ErrorBoundary","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T20:20:00Z"},"unsafe-html":{"status":"passed","command":"npx vitest run (markdown.test.tsx, casos negativos)","result":"script, onerror y javascript: neutralizados; percent-encoding inv\u00e1lido no rompe el render; clic medio sin navegaci\u00f3n","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T20:20:00Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11 con fixture-docs hostil, operada por computer-use","result":"Sobre este candidato: README y nota.md renderizados, Mermaid dibujado (tambi\u00e9n tras editarlo en disco), enlace relativo dentro de la app. Casos hostiles verificados en rondas anteriores; Markdown.tsx, index.html y docs.go no cambiaron","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T20:20:00Z"},"security-review":{"status":"passed","command":"Re-revisi\u00f3n independiente (quality_reviewer, agente ad91c34fd2aa826fd)","result":"APPROVED en la re-revisi\u00f3n de TASK-003. Cambios posteriores: TASK-002 (restaurar documento) y TASK-004 (observador): no tocan saneado, CSP ni lectura; el observador no sigue enlaces, excluye .git/node_modules/vendor y se limita a 4000 carpetas (spec \u00a74)","version":"revisi\u00f3n 2026-12-03","observed_at":"2026-12-03T20:20:00Z"}}}
- **Blocker:** none
- **Reopen reason:** TASK-002 cambió App.tsx, Docs.tsx y projects_test.go (alcance compartido); se repite la verificación
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación

### TASK-004 — Ver los cambios en disco sin reabrir
- **State:** DONE
- **Depends on:** TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Risk:** standard
- **Verification:** {"watch":{"kind":"test","target":"internal/app/watch_test.go"},"ui-live":{"kind":"test","target":"app/frontend/src/live.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: editar, crear y borrar un markdown con la app abierta"}}
- **Acceptance:** Modificar, crear o borrar un markdown se refleja en menos de 2 segundos; un documento abierto que se borra muestra su estado y permite volver.
- **Scope:** ["internal/app/watch.go", "internal/app/watch_test.go", "go.mod", "go.sum", "app/go.mod", "app/go.sum", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/Docs.tsx", "app/frontend/src/App.css", "app/frontend/src/live.test.tsx"]
- **Evidence:** {"candidate":"sha256:dbadd4f4715d499269abe000af55ea81510dfa8f873cd565afcbe35f5bd1dabd","runs":{"watch":{"status":"passed","command":"go test -count=3 -run Watch ./internal/app/ (y -count=1 -v)","result":"7 tests en 3 corridas: modificar, crear y borrar reportados en <2 s; carpetas nuevas seguidas; ignora no-markdown, node_modules y .git; r\u00e1faga de 10 escrituras = un aviso; stop idempotente; carpeta inexistente rechazada","version":"go1.27.1 windows/amd64, fsnotify v1.10.1","observed_at":"2026-12-03T20:20:00Z"},"ui-live":{"status":"passed","command":"npx vitest run src/live.test.tsx","result":"7 passed (RED previo: 6 fallaban): observa al abrir; actualiza el abierto sin reabrir; agrega/quita de la lista; borrado indicado con 'Volver a la lista'; ignora otro proyecto; conserva el encabezado visible (scrollBy 120); sin observador avisa y funciona","version":"vitest 3.2.7, node v24.20.0","observed_at":"2026-12-03T20:20:00Z"},"app-run":{"status":"passed","command":"Ejecuci\u00f3n real de chuli-app.exe en Windows 11 con CHULI_APP_PROJECTS temporal (alfa y beta), operada por computer-use","result":"editar README abierto se refleja sin reabrir; crear docs/nota.md aparece en la lista; insertar 12 l\u00edneas arriba del encabezado visible deja 'Secci\u00f3n 4' en el mismo lugar; borrar el abierto muestra 'docs/plan.md se borr\u00f3 o se movi\u00f3.' y 'Volver a la lista' abre el README; editar alfa con beta abierto no afecta beta y editar beta s\u00ed. La latencia exacta la miden las pruebas de Go (la captura suma la demora de la herramienta)","version":"chuli-app (go build), WebView2","observed_at":"2026-12-03T20:20:00Z"}}}
- **Blocker:** none

### TASK-005 — Ver tableros TTP con validez comprobada
- **State:** PLANNED
- **Depends on:** TASK-001, TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"boards":{"kind":"test","target":"internal/app/taskboards_test.go"},"no-python":{"kind":"negative","target":"internal/app/taskboards_test.go"}}
- **Acceptance:** Cada tablero muestra tareas, estados y conteo DONE/activas; uno que falla taskboard.py check se marca inválido con la salida; sin Python o validador se muestra como no comprobado, nunca como válido.
- **Scope:** ["internal/app/taskboards.go", "internal/app/taskboards_test.go", "app/frontend/src/Taskboards.tsx"]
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
- **Scope:** ["internal/app/github.go", "internal/app/github_test.go", "app/frontend/src/GitHub.tsx"]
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
