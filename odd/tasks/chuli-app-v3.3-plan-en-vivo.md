# Feature: Chuli App v3.3 · Plan en vivo

- **Spec:** docs/specs/chuli-app-v3.3-plan-en-vivo.md
- **Design:** docs/specs/chuli-app-v3.3-plan-en-vivo.md#4-diseño-técnico-preliminar-y-plan-por-cortes
- **Approval:** approved
- **Evidence mode:** quality-v1
- **Trace mode:** requirements-v1

> Relevamiento R2 del 2026-12-11: la persona responsable aprobó las decisiones `P1`–`P4`, la especificación (`docs/specs/chuli-app-v3.3-plan-en-vivo.md`), la creación del issue #123 (`status:approved`) y autorizó la ejecución el 2026-12-11.
> Criterio de `Scope`: las tareas no incluyen la especificación compartida ni la hoja de ruta, pero sí el código compartido que modifica cada unidad.

## Especificacion

- **REQ-001:** docs/specs/chuli-app-v3.3-plan-en-vivo.md#req-001--archivos-tocados-y-diff-de-solo-lectura-en-el-worktree-capa-1-universal
- **REQ-002:** docs/specs/chuli-app-v3.3-plan-en-vivo.md#req-002--proyección-de-tableros-ttp-del-worktree-como-respaldo-de-plan
- **REQ-003:** docs/specs/chuli-app-v3.3-plan-en-vivo.md#req-003--adaptadores-incrementales-de-solo-lectura-por-cliente-codex-claude-code-agy-cli
- **REQ-004:** docs/specs/chuli-app-v3.3-plan-en-vivo.md#req-004--detección-de-decisiones-pendientes-y-bandeja-global-asep
- **REQ-005:** docs/specs/chuli-app-v3.3-plan-en-vivo.md#req-005--monitor-periódico-acotado-en-backend-y-eventos-wails-en-tiempo-real
- **REQ-006:** docs/specs/chuli-app-v3.3-plan-en-vivo.md#req-006--panel-lateral-plan--archivos-y-bandeja-global-en-ui-fósforo-refinado
- **REQ-007:** docs/specs/chuli-app-v3.3-plan-en-vivo.md#req-007--frontera-de-seguridad-privacidad-y-solo-lectura-intacta-criticidad-c
- **REQ-008:** docs/specs/chuli-app-v3.3-plan-en-vivo.md#req-008--compilación-multiplataforma-sin-cgo-e-independencia-del-perfil
- **REQ-009:** docs/specs/chuli-app-v3.3-plan-en-vivo.md#req-009--validación-end-to-end-sobre-entorno-real

## Seguimiento Git

- **Issue:** #123 (`status:approved`, `type:feature`).
- **Estrategia:** PR inicial con roadmap v3.2 + especificación aprobada v3.3 + este tablero; luego cortes acotados por unidad (`<= 400` líneas de autoría cuando sea divisible sin romper verificación).

## Tasks

