# Feature: Chuli App v3.2 · Sesiones de agente

- **Spec:** docs/specs/chuli-app-v3.2-sesiones.md
- **Design:** docs/specs/chuli-app-v3.2-sesiones.md#5-diseño-técnico-preliminar
- **Approval:** approved
- **Evidence mode:** quality-v1
- **Trace mode:** requirements-v1

> Relevamiento R2 del 2026-12-11: la persona responsable aprobó la especificación (`docs/specs/chuli-app-v3.2-sesiones.md`), las decisiones `S1`–`S6`, la creación del issue #120 (`status:approved`) y autorizó la ejecución el 2026-12-11.
> Criterio de `Scope`: las tareas no incluyen la especificación compartida, pero sí el código compartido que modifica cada unidad.

## Especificacion

- **REQ-001:** docs/specs/chuli-app-v3.2-sesiones.md#req-001--descubrimiento-de-clientes-y-degradación
- **REQ-002:** docs/specs/chuli-app-v3.2-sesiones.md#req-002--worktree-aislado-y-rama-nueva-por-sesión
- **REQ-003:** docs/specs/chuli-app-v3.2-sesiones.md#req-003--terminal-pty-real-multiplataforma-sin-cgo
- **REQ-004:** docs/specs/chuli-app-v3.2-sesiones.md#req-004--persistencia-estado-del-worktree-y-reanudación
- **REQ-005:** docs/specs/chuli-app-v3.2-sesiones.md#req-005--eliminación-segura-con-confirmación-explícita
- **REQ-006:** docs/specs/chuli-app-v3.2-sesiones.md#req-006--pestaña-sesiones-por-proyecto-y-cierre-de-la-app
- **REQ-007:** docs/specs/chuli-app-v3.2-sesiones.md#req-007--frontera-de-seguridad-solo-lectura-en-otras-vistas-y-criticidad-c
- **REQ-008:** docs/specs/chuli-app-v3.2-sesiones.md#req-008--compilación-multiplataforma-e-independencia-del-paquete-del-perfil
- **REQ-009:** docs/specs/chuli-app-v3.2-sesiones.md#req-009--recorrido-real-sobre-el-repositorio-de-prueba

## Seguimiento Git

- **Issue:** #120 (`status:approved`, `type:feature`).
- **Estrategia:** PR inicial con especificación aprobada, este tablero y ADR/elección de librería PTY; luego PRs apilados por unidad (`<= 400` líneas de autoría por corte cuando sea divisible sin romper verificación).

## Tasks

### TASK-001 — Descubrir clientes disponibles sin flags de escalamiento
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001, REQ-007
- **Risk:** standard
- **Verification:** {"discover":{"kind":"test","target":"internal/app/clients_test.go (subconjunto presente en PATH simulado y shell de sistema)"},"no-bypass":{"kind":"negative","target":"internal/app/clients_test.go (los comandos armados para codex, claude y agy no incluyen flags de bypass ni errores sin binarios de IA)"}}
- **Acceptance:** `DiscoverClients` devuelve los cuatro clientes con `available` y ruta o causa+sugerencia; los comandos generados para `codex`, `claude` y `agy` no contienen flags que omitan aprobaciones ni sandbox.
- **Scope:** ["internal/app/clients.go", "internal/app/clients_test.go"]
- **Evidence:** {"candidate":"sha256:8fd6db28896b9c3b5c3469480c5c50f4f1740dd3229ef99808a05b56f3abcf5a","runs":{"no-bypass":{"status":"passed","command":"go test -v -run 'TestDiscoverClients|TestBuildClientCommand' ./internal/app","observed_at":"2026-12-11T18:18:00Z","version":"go1.27.1 windows/amd64","result":"GREEN: TestBuildClientCommandNeverIncludesBypassFlags PASS (verifica codex, claude, agy y shell sin flags --dangerously-skip-permissions/--yolo/--full-auto/Bypass, rechazo de cliente desconocido o ausente)."},"discover":{"status":"passed","command":"go test -v -run 'TestDiscoverClients|TestBuildClientCommand' ./internal/app","observed_at":"2026-12-11T18:18:00Z","version":"go1.27.1 windows/amd64","result":"RED previo por ausencia de DiscoverClients/ClientDiscovery. GREEN: TestDiscoverClientsSubsetAndDegradation PASS (windows subconjunto claude+pwsh, linux sin CLIs de IA con fallback /sh, windows fallback cmd y darwin fallback sh)."}}}
- **Blocker:** none

