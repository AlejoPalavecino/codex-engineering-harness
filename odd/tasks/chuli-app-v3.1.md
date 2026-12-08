# Feature: Chuli App v3.1 · Corte 1 · Trazabilidad

- **Spec:** docs/specs/chuli-app-v3.1.md
- **Design:** docs/specs/chuli-app-v3.1.md#4-diseño-técnico
- **Approval:** approved
- **Evidence mode:** quality-v1
- **Trace mode:** requirements-v1

> Convención de documentos cerrada y v3.1 partida en dos cortes el 2026-12-07 ([visión §5 y §6.4](../../docs/specs/chuli-app-v3.md)).
> Especificación, requisitos y decisiones T1–T5 aprobados; implementación autorizada (2026-12-07).
> Mismo criterio de `Scope` que v3.0: las tareas no incluyen la spec compartida, pero sí el código compartido que sostienen.

## Especificacion

- **REQ-001:** docs/specs/chuli-app-v3.1.md#req-001--épicas-e-historias-desde-el-frontmatter
- **REQ-002:** docs/specs/chuli-app-v3.1.md#req-002--requisitos-y-tareas-de-los-tableros
- **REQ-003:** docs/specs/chuli-app-v3.1.md#req-003--prs-vinculados-por-su-cuerpo
- **REQ-004:** docs/specs/chuli-app-v3.1.md#req-004--estado-de-prueba-de-cada-tarea
- **REQ-005:** docs/specs/chuli-app-v3.1.md#req-005--pestaña-trazabilidad
- **REQ-006:** docs/specs/chuli-app-v3.1.md#req-006--documentos-sin-clasificar
- **REQ-007:** docs/specs/chuli-app-v3.1.md#req-007--sin-escrituras-en-el-proyecto
- **REQ-008:** docs/specs/chuli-app-v3.1.md#req-008--convención-documentada

## Seguimiento Git

- **Issue:** #95 (`status:approved`).
- **Rama:** `feat/app-v3.1-trace` desde `main`. El primer PR lleva las decisiones de §6.4, el corte de v3.1, esta especificación, este tablero y TASK-001.
- **Estrategia:** PRs encadenados por tarea, de unas 400 líneas de autoría.
- **TASK-005 en tres PRs:** (1) servicio `TraceService` y validación de tableros en paralelo; (2) pestaña con árbol navegable con teclado, navegación y estado vacío; (3) panel de huecos, filtro y actualización automática. La tarea pasa a DONE en el tercero. Su `Scope` suma `trace.go` (el grafo real tardaba 4,8 s contra los 2 s de la spec), `main.go` y `main.tsx` (registro del servicio y de su API) y `Taskboards.tsx` (abrir un tablero desde la pestaña).

## Tasks

