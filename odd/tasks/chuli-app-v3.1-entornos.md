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
- **Evidence:** {"candidate":"sha256:8b253b84e5db086df93e08eac8326f98712f7cdd47888ac7d87f00aa83ee6d93","runs":{"position":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"Reverificaci\u00f3n tras entornos TASK-005 (aditivo: StageRules en github.go distingue un 404 de rama o Environment y una rama sin protecci\u00f3n ni rulesets, con los mismos GET de solo lectura; pipeline.go suma AddDrift, MemoRules y la lista de diferencias; todav\u00eda sin consumidores en la app). RED previo por la causa esperada (BuildPipeline, PipelinePR y DeploymentHeads no exist\u00edan). ok: TestBuildPipelinePlacesPRsByAncestry (ramas develop, release y main: #1 en prod, #2 en preprod, #3 en dev; el PR abierto queda afuera; el merge commit cubre merge, squash y rebase), TestBuildPipelineResolvesTagAndDeploymentStages (tag v* m\u00e1s reciente por fecha de commit, con tag anotado; deployment por la funci\u00f3n inyectada) y TestGitHubDeploymentHeads (gh simulado: el deployment m\u00e1s nuevo cuyo \u00faltimo estado es success; nombre de Environment escapado; sin \u00e9xito o sin sesi\u00f3n es una causa). TestGitHubListsAllPullRequestsForTrace lee mergeCommit y baseRefName."},"named":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"Reverificaci\u00f3n tras entornos TASK-005 (aditivo: StageRules en github.go distingue un 404 de rama o Environment y una rama sin protecci\u00f3n ni rulesets, con los mismos GET de solo lectura; pipeline.go suma AddDrift, MemoRules y la lista de diferencias; todav\u00eda sin consumidores en la app). ok: TestBuildPipelineRecognisesNamedPromotions: #4 llega a preprod por la l\u00ednea Promoci\u00f3n: #4 de #5 (cherry-pick); las l\u00edneas fuera de la secci\u00f3n o dentro de un comentario no cuentan; StageOfAll da la etapa a la que llegaron todos los PRs de una historia. Mutaci\u00f3n revertida: sin la regla de l\u00edneas nombradas #4 queda en dev y la prueba falla."},"missing":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"Reverificaci\u00f3n tras entornos TASK-005 (aditivo: StageRules en github.go distingue un 404 de rama o Environment y una rama sin protecci\u00f3n ni rulesets, con los mismos GET de solo lectura; pipeline.go suma AddDrift, MemoRules y la lista de diferencias; todav\u00eda sin consumidores en la app). ok: TestBuildPipelineNeverGuessesUncheckedStages: un commit de etapa que no est\u00e1 en el clon, una rama inexistente, un deployment sin \u00e9xito, un remoto ilegible y un clon superficial dejan la etapa sin comprobar con causa y soluci\u00f3n (git fetch o --unshallow), y cada PR queda unchecked ah\u00ed. Mutaciones revertidas: tratar la etapa sin comprobar como ausente o no detectar el clon superficial hace fallar la prueba."},"perf":{"status":"passed","command":"CHULI_PERF=1 go test -count=1 -v -run BuildPipelinePerformance ./internal/app/","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T14:26:55Z","result":"Reverificaci\u00f3n tras entornos TASK-005 (aditivo: StageRules en github.go distingue un 404 de rama o Environment y una rama sin protecci\u00f3n ni rulesets, con los mismos GET de solo lectura; pipeline.go suma AddDrift, MemoRules y la lista de diferencias; todav\u00eda sin consumidores en la app). No repetida: el delta solo suma una pasada por las etapas sobre los mapas de ls-remote ya le\u00eddos; no cambia c\u00f3mo se ubican los PRs. Se conserva la medici\u00f3n del 2026-12-08T14:26:55Z. 200 PRs, 3 etapas y 5000 commits generados con git fast-import: BuildPipeline 440-469 ms, de los que ls-remote son 90-96 ms; sin ls-remote 344-380 ms en tres corridas, contra el umbral de 2 s de la spec. El umbral queda confirmado. La prueba registra el tiempo siempre y solo lo exige con CHULI_PERF=1."}}}
- **Blocker:** none
- **Reopen reason:** Reverificar tras el arreglo de CI en pipeline_test.go (identidad del tag anotado)
- **Reopen reason:** Reverificación tras entornos TASK-003: trace.go cambió en el Scope
- **Reopen reason:** Reverificación tras entornos TASK-004: pipeline.go cambió en el Scope
- **Reopen reason:** Reverificación tras entornos TASK-005: pipeline.go y github.go cambiaron en el Scope