### TASK-002 — Crear y validar worktrees aislados bajo caché de la app
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-002, REQ-007
- **Risk:** critical
- **Verification:** {"create":{"kind":"test","target":"internal/app/worktrees_test.go (repo temporal con rama chuli/<slug> creada bajo CHULI_APP_WORKTREES y checkout origen intacto)"},"guards":{"kind":"negative","target":"internal/app/worktrees_test.go (rechazo de escapes de ruta, enlaces externos, rama inválida y trampa core.fsmonitor)"},"security-review":{"kind":"review","target":"revisión independiente sobre validación de rutas, enlaces y core.fsmonitor en internal/app/worktrees.go"}}
- **Acceptance:** Crear un worktree produce una carpeta dentro de `<UserCacheDir>/chuli-app/worktrees/` con la rama nueva y `git status --porcelain` del checkout principal sin cambios; los nombres de rama inválidos, escapes de ruta y enlaces externos devuelven error sin ejecutar ni crear carpetas fuera de la raíz de worktrees.
- **Scope:** ["internal/app/worktrees.go", "internal/app/worktrees_test.go", "internal/app/git.go"]
- **Evidence:** {"candidate":"sha256:a84e6aa9c2ab98d466a10cdb06a7a2b2db17f9bf42fa4b34f3288220fd0665ab","runs":{"guards":{"status":"passed","command":"CGO_ENABLED=0 go test -count=1 ./internal/app -run 'TestWorktreeSecurityGuards'","observed_at":"2026-12-11T18:37:37Z","version":"go1.27.1 windows/amd64","result":"RED previo tras hallazgos (proj., arbol sin .git, enlace en ancestro de worktreesRoot y post-checkout/core.hooksPath). GREEN tras corregir worktrees.go: checkWorktreeRootChain bloquea enlaces en ancestros/raiz/descendientes, core.hooksPath vacio y core.fsmonitor=false neutralizan trampas, worktreeMu serializa duplicados sin borrar existentes, rechaza nombres reservados Windows y refs -/^/..; pasa CGO_ENABLED=0 go test -count=1 ./internal/app (236.381s)."},"create":{"status":"passed","command":"CGO_ENABLED=0 go test -count=1 ./internal/app -run 'TestDefaultWorktreesRoot|TestCreateAndInspectWorktree|TestWorktreeSecurityGuards'","observed_at":"2026-12-11T18:37:37Z","version":"go1.27.1 windows/amd64","result":"RED previo por ausencia de CreateWorktree/InspectWorktree. GREEN: TestDefaultWorktreesRoot y TestCreateAndInspectWorktree PASS (worktree bajo CHULI_APP_WORKTREES con rama chuli/sesion-uno, checkout principal intacto, deteccion dirty/commits y worktree borrado)."},"security-review":{"status":"passed","command":"quality_reviewer independiente (ronda 1 CHANGES_REQUESTED -> ronda 2 VERIFIED) sobre internal/app/worktrees.go, worktrees_test.go y git.go","observed_at":"2026-12-11T18:37:37Z","version":"quality_reviewer","result":"Veredicto VERIFIED en ronda 2 tras corregir los 5 hallazgos de ronda 1. Riesgo residual documentado: filter.*.smudge del checkout real al crear sesion; rama Unix validada por lectura y pendiente de CI multiplataforma (TASK-008)."}}}
- **Blocker:** none

