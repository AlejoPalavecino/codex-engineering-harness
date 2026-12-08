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
- **Evidence:** {"candidate":"sha256:f7c800b2dc79b576ce133b58093f0cd782bb854f4ba51c4009cf504d6328b5b4","runs":{"projects":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok: alta, baja, duplicados y persistencia de la lista.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"ui":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). tsc OK, 89 pruebas OK (App.test incluido), build OK.","version":"node v24.20.0","observed_at":"2026-12-08T02:17:51Z"},"build":{"status":"passed","command":"cd app && go vet . && go test -count=1 . && go build del m\u00f3dulo app/ + npm run build","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). go vet, go test y go build OK; binario generado.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"app-run":{"status":"passed","command":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11, operada por computer-use","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). No repetido en la app real: el delta suma una secci\u00f3n al final de la pesta\u00f1a Trazabilidad y no toca esta vista (tsc, 89 pruebas de vitest y build del frontend OK). La \u00faltima recorrida en la app real es la de v3.1 TASK-005 (2026-12-08T00:21:33Z, build de esa rama): desde Trazabilidad, una historia abre su documento en Documentos y una tarea abre su tablero en Tableros, desplegado y con foco. Se conserva la observaci\u00f3n del 2026-12-07T16:17:13Z. Agregar con el selector de carpetas este repositorio; con la lista temporal, reiniciar la app conserva gamma; \u00abQuitar proyecto\u2026\u00bb pide confirmaci\u00f3n, deja la lista vac\u00eda y la carpeta de gamma intacta. Marca, barra lateral y pesta\u00f1as con el estilo nuevo. Una lista da\u00f1ada se informa en pantalla.","version":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11","observed_at":"2026-12-07T16:17:13Z"}}}
- **Blocker:** none
- **Reopen reason:** Cambió la spec compartida (sección Seguridad de TASK-003); el código de TASK-001 no cambió; se repite la verificación
- **Reopen reason:** Re-revisión de TASK-003: isGitRepository pasa por gitCommand (projects.go) y la spec documenta el riesgo UNC; se repite la verificación
- **Reopen reason:** TASK-002 cambió App.tsx, Docs.tsx y projects_test.go (alcance compartido); se repite la verificación
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla
- **Reopen reason:** Reverificación tras #92, #93 y el Corte 2 (cambiaron archivos del Scope o de sus dependencias)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)

### TASK-002 — Cambiar entre varios proyectos sin mezclar datos
- **State:** DONE
- **Depends on:** TASK-001, TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Risk:** standard
- **Verification:** {"isolation":{"kind":"test","target":"internal/app/projects_test.go"},"ui-state":{"kind":"test","target":"app/frontend/src/projects.test.tsx"}}
- **Acceptance:** Con tres repositorios de fixture, cada vista muestra solo datos del proyecto seleccionado y volver a un proyecto conserva el documento abierto.
- **Scope:** ["internal/app/projects.go", "internal/app/projects_test.go", "app/frontend/src/App.tsx", "app/frontend/src/Docs.tsx", "app/frontend/src/projects.test.tsx"]
- **Evidence:** {"candidate":"sha256:fadc720b79258a720b78fdf9f3db89e893fdfec5f0729532313766201050239c","runs":{"isolation":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). ok: proyectos aislados por ID.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:26:22Z"},"ui-state":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). 89 pruebas OK; projects.test cambia de proyecto sin mezclar documentos ni pesta\u00f1as.","version":"node v24.20.0","observed_at":"2026-12-08T14:26:22Z"}}}
- **Blocker:** none
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla
- **Reopen reason:** Reverificación tras #92, #93 y el Corte 2 (cambiaron archivos del Scope o de sus dependencias)
- **Reopen reason:** Reverificación tras v3.1 TASK-001: docs.go suma epic y listas de requirements al parser de frontmatter
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)
- **Reopen reason:** Reverificar tras entornos TASK-002 (aditivo en git.go y github.go)