### TASK-003 — Marcar hotfixes y detectar back-merges pendientes
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-004
- **Risk:** standard
- **Verification:** {"hotfix":{"kind":"test","target":"internal/app/pipeline_test.go (hotfix en prod sin estar en preprod ni dev: un hueco por etapa; resuelto por ancestros y por Back-merge: #N)"},"parse":{"kind":"test","target":"internal/app/trace_test.go (líneas Hotfix, Back-merge y Promoción en la sección)"},"bad-lines":{"kind":"negative","target":"internal/app/pipeline_test.go (hotfix sin motivo, etapa inexistente, Back-merge a un PR inexistente)"}}
- **Acceptance:** Un hotfix muestra su motivo y un hueco por cada etapa anterior que le falta, con la tarea de back-merge propuesta; el hueco desaparece al llegar el cambio por ancestros o por Back-merge: #N; cada línea inválida es un problema del PR.
- **Scope:** ["internal/app/pipeline.go", "internal/app/pipeline_test.go", "internal/app/trace.go", "internal/app/trace_test.go"]
- **Evidence:** {"candidate":"sha256:eb8ac4cb8f82bb28f9643b6dfa491f7f4366eddf602dd5be33e386c88dcbc2d2","runs":{"hotfix":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"Reverificaci\u00f3n tras entornos TASK-005 (aditivo: StageRules en github.go distingue un 404 de rama o Environment y una rama sin protecci\u00f3n ni rulesets, con los mismos GET de solo lectura; pipeline.go suma AddDrift, MemoRules y la lista de diferencias; todav\u00eda sin consumidores en la app). RED previo por la causa esperada (PipelinePR no ten\u00eda el campo Hotfix ni exist\u00edan hotfixes y backMergeTask). ok: TestBuildPipelineTracksHotfixBackMerges: un hotfix mergeado en main con \u00abHotfix: prod \u2014 Ca\u00edda del login\u00bb muestra su motivo, queda en prod y deja un hueco hotfix-sin-back-merge por preprod y otro por dev, cada uno con su tarea TTP propuesta (TASK-XXX, READY, Evidence none). Al mergear main en release desaparece el de preprod por ancestros, y un cherry-pick en develop con \u00abBack-merge: #20\u00bb cierra el de dev. Con dev sin comprobar solo queda el hueco de preprod. Mutaciones revertidas: contar una etapa sin comprobar como hueco y no aplanar el t\u00edtulo del PR en la tarea propuesta hacen fallar la prueba."},"parse":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"Reverificaci\u00f3n tras entornos TASK-005 (aditivo: StageRules en github.go distingue un 404 de rama o Environment y una rama sin protecci\u00f3n ni rulesets, con los mismos GET de solo lectura; pipeline.go suma AddDrift, MemoRules y la lista de diferencias; todav\u00eda sin consumidores en la app). ok: TestParseTraceDirectives: dentro de ## Trazabilidad lee Hotfix con raya, guion medio o guion simple, con vi\u00f1eta, negrita y c\u00f3digo; Promoci\u00f3n con o sin tilde y varios n\u00fameros; Back-merge en negrita. No cuentan las l\u00edneas fuera de la secci\u00f3n, dentro de un comentario HTML ni sin n\u00famero, y acepta finales de l\u00ednea CRLF. parseTraceSection pasa a usar traceSectionLines y sus pruebas siguen verdes."},"bad-lines":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"Reverificaci\u00f3n tras entornos TASK-005 (aditivo: StageRules en github.go distingue un 404 de rama o Environment y una rama sin protecci\u00f3n ni rulesets, con los mismos GET de solo lectura; pipeline.go suma AddDrift, MemoRules y la lista de diferencias; todav\u00eda sin consumidores en la app). ok: TestBuildPipelineReportsBadHotfixLines: \u00abHotfix: preprod\u00bb sin motivo, una etapa que no existe y \u00abBack-merge: #404\u00bb que nombra un PR no le\u00eddo son cada uno un problema con la URL del PR y su n\u00famero; una l\u00ednea Hotfix inv\u00e1lida no marca el PR como hotfix. Mutaciones revertidas: no exigir el motivo y no reportar el PR nombrado inexistente hacen fallar la prueba."}}}
- **Blocker:** none
- **Reopen reason:** Reverificación tras entornos TASK-004: pipeline.go cambió en el Scope
- **Reopen reason:** Reverificación tras entornos TASK-005: pipeline.go y github.go cambiaron en el Scope