### TASK-001 — Ver épicas e historias con sus problemas
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Risk:** standard
- **Verification:** {"index":{"kind":"test","target":"internal/app/trace_test.go"},"frontmatter":{"kind":"test","target":"internal/app/docs_test.go (listas en línea y en bloque, epic)"},"problems":{"kind":"negative","target":"internal/app/trace_test.go (campo faltante, id inválido o duplicado, épica o requisito inexistente, status desconocido)"}}
- **Acceptance:** Un fixture con épicas e historias válidas produce el índice esperado; cada documento inválido aparece con su ruta y el motivo exacto, y sus datos válidos siguen en el índice.
- **Scope:** ["internal/app/trace.go", "internal/app/trace_test.go", "internal/app/docs.go", "internal/app/docs_test.go"]
- **Evidence:** {"candidate":"sha256:567b05775a89dcd542f90e3ce674554d055f3daa0ebc17e480c42dbedbb1c3b5","runs":{"index":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). RED previo por la causa esperada (sin epic, sin listas, sin \u00edndice). ok: TestIndexDocsBuildsEpicsAndStories y TestIndexDocsSkipsRequirementExistenceWithoutBoards. Revisi\u00f3n independiente (quality_reviewer) de 7f604a1..74d70ef: VERIFIED sin bloqueantes; s\u00f3lo lectura v\u00eda ListDocs/ReadDoc.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"frontmatter":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok: TestReadDocParsesRequirementLists (en l\u00ednea, en bloque, vac\u00eda y con comentarios tras requirements: y tras valores citados; RED previo: el comentario se tomaba como requisito y se perd\u00eda la lista), TestReadDocWithoutCardFieldsHasNoMeta (sin campos de ficha meta sigue nil como en v3.0) y TestReadDocSplitsFrontmatter con epic. Fuzzing de 30 s del revisor sobre splitFrontmatter sin panics; costo lineal hasta 5 MB.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"problems":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok: TestIndexDocsReportsProblems: falta title y epic, id inv\u00e1lido en \u00e9pica e historia, id duplicado con ambas rutas, \u00e9pica inexistente, status desconocido, requisito con formato inv\u00e1lido e inexistente; los documentos con problemas conservan sus datos. Un documento ilegible se informa sin ruta absoluta.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"}}}
- **Blocker:** none
- **Reopen reason:** La revisión independiente encontró que un comentario tras requirements: perdía la lista en bloque
- **Reopen reason:** Reverificación tras v3.1 TASK-002: taskboards.go y trace.go suman la trazabilidad de los tableros
- **Reopen reason:** Reverificación tras v3.1 TASK-003: github.go comparte ghSetup y runGhJSON y suma AllPullRequests; trace.go vincula PRs
- **Reopen reason:** Reverificación tras v3.1 TASK-004: taskboards.go suma CheckCurrent, Evidence mode y Verification; trace.go calcula el estado de evidencia
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)