### TASK-003 — Leer documentación renderizada con Mermaid y errores claros
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-003, REQ-004
- **Risk:** critical
- **Verification:** {"docs-index":{"kind":"test","target":"internal/app/docs_test.go"},"path-escape":{"kind":"negative","target":"internal/app/docs_test.go (.., absoluta, symlink, junction, fsmonitor, tamaño)"},"render":{"kind":"test","target":"app/frontend/src/markdown.test.tsx"},"unsafe-html":{"kind":"negative","target":"app/frontend/src/markdown.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: Mermaid válido e inválido, HTML con script, ficha, enlaces"},"security-review":{"kind":"review","target":"Revisión independiente: saneado de HTML, Mermaid strict, lectura acotada y apertura de enlaces"}}
- **Acceptance:** Markdown con GFM, código y Mermaid válido se renderiza; la ficha de frontmatter aparece cuando existe; los enlaces relativos navegan dentro de la app; un Mermaid inválido muestra su error sin ocultar el resto; HTML con script no se ejecuta.
- **Scope:** ["docs/specs/chuli-app-v3.0.md", "internal/app/docs.go", "internal/app/docs_test.go", "internal/app/git.go", "app/frontend/index.html", "app/main.go", "app/services.go", "app/frontend/package.json", "app/frontend/package-lock.json", "app/frontend/src/api.ts", "app/frontend/src/Markdown.tsx", "app/frontend/src/Docs.tsx", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/markdown.test.tsx"]
- **Evidence:** {"candidate":"sha256:ee7e7bd5978ed35ac3f66b81336e5f462a907d15551c0f97eff8f7370c34b98a","runs":{"docs-index":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). ok: \u00edndice de documentos y exclusiones.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:26:22Z"},"path-escape":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). ok: .., absoluta, symlink de carpeta, junction, fsmonitor y tama\u00f1o rechazados; tambi\u00e9n los escapes de imagen (images_test). Symlink a archivo omitido: el sistema no los permite.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:26:22Z"},"render":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). 89 pruebas OK; markdown.test cubre Mermaid, ficha, enlaces, c\u00f3digo y avisos.","version":"node v24.20.0","observed_at":"2026-12-08T14:26:22Z"},"unsafe-html":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). markdown.test: <script>, onerror y javascript: no sobreviven; rehypeCallouts corre despu\u00e9s de rehype-sanitize.","version":"node v24.20.0","observed_at":"2026-12-08T14:26:22Z"},"app-run":{"status":"passed","command":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11, proyecto de fixture gamma (git, docs/guia.md con frontmatter, Mermaid v\u00e1lido e inv\u00e1lido, HTML no confiable, imagen local; odd/tasks/bien.md v\u00e1lido y mal.md inv\u00e1lido) cargado con CHULI_APP_PROJECTS temporal, operada por computer-use","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). No repetido: el delta es aditivo en el backend y no cambia este flujo. Se conserva la observaci\u00f3n del 2026-12-07T16:17:13Z. Ficha con t\u00edtulo \u00abGu\u00eda de gamma\u00bb y estado draft; Mermaid v\u00e1lido dibujado con la paleta, el inv\u00e1lido muestra \u00abNo se pudo dibujar el diagrama.\u00bb con el error; el div con onclick y el enlace javascript: no hacen nada al pulsarlos, el <script> no cambi\u00f3 el t\u00edtulo de la ventana, <img onerror> queda como tarjeta de formato no admitido y la imagen local se ve. El \u00edndice salta a cada secci\u00f3n y la marca (arreglado al final de un documento corto).","version":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11","observed_at":"2026-12-07T16:17:13Z"},"security-review":{"status":"passed","command":"quality_reviewer independiente sobre git diff 7f604a1..74d70ef -- internal/app, m\u00e1s las correcciones de sus hallazgos verificadas con pruebas","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). No repetida: los comandos de git nuevos (ls-remote, cat-file, show, rev-list) pasan por gitCommand con core.fsmonitor=false y todav\u00eda no los llama la app; la revisi\u00f3n de solo lectura del Corte 2 llega en chuli-app-v3.1-entornos#TASK-008. Se conserva la observaci\u00f3n del 2026-12-07T21:21:50Z. HOLDS: ReadDoc sigue pasando por resolveFileInside con lectura acotada; IndexDocs s\u00f3lo usa ListDocs y ReadDoc, sin escrituras ni ejecuci\u00f3n; el parser propio no interpreta anchors ni aliases; fuzzing de 30 s sin panics y costo lineal hasta 5 MB. Sus hallazgos (comentario tras requirements:, ficha vac\u00eda, ruta absoluta en un problema) se corrigieron con pruebas en rojo primero.","version":"Opus 5.5 (quality_reviewer)","observed_at":"2026-12-07T21:21:50Z"}}}
- **Blocker:** none
- **Reopen reason:** TASK-002 cambió App.tsx, Docs.tsx y projects_test.go (alcance compartido); se repite la verificación
- **Reopen reason:** TASK-004 cambió archivos compartidos (Docs.tsx, api.ts, services.go, App.css, app/go.mod, spec); se repite la verificación
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla
- **Reopen reason:** Reverificación tras #92, #93 y el Corte 2 (cambiaron archivos del Scope o de sus dependencias)
- **Reopen reason:** Reverificación tras v3.1 TASK-001: docs.go suma epic y listas de requirements al parser de frontmatter
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)
- **Reopen reason:** Reverificar tras entornos TASK-002 (aditivo en git.go y github.go)