### TASK-004 — Mostrar qué le falta a cada PR para avanzar
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-003
- **Risk:** standard
- **Verification:** {"gates":{"kind":"test","target":"internal/app/pipeline_test.go (CI del PR, evidencia de tareas y reglas del destino: cumplida, pendiente y fallida, con su fuente)"},"gh-fake":{"kind":"test","target":"internal/app/github_test.go (gh simulado: rulesets, Environment con revisores y espera, checks del PR)"},"no-access":{"kind":"negative","target":"internal/app/pipeline_test.go (sin permiso o sin dato: sin comprobar con causa, nunca cumplida)"}}
- **Acceptance:** Cada PR lista sus puertas hacia la etapa siguiente con estado y fuente; una puerta sin datos o sin permiso queda sin comprobar con su causa.
- **Scope:** ["internal/app/pipeline.go", "internal/app/pipeline_test.go", "internal/app/github.go", "internal/app/github_test.go"]
- **Evidence:** {"candidate":"sha256:4253ac10e42911bc0b9464b6ee5957a10adfe032b8929fefb838d6722b4f7878","runs":{"gates":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"Reverificaci\u00f3n tras entornos TASK-005 (aditivo: StageRules en github.go distingue un 404 de rama o Environment y una rama sin protecci\u00f3n ni rulesets, con los mismos GET de solo lectura; pipeline.go suma AddDrift, MemoRules y la lista de diferencias; todav\u00eda sin consumidores en la app). RED previo por la causa esperada (Gate, AddGates, PRChecks y StageRules no exist\u00edan). ok: TestAddGatesReportsCIEvidenceAndRules: cada PR que no est\u00e1 en la \u00faltima etapa recibe su etapa siguiente y tres puertas con fuente (CI y reglas de github, evidencia del tablero), con los estados acordados el 2026-12-08: CI cumplida con checks ok, omitidos o neutrales aunque se repitan; fallida si alguno fall\u00f3 o se cancel\u00f3 (lista fall\u00f3 y sin terminar); pendiente si alguno corre. Evidencia: gana el peor estado (vencida da fallida; sin evidencia, pendiente; todas vigentes, cumplida). Reglas: pendientes con la lista de lo que GitHub va a exigir al promover, cumplida sin reglas. Los checks se piden en una sola llamada y las reglas una vez por etapa. Un PR en la \u00faltima etapa no tiene puertas. Mutaciones revertidas: ignorar la evidencia vencida hace fallar la prueba."},"gh-fake":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"Reverificaci\u00f3n tras entornos TASK-005 (aditivo: StageRules en github.go distingue un 404 de rama o Environment y una rama sin protecci\u00f3n ni rulesets, con los mismos GET de solo lectura; pipeline.go suma AddDrift, MemoRules y la lista de diferencias; todav\u00eda sin consumidores en la app). ok: TestGitHubPRChecks (gh simulado: una consulta GraphQL con un alias por PR y owner/name como -f; check run en curso queda PENDING, commit status conserva su estado, PR sin checks y PR que GitHub no devuelve se distinguen; sin sesi\u00f3n, cada PR trae la causa) y TestGitHubStageRules (rama con barra escapada por segmento, checks de la protecci\u00f3n cl\u00e1sica y de rulesets sin repetir, revisiones de rulesets y de la protecci\u00f3n cl\u00e1sica, revisores y espera del Environment sin leer otros campos, nombre de Environment escapado). Formas de respuesta tomadas de gh real sobre este repositorio (statusCheckRollup de #111, rules/branches/main, branches/main y un Environment inexistente). Mutaci\u00f3n revertida: no marcar PENDING un check en curso hace fallar la prueba."},"no-access":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"Reverificaci\u00f3n tras entornos TASK-005 (aditivo: StageRules en github.go distingue un 404 de rama o Environment y una rama sin protecci\u00f3n ni rulesets, con los mismos GET de solo lectura; pipeline.go suma AddDrift, MemoRules y la lista de diferencias; todav\u00eda sin consumidores en la app). ok: TestAddGatesNeverPassesWithoutData: PR sin checks, gh sin sesi\u00f3n, PR sin respuesta, PR m\u00e1s all\u00e1 del tope de 50, PR sin tareas vinculadas, tarea con evidencia sin comprobar, reglas en parte ilegibles (muestra lo que s\u00ed ley\u00f3), etapa siguiente por tag y sin lectores: cada puerta queda sin comprobar con su causa, nunca cumplida. TestGitHubStageRules: rama inexistente, Environment inexistente, protecci\u00f3n cl\u00e1sica que solo lee un administrador y gh sin sesi\u00f3n son causas, no \u00absin reglas\u00bb. Mutaciones revertidas: tratar un error de reglas como sin reglas, un PR sin checks como cumplido, ignorar la protecci\u00f3n cl\u00e1sica ilegible o quitar el tope hacen fallar las pruebas."}}}
- **Blocker:** none
- **Reopen reason:** Reverificación tras entornos TASK-005: pipeline.go y github.go cambiaron en el Scope

