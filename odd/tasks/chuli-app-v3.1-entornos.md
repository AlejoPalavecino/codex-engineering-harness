# Feature: Chuli App v3.1 · Corte 2 · Entornos

- **Spec:** docs/specs/chuli-app-v3.1-entornos.md
- **Design:** docs/specs/chuli-app-v3.1-entornos.md#4-diseño-técnico
- **Approval:** approved
- **Evidence mode:** quality-v1
- **Trace mode:** requirements-v1

> Relevamiento del 2026-12-08: la persona responsable eligió las opciones recomendadas para la definición de entornos, la señal por etapa, la escritura, la unidad, las puertas, el hotfix, los niveles y el caso real.
> Especificación, requisitos y decisiones E1–E6 aprobados; implementación autorizada (2026-12-08). El umbral de rendimiento se confirma con la medición de TASK-002.
> Mismo criterio de `Scope` que v3.0 y el Corte 1: las tareas no incluyen la spec compartida, pero sí el código compartido que sostienen.

## Especificacion

- **REQ-001:** docs/specs/chuli-app-v3.1-entornos.md#req-001--archivo-de-entornos
- **REQ-002:** docs/specs/chuli-app-v3.1-entornos.md#req-002--en-qué-etapa-está-cada-pr
- **REQ-003:** docs/specs/chuli-app-v3.1-entornos.md#req-003--qué-falta-para-avanzar
- **REQ-004:** docs/specs/chuli-app-v3.1-entornos.md#req-004--hotfix-y-back-merge
- **REQ-005:** docs/specs/chuli-app-v3.1-entornos.md#req-005--diferencias-entre-el-archivo-y-github
- **REQ-006:** docs/specs/chuli-app-v3.1-entornos.md#req-006--niveles-guiados
- **REQ-007:** docs/specs/chuli-app-v3.1-entornos.md#req-007--pestaña-entornos-y-eslabón-en-trazabilidad
- **REQ-008:** docs/specs/chuli-app-v3.1-entornos.md#req-008--sin-escrituras-en-el-proyecto
- **REQ-009:** docs/specs/chuli-app-v3.1-entornos.md#req-009--convención-documentada

## Seguimiento Git

- **Issue:** #108 (`status:approved`).
- **Estrategia:** PRs encadenados por tarea, de unas 400 líneas de autoría. El primero lleva esta especificación, el ajuste de la visión, este tablero y TASK-001.
- **Repo de prueba:** crearlo requiere autorización específica antes de TASK-010.

## Tasks

### TASK-001 — Leer y validar el archivo de entornos
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Risk:** standard
- **Verification:** {"parse":{"kind":"test","target":"internal/app/environments_test.go (ejemplo de la spec, las tres señales, deployment con branch)"},"problems":{"kind":"negative","target":"internal/app/environments_test.go (JSON ilegible, version desconocida, sin señal, dos señales, nombre repetido o inválido, campo desconocido, menos de dos etapas)"}}
- **Acceptance:** El ejemplo de la spec produce tres etapas en orden con su señal; cada archivo inválido produce el problema con su motivo exacto y conserva las etapas válidas; sin archivo, el resultado lo indica sin error.
- **Scope:** ["internal/app/environments.go", "internal/app/environments_test.go"]
- **Evidence:** {"candidate":"sha256:015350e3f07d87dcddf56b10e50cea6b51d3e96a53b9037c38b0ce95ab1e8a16","runs":{"parse":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:11:54Z","result":"RED previo por la causa esperada (ReadEnvironments no exist\u00eda). ok: TestReadEnvironmentsParsesTheSpecExample (el ejemplo de la spec da dev, preprod y prod en orden; prod es deployment con su rama main), TestReadEnvironmentsAcceptsTagStages (tag v* y archivo con CRLF) y TestReadEnvironmentsWithoutFile (sin archivo: Found=false, sin error ni problemas)."},"problems":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:11:54Z","result":"ok: TestReadEnvironmentsReportsProblems con 15 casos, cada uno con su motivo exacto y conservando las etapas v\u00e1lidas: JSON ilegible, no es objeto, version desconocida o faltante, campo desconocido arriba y en etapa, sin stages, stages no es lista, sin se\u00f1al, dos se\u00f1ales, nombre repetido, inv\u00e1lido o faltante, valor que no es texto, valores con forma de opci\u00f3n o con .., y menos de dos etapas. TestReadEnvironmentsRefusesLinks: un .chuli que es enlace da un problema sin ruta absoluta. TestReadEnvironmentsRefusesHugeFiles: m\u00e1s de 256 KB se rechaza. Mutaciones revertidas: quitar el chequeo de .. o aceptar ramas que empiezan con - hace fallar la prueba."}}}
- **Blocker:** none