### TASK-004 — Ver los cambios en disco sin reabrir
- **State:** DONE
- **Depends on:** TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Risk:** standard
- **Verification:** {"watch":{"kind":"test","target":"internal/app/watch_test.go"},"ui-live":{"kind":"test","target":"app/frontend/src/live.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: editar, crear y borrar un markdown con la app abierta"}}
- **Acceptance:** Modificar, crear o borrar un markdown se refleja en menos de 2 segundos; un documento abierto que se borra muestra su estado y permite volver.
- **Scope:** ["internal/app/watch.go", "internal/app/watch_test.go", "go.mod", "go.sum", "app/go.mod", "app/go.sum", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/Docs.tsx", "app/frontend/src/App.css", "app/frontend/src/live.test.tsx"]
- **Evidence:** {"candidate":"sha256:9a3f605b00eb6ce7f851b6b1cc4bb037fc47034edc113b7984a5e71ed2049163","runs":{"watch":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). ok: el observador avisa altas, cambios y bajas de markdown.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:26:22Z"},"ui-live":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). 89 pruebas OK; live.test cubre recarga y anclaje del scroll en el panel del documento.","version":"node v24.20.0","observed_at":"2026-12-08T14:26:22Z"},"app-run":{"status":"passed","command":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11, proyecto de fixture gamma (git, docs/guia.md con frontmatter, Mermaid v\u00e1lido e inv\u00e1lido, HTML no confiable, imagen local; odd/tasks/bien.md v\u00e1lido y mal.md inv\u00e1lido) cargado con CHULI_APP_PROJECTS temporal, operada por computer-use","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). No repetido: el delta es aditivo en el backend y no cambia este flujo. Se conserva la observaci\u00f3n del 2026-12-07T16:17:13Z. Con guia.md abierto, editarlo desde fuera muestra el texto nuevo sin reabrir; crear docs/nuevo.md lo agrega al \u00e1rbol y borrar docs/otro.md lo quita.","version":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11","observed_at":"2026-12-07T16:17:13Z"}}}
- **Blocker:** none
- **Reopen reason:** TASK-005 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla
- **Reopen reason:** Reverificación tras #92, #93 y el Corte 2 (cambiaron archivos del Scope o de sus dependencias)
- **Reopen reason:** Reverificación tras v3.1 TASK-001: docs.go suma epic y listas de requirements al parser de frontmatter
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)
- **Reopen reason:** Reverificar tras entornos TASK-002 (aditivo en git.go y github.go)