### TASK-001 — Listar archivos cambiados, diff seguro y respaldo TTP del worktree
- **State:** PLANNED
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001, REQ-002, REQ-007
- **Risk:** critical
- **Verification:** {"worktree-diff":{"kind":"test","target":"internal/app/live_worktree_test.go (archivos M/A/D/?, diff unificado y untracked truncado a 64 KiB UTF-8, binario sin bytes y proyección odd/tasks/*.md)"},"guards":{"kind":"negative","target":"internal/app/live_worktree_test.go (rechazo de escapes .., rutas absolutas, .git, enlaces/junctions, prefijos - y trampa core.fsmonitor)"},"diff-review":{"kind":"review","target":"revisión independiente de fronteras de rutas, truncado seguro y solo lectura en internal/app/live_worktree.go"}}
- **Acceptance:** `ListWorktreeChanges` lista archivos modificados y untracked con `core.fsmonitor=false --no-optional-locks`; `ReadWorktreeFileDiff` rechaza escapes o enlaces externos y devuelve diff truncado a `64 KiB` válido en UTF-8 o `binary: true`; `ReadWorktreeTTPPlan` proyecta tareas del worktree sin alterar el checkout principal.
- **Scope:** ["internal/app/live_worktree.go", "internal/app/live_worktree_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-002 — Adaptadores incrementales de solo lectura por cliente CLI
- **State:** PLANNED
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-003, REQ-007
- **Risk:** standard
- **Verification:** {"adapters":{"kind":"test","target":"internal/app/live_adapters_test.go (lectura incremental por offset de Codex, Claude Code y AGY CLI asociados por cwd con pasos y decisiones pendientes)"},"degraded":{"kind":"negative","target":"internal/app/live_adapters_test.go (líneas JSONL incompletas o esquemas desconocidos degradan a sourceStatus degraded sin abortar y jamás leen archivos de credenciales)"}}
- **Acceptance:** Los adaptadores leen incrementalmente desde el último offset archivos JSONL de Codex, Claude Code y AGY CLI cuyo `cwd` coincide con `worktreePath`, devuelven foco, pasos y preguntas pendientes sin acceder a credenciales y degradan a `sourceStatus: "degraded"` ante líneas inválidas o desconocidas.
- **Scope:** ["internal/app/live_adapters.go", "internal/app/live_adapters_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-003 — Coordinar LiveMonitor, decisiones pendientes y limpieza al actuar
- **State:** PLANNED
- **Depends on:** TASK-001, TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-004, REQ-005
- **Risk:** standard
- **Verification:** {"monitor":{"kind":"test","target":"internal/app/live_monitor_test.go (fusión adaptador + respaldo worktree-ttp, emisión solo cuando cambia el estado y detención limpia de timers en Close)"},"decisions":{"kind":"test","target":"internal/app/live_monitor_test.go (detección por señal estructurada o heurística ANSI-stripped con quietMs >= 2000 y limpieza al escribir por Write o terminar la sesión)"}}
- **Acceptance:** `LiveMonitor` combina Capa 1 y Capa 2 priorizando adaptador y cayendo a `worktree-ttp`, detecta decisiones pendientes por evento explícito o tras `quietMs >= 2000` sobre cola PTY sin ANSI, limpia alertas cuando la sesión recibe `Write` o termina, y detiene sus timers al cerrar.
- **Scope:** ["internal/app/live_monitor.go", "internal/app/live_monitor_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-004 — Exponer LiveSnapshot, WorktreeFileDiff, PendingDecisions y evento sessions:live
- **State:** PLANNED
- **Depends on:** TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-005, REQ-007, REQ-008
- **Risk:** critical
- **Verification:** {"services":{"kind":"test","target":"app/services_test.go (lectura LiveSnapshot, WorktreeFileDiff, PendingDecisions y emisión de sessions:live con limpieza en ServiceShutdown)"},"readonly-boundary":{"kind":"negative","target":"app/services_test.go (inventario cerrado separa los 7 servicios de solo lectura y solo agrega lecturas en SessionsService)"},"boundary-review":{"kind":"review","target":"quality_reviewer independiente sobre fronteras de lectura en app/services.go y app/services_test.go"}}
- **Acceptance:** `SessionsService` expone `LiveSnapshot`, `WorktreeFileDiff` y `PendingDecisions` en solo lectura y emite `sessions:live` mientras hay sesiones activas; `TestServicesExposeNoProjectWrites` mantiene intactos los siete servicios de solo lectura y verifica la lista cerrada actualizada.
- **Scope:** ["app/services.go", "app/services_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-005 — Panel lateral plegable Plan | Archivos y visor diff en Sesiones
- **State:** PLANNED
- **Depends on:** TASK-004
- **Owner:** chuli_worker
- **Requirements:** REQ-006, REQ-007
- **Risk:** standard
- **Verification:** {"inspector":{"kind":"test","target":"app/frontend/src/sessions_live.test.tsx (plegar/expandir panel Plan | Archivos, estados textuales+símbolo, visor diff truncado o binario y aislamiento entre proyectos)"},"bundle":{"kind":"test","target":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build"}}
- **Acceptance:** La pestaña **Sesiones** muestra un panel lateral plegable `Plan | Archivos` con fuente/estado textual+símbolo en **Plan** y lista de cambios + visor diff solo lectura en **Archivos** (indicando `truncado` o `binario`), sin perder aislamiento entre proyectos ni fallar `tsc`/Vitest/build.
- **Scope:** ["app/frontend/src/api.ts", "app/frontend/src/LiveInspector.tsx", "app/frontend/src/Sessions.tsx", "app/frontend/src/App.css"]
- **Evidence:** none
- **Blocker:** none

### TASK-006 — Bandeja global Decisiones con salto al foco de terminal
- **State:** PLANNED
- **Depends on:** TASK-005
- **Owner:** chuli_worker
- **Requirements:** REQ-004, REQ-006, REQ-008
- **Risk:** standard
- **Verification:** {"inbox":{"kind":"test","target":"app/frontend/src/sessions_live.test.tsx (badge numérico global en barra lateral, listado de decisiones pendientes y clic salta al proyecto/sesión enfocando TerminalPane sin llamar Write)"},"bundle":{"kind":"test","target":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build"}}
- **Acceptance:** La barra lateral izquierda muestra el acceso **Decisiones** con el contador de sesiones pendientes y al elegir un ítem navega al proyecto y sesión correspondientes enfocando `@xterm/xterm` sin escribir bytes automáticamente en el PTY.
- **Scope:** ["app/frontend/src/DecisionsInbox.tsx", "app/frontend/src/TerminalPane.tsx", "app/frontend/src/App.tsx", "app/frontend/src/sessions_live.test.tsx"]
- **Evidence:** none
- **Blocker:** none

### TASK-007 — Validar CI multiplataforma sin cgo y presupuesto del perfil
- **State:** PLANNED
- **Depends on:** TASK-004, TASK-006
- **Owner:** test_engineer
- **Requirements:** REQ-008
- **Risk:** standard
- **Verification:** {"ci-gate":{"kind":"test","target":"python tests/validate_repository.py && package_release.py profile + verify_release.py + checks de validate.yml en windows-latest, ubuntu-latest y macos-latest"}}
- **Acceptance:** Todos los jobs de `validate.yml` (`chuli-go`, `chuli-app`, `security` con `govulncheck`, `structure`, `windows-installer`, `posix-installer`, `release-candidate`) pasan en los tres sistemas operativos y el paquete del perfil excluye `app/` e `internal/app/`.
- **Scope:** ["scripts/verify_release.py", "tests/validate_repository.py"]
- **Evidence:** none
- **Blocker:** none

### TASK-008 — Validar recorrido real de Plan en vivo con chuli-app.exe
- **State:** PLANNED
- **Depends on:** TASK-007
- **Owner:** chuli_worker
- **Requirements:** REQ-009
- **Risk:** standard
- **Verification:** {"probe":{"kind":"test","target":"sonda real sobre clon descartable verificando archivos tocados, diff truncado, respaldo TTP y detección de decisión pendiente sin alterar checkout principal"},"walkthrough":{"kind":"review","target":"recorrido documentado con chuli-app.exe compilada sobre repo de prueba en docs/specs/chuli-app-v3.3-plan-en-vivo-recorrido.md"}}
- **Acceptance:** En `chuli-app.exe` real sobre un proyecto aislado se ven los archivos cambiados y diff del worktree sin ensuciar el checkout principal, se actualiza el panel `Plan` y la bandeja **Decisiones** salta al foco de `@xterm/xterm` sin inyectar teclas, registrado en `docs/specs/chuli-app-v3.3-plan-en-vivo-recorrido.md`.
- **Scope:** ["docs/specs/chuli-app-v3.3-plan-en-vivo-recorrido.md"]
- **Evidence:** none
- **Blocker:** none