### TASK-002 — Ubicar cada PR mergeado en su etapa
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Risk:** standard
- **Verification:** {"position":{"kind":"test","target":"internal/app/pipeline_test.go (repo temporal con ramas por etapa, tag por patrón y deployment simulado; merge, squash y rebase)"},"named":{"kind":"test","target":"internal/app/pipeline_test.go (cherry-pick reconocido por Promoción: #N y Back-merge: #N; historia en la etapa de su PR más atrasado)"},"missing":{"kind":"negative","target":"internal/app/pipeline_test.go (commit de etapa ausente en el clon: sin comprobar con la solución git fetch, nunca presente ni ausente)"},"perf":{"kind":"static","target":"medición de 200 PRs y 3 etapas sobre un repo generado, registrada contra el umbral de la spec"}}
- **Acceptance:** Cada PR mergeado del fixture queda en su etapa actual según ancestros o una línea Promoción/Back-merge; una etapa cuyo commit no está en el clon queda sin comprobar con su causa; la medición de rendimiento queda registrada contra el umbral.
- **Scope:** ["internal/app/pipeline.go", "internal/app/pipeline_test.go", "internal/app/git.go", "internal/app/github.go", "internal/app/github_test.go"]
- **Evidence:** {"candidate": "sha256:5d522100398b8dde0f76697e236bd983e841979c732c81fed934afa250c686ea", "runs": {"position": {"status": "passed", "command": "go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)", "version": "go1.27.1 windows/amd64", "observed_at": "2026-12-08T14:50:11Z", "result": "Reverificaci\u00f3n tras entornos TASK-003 (trace.go: parseTraceSection pasa a usar traceSectionLines, compartida con el nuevo parseTraceDirectives, sin cambio de comportamiento; pipeline.go suma hotfixes y back-merges). RED previo por la causa esperada (BuildPipeline, PipelinePR y DeploymentHeads no exist\u00edan). ok: TestBuildPipelinePlacesPRsByAncestry (ramas develop, release y main: #1 en prod, #2 en preprod, #3 en dev; el PR abierto queda afuera; el merge commit cubre merge, squash y rebase), TestBuildPipelineResolvesTagAndDeploymentStages (tag v* m\u00e1s reciente por fecha de commit, con tag anotado; deployment por la funci\u00f3n inyectada) y TestGitHubDeploymentHeads (gh simulado: el deployment m\u00e1s nuevo cuyo \u00faltimo estado es success; nombre de Environment escapado; sin \u00e9xito o sin sesi\u00f3n es una causa). TestGitHubListsAllPullRequestsForTrace lee mergeCommit y baseRefName."}, "named": {"status": "passed", "command": "go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)", "version": "go1.27.1 windows/amd64", "observed_at": "2026-12-08T14:50:11Z", "result": "Reverificaci\u00f3n tras entornos TASK-003 (trace.go: parseTraceSection pasa a usar traceSectionLines, compartida con el nuevo parseTraceDirectives, sin cambio de comportamiento; pipeline.go suma hotfixes y back-merges). ok: TestBuildPipelineRecognisesNamedPromotions: #4 llega a preprod por la l\u00ednea Promoci\u00f3n: #4 de #5 (cherry-pick); las l\u00edneas fuera de la secci\u00f3n o dentro de un comentario no cuentan; StageOfAll da la etapa a la que llegaron todos los PRs de una historia. Mutaci\u00f3n revertida: sin la regla de l\u00edneas nombradas #4 queda en dev y la prueba falla."}, "missing": {"status": "passed", "command": "go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)", "version": "go1.27.1 windows/amd64", "observed_at": "2026-12-08T14:50:11Z", "result": "Reverificaci\u00f3n tras entornos TASK-003 (trace.go: parseTraceSection pasa a usar traceSectionLines, compartida con el nuevo parseTraceDirectives, sin cambio de comportamiento; pipeline.go suma hotfixes y back-merges). ok: TestBuildPipelineNeverGuessesUncheckedStages: un commit de etapa que no est\u00e1 en el clon, una rama inexistente, un deployment sin \u00e9xito, un remoto ilegible y un clon superficial dejan la etapa sin comprobar con causa y soluci\u00f3n (git fetch o --unshallow), y cada PR queda unchecked ah\u00ed. Mutaciones revertidas: tratar la etapa sin comprobar como ausente o no detectar el clon superficial hace fallar la prueba."}, "perf": {"status": "passed", "command": "CHULI_PERF=1 go test -count=1 -v -run BuildPipelinePerformance ./internal/app/", "version": "go1.27.1 windows/amd64", "observed_at": "2026-12-08T14:26:55Z", "result": "Reverificaci\u00f3n tras entornos TASK-003 (trace.go: parseTraceSection pasa a usar traceSectionLines, compartida con el nuevo parseTraceDirectives, sin cambio de comportamiento; pipeline.go suma hotfixes y back-merges). No repetida: el delta no cambia c\u00f3mo se calculan las etapas. Se conserva la medici\u00f3n del 2026-12-08T14:26:55Z. 200 PRs, 3 etapas y 5000 commits generados con git fast-import: BuildPipeline 440-469 ms, de los que ls-remote son 90-96 ms; sin ls-remote 344-380 ms en tres corridas, contra el umbral de 2 s de la spec. El umbral queda confirmado. La prueba registra el tiempo siempre y solo lo exige con CHULI_PERF=1."}}}
- **Blocker:** none
- **Reopen reason:** Reverificar tras el arreglo de CI en pipeline_test.go (identidad del tag anotado)
- **Reopen reason:** Reverificación tras entornos TASK-003: trace.go cambió en el Scope