### TASK-005 — Ver tableros TTP con validez comprobada
- **State:** DONE
- **Depends on:** TASK-001, TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"boards":{"kind":"test","target":"internal/app/taskboards_test.go"},"no-python":{"kind":"negative","target":"internal/app/taskboards_test.go"},"ui-boards":{"kind":"test","target":"app/frontend/src/taskboards.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real: tablero válido, inválido con salida y sin Python"}}
- **Acceptance:** Cada tablero muestra tareas, estados y conteo DONE/activas; uno que falla taskboard.py check se marca inválido con la salida; sin Python o validador se muestra como no comprobado, nunca como válido.
- **Scope:** ["internal/app/taskboards.go", "internal/app/taskboards_test.go", "internal/app/proc_windows.go", "internal/app/proc_other.go", "app/main.go", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/Taskboards.tsx", "app/frontend/src/taskboards.test.tsx"]
- **Evidence:** {"candidate":"sha256:43994dd46e213417af96a1d704fd058b15f240b7b19fab4dde7f2182aaba86ed","runs":{"boards":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). ok: listado y validez de tableros.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:26:22Z"},"no-python":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). ok: sin Python el tablero queda sin comprobar con la causa.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:26:22Z"},"ui-boards":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). 89 pruebas OK; taskboards.test incluye la barra de progreso accesible y los chips de estado.","version":"node v24.20.0","observed_at":"2026-12-08T14:26:22Z"},"app-run":{"status":"passed","command":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11, proyecto de fixture gamma (git, docs/guia.md con frontmatter, Mermaid v\u00e1lido e inv\u00e1lido, HTML no confiable, imagen local; odd/tasks/bien.md v\u00e1lido y mal.md inv\u00e1lido) cargado con CHULI_APP_PROJECTS temporal, operada por computer-use","result":"Reverificaci\u00f3n tras entornos TASK-002 (aditivo en git.go y github.go: lsRemote, localCommits, reachable, DeploymentHeads y mergeCommit/baseRefName en AllPullRequests; todav\u00eda sin consumidores en la app). No repetido: el delta es aditivo en el backend y no cambia este flujo. Se conserva la observaci\u00f3n del 2026-12-07T16:17:13Z. Relanzada con PATH sin Python: ambos \u00ab! No comprobado: no se encontr\u00f3 Python (python, python3 o py)\u00bb. En este repositorio los tableros se ven v\u00e1lidos con el estilo nuevo.","version":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11","observed_at":"2026-12-07T16:17:13Z"}}}
- **Blocker:** none
- **Reopen reason:** TASK-006 cambió archivos compartidos (App.tsx, App.css, api.ts, main.tsx, services.go, main.go); se repite la verificación
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla
- **Reopen reason:** Reverificación tras #92, #93 y el Corte 2 (cambiaron archivos del Scope o de sus dependencias)
- **Reopen reason:** Reverificación tras v3.1 TASK-001: docs.go suma epic y listas de requirements al parser de frontmatter
- **Reopen reason:** Reverificación tras v3.1 TASK-002: taskboards.go y trace.go suman la trazabilidad de los tableros
- **Reopen reason:** Reverificación tras v3.1 TASK-004: taskboards.go suma CheckCurrent, Evidence mode y Verification; trace.go calcula el estado de evidencia
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)
- **Reopen reason:** Reverificar tras entornos TASK-002 (aditivo en git.go y github.go)