### TASK-003 — Implementar PTY multiplataforma sin cgo y ciclo de vida de procesos
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-003, REQ-008
- **Risk:** critical
- **Verification:** {"pty-io":{"kind":"test","target":"internal/app/pty_test.go (proceso interactivo real con escritura, lectura en streaming, Resize y código de salida en Windows/Unix)"},"cleanup":{"kind":"negative","target":"internal/app/pty_test.go (Stop y dimensiones inválidas <= 0 terminan hijos sin colgar ni paniquear; compilación sin cgo en módulo raíz)"},"pty-review":{"kind":"review","target":"revisión independiente de ciclo de vida PTY, ConPTY y ausencia de cgo en internal/app/pty*.go"}}
- **Acceptance:** Un proceso interactivo iniciado con `StartPTY` intercambia stdin/stdout en tiempo real, acepta `Resize` positivo, rechaza dimensiones `<= 0`, informa su código de salida al terminar y muere completo tras `Stop`; `go test ./...` pasa sin `cgo` en el módulo raíz.
- **Scope:** ["internal/app/pty.go", "internal/app/pty_windows.go", "internal/app/pty_unix.go", "internal/app/pty_test.go", "go.mod", "go.sum", "app/go.mod", "app/go.sum"]
- **Evidence:** {"candidate":"sha256:b36bf8e522293db65be30c2edcace939eee2a0da29108490b3486241a6cc034f","runs":{"cleanup":{"status":"passed","command":"CGO_ENABLED=0 go test -count=1 ./internal/app -run 'TestStartPTYValidationStopCloseAndConcurrency' && (cd app && go vet . && go test -count=1 .)","observed_at":"2026-12-11T19:00:12Z","version":"go1.27.1 windows/amd64","result":"GREEN: TestStartPTYValidationStopCloseAndConcurrency PASS (rechaza <=0 y >32767, concurrencia Stop/Close/Wait, post-Close sin UAF y Close directo sobre sleeper; killProcessTree acotado con timeout 3s). Compilacion cruzada CGO_ENABLED=0 OK en windows/amd64, linux/amd64 y darwin/arm64; app/ OK."},"pty-review":{"status":"passed","command":"quality_reviewer independiente (Ronda 1 y 2 CHANGES_REQUESTED -> Ronda 3 VERIFIED) sobre pty.go, pty_windows.go, pty_unix.go, pty_test.go, go.mod y app/go.mod","observed_at":"2026-12-11T19:00:12Z","version":"quality_reviewer","result":"Veredicto VERIFIED en Ronda 3 tras migrar Windows ConPTY a x/sys/windows (eliminando UserExistsError/conpty), cambiar Unix a pty.Open + SyscallConn().Control sin f.Fd(), y restaurar timeout de taskkill. Limites: go test -race y ejecucion nativa Linux/macOS pendientes de CI (TASK-008)."},"pty-io":{"status":"passed","command":"CGO_ENABLED=0 go test -count=1 ./internal/app -run 'TestStartPTY' && CGO_ENABLED=0 GOOS={windows,linux,darwin} go build ./internal/app","observed_at":"2026-12-11T19:00:12Z","version":"go1.27.1 windows/amd64","result":"RED previo (conpty@v0.1.4 colgaba Read tras Wait sin Close). GREEN tras migrar pty_windows.go a golang.org/x/sys/windows directo (cerrando ptyIn/ptyOut tras CreatePseudoConsole y envolviendo cmdIn/cmdOut en *os.File) y pty_unix.go a pty.Open + SyscallConn().Control: TestStartPTYInteractiveIOAndNaturalEOF PASS (EOF natural antes de Close, exit 0 y 7), TestStartPTYObservableResizeAndEnv PASS (Resize 105x33 observado dentro del hijo, TERM por defecto y UTF-8)."}}}
- **Blocker:** none