### TASK-003 — Marcar hotfixes y detectar back-merges pendientes
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-004
- **Risk:** standard
- **Verification:** {"hotfix":{"kind":"test","target":"internal/app/pipeline_test.go (hotfix en prod sin estar en preprod ni dev: un hueco por etapa; resuelto por ancestros y por Back-merge: #N)"},"parse":{"kind":"test","target":"internal/app/trace_test.go (líneas Hotfix, Back-merge y Promoción en la sección)"},"bad-lines":{"kind":"negative","target":"internal/app/pipeline_test.go (hotfix sin motivo, etapa inexistente, Back-merge a un PR inexistente)"}}
- **Acceptance:** Un hotfix muestra su motivo y un hueco por cada etapa anterior que le falta, con la tarea de back-merge propuesta; el hueco desaparece al llegar el cambio por ancestros o por Back-merge: #N; cada línea inválida es un problema del PR.
- **Scope:** ["internal/app/pipeline.go", "internal/app/pipeline_test.go", "internal/app/trace.go", "internal/app/trace_test.go"]
- **Evidence:** {"candidate":"sha256:1ad3b18ce4158a5302a8eaec0fa4437f64cd3740d99fa6462eb3035b2899f5d8","runs":{"hotfix":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:50:56Z","result":"RED previo por la causa esperada (PipelinePR no ten\u00eda el campo Hotfix ni exist\u00edan hotfixes y backMergeTask). ok: TestBuildPipelineTracksHotfixBackMerges: un hotfix mergeado en main con \u00abHotfix: prod \u2014 Ca\u00edda del login\u00bb muestra su motivo, queda en prod y deja un hueco hotfix-sin-back-merge por preprod y otro por dev, cada uno con su tarea TTP propuesta (TASK-XXX, READY, Evidence none). Al mergear main en release desaparece el de preprod por ancestros, y un cherry-pick en develop con \u00abBack-merge: #20\u00bb cierra el de dev. Con dev sin comprobar solo queda el hueco de preprod. Mutaciones revertidas: contar una etapa sin comprobar como hueco y no aplanar el t\u00edtulo del PR en la tarea propuesta hacen fallar la prueba."},"parse":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:50:56Z","result":"ok: TestParseTraceDirectives: dentro de ## Trazabilidad lee Hotfix con raya, guion medio o guion simple, con vi\u00f1eta, negrita y c\u00f3digo; Promoci\u00f3n con o sin tilde y varios n\u00fameros; Back-merge en negrita. No cuentan las l\u00edneas fuera de la secci\u00f3n, dentro de un comentario HTML ni sin n\u00famero, y acepta finales de l\u00ednea CRLF. parseTraceSection pasa a usar traceSectionLines y sus pruebas siguen verdes."},"bad-lines":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:50:56Z","result":"ok: TestBuildPipelineReportsBadHotfixLines: \u00abHotfix: preprod\u00bb sin motivo, una etapa que no existe y \u00abBack-merge: #404\u00bb que nombra un PR no le\u00eddo son cada uno un problema con la URL del PR y su n\u00famero; una l\u00ednea Hotfix inv\u00e1lida no marca el PR como hotfix. Mutaciones revertidas: no exigir el motivo y no reportar el PR nombrado inexistente hacen fallar la prueba."}}}
- **Blocker:** none

### TASK-004 — Mostrar qué le falta a cada PR para avanzar
- **State:** PLANNED
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-003
- **Risk:** standard
- **Verification:** {"gates":{"kind":"test","target":"internal/app/pipeline_test.go (CI del PR, evidencia de tareas y reglas del destino: cumplida, pendiente y fallida, con su fuente)"},"gh-fake":{"kind":"test","target":"internal/app/github_test.go (gh simulado: rulesets, Environment con revisores y espera, checks del PR)"},"no-access":{"kind":"negative","target":"internal/app/pipeline_test.go (sin permiso o sin dato: sin comprobar con causa, nunca cumplida)"}}
- **Acceptance:** Cada PR lista sus puertas hacia la etapa siguiente con estado y fuente; una puerta sin datos o sin permiso queda sin comprobar con su causa.
- **Scope:** ["internal/app/pipeline.go", "internal/app/pipeline_test.go", "internal/app/github.go", "internal/app/github_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-005 — Señalar diferencias entre el archivo y GitHub
- **State:** PLANNED
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Risk:** standard
- **Verification:** {"drift":{"kind":"test","target":"internal/app/pipeline_test.go (rama o Environment inexistente, patrón sin tags, rama de etapa sin reglas como aviso)"},"file-wins":{"kind":"negative","target":"internal/app/pipeline_test.go (el archivo no se corrige: las etapas declaradas siguen en el pipeline con su problema)"}}
- **Acceptance:** Cada diferencia entre el archivo y GitHub aparece como problema o aviso con su causa, y el pipeline conserva las etapas declaradas.
- **Scope:** ["internal/app/pipeline.go", "internal/app/pipeline_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-006 — Detectar el nivel y proponer el siguiente
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"levels":{"kind":"test","target":"internal/app/levels_test.go (fixtures de nivel 0 a 3; nivel al menos N sin acceso a reglas)"},"proposals":{"kind":"test","target":"internal/app/levels_test.go (workflow según go.mod, package.json, pyproject.toml o genérico; comando gh del ruleset; environments.json desde ramas y Environments existentes que pasa la validación de TASK-001)"},"escaping":{"kind":"negative","target":"internal/app/levels_test.go (nombres de rama o Environment con caracteres especiales no se interpolan sin validar)"}}
- **Acceptance:** Cada fixture queda en su nivel; cada propuesta es válida para su destino (el environments.json propuesto pasa la validación de TASK-001) y no interpola datos sin validar.
- **Scope:** ["internal/app/levels.go", "internal/app/levels_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-007 — Recorrer el pipeline en la pestaña Entornos
- **State:** PLANNED
- **Depends on:** TASK-003, TASK-004, TASK-005, TASK-006
- **Owner:** chuli_worker
- **Requirements:** REQ-007
- **Risk:** standard
- **Verification:** {"ui":{"kind":"test","target":"app/frontend/src/environments.test.tsx (columnas, tarjetas, puertas, huecos, filtro, niveles, copiar y teclado)"},"trace-stage":{"kind":"test","target":"app/frontend/src/trace.test.tsx (etapa de PR, tarea e historia)"},"services":{"kind":"test","target":"app/services_test.go (EnvironmentsService en el inventario)"},"app-run":{"kind":"review","target":"recorrido de la app real con checklist por requisito sobre un fixture local"}}
- **Acceptance:** La pestaña muestra cada etapa con sus PRs, puertas y huecos, navegable con teclado y con estados que no dependen solo del color; la Trazabilidad muestra la etapa; sin gh las etapas quedan sin comprobar con la causa de la pestaña GitHub.
- **Scope:** ["app/services.go", "app/services_test.go", "app/main.go", "app/frontend/src/Environments.tsx", "app/frontend/src/environments.test.tsx", "app/frontend/src/Trace.tsx", "app/frontend/src/trace.test.tsx", "app/frontend/src/api.ts", "app/frontend/src/App.css", "app/frontend/src/main.tsx"]
- **Evidence:** none
- **Blocker:** none

### TASK-008 — Garantizar que Entornos no escribe en el proyecto
- **State:** PLANNED
- **Depends on:** TASK-007
- **Owner:** chuli_worker
- **Requirements:** REQ-008
- **Risk:** critical
- **Verification:** {"readonly":{"kind":"test","target":"internal/app/readonly_test.go (huella con .git y git status iguales tras Pipeline y Levels sobre el fixture con trampas de v3.0)"},"no-fetch":{"kind":"negative","target":"internal/app/readonly_test.go (un commit de etapa ausente no dispara fetch: .git y sus refs no cambian)"},"readonly-review":{"kind":"review","target":"quality_reviewer independiente sobre el backend del Corte 2"}}
- **Acceptance:** Recorrer Entornos y Trazabilidad deja iguales la huella con .git y git status; ningún comando de Git modifica referencias; la revisión independiente no encuentra escrituras.
- **Scope:** ["internal/app/readonly_test.go", "app/services_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-009 — Documentar entornos y hotfix en la convención
- **State:** PLANNED
- **Depends on:** TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-009
- **Risk:** standard
- **Verification:** {"doc-examples":{"kind":"test","target":"internal/app/trace_test.go y pipeline_test.go (los ejemplos de entornos y de líneas de PR en docs/TRACEABILITY.md no generan problemas)"},"protocol":{"kind":"test","target":"tests/validate_repository.py (GIT-GITHUB pide Hotfix, Back-merge y Promoción)"}}
- **Acceptance:** TRACEABILITY.md documenta el archivo de entornos y las líneas Hotfix, Back-merge y Promoción con ejemplos que la app valida sin problemas; GIT-GITHUB las pide y la validación del repositorio lo comprueba.
- **Scope:** ["docs/TRACEABILITY.md", "docs/protocols/GIT-GITHUB.md", "tests/validate_repository.py", "internal/app/trace_test.go", "internal/app/pipeline_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-010 — Recorrer el corte sobre el repo de prueba
- **State:** PLANNED
- **Depends on:** TASK-008, TASK-009
- **Owner:** chuli_worker
- **Requirements:** REQ-002, REQ-003, REQ-004, REQ-005, REQ-007
- **Risk:** standard
- **Verification:** {"real-repo":{"kind":"test","target":"Pipeline y Levels con el gh real contra el repo de prueba (dev → preprod → prod, deployments simulados por CI)"},"walkthrough":{"kind":"review","target":"recorrido de la app real con checklist por requisito: un PR por etapa, un hotfix con back-merge pendiente y luego resuelto, puertas con reglas reales, registrado en docs/specs/chuli-app-v3.1-entornos-recorrido.md"}}
- **Acceptance:** Sobre el repo de prueba, cada PR aparece en su etapa real, las puertas reflejan las reglas configuradas, el hotfix muestra su hueco hasta el back-merge y las diferencias provocadas aparecen como problemas.
- **Scope:** ["docs/specs/chuli-app-v3.1-entornos-recorrido.md"]
- **Evidence:** none
- **Blocker:** Crear el repo de prueba en GitHub requiere autorización específica de la persona responsable
