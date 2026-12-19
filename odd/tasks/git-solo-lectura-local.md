# Feature: Git solo local al leer proyectos en Chuli App

- **Spec:** #especificacion
- **Design:** #diseno-tecnico
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

## Especificacion

- **REQ-001:** Abrir o recorrer un proyecto copiado o descomprimido cuyo `.git/config` declara un clon parcial con un remoto promisor (`core.sshCommand` o remoto `ext::`) no ejecuta ese comando: ninguna llamada de git de `internal/app` que solo lee el árbol (o escribe solo localmente) puede hacer *lazy fetch* ni usar un transporte.
- **REQ-002:** `ls-remote` (`lsRemote`, `defaultBranch`) y `git worktree add` conservan los transportes reales, sin pedir credenciales.
- **REQ-003:** Toda invocación de git de `internal/app` oculta la consola en Windows sin depender de cada llamador.

## Diseno tecnico

- `internal/app/git.go`: `gitCommand` agrega `gitLocalOnlyEnv` (`GIT_NO_LAZY_FETCH=1`, `GIT_ALLOW_PROTOCOL=none`, `GIT_TERMINAL_PROMPT=0`, `GCM_INTERACTIVE=never`) y llama a `hideConsole`; `gitRemoteCommand` conserva los transportes con `remoteEnv`. Seguro por defecto: una llamada nueva queda solo local salvo que elija `gitRemoteCommand`.
- `internal/app/levels.go` y `internal/app/worktrees.go`: `defaultBranch` y `worktree add` usan `gitRemoteCommand`; se quitan las llamadas a `hideConsole` ya redundantes en `live_worktree.go` y `sessions_remove.go`.
- `internal/app/docs_test.go`: trampas de la revisión independiente (índice disperso con árbol ausente vía `ssh` y `ext::`; `.gitignore` con `skip-worktree` y blob ausente) contra `ListDocs` y `git status`, más una prueba de los entornos de ambos helpers.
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
- **Evidence:** {"command": "CGO_ENABLED=0 go test -count=1 ./internal/app; (cd app && CGO_ENABLED=0 go test -count=1 -tags purego ./...)", "result": "internal/app: 140 pruebas PASS (git 2.43, Linux); las 3 trampas (sparse ssh, sparse ext::, .gitignore skip-worktree) y la de git status FALLAN sin el entorno de gitCommand y pasan con \u00e9l; TestBuildPipelinePerformance ejecuta lsRemote contra un remoto local y pasa. app: ok con -tags purego (sin GTK/WebKit en el entorno). Windows sin probar: las trampas se omiten ah\u00ed.", "candidate": "sha256:fa10e236f9850c572b1c882cd657bf15f74ba10ac562aa0914869ee5bbb93d13"}
- **Blocker:** none

### TASK-002 — ListDocs no expande el índice disperso (git 2.56)
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001
- **Verification:** CGO_ENABLED=0 go test -count=1 ./internal/app (con git 2.43 y git 2.56.1)
- **Acceptance:** Con git 2.56.1, `ListDocs` sobre la trampa del índice disperso lista los documentos sin fallo de segmentación porque pasa `--sparse`; una lectura que sí expande el índice tampoco contacta el remoto; las trampas fallan sin el entorno de `gitCommand` con git 2.43 y con 2.56.1.
- **Scope:** ["internal/app/docs.go", "internal/app/docs_test.go", "internal/app/git.go", "docs/specs/chuli-app-v3.0.md"]
- **Evidence:** {"command": "CGO_ENABLED=0 go test -count=1 ./internal/app con git 2.43.0 y con git 2.56.1 compilado de v2.56.1", "result": "internal/app ok con ambas versiones. Sin --sparse, git 2.56.1 termina con SIGSEGV (exit 139) en TestListDocsDoesNotFetchMissingSparseTree, igual que en la CI chuli-go (ubuntu-latest). Sin el entorno de gitCommand, las 4 trampas (sparse ssh, sparse ext::, .gitignore skip-worktree en ListDocs y en status) fallan con ambas versiones.", "candidate": "sha256:31e1a33f58db9ad1aa07a487db2b211c0867c218bf3b81f974916aaea428e615"}
- **Blocker:** none