### TASK-006 — Ver PRs e issues abiertos y entender por qué faltan
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-007, REQ-008
- **Risk:** standard
- **Verification:** {"gh-fake":{"kind":"test","target":"internal/app/github_test.go"},"gh-missing":{"kind":"negative","target":"internal/app/github_test.go"},"gh-real":{"kind":"review","target":"Comparación con gh pr list y gh issue list en un repositorio real"},"ui-github":{"kind":"test","target":"app/frontend/src/github.test.tsx"}}
- **Acceptance:** Con gh autenticado la lista coincide con gh pr list y gh issue list; sin gh, sin sesión, sin red o con remoto no GitHub se muestra la causa y las demás vistas siguen respondiendo.
- **Scope:** ["internal/app/github.go", "internal/app/github_test.go", "app/main.go", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/GitHub.tsx", "app/frontend/src/github.test.tsx"]
- **Evidence:** {"candidate":"sha256:63f6efe80b91951c03556d91da9cb6d6ca4743cc8c09a599c20d672358bfd60d","runs":{"gh-fake":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras entornos TASK-004 (aditivo: github.go suma PRChecks y StageRules, de solo lectura con gh api; pipeline.go suma AddGates; todav\u00eda sin consumidores en la app). ok: listado con gh simulado.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T16:09:36Z"},"gh-missing":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras entornos TASK-004 (aditivo: github.go suma PRChecks y StageRules, de solo lectura con gh api; pipeline.go suma AddGates; todav\u00eda sin consumidores en la app). ok: sin gh, sin sesi\u00f3n y sin remoto explican la causa.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T16:09:36Z"},"gh-real":{"status":"passed","command":"GitHub{}.Open sobre este repositorio (prueba descartable) frente a gh pr list y gh issue list (gh 2.90.0)","result":"Reverificaci\u00f3n tras entornos TASK-004 (aditivo: github.go suma PRChecks y StageRules, de solo lectura con gh api; pipeline.go suma AddGates; todav\u00eda sin consumidores en la app). No repetido: el delta es aditivo en el backend y no cambia este flujo. Se conserva la observaci\u00f3n del 2026-12-07T23:13:37Z. Repetido con GitHub{}.Open sobre este repositorio (prueba descartable): coinciden con gh pr list y gh issue list, 1 PR abierto (#99) y 1 issue abierto (#95), sin problema informado.","version":"gh 2.90.0","observed_at":"2026-12-07T23:13:37Z"},"ui-github":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","result":"Reverificaci\u00f3n tras entornos TASK-004 (aditivo: github.go suma PRChecks y StageRules, de solo lectura con gh api; pipeline.go suma AddGates; todav\u00eda sin consumidores en la app). 89 pruebas OK; github.test sin cambios.","version":"node v24.20.0","observed_at":"2026-12-08T16:09:36Z"}}}
- **Blocker:** none
- **Reopen reason:** CI en ubuntu/macos: la prueba sin gh encontraba el gh real junto a git; se corrigió la prueba y se repite la verificación

> Decisiones de la persona responsable para TASK-007 (2026-12-03): la app instala y actualiza solo desde releases oficiales (como `chuli install/update` sin `--source`; el checkout local se usa solo dentro de las pruebas de equivalencia); permite elegir el preset del cliente (como `--preset`); ante un orquestador de Gentle reconocido ofrece «Revisar plan con adopción», que prepara de nuevo con `--adopt-gentle-routing` y pide su propia confirmación.
- **Reopen reason:** TASK-007 cambió código compartido (App.tsx, App.css, api.ts, main.tsx, main.go, services.go, go.mod); se revalida antes de cerrarla
- **Reopen reason:** Reverificación tras #92, #93 y el Corte 2 (cambiaron archivos del Scope o de sus dependencias)
- **Reopen reason:** Reverificación tras v3.1 TASK-003: github.go comparte ghSetup y runGhJSON y suma AllPullRequests; trace.go vincula PRs
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)
- **Reopen reason:** Reverificar tras entornos TASK-002 (aditivo en git.go y github.go)
- **Reopen reason:** Reverificación tras entornos TASK-004: github.go cambió en el Scope de TASK-006

### TASK-007 — Administrar el perfil de Chuli desde la app
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-009
- **Risk:** critical
- **Verification:** {"parity":{"kind":"test","target":"internal/app/profile_test.go"},"no-confirm":{"kind":"negative","target":"internal/app/profile_test.go"},"console":{"kind":"test","target":"internal/app/console_test.go"},"ui-profile":{"kind":"test","target":"app/frontend/src/profile.test.tsx"},"app-run":{"kind":"review","target":"Ejecución real sobre perfiles temporales: instalar, cancelar, diagnosticar y revertir"},"profile-review":{"kind":"review","target":"Revisión independiente de equivalencia con el CLI y confirmaciones"}}
- **Acceptance:** Sobre un perfil temporal, instalar y revertir desde la app deja los mismos archivos, manifiesto y hashes que el CLI; doctor devuelve el mismo informe; ninguna acción modificadora corre sin confirmación.
- **Scope:** ["internal/app/profile.go", "internal/app/profile_test.go", "internal/app/console.go", "internal/app/console_windows.go", "internal/app/console_other.go", "internal/app/console_test.go", "go.mod", "go.sum", "app/main.go", "app/services.go", "app/frontend/src/api.ts", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/main.tsx", "app/frontend/src/Profile.tsx", "app/frontend/src/profile.test.tsx"]
- **Evidence:** {"candidate":"sha256:7bb7d019e6691f67358abd554cfdb348a92b1a7889412ec7dab3de430e50c186","runs":{"parity":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok: argumentos equivalentes a chuli.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"no-confirm":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok: nada se aplica sin token confirmado.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"console":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"ui-profile":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). 89 pruebas OK; profile.test suma la prueba de Revertir como acci\u00f3n de riesgo con confirmaci\u00f3n.","version":"node v24.20.0","observed_at":"2026-12-08T02:17:51Z"},"app-run":{"status":"passed","command":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11 sobre los perfiles reales, solo acciones sin escritura, operada por computer-use","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). No repetido en la app real: el delta suma una secci\u00f3n al final de la pesta\u00f1a Trazabilidad y no toca esta vista (tsc, 89 pruebas de vitest y build del frontend OK). La \u00faltima recorrida en la app real es la de v3.1 TASK-005 (2026-12-08T00:21:33Z, build de esa rama): desde Trazabilidad, una historia abre su documento en Documentos y una tarea abre su tablero en Tableros, desplegado y con foco. Se conserva la observaci\u00f3n del 2026-12-07T16:17:13Z. Actualizar como acci\u00f3n principal y Revertir aparte en rojo; Revertir prepara un plan DRY-RUN (0 archivos) con borde rojo, aviso y Confirmar en rojo, y Cancelar lo descarta sin aplicar; Diagnosticar muestra el informe sin confirmaci\u00f3n. No se repiti\u00f3 instalar ni aplicar sobre perfiles temporales: Profile.tsx solo cambi\u00f3 clases y un texto, y el backend del perfil no cambi\u00f3 desde 1d2e010 (profile-review).","version":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11","observed_at":"2026-12-07T16:17:13Z"},"profile-review":{"status":"passed","command":"quality_reviewer independiente sobre git diff 1d2e010..200386d -- app internal, con go test ./internal/app/, go test del m\u00f3dulo app/ y vitest de markdown y profile","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). No repetida: el delta no toca el perfil ni Profile.tsx. Se conserva la del 2026-12-07T16:17:13Z. HOLDS: prepare \u2192 confirm \u2192 apply con token, cancelar y reiniciar descartan el token, Revertir conserva su confirmaci\u00f3n, el bot\u00f3n queda deshabilitado mientras aplica; c95356f solo cambia clases y un aviso.","version":"claude-opus-5-5","observed_at":"2026-12-07T16:17:13Z"}}}
- **Blocker:** none
- **Reopen reason:** CI windows-latest: la paridad del doctor fallaba porque TEMP del runner es una ruta 8.3 (RUNNER~1) y el informe trae la ruta larga; se corrigió la prueba y se repite la verificación
- **Reopen reason:** Reverificación tras #92, #93 y el Corte 2 (cambiaron archivos del Scope o de sus dependencias)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)

### TASK-008 — Garantizar que la app no escribe en los proyectos
- **State:** DONE
- **Depends on:** TASK-003, TASK-004, TASK-005, TASK-006
- **Owner:** test_engineer
- **Requirements:** REQ-010
- **Risk:** critical
- **Verification:** {"readonly":{"kind":"test","target":"internal/app/readonly_test.go"},"path-escape":{"kind":"negative","target":"internal/app/readonly_test.go"},"services":{"kind":"test","target":"app/services_test.go"},"app-run":{"kind":"review","target":"Ejecución real: recorrer todas las vistas sobre un fixture y comparar huella y git status"},"readonly-review":{"kind":"review","target":"Revisión independiente de la superficie del backend"}}
- **Acceptance:** Ejercitar todos los servicios de lectura sobre un fixture deja idénticos la huella SHA-256 del árbol y git status; rutas con .. o enlaces simbólicos que salen del proyecto se rechazan.
- **Scope:** ["internal/app/readonly_test.go", "app/services_test.go"]
- **Evidence:** {"candidate":"sha256:6a28cfd1d9d443b7b6af81c11eb8243f9f6e4bd9e8730280f8eec0ab9a724571","runs":{"readonly":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras entornos TASK-004 (aditivo: github.go suma PRChecks y StageRules, de solo lectura con gh api; pipeline.go suma AddGates; todav\u00eda sin consumidores en la app). ok: recorrer las vistas de lectura sobre un fixture, incluida ReadImage, no cambia la huella SHA-256 ni git status.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T16:09:36Z"},"path-escape":{"status":"passed","command":"go test -count=1 ./internal/app/","result":"Reverificaci\u00f3n tras entornos TASK-004 (aditivo: github.go suma PRChecks y StageRules, de solo lectura con gh api; pipeline.go suma AddGates; todav\u00eda sin consumidores en la app). ok: escapes de documentos e im\u00e1genes rechazados.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T16:09:36Z"},"services":{"status":"passed","command":"cd app && go vet . && go test -count=1 .","result":"Reverificaci\u00f3n tras entornos TASK-004 (aditivo: github.go suma PRChecks y StageRules, de solo lectura con gh api; pipeline.go suma AddGates; todav\u00eda sin consumidores en la app). cd app && go vet . && go test -count=1 .: ok; TestServicesExposeNoProjectWrites incluye TraceService.Graph y TraceService.PullRequests como solo lectura, y el conteo de servicios de main.go (6) coincide; RED previo: sin TraceService la prueba no compila.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T16:09:36Z"},"app-run":{"status":"passed","command":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11, proyecto de fixture gamma (git, docs/guia.md con frontmatter, Mermaid v\u00e1lido e inv\u00e1lido, HTML no confiable, imagen local; odd/tasks/bien.md v\u00e1lido y mal.md inv\u00e1lido) cargado con CHULI_APP_PROJECTS temporal, operada por computer-use","result":"Reverificaci\u00f3n tras entornos TASK-004 (aditivo: github.go suma PRChecks y StageRules, de solo lectura con gh api; pipeline.go suma AddGates; todav\u00eda sin consumidores en la app). No repetido: el delta es aditivo en el backend y no cambia este flujo. Se conserva la observaci\u00f3n del 2026-12-07T16:17:13Z. Huella SHA-256 de los archivos de gamma m\u00e1s git status --porcelain antes y despu\u00e9s de recorrer Documentos (Mermaid, HTML, imagen, \u00edndice), Tableros y GitHub: id\u00e9ntica (924b22bd\u2026), git status vac\u00edo.","version":"chuli-app.exe (go build de feat/app-visual-rest), WebView2, Windows 11","observed_at":"2026-12-07T16:17:13Z"},"readonly-review":{"status":"passed","command":"quality_reviewer independiente sobre git diff 7f604a1..74d70ef -- internal/app","result":"Reverificaci\u00f3n tras entornos TASK-004 (aditivo: github.go suma PRChecks y StageRules, de solo lectura con gh api; pipeline.go suma AddGates; todav\u00eda sin consumidores en la app). No repetida: las lecturas nuevas todav\u00eda no las llama ning\u00fan servicio; la revisi\u00f3n de solo lectura del Corte 2 llega en chuli-app-v3.1-entornos#TASK-008. Se conserva la observaci\u00f3n del 2026-12-07T21:21:50Z. En un clon con la trampa de core.fsmonitor, check --current del perfil sobre 30 tableros reales y gh pr list --state all real dejaron igual la huella (con .git) y el mtime de .git/index. Hallazgo medio corregido antes de cerrar: el test no ejercitaba el fingerprint; ahora suma un tablero con evidencia vigente y desactualizada y falla si el validador no corre. Hallazgo bajo, abierto: el gh simulado no llama a git, as\u00ed que la prueba no ejercita las variables GIT_CONFIG_* de runGhJSON (el gh real se comprob\u00f3 a mano). Se conserva la del 2026-12-07T21:21:50Z. ","version":"Opus 5.5 (quality_reviewer)","observed_at":"2026-12-07T21:21:50Z"}}}
- **Blocker:** none
- **Reopen reason:** Reverificación tras #92, #93 y el Corte 2 (cambiaron archivos del Scope o de sus dependencias)
- **Reopen reason:** Reverificación tras v3.1 TASK-001: docs.go suma epic y listas de requirements al parser de frontmatter
- **Reopen reason:** Reverificación tras v3.1 TASK-002: taskboards.go y trace.go suman la trazabilidad de los tableros
- **Reopen reason:** Reverificación tras v3.1 TASK-003: github.go comparte ghSetup y runGhJSON y suma AllPullRequests; trace.go vincula PRs
- **Reopen reason:** Reverificación tras v3.1 TASK-004: taskboards.go suma CheckCurrent, Evidence mode y Verification; trace.go calcula el estado de evidencia
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)
- **Reopen reason:** Reverificar tras v3.1 TASK-007 (sólo pruebas: readonly_test.go y trace_test.go)
- **Reopen reason:** Reverificar tras entornos TASK-002 (aditivo en git.go y github.go)
- **Reopen reason:** Reverificación tras entornos TASK-004: github.go cambió en el Scope de TASK-006