### TASK-002 — Sumar requisitos y tareas de los tableros
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Risk:** standard
- **Verification:** {"boards":{"kind":"test","target":"internal/app/taskboards_test.go (Trace mode, REQ y Requirements)"},"graph":{"kind":"test","target":"internal/app/trace_test.go (IDs calificados, tablero sin trazabilidad)"},"unknown-req":{"kind":"negative","target":"internal/app/trace_test.go (tarea con requisito no definido)"}}
- **Acceptance:** Los requisitos y tareas de un tablero con Trace mode aparecen como <tablero>#REQ-### y <tablero>#TASK-### vinculados; un tablero sin Trace mode aporta tareas sin requisitos y queda marcado; una tarea con un requisito no definido es un problema.
- **Scope:** ["internal/app/taskboards.go", "internal/app/taskboards_test.go", "internal/app/trace.go", "internal/app/trace_test.go"]
- **Evidence:** {"candidate":"sha256:39229c19bd2b23211ce1c9d58994c62dc091e32afe55db7f52e37e58f8a95011","runs":{"boards":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). RED previo por la causa esperada (ParseBoard sin Trace mode y BuildTrace vac\u00edo). ok: TestParseBoardReadsTraceability (Trace mode, REQ-### con texto o enlace y Requirements de cada tarea con CRLF; un tablero sin Trace mode no aporta requisitos) y TestParseBoardReadsTasksAndCounts.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"graph":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok: TestBuildTraceQualifiesBoardIDs: reservas#REQ-001/002 con su definici\u00f3n, tareas reservas#TASK-### y legado#TASK-001 con t\u00edtulo y estado, v\u00ednculos calificados a requisitos; el tablero sin Trace mode queda traced=false y sus Requirements se ignoran.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"unknown-req":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok: TestBuildTraceReportsUnknownRequirements: la tarea con REQ-009 no definido en su tablero es un problema y conserva el requisito v\u00e1lido; una historia que nombra reservas#REQ-404 o un requisito de un tablero sin trazabilidad recibe \u00abrequisito inexistente\u00bb.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"}}}
- **Blocker:** none
- **Reopen reason:** Reverificación tras v3.1 TASK-003: github.go comparte ghSetup y runGhJSON y suma AllPullRequests; trace.go vincula PRs
- **Reopen reason:** Reverificación tras v3.1 TASK-004: taskboards.go suma CheckCurrent, Evidence mode y Verification; trace.go calcula el estado de evidencia
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)

### TASK-003 — Vincular PRs por su sección de trazabilidad
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-003
- **Risk:** standard
- **Verification:** {"gh-fake":{"kind":"test","target":"internal/app/github_test.go (PRs en todos los estados con gh simulado)"},"parse":{"kind":"test","target":"internal/app/trace_test.go (sección válida, sin sección)"},"bad-ids":{"kind":"negative","target":"internal/app/trace_test.go (IDs inexistentes; sin gh, sin sesión, sin remoto)"},"gh-real":{"kind":"review","target":"Comparación con gh pr list --state all en este repositorio"}}
- **Acceptance:** Un PR con «## Trazabilidad» queda vinculado a cada ID existente con número, título, estado y fecha de merge; un ID inexistente es problema del PR; un PR sin sección queda fuera sin problema; sin gh la pestaña sigue sin PRs y explica la causa; la plantilla de PR del repo tiene la sección.
- **Scope:** ["internal/app/github.go", "internal/app/github_test.go", "internal/app/trace.go", "internal/app/trace_test.go", ".github/PULL_REQUEST_TEMPLATE.md"]
- **Evidence:** {"candidate":"sha256:9843af23b025bc36ad54fcf587a05ae98a3a0463dd6aaf3cbe3856758ecee451","runs":{"gh-fake":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). RED previo por la causa esperada (AllPullRequests vac\u00edo). ok: TestGitHubListsAllPullRequestsForTrace: gh simulado recibe exactamente pr list --state all --limit 200 --json number,title,state,url,body,mergedAt; devuelve PRs MERGED y OPEN con cuerpo y mergedAt nulo vac\u00edo.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"parse":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). RED previo (parser vac\u00edo). ok: TestParseTraceSection (secci\u00f3n v\u00e1lida entre otras, vi\u00f1etas y negritas, CRLF, comentario HTML de plantilla ignorado, sin secci\u00f3n), TestLinkPullRequests (PR sin secci\u00f3n queda fuera sin problema; IDs repetidos se cuentan una vez) y TestPullRequestTemplateHasTraceSection (falla si la plantilla no tiene la secci\u00f3n: mutaci\u00f3n comprobada).","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"bad-ids":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok: TestLinkPullRequests e TestTracePullRequestsLinksAgainstTheProject: reservas#TASK-099 y reservas#REQ-404 son \u00abID inexistente\u00bb del PR, TASK-002 sin calificar es \u00abID con formato inv\u00e1lido\u00bb; sin gh, sin sesi\u00f3n, sin red y sin remoto el resultado trae la causa con su soluci\u00f3n, sin PRs y sin error.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"gh-real":{"status":"passed","command":"TracePullRequests sobre este repositorio (prueba descartable) frente a gh pr list --state all --limit 200 --json number,state,body","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). No repetido: el delta no toca github.go ni GitHub.tsx. Se conserva la observaci\u00f3n del 2026-12-08T00:21:33Z. Repetido con TracePullRequests sobre este repositorio (prueba descartable): 80 PRs le\u00eddos de 200, igual que gh pr list --state all; #96 a #99, #102 y #103 tienen ## Trazabilidad y cada uno queda vinculado a su TASK y sus REQ de chuli-app-v3.1, sin problemas. En la app real, TASK-005 muestra #103 (OPEN) y #102 (MERGED) y TASK-001 muestra #96 (MERGED).","version":"gh 2.90.0","observed_at":"2026-12-08T00:21:33Z"}}}
- **Blocker:** none
- **Reopen reason:** Reverificación tras v3.1 TASK-004: taskboards.go suma CheckCurrent, Evidence mode y Verification; trace.go calcula el estado de evidencia
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)