### TASK-005 — Señalar diferencias entre el archivo y GitHub
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Risk:** standard
- **Verification:** {"drift":{"kind":"test","target":"internal/app/pipeline_test.go (rama o Environment inexistente, patrón sin tags, rama de etapa sin reglas como aviso)"},"file-wins":{"kind":"negative","target":"internal/app/pipeline_test.go (el archivo no se corrige: las etapas declaradas siguen en el pipeline con su problema)"}}
- **Acceptance:** Cada diferencia entre el archivo y GitHub aparece como problema o aviso con su causa, y el pipeline conserva las etapas declaradas.
- **Scope:** ["internal/app/pipeline.go", "internal/app/pipeline_test.go", "internal/app/github.go", "internal/app/github_test.go"]
- **Evidence:** {"candidate":"sha256:55305e32e65bdd5a01395de9810dde9b6e31972f5f4693bc12f5e4202595088f","runs":{"drift":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"RED previo por la causa esperada (PipelineDrift, AddDrift, MemoRules y los campos BranchMissing, EnvironmentMissing y Unguarded de StageRules no exist\u00edan). ok: TestPipelineReportsDriftAndKeepsTheFile: una rama declarada que no est\u00e1 en el remoto (ls-remote) y un patr\u00f3n de tag sin coincidencias son problemas; un Environment que GitHub responde con 404 es problema; una rama sin protecci\u00f3n ni rulesets es aviso, tambi\u00e9n la de una etapa por deployment. Cada diferencia trae etapa, referencia, causa y qu\u00e9 revisar en .chuli/environments.json; la rama que falta en el remoto y en GitHub se informa una sola vez; la lista sale en el orden de las etapas; las reglas se leen una vez por etapa y las comparten las puertas (MemoRules). TestGitHubStageRules: solo un 404 marca rama o Environment inexistente; un 403 queda como regla sin leer; un ruleset que solo impide borrar o una protecci\u00f3n que no exige nada no cuentan como rama sin reglas; sin sesi\u00f3n no se marca nada. Mutaciones revertidas que hacen fallar las pruebas: un 403 como inexistente, \u00absin requisitos\u00bb como \u00absin reglas\u00bb, la rama faltante duplicada, diferencias con el remoto ilegible, reglas sin memo, lista sin ordenar y un tag que coincide reportado."},"file-wins":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-08T18:29:28Z","result":"ok: TestPipelineReportsDriftAndKeepsTheFile: las siete etapas declaradas siguen en el pipeline, en orden y con la referencia del archivo (la rama inexistente, el patr\u00f3n sin tags y el Environment inexistente no se corrigen ni se reemplazan); las diferencias no se mezclan con los problemas de PRs; con el remoto ilegible las etapas siguen todas y no se informa ninguna diferencia, porque nada prueba que falte."}}}
- **Blocker:** none

### TASK-006 — Detectar el nivel y proponer el siguiente
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"levels":{"kind":"test","target":"internal/app/levels_test.go (fixtures de nivel 0 a 3; nivel al menos N sin acceso a reglas)"},"proposals":{"kind":"test","target":"internal/app/levels_test.go (workflow según go.mod, package.json, pyproject.toml o genérico; comando gh del ruleset; environments.json desde ramas y Environments existentes que pasa la validación de TASK-001)"},"escaping":{"kind":"negative","target":"internal/app/levels_test.go (nombres de rama o Environment con caracteres especiales no se interpolan sin validar)"}}
- **Acceptance:** Cada fixture queda en su nivel; cada propuesta es válida para su destino (el environments.json propuesto pasa la validación de TASK-001) y no interpola datos sin validar.
- **Scope:** ["internal/app/levels.go", "internal/app/levels_test.go"]
- **Evidence:** {"candidate":"sha256:ef72d927eb8e95a06702ce9e16234726fe6bd724fad0324bbfde77a3a8d775b8","runs":{"levels":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-09T02:05:24Z","result":"RED previo por la causa esperada (sin levels.go no exist\u00edan ProjectLevels ni DetectLevels). ok: TestDetectLevelsClimbsTheStaircase con fixtures Git reales: sin CI y solo pull_request_target dan 0; on: en l\u00ednea o en bloque con pull_request dan 1; una rama por defecto que solo exige revisiones sigue en 1; con un check requerido, 2; con archivo de entornos v\u00e1lido, 3 y sin propuesta. Escalera acordada el 2026-12-08: entornos v\u00e1lidos sin CI dejan el proyecto en 0 y cada paso se informa igual por separado. Reglas ilegibles, origin ilegible o sin lector de reglas dan \u00abal menos 1\u00bb con la causa. TestRecentChecksUseTheNewestMergedPR: una sola lectura de los 5 PRs mergeados m\u00e1s recientes; gana el m\u00e1s nuevo con checks que pasaron. Mutaciones revertidas que hacen fallar las pruebas: contar pull_request_target, nivel sin escalera, revisiones como protecci\u00f3n, reglas ilegibles como faltantes y checks que no pasaron."},"proposals":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-09T02:05:24Z","result":"ok: TestLevelProposalsFitTheProject: el workflow propuesto lleva setup-go y go test con go.mod, setup-node y npm test con package.json, setup-python y pytest con pyproject.toml, o un comentario donde va el comando; aplicado a un repo, ese workflow lo deja en nivel 1. El ruleset.json apunta a ~DEFAULT_BRANCH con los checks del PR m\u00e1s reciente, o con los jobs del workflow y un aviso para comprobarlos (los jobs con matriz o nombre con expresi\u00f3n quedan afuera y nombrados); el comando es gh api --method POST repos/acme/demo/rulesets --input ruleset.json. El .chuli/environments.json propuesto ordena develop \u2192 release \u2192 production (deployment si existe el Environment, si no la rama por defecto), ignora ramas de feature y pasa la validaci\u00f3n de TASK-001 (ReadEnvironments sin problemas); con menos de dos etapas propone un ejemplo v\u00e1lido y dice qu\u00e9 falta. Mutaciones revertidas: jobs con matriz incluidos y un workflow sin pull_request hacen fallar las pruebas."},"escaping":{"status":"passed","command":"go test -count=1 ./internal/app/ && (cd app && go vet . && go test -count=1 .)","version":"go1.27.1 windows/amd64","observed_at":"2026-12-09T02:05:24Z","result":"ok: TestLevelProposalsNeverInterpolateUntrustedNames: checks con comillas, barra invertida, salto de l\u00ednea, $(\u2026) y acentos graves llegan al ruleset solo como JSON y se decodifican iguales; el comando no los contiene. Una rama por defecto \u00abx;y\u00bb no entra al environments.json ni al comando (el ruleset usa ~DEFAULT_BRANCH). Un origin que no es owner/repo plano deja <owner>/<repo> con aviso. Mutaciones revertidas: no validar el repo o la rama por defecto hacen fallar la prueba."}}}
- **Blocker:** none