### TASK-004 — Persistir sesiones, inspeccionar worktrees y reabrir detenidas
- **State:** PLANNED
- **Depends on:** TASK-001, TASK-002, TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-004, REQ-007
- **Risk:** standard
- **Verification:** {"persist":{"kind":"test","target":"internal/app/sessions_test.go (alta en sessions.json, reinicio simulado deja estado detenido, reapertura conserva archivos y commits del worktree)"},"status":{"kind":"test","target":"internal/app/sessions_test.go (reporta dirty, archivos modificados, commits adelantados y worktree-ausente si se borró en disco)"}}
- **Acceptance:** Tras recargar `SessionStore` desde `sessions.json`, todas las sesiones guardadas pasan a estado detenida (o worktree ausente si falta la carpeta), muestran si tienen cambios sin commitear o commits respecto de `baseRef`, y reabrir una sesión detenida arranca el proceso sobre el mismo worktree y rama.
- **Scope:** ["internal/app/sessions.go", "internal/app/sessions_test.go", "internal/app/worktrees.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-005 — Eliminar sesiones y worktrees solo con confirmación explícita
- **State:** PLANNED
- **Depends on:** TASK-004
- **Owner:** chuli_worker
- **Requirements:** REQ-005, REQ-007
- **Risk:** critical
- **Verification:** {"remove":{"kind":"test","target":"internal/app/sessions_test.go (resumen previo con dirty y commits; rechazo sin force cuando hay cambios; borrado con confirmación limpia worktree y sessions.json)"},"prune":{"kind":"negative","target":"internal/app/sessions_test.go (worktree borrado fuera de la app se sanea con prune; el repo principal y rutas fuera de worktrees nunca se borran)"},"delete-review":{"kind":"review","target":"revisión independiente de confirmación de borrado y frontera de rutas en sessions.go y worktrees.go"}}
- **Acceptance:** `RemoveSummary` devuelve `dirty`, cantidad de cambios, commits sobre `baseRef` y si está corriendo; eliminar sin `force` cuando hay cambios devuelve error sin borrar; eliminar con confirmación limpia el worktree y la entrada en `sessions.json`, y un worktree ausente se sanea con `prune` sin tocar el repositorio principal.
- **Scope:** ["internal/app/sessions.go", "internal/app/sessions_test.go", "internal/app/worktrees.go", "internal/app/worktrees_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-006 — Exponer SessionsService, eventos Wails y resguardar frontera de servicios
- **State:** PLANNED
- **Depends on:** TASK-005
- **Owner:** chuli_worker
- **Requirements:** REQ-003, REQ-004, REQ-005, REQ-007, REQ-008
- **Risk:** critical
- **Verification:** {"services":{"kind":"test","target":"app/services_test.go (inventario separado de solo lectura vs SessionsService; main.go hook de cierre)"},"build":{"kind":"test","target":"cd app && go vet . && go test -count=1 . (compila módulo app con Wails sin errores)"},"readonly-boundary":{"kind":"negative","target":"app/services_test.go (agregar método fuera de inventario hace fallar TestServicesExposeNoProjectWrites)"},"boundary-review":{"kind":"review","target":"quality_reviewer independiente sobre SessionsService, ServiceShutdown y frontera de solo lectura"}}
- **Acceptance:** `SessionsService` expone crear, listar, abrir/conectar, escribir, redimensionar, detener, resumir y eliminar sesiones emitiendo eventos al frontend; `ServiceShutdown` detiene sesiones activas; `TestServicesExposeNoProjectWrites` mantiene intactos los siete servicios de solo lectura y verifica que `SessionsService` solo opera sobre worktrees en caché y `sessions.json`.
- **Scope:** ["app/services.go", "app/main.go", "app/services_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-007 — Construir pestaña Sesiones con terminal xterm y confirmaciones UI
- **State:** PLANNED
- **Depends on:** TASK-006
- **Owner:** chuli_worker
- **Requirements:** REQ-006, REQ-007, REQ-008
- **Risk:** standard
- **Verification:** {"frontend":{"kind":"test","target":"app/frontend/src/sessions.test.tsx (selector concurrente, crear sesión, degradación sin CLI, terminal xterm simulada, confirmación de borrado dirty, cambio entre proyectos sin perder sesión, confirmación de cierre)"},"bundle":{"kind":"test","target":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build"}}
- **Acceptance:** La pestaña **Sesiones** aparece por proyecto y se recorre con teclado, crea sesiones o avisa si falta un CLI, renderiza salida de `@xterm/xterm` por sesión sin mezclar proyectos, exige confirmación al eliminar con cambios sin commitear o cerrar con sesiones activas, y pasa `tsc`, Vitest y Vite build.
- **Scope:** ["app/frontend/src/Sessions.tsx", "app/frontend/src/TerminalPane.tsx", "app/frontend/src/sessions.test.tsx", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/api.ts", "app/frontend/package.json", "app/frontend/package-lock.json"]
- **Evidence:** none
- **Blocker:** none

### TASK-008 — Validar CI multiplataforma y presupuesto del paquete del perfil
- **State:** PLANNED
- **Depends on:** TASK-006, TASK-007
- **Owner:** test_engineer
- **Requirements:** REQ-008
- **Risk:** standard
- **Verification:** {"ci-gate":{"kind":"test","target":"python tests/validate_repository.py && python scripts/verify_release.py + checks de validate.yml en windows-latest, ubuntu-latest y macos-latest (chuli-go, chuli-app, security/govulncheck, structure)"}}
- **Acceptance:** Todas las suites de GitHub Actions (`chuli-go`, `chuli-app`, `security`, `structure`, `windows-installer`, `posix-installer`) pasan en los tres sistemas operativos, `govulncheck` reporta 0 vulnerabilidades conocidas y el paquete del perfil no incluye archivos de `app/`.
- **Scope:** ["scripts/verify_release.py", "tests/validate_repository.py"]
- **Evidence:** none
- **Blocker:** none

### TASK-009 — Recorrer sesiones reales en worktree aislado sobre repo de prueba
- **State:** PLANNED
- **Depends on:** TASK-008
- **Owner:** chuli_worker
- **Requirements:** REQ-009
- **Risk:** standard
- **Verification:** {"probe":{"kind":"test","target":"sonda con SessionManager + worktree real sobre repo de prueba comprobando aislamiento y limpieza sin alterar checkout principal"},"walkthrough":{"kind":"review","target":"recorrido de chuli-app.exe compilada sobre clon de prueba o AlejoPalavecino/chuli-app-entornos-demo documentado en docs/specs/chuli-app-v3.2-sesiones-recorrido.md"}}
- **Acceptance:** En `chuli-app.exe` real se detectan los CLIs presentes en la máquina, se crea una sesión en `<UserCacheDir>/chuli-app/worktrees/`, se modifica un archivo dentro de la terminal manteniendo limpio el `git status` del checkout principal, se reinicia la app reabriendo la sesión detenida con el archivo intacto, y se elimina tras confirmación explícita dejando limpio el worktree.
- **Scope:** ["docs/specs/chuli-app-v3.2-sesiones-recorrido.md"]
- **Evidence:** none
- **Blocker:** none