### TASK-004 — Mostrar el estado de evidencia de cada tarea
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-004
- **Risk:** standard
- **Verification:** {"evidence":{"kind":"test","target":"internal/app/trace_test.go (sin evidencia, vigente, desactualizada, casos quality-v1)"},"no-validator":{"kind":"negative","target":"internal/app/trace_test.go (sin Python o sin taskboard.py nunca da vigente)"}}
- **Acceptance:** Cada tarea muestra sin evidencia, vigente, desactualizada o sin comprobar con la causa; en quality-v1 se listan los casos con su estado registrado; sin validador nunca aparece vigente.
- **Scope:** ["internal/app/taskboards.go", "internal/app/taskboards_test.go", "internal/app/trace.go", "internal/app/trace_test.go"]
- **Evidence:** {"candidate":"sha256:f55e9beab2f0be75fcb0ea7b85c03b57ee063297197c1ce2408512b63f309139","runs":{"evidence":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). RED previo por la causa esperada (estado vac\u00edo). ok: TestBuildTraceEvidenceWithTheValidator con scripts/taskboard.py real sobre un fixture quality-v1 con huellas reales: una tarea vigente, otra desactualizada al cambiar su Scope y otra sin evidencia; casos quality-v1 con su estado (passed y not-run). TestTaskEvidenceStates cubre failed, incomplete y not-run, tarea reabierta y tablero sin huellas. TestReadBoardCheck separa errores de huella de errores estructurales. Cotejo real: BuildTrace sobre este repositorio con el validador del perfil coincide con taskboard.py check --current en chuli-app-v3.0, chuli-app-v3.1, chuli-app-visual, audit-findings-cleanup y git-github-workflow.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"},"no-validator":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok: TestBuildTraceEvidenceWithoutValidatorIsNeverCurrent: sin Python (LocateValidator con lookPath vac\u00edo) y sin validador (nil) ninguna tarea queda vigente; las que tienen evidencia quedan sin comprobar con la causa. Un error estructural del tablero deja todas sin comprobar con la primera l\u00ednea del validador.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z"}}}
- **Blocker:** none
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 3)
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)