### TASK-009 — Compilar la app en CI sin tocar el paquete del perfil
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-011
- **Risk:** standard
- **Verification:** {"ci-build":{"kind":"test","target":"CI: compilación Windows, Linux y macOS con pruebas de backend y frontend"},"package-budget":{"kind":"test","target":"python scripts/verify_release.py"}}
- **Acceptance:** CI compila la app en los tres sistemas y ejecuta sus pruebas; verify_release.py pasa sin archivos de la app en el paquete del perfil.
- **Scope:** [".github/workflows/validate.yml", "scripts/verify_release.py", "tests/test_verify_release.py"]
- **Evidence:** {"candidate":"sha256:cf0b16f2d656979c2597502cacc8b43fdd03e2f2178762073bdfac250ea0b946","runs":{"ci-build":{"status":"passed","command":"GitHub Actions validate.yml sobre 8b1a5d6 (PR #94): runs 47864963597 (push) y 47865069047 (pull_request), job chuli-app en ubuntu-latest, windows-latest y macos-latest","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). No repetido aqu\u00ed: lo repite el CI de este PR con el mismo job chuli-app. Se conserva la observaci\u00f3n del 2026-12-07T16:24:34Z. Los 6 jobs chuli-app pasan (npm ci, vitest, tsc + build del frontend, gofmt, go vet, go test y go build del m\u00f3dulo app/). El resto del CI tambi\u00e9n pasa: chuli-go en 3 SO, instaladores, structure, security y release-candidate; review-size pasa en una corrida y se omite en la otra.","version":"GitHub-hosted runners, Wails v3.1.0","observed_at":"2026-12-07T16:24:34Z"},"package-budget":{"status":"passed","command":"python scripts/verify_release.py \"$(cat VERSION)\" dist (job release-candidate de las mismas corridas) + pytest tests/test_verify_release.py local","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). No repetido: el delta no toca el paquete del perfil ni scripts/verify_release.py. Se conserva la observaci\u00f3n del 2026-12-07T16:24:34Z. Local: 18 pruebas OK (5 subtests).","version":"runners de GitHub, Python 3.12 local","observed_at":"2026-12-07T16:24:34Z"}}}
- **Blocker:** none
- **Reopen reason:** Reverificación tras #92, #93 y el Corte 2 (cambiaron archivos del Scope o de sus dependencias)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)

