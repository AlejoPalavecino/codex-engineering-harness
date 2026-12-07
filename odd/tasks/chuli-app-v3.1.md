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

- **Issue:** #95 (falta `status:approved`).
- **Rama:** `feat/app-v3.1-trace` desde `main`. El primer PR lleva las decisiones de §6.4, el corte de v3.1, esta especificación, este tablero y TASK-001.
- **Estrategia:** PRs encadenados por tarea, de unas 400 líneas de autoría.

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
- **Evidence:** {"candidate":"sha256:c2c5ec6ec6865e9f8961d223da68637ed3aeec0398f6352d1cdc964db5d4a9fa","runs":{"index":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"RED previo por la causa esperada: sin epic, sin listas y sin \u00edndice (stub vac\u00edo). ok: TestIndexDocsBuildsEpicsAndStories (\u00e9pica y dos historias en carpetas distintas; doc y sin frontmatter quedan fuera) y TestIndexDocsSkipsRequirementExistenceWithoutBoards.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-07T21:13:13Z"},"frontmatter":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"ok: TestReadDocParsesRequirementLists (lista en l\u00ednea con comillas y comentario, en bloque con l\u00ednea vac\u00eda y guion sin sangr\u00eda, lista vac\u00eda; el campo siguiente se conserva) y TestReadDocSplitsFrontmatter con epic.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-07T21:13:13Z"},"problems":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","result":"ok: TestIndexDocsReportsProblems: falta title y epic, id inv\u00e1lido en \u00e9pica e historia, id duplicado con ambas rutas, \u00e9pica inexistente, status desconocido, requisito con formato inv\u00e1lido e inexistente; los documentos con problemas conservan sus datos en el \u00edndice.","version":"go1.27.1 windows/amd64","observed_at":"2026-12-07T21:13:13Z"}}}
- **Blocker:** none

### TASK-002 — Sumar requisitos y tareas de los tableros
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Risk:** standard
- **Verification:** {"boards":{"kind":"test","target":"internal/app/taskboards_test.go (Trace mode, REQ y Requirements)"},"graph":{"kind":"test","target":"internal/app/trace_test.go (IDs calificados, tablero sin trazabilidad)"},"unknown-req":{"kind":"negative","target":"internal/app/trace_test.go (tarea con requisito no definido)"}}
- **Acceptance:** Los requisitos y tareas de un tablero con Trace mode aparecen como <tablero>#REQ-### y <tablero>#TASK-### vinculados; un tablero sin Trace mode aporta tareas sin requisitos y queda marcado; una tarea con un requisito no definido es un problema.
- **Scope:** ["internal/app/taskboards.go", "internal/app/taskboards_test.go", "internal/app/trace.go", "internal/app/trace_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-003 — Vincular PRs por su sección de trazabilidad
- **State:** PLANNED
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-003
- **Risk:** standard
- **Verification:** {"gh-fake":{"kind":"test","target":"internal/app/github_test.go (PRs en todos los estados con gh simulado)"},"parse":{"kind":"test","target":"internal/app/trace_test.go (sección válida, sin sección)"},"bad-ids":{"kind":"negative","target":"internal/app/trace_test.go (IDs inexistentes; sin gh, sin sesión, sin remoto)"},"gh-real":{"kind":"review","target":"Comparación con gh pr list --state all en este repositorio"}}
- **Acceptance:** Un PR con «## Trazabilidad» queda vinculado a cada ID existente con número, título, estado y fecha de merge; un ID inexistente es problema del PR; un PR sin sección queda fuera sin problema; sin gh la pestaña sigue sin PRs y explica la causa; la plantilla de PR del repo tiene la sección.
- **Scope:** ["internal/app/github.go", "internal/app/github_test.go", "internal/app/trace.go", "internal/app/trace_test.go", ".github/pull_request_template.md"]
- **Evidence:** none
- **Blocker:** none

### TASK-004 — Mostrar el estado de evidencia de cada tarea
- **State:** PLANNED
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-004
- **Risk:** standard
- **Verification:** {"evidence":{"kind":"test","target":"internal/app/trace_test.go (sin evidencia, vigente, desactualizada, casos quality-v1)"},"no-validator":{"kind":"negative","target":"internal/app/trace_test.go (sin Python o sin taskboard.py nunca da vigente)"}}
- **Acceptance:** Cada tarea muestra sin evidencia, vigente, desactualizada o sin comprobar con la causa; en quality-v1 se listan los casos con su estado registrado; sin validador nunca aparece vigente.
- **Scope:** ["internal/app/taskboards.go", "internal/app/taskboards_test.go", "internal/app/trace.go", "internal/app/trace_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-005 — Recorrer la trazabilidad en su pestaña
- **State:** PLANNED
- **Depends on:** TASK-003, TASK-004
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Risk:** standard
- **Verification:** {"ui-tree":{"kind":"test","target":"app/frontend/src/trace.test.tsx (árbol, teclado, filtro sin acentos, navegación, huecos, estado vacío)"},"services":{"kind":"test","target":"app/services_test.go (TraceService en el inventario)"},"app-run":{"kind":"review","target":"Ejecución real sobre un fixture y sobre este repositorio con checklist por criterio"}}
- **Acceptance:** La pestaña muestra épica → historia → requisito → tarea con PRs y evidencia; el panel de huecos cuenta y lleva a cada caso; épica o historia abre Documentos, tarea abre Tableros, PR abre el navegador; el árbol se recorre con flechas; un proyecto sin datos muestra el estado vacío con la convención.
- **Scope:** ["app/services.go", "app/services_test.go", "app/frontend/src/api.ts", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/Trace.tsx", "app/frontend/src/trace.test.tsx"]
- **Evidence:** none
- **Blocker:** none

### TASK-006 — Proponer frontmatter para documentos sin clasificar
- **State:** PLANNED
- **Depends on:** TASK-005
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"proposal":{"kind":"test","target":"internal/app/trace_test.go (exclusiones, tipo por carpeta, siguiente id libre, título)"},"ui-copy":{"kind":"test","target":"app/frontend/src/trace.test.tsx (Copiar entrega el bloque exacto y lo anuncia)"},"type-doc":{"kind":"negative","target":"internal/app/trace_test.go (type: doc no aparece sin clasificar ni en el grafo)"}}
- **Acceptance:** Los markdown sin type (fuera de las exclusiones) aparecen con una propuesta de type, id, title y status: draft; Copiar entrega el bloque exacto; un documento con type: doc deja de figurar sin clasificar y no entra en el grafo.
- **Scope:** ["internal/app/trace.go", "internal/app/trace_test.go", "app/frontend/src/Trace.tsx", "app/frontend/src/trace.test.tsx"]
- **Evidence:** none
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