### TASK-005 — Recorrer la trazabilidad en su pestaña
- **State:** DONE
- **Depends on:** TASK-003, TASK-004
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Risk:** standard
- **Verification:** {"ui-tree":{"kind":"test","target":"app/frontend/src/trace.test.tsx (árbol, teclado, filtro sin acentos, navegación, huecos, estado vacío)"},"services":{"kind":"test","target":"app/services_test.go (TraceService en el inventario)"},"app-run":{"kind":"review","target":"Ejecución real sobre un fixture y sobre este repositorio con checklist por criterio"}}
- **Acceptance:** La pestaña muestra épica → historia → requisito → tarea con PRs y evidencia; el panel de huecos cuenta y lleva a cada caso; épica o historia abre Documentos, tarea abre Tableros, PR abre el navegador; el árbol se recorre con flechas; un proyecto sin datos muestra el estado vacío con la convención.
- **Scope:** ["internal/app/trace.go", "app/main.go", "app/services.go", "app/services_test.go", "app/frontend/src/api.ts", "app/frontend/src/main.tsx", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/Taskboards.tsx", "app/frontend/src/Trace.tsx", "app/frontend/src/trace.test.tsx"]
- **Evidence:** {"candidate":"sha256:d6deb3d7ba5fcaaef3a42a5339e068371488160dfff485649c821aed1d6cbe00","runs":{"ui-tree":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","version":"node v24.20.0","observed_at":"2026-12-08T02:17:51Z","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). tsc, 89 pruebas de vitest (18 en trace.test.tsx) y build OK. Cubren \u00e1rbol, niveles, teclado con roving tabindex, agrupaci\u00f3n por tablero, navegaci\u00f3n a Documentos, Tableros y navegador (tambi\u00e9n integrada en App), falta de gh, estado vac\u00edo, documentos con id repetido o sin id, huecos con conteo y salto a su fila, PRs no le\u00eddos como \u00abno se puede comprobar\u00bb, filtro sin acentos con Escape, actualizaci\u00f3n autom\u00e1tica sin apilar lecturas y \u00abActualizar PRs\u00bb. RED previo por la causa esperada en ids malformados y en el filtro (una fila que coincid\u00eda escond\u00eda coincidencias debajo y no se pod\u00eda desplegar). Trace.tsx de PR 2 se escribi\u00f3 antes que sus pruebas: en lugar de RED, cinco mutaciones hacen fallar al menos una prueba cada una."},"services":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). ok: el inventario de services_test.go incluye TraceService.Graph y TraceService.PullRequests (RED previo: sin TraceService no compilaba). BuildTrace valida 8 tableros a la vez: con 50 tableros y 500 documentos tarda 1,55\u20131,6 s en caliente y 2,3 s en fr\u00edo (la spec pide < 2 s)."},"app-run":{"status":"passed","command":"chuli-app.exe (go build -tags production de esta rama) con CHULI_APP_PROJECTS temporal, WebView2, Windows 11","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T00:21:33Z","result":"Reverificaci\u00f3n tras v3.1 TASK-006 (lista \u00abSin clasificar\u00bb con propuesta de frontmatter y Copiar en Trace.tsx; tipo UnclassifiedDoc en api.ts; reglas .trace-unclassified y .proposal en App.css; propuestas en IndexDocs de trace.go). No repetido en la app real: el delta suma la secci\u00f3n \u00abSin clasificar\u00bb debajo del \u00e1rbol; el \u00e1rbol, los huecos, el filtro y la actualizaci\u00f3n autom\u00e1tica no cambian (trace.test.tsx, 18 pruebas OK). Se conserva la observaci\u00f3n del 2026-12-08T00:21:33Z. Fixture (\u00e9pica, dos historias, tablero trazado y tablero legado, sin remoto): \u00e1rbol EP-001 \u2192 US-001 \u2192 REQ \u2192 tareas con evidencia vigente, desactualizada y sin evidencia; requisitos sin historia y tareas sin requisito agrupados por tablero, con \u00abtablero sin trazabilidad\u00bb; huecos (3) con historia sin requisitos, DONE desactualizada, problema de status y DONE sin PR \u00abno se puede comprobar\u00bb por falta de remoto. Teclado: Tab entra al \u00e1rbol, flechas despliegan y bajan, el foco sigue con scroll; Enter en una tarea abre su tablero en Tableros desplegado y con foco; clic en una historia abre su documento. El recorrido encontr\u00f3 dos fallas del filtro y una de foco, corregidas con prueba antes de cerrar: con \u00abcancel\u00e1r\u00bb US-001 quedaba plegada y escond\u00eda TASK-002; ahora se ve el camino completo. Un hueco clicado ahora marca su fila. Agregar status a US-002 actualiz\u00f3 solo la pesta\u00f1a (huecos 3 \u2192 2, chip draft) sin mover el foco; restaurado, la huella del fixture coincide con la previa. Este repositorio: 80 PRs le\u00eddos (tope 200), 6 con secci\u00f3n; TASK-001 \u2192 #96 MERGED, TASK-005 \u2192 #103 OPEN y #102 MERGED. No se abri\u00f3 un PR en el navegador con la app real (lo cubre trace.test.tsx)."}}}
- **Blocker:** none
- **Reopen reason:** Reverificar tras v3.1 TASK-006 (cambios en trace.go, Trace.tsx, api.ts y App.css)

