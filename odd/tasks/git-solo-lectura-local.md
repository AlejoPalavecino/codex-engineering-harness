# Feature: Git solo local al leer proyectos en Chuli App

- **Spec:** #especificacion
- **Design:** #diseno-tecnico
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

## Especificacion

- **REQ-001:** Abrir o recorrer un proyecto copiado o descomprimido cuyo `.git/config` declara un clon parcial con un remoto promisor (`core.sshCommand` o remoto `ext::`) no ejecuta ese comando: ninguna llamada de git de `internal/app` que solo lee el árbol (o escribe solo localmente) puede hacer *lazy fetch* ni usar un transporte.
- **REQ-002:** `ls-remote` (`lsRemote`, `defaultBranch`) y `git worktree add` conservan los transportes reales, sin pedir credenciales; `ls-remote` no carga el `.git/config` del proyecto.
- **REQ-003:** Toda invocación de git de `internal/app` oculta la consola en Windows sin depender de cada llamador.
- **REQ-004:** `ListDocs` funciona con git anterior a 2.35 y, si a un clon parcial le falta un objeto que la app no descarga, el error dice la causa y el paso para resolverlo.
- **REQ-005:** Consultar el estado o el diff de un worktree, o eliminarlo, no ejecuta filtros definidos en el `.git/config` del proyecto.

## Diseno tecnico

- `internal/app/git.go`: `gitCommand` agrega `gitLocalOnlyEnv` (`GIT_NO_LAZY_FETCH=1`, `GIT_ALLOW_PROTOCOL=none`, `GIT_TERMINAL_PROMPT=0`, `GCM_INTERACTIVE=never`) y llama a `hideConsole`; `gitRemoteCommand` conserva los transportes con `remoteEnv`. Seguro por defecto: una llamada nueva queda solo local salvo que elija `gitRemoteCommand`.
- `internal/app/levels.go` y `internal/app/worktrees.go`: `defaultBranch` y `worktree add` usan `gitRemoteCommand`; se quitan las llamadas a `hideConsole` ya redundantes en `live_worktree.go` y `sessions_remove.go`.
- `internal/app/docs_test.go`: trampas de la revisión independiente (índice disperso con árbol ausente vía `ssh` y `ext::`; `.gitignore` con `skip-worktree` y blob ausente) contra `ListDocs` y `git status`, más una prueba de los entornos de ambos helpers.
- `internal/app/git_untrusted.go`: `gitListFiles` (reintento sin `--sparse`), `explainGitError`, `gitContentCommand` (filtros del proyecto reemplazados por los de la persona o desactivados) y `lsRemoteOrigin` (consulta la URL desde una carpeta vacía).
- Reversión: revertir el commit; vuelve el comportamiento anterior (solo `core.fsmonitor=false`).

## Tasks

### TASK-001 — gitCommand solo local por defecto y gitRemoteCommand para el remoto
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002, REQ-003
- **Verification:** CGO_ENABLED=0 go test -count=1 ./internal/app
- **Acceptance:** Las tres trampas de la revisión dejan sin crear el archivo marcador al listar documentos y al consultar `git status`, y fallan si se quita el entorno de `gitCommand`; `lsRemote` sigue listando un remoto real; `go test ./internal/app` y `go test ./...` de `app` pasan.
- **Scope:** ["internal/app/git.go", "internal/app/levels.go", "internal/app/worktrees.go", "internal/app/live_worktree.go", "internal/app/sessions_remove.go", "internal/app/docs_test.go", "docs/specs/chuli-app-v3.0.md"]
- **Evidence:** {"command": "CGO_ENABLED=0 go test -count=1 ./internal/app; (cd app && CGO_ENABLED=0 go test -count=1 -tags purego ./...)", "result": "internal/app: 140 pruebas PASS (git 2.43, Linux); las 3 trampas (sparse ssh, sparse ext::, .gitignore skip-worktree) y la de git status FALLAN sin el entorno de gitCommand y pasan con \u00e9l; TestBuildPipelinePerformance ejecuta lsRemote contra un remoto local y pasa. Repetida tras TASK-003 en internal/app: 147 PASS, 6 omitidas. app: ok con -tags purego (sin GTK/WebKit en el entorno). Windows sin probar: las trampas se omiten ah\u00ed.", "candidate": "sha256:e0011edd618cdeaa3bec30eab4f4de12986256e99a138a6937202206d7638f0b"}
- **Blocker:** none

### TASK-002 — ListDocs no expande el índice disperso (git 2.56)
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001
- **Verification:** CGO_ENABLED=0 go test -count=1 ./internal/app (con git 2.43 y git 2.56.1)
- **Acceptance:** Con git 2.56.1, `ListDocs` sobre la trampa del índice disperso lista los documentos sin fallo de segmentación porque pasa `--sparse`; una lectura que sí expande el índice tampoco contacta el remoto; las trampas fallan sin el entorno de `gitCommand` con git 2.43 y con 2.56.1.
- **Scope:** ["internal/app/docs.go", "internal/app/docs_test.go", "internal/app/git.go", "docs/specs/chuli-app-v3.0.md"]
- **Evidence:** {"command": "CGO_ENABLED=0 go test -count=1 ./internal/app con git 2.43.0 y con git 2.56.1 compilado de v2.56.1", "result": "internal/app ok con ambas versiones. Sin --sparse, git 2.56.1 termina con SIGSEGV (exit 139) en TestListDocsDoesNotFetchMissingSparseTree, igual que en la CI chuli-go (ubuntu-latest). Sin el entorno de gitCommand, las 4 trampas (sparse ssh, sparse ext::, .gitignore skip-worktree en ListDocs y en status) fallan con ambas versiones. Repetida tras TASK-003 solo con git 2.43: ok; la versión nueva de git queda a cargo de la CI.", "candidate": "sha256:b985ca55f497ef1850bf68252f4f95e738a7b6d49dc05c990b98132aaa2e648f"}
- **Blocker:** none

### TASK-003 — Correcciones de la revisión del PR
- **State:** DONE
- **Depends on:** TASK-001, TASK-002
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002, REQ-004, REQ-005
- **Verification:** CGO_ENABLED=0 go test -count=1 ./internal/app
- **Acceptance:** `ListDocs` lista con un git que rechaza `--sparse`; en un clon parcial real no descarga objetos y lista, o devuelve `ErrMissingGitObject` y lista tras `git status` (según la versión de git); `defaultBranch` y `lsRemote` no ejecutan `core.sshCommand` ni `ext::` del proyecto; estado, diff y eliminación de un worktree no ejecutan filtros del proyecto. Cada trampa se activa en su control sin la protección.
- **Scope:** ["internal/app/git.go", "internal/app/git_untrusted.go", "internal/app/git_untrusted_test.go", "internal/app/docs.go", "internal/app/levels.go", "internal/app/live_worktree.go", "internal/app/sessions_remove.go", "internal/app/worktrees.go", "docs/specs/chuli-app-v3.0.md"]
- **Evidence:** {"command": "CGO_ENABLED=0 go test -count=1 ./internal/app", "result": "147 PASS, 6 omitidas, 0 fallas (git 2.43, Linux). El git anterior a 2.35 se simula con un envoltorio que rechaza --sparse con código 129. Windows: go vet pasa; las trampas POSIX se omiten.", "candidate": "sha256:3d737da427911e0a23f32d1151c1f3b5c3c6373feab353d7daa5334eb822682a"}
- **Blocker:** none