### TASK-007 — Recorrer el pipeline en la pestaña Entornos
- **State:** IN_PROGRESS
- **Depends on:** TASK-003, TASK-004, TASK-005, TASK-006
- **Owner:** chuli_worker
- **Requirements:** REQ-007
- **Risk:** standard
- **Verification:** {"ui":{"kind":"test","target":"app/frontend/src/environments.test.tsx (columnas, tarjetas, puertas, huecos, filtro, niveles, copiar y teclado)"},"trace-stage":{"kind":"test","target":"app/frontend/src/trace.test.tsx (etapa de PR, tarea e historia)"},"services":{"kind":"test","target":"app/services_test.go (EnvironmentsService en el inventario)"},"app-run":{"kind":"review","target":"recorrido de la app real con checklist por requisito sobre un fixture local"}}
- **Acceptance:** La pestaña muestra cada etapa con sus PRs, puertas y huecos, navegable con teclado y con estados que no dependen solo del color; la Trazabilidad muestra la etapa; sin gh las etapas quedan sin comprobar con la causa de la pestaña GitHub.
- **Scope:** ["internal/app/envview.go", "internal/app/envview_test.go", "internal/app/watch.go", "internal/app/watch_test.go", "app/services.go", "app/services_test.go", "app/main.go", "app/frontend/src/Environments.tsx", "app/frontend/src/environments.test.tsx", "app/frontend/src/Trace.tsx", "app/frontend/src/trace.test.tsx", "app/frontend/src/api.ts", "app/frontend/src/App.css", "app/frontend/src/App.tsx", "app/frontend/src/main.tsx"]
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