### TASK-006 — Proponer frontmatter para documentos sin clasificar
- **State:** DONE
- **Depends on:** TASK-005
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"proposal":{"kind":"test","target":"internal/app/trace_test.go (exclusiones, tipo por carpeta, siguiente id libre, título)"},"ui-copy":{"kind":"test","target":"app/frontend/src/trace.test.tsx (Copiar entrega el bloque exacto y lo anuncia)"},"type-doc":{"kind":"negative","target":"internal/app/trace_test.go (type: doc no aparece sin clasificar ni en el grafo)"}}
- **Acceptance:** Los markdown sin type (fuera de las exclusiones) aparecen con una propuesta de type, id, title y status: draft; Copiar entrega el bloque exacto; un documento con type: doc deja de figurar sin clasificar y no entra en el grafo.
- **Scope:** ["internal/app/trace.go", "internal/app/trace_test.go", "app/frontend/src/Trace.tsx", "app/frontend/src/trace.test.tsx", "app/frontend/src/api.ts", "app/frontend/src/App.css"]
- **Evidence:** {"candidate":"sha256:3c144e0f53bc8d6c999f36e15b61b4f36be5ca55abc2846cba4ee6b186d3928b","runs":{"proposal":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z","result":"ok: TestIndexDocsProposesFrontmatterForUnclassified cubre exclusiones (odd/tasks/, README, CHANGELOG, AGENTS, CLAUDE, LICENSE*, CONTRIBUTING, tambi\u00e9n en subcarpetas), tipo por la carpeta epics/ o stories/ m\u00e1s cercana (doc en otra), siguiente id libre por tipo contando ids ya usados (EP-002 y EP-003 tras EP-001; DOC-005 tras DOC-004), t\u00edtulo del primer \u00ab# \u00bb fuera de bloques de c\u00f3digo o del nombre del archivo, status draft, y que cada bloque se lee de vuelta como su propuesta. TestYAMLTitleRoundTrips: t\u00edtulos con dos puntos, numeral, guion, comillas o barra se citan y se leen igual; con ambas comillas al principio se rechaza y la propuesta usa el nombre del archivo. RED previo: DocIndex no ten\u00eda Unclassified (no compilaba)."},"ui-copy":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","version":"node v24.20.0","observed_at":"2026-12-08T02:17:51Z","result":"tsc, 89 pruebas de vitest (18 en trace.test.tsx) y build OK. \u00abSin clasificar\u00bb lista cada documento con su bloque; Copiar entrega el bloque exacto a navigator.clipboard.writeText y anuncia \u00abCopiado\u00bb en role=status, o \u00abNo se pudo copiar\u00bb si falla; la ruta abre el documento; sin documentos no hay secci\u00f3n; se muestra tambi\u00e9n en un proyecto sin trazabilidad; normalizeGraph convierte la lista nula de Go en []. RED previo: 4 pruebas fallaban porque no exist\u00eda la secci\u00f3n ni la normalizaci\u00f3n. No se recorri\u00f3 en la app real: Copiar usa el mismo navigator.clipboard que el bot\u00f3n de c\u00f3digo de Documentos."},"type-doc":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T02:17:51Z","result":"ok: en TestIndexDocsProposesFrontmatterForUnclassified, docs/guia.md con type: doc no figura sin clasificar, no entra en \u00e9picas ni historias y su id DOC-004 corre la numeraci\u00f3n de las propuestas doc."}}}
- **Blocker:** none

### TASK-007 — Garantizar que la trazabilidad no escribe en el proyecto
- **State:** PLANNED
- **Depends on:** TASK-005, TASK-006
- **Owner:** chuli_worker
- **Requirements:** REQ-007
- **Risk:** critical
- **Verification:** {"readonly":{"kind":"test","target":"internal/app/readonly_test.go (Graph y PullRequests sobre un fixture sin cambiar huella ni git status)"},"inventory":{"kind":"negative","target":"app/services_test.go (un método nuevo sin revisar falla)"},"readonly-review":{"kind":"review","target":"Revisión independiente de la superficie nueva del backend"}}
- **Acceptance:** Recorrer la pestaña Trazabilidad sobre un fixture deja iguales la huella SHA-256 y git status --porcelain; el inventario incluye TraceService y falla ante un método no revisado; la revisión independiente no encuentra escrituras.
- **Scope:** ["internal/app/readonly_test.go", "app/services_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-008 — Documentar la convención y pedirla en el protocolo Git
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-008
- **Risk:** standard
- **Verification:** {"doc-examples":{"kind":"test","target":"internal/app/trace_test.go (los ejemplos de docs/TRACEABILITY.md no generan problemas)"},"protocol":{"kind":"test","target":"tests/validate_repository.py (GIT-GITHUB pide la sección ## Trazabilidad)"}}
- **Acceptance:** docs/TRACEABILITY.md describe tipos, campos, IDs calificados, la sección del PR y type: doc con ejemplos que la app valida sin problemas; GIT-GITHUB pide la sección en PRs con tablero y la validación del repositorio lo comprueba.
- **Scope:** ["docs/TRACEABILITY.md", "docs/protocols/GIT-GITHUB.md", "tests/validate_repository.py", "internal/app/trace_test.go"]
- **Evidence:** none
- **Blocker:** none
