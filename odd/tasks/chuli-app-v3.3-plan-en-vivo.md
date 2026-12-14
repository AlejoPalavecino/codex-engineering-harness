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
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001, REQ-002, REQ-007
- **Risk:** critical
- **Verification:** {"worktree-diff":{"kind":"test","target":"internal/app/live_worktree_test.go (archivos M/A/D/?, diff unificado y untracked truncado a 64 KiB UTF-8, binario sin bytes y proyección odd/tasks/*.md)"},"guards":{"kind":"negative","target":"internal/app/live_worktree_test.go (rechazo de escapes .., rutas absolutas, .git, enlaces/junctions, prefijos - y trampa core.fsmonitor)"},"diff-review":{"kind":"review","target":"revisión independiente de fronteras de rutas, truncado seguro y solo lectura en internal/app/live_worktree.go"}}
- **Acceptance:** `ListWorktreeChanges` lista archivos modificados y untracked con `core.fsmonitor=false --no-optional-locks`; `ReadWorktreeFileDiff` rechaza escapes o enlaces externos y devuelve diff truncado a `64 KiB` válido en UTF-8 o `binary: true`; `ReadWorktreeTTPPlan` proyecta tareas del worktree sin alterar el checkout principal.
- **Scope:** ["internal/app/live_worktree.go", "internal/app/live_worktree_test.go"]
- **Evidence:** {"candidate":"sha256:f92601968da68fa4a79a12e90c11acc73bb55b050409dd55facbc400073534d2","runs":{"diff-review":{"status":"passed","command":"quality_reviewer independiente (Ronda 1 CHANGES_REQUESTED -> Ronda 2 VERIFIED) sobre internal/app/live_worktree.go e internal/app/live_worktree_test.go","observed_at":"2026-12-11T22:04:40Z","version":"quality_reviewer","result":"Veredicto VERIFIED en Ronda 2 tras corregir los 5 hallazgos de Ronda 1 (looksLikeBinaryDiff solo en headers antes de @@, propagacion de cancelacion/timeout en runGitDiffBounded, rechazo de .git case-insensitive/anidado/enlace y filtrado de junctions en ListWorktreeChanges). Re-ejecucion independiente: 15.154s PASS, go vet OK, cross-compile linux/darwin OK y validate_repository.py OK."},"worktree-diff":{"status":"passed","command":"CGO_ENABLED=0 go test -v -count=1 ./internal/app -run 'TestLiveWorktreeListChangesAndDiff|TestLiveWorktreeTTPPlanFallback'","observed_at":"2026-12-11T22:04:40Z","version":"go1.27.1 windows/amd64","result":"RED previo por ausencia de ListWorktreeChanges/ReadWorktreeFileDiff/ReadWorktreeTTPPlan. GREEN: cubre cambios M/A/D/? (incluyendo espacios), diff trackeado y untracked > 64 KiB truncado en limite UTF-8 valido, deteccion binaria sin falso positivo ante texto de hunk y respaldo odd/tasks/*.md sin mutar el checkout principal."},"guards":{"status":"passed","command":"CGO_ENABLED=0 go test -v -count=1 ./internal/app -run 'TestLiveWorktreeSecurityGuards'","observed_at":"2026-12-11T22:04:40Z","version":"go1.27.1 windows/amd64","result":"GREEN: rechaza .., rutas absolutas, .git/.GIT/.git./sub/.git/config, prefijos -, NUL, junctions externos y .git como enlace; neutraliza trampas armadas core.fsmonitor, diff.external y diff.*.textconv; verifica propagacion de contexto cancelado; compilacion cruzada sin cgo OK para windows/linux/darwin."}}}
- **Blocker:** none

### TASK-002 — Adaptadores incrementales de solo lectura por cliente CLI
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-003, REQ-007
- **Risk:** standard
- **Verification:** {"adapters":{"kind":"test","target":"internal/app/live_adapters_test.go (lectura incremental por offset de Codex, Claude Code y AGY CLI asociados por cwd con pasos y decisiones pendientes)"},"degraded":{"kind":"negative","target":"internal/app/live_adapters_test.go (líneas JSONL incompletas o esquemas desconocidos degradan a sourceStatus degraded sin abortar y jamás leen archivos de credenciales)"}}
- **Acceptance:** Los adaptadores leen incrementalmente desde el último offset archivos JSONL de Codex, Claude Code y AGY CLI cuyo `cwd` coincide con `worktreePath`, devuelven foco, pasos y preguntas pendientes sin acceder a credenciales y degradan a `sourceStatus: "degraded"` ante líneas inválidas o desconocidas.
- **Scope:** ["internal/app/live_adapters.go", "internal/app/live_adapters_test.go"]
- **Evidence:** {"candidate":"sha256:407f444be4439117589a52b4068e7ae98ebc6a87cac58eccfa4e6f87f7fd4d9f","runs":{"adapters":{"status":"passed","command":"CGO_ENABLED=0 go test -v -count=1 ./internal/app -run TestLiveAdapter","observed_at":"2026-12-11T22:36:48Z","version":"go1.27.1 windows/amd64","result":"RED previo por ausencia de NewLiveAdapterReader/LiveAdapterConfig/AdapterStatusActive. GREEN: TestLiveAdaptersIncrementalCodexClaudeAndAGY PASS (Codex rollout, Claude Code TodoWrite/AskUserQuestion, AGY transcript.jsonl update_steps/update_focus/ask_question con truncado ANSI/UTF-8 <= 200 runas y unavailable para shell/directorios ausentes). gofmt limpio, go vet OK, cross-compile CGO_ENABLED=0 linux/amd64, darwin/arm64 y windows/amd64 OK, validate_repository.py OK."},"degraded":{"status":"passed","command":"CGO_ENABLED=0 go test -v -count=1 ./internal/app -run TestLiveAdaptersDegradedAndCredentialGuards","observed_at":"2026-12-11T22:36:48Z","version":"go1.27.1 windows/amd64","result":"GREEN: TestLiveAdaptersDegradedAndCredentialGuards PASS (l\u00edneas JSONL corruptas, fragmentos incompletos al EOF que recuperan al completarse con newline y esquemas desconocidos degradan a sourceStatus degraded preservando pasos previos; auth.json, .credentials.json, auth.jsonl, secret-token.jsonl, oauth-token.jsonl y junctions/symlinks externos jam\u00e1s se leen)."}}}
- **Blocker:** none

### TASK-003 — Coordinar LiveMonitor, decisiones pendientes y limpieza al actuar
- **State:** DONE
- **Depends on:** TASK-001, TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-004, REQ-005
- **Risk:** standard
- **Verification:** {"monitor":{"kind":"test","target":"internal/app/live_monitor_test.go (fusión adaptador + respaldo worktree-ttp, emisión solo cuando cambia el estado y detención limpia de timers en Close)"},"decisions":{"kind":"test","target":"internal/app/live_monitor_test.go (detección por señal estructurada o heurística ANSI-stripped con quietMs >= 2000 y limpieza al escribir por Write o terminar la sesión)"}}
- **Acceptance:** `LiveMonitor` combina Capa 1 y Capa 2 priorizando adaptador y cayendo a `worktree-ttp`, detecta decisiones pendientes por evento explícito o tras `quietMs >= 2000` sobre cola PTY sin ANSI, limpia alertas cuando la sesión recibe `Write` o termina, y detiene sus timers al cerrar.
- **Scope:** ["internal/app/live_monitor.go", "internal/app/live_monitor_test.go"]
- **Evidence:** {"candidate":"sha256:3eaac18f6c69fb54cbc5c0d29175d6b578f0557626814381f36917c6678daa75","runs":{"monitor":{"status":"passed","command":"CGO_ENABLED=0 go test -v -count=1 ./internal/app -run TestLiveMonitorFusionCoalescingAndClose","observed_at":"2026-12-12T00:25:19Z","version":"go1.27.1 windows/amd64","result":"RED previo por ausencia de LiveMonitor/LiveMonitorConfig/LiveEventPayload. GREEN: TestLiveMonitorFusionCoalescingAndClose PASS (8.76s): fusiona Capa 1 (worktree-ttp + archivos cambiados) y prioriza Capa 2 (adaptador Codex activo), deduplica emisiones en reposo por hash sem\u00e1ntico, detiene el poller al salir la \u00faltima sesi\u00f3n activa y Close es idempotente sin emitir tras cierre. gofmt limpio, go vet OK, cross-compile CGO_ENABLED=0 linux/amd64, darwin/arm64 y windows/amd64 OK, validate_repository.py OK."},"decisions":{"status":"passed","command":"CGO_ENABLED=0 go test -v -count=1 ./internal/app -run TestLiveMonitorPendingDecisionsAndClearing","observed_at":"2026-12-12T00:25:19Z","version":"go1.27.1 windows/amd64","result":"GREEN: TestLiveMonitorPendingDecisionsAndClearing PASS (8.52s): detecta se\u00f1ales estructuradas del adaptador con precedencia sobre pty-heuristic, exige quietMs >= 2000 en cola PTY sin ANSI antes de emitir, preserva DetectedAt estable, limpia alertas inmediatamente al llamar NotifyOutput/NotifyWrite/NotifyExit sin resurrecci\u00f3n prematura, limpia estado al llamar NotifyRemoved y delega WorktreeFileDiff rechazando escapes ../."}}}
- **Blocker:** none

### TASK-004 — Exponer LiveSnapshot, WorktreeFileDiff, PendingDecisions y evento sessions:live
- **State:** DONE
- **Depends on:** TASK-003
- **Owner:** chuli_worker
- **Requirements:** REQ-005, REQ-007, REQ-008
- **Risk:** critical
- **Verification:** {"services":{"kind":"test","target":"app/services_test.go (lectura LiveSnapshot, WorktreeFileDiff, PendingDecisions y emisión de sessions:live con limpieza en ServiceShutdown)"},"readonly-boundary":{"kind":"negative","target":"app/services_test.go (inventario cerrado separa los 7 servicios de solo lectura y solo agrega lecturas en SessionsService)"},"boundary-review":{"kind":"review","target":"quality_reviewer independiente sobre fronteras de lectura en app/services.go y app/services_test.go"}}
- **Acceptance:** `SessionsService` expone `LiveSnapshot`, `WorktreeFileDiff` y `PendingDecisions` en solo lectura y emite `sessions:live` mientras hay sesiones activas; `TestServicesExposeNoProjectWrites` mantiene intactos los siete servicios de solo lectura y verifica la lista cerrada actualizada.
- **Scope:** ["app/services.go", "app/services_test.go"]
- **Evidence:** {"candidate":"sha256:7ca58a08e9e9c59bcd9aff2cdda5b1ad984bd496cd9c607cedf01cc95e4502cd","runs":{"services":{"status":"passed","command":"CGO_ENABLED=0 go test -v -count=1 ./... (en app/)","observed_at":"2026-12-12T00:39:44Z","version":"go1.27.1 windows/amd64","result":"RED previo por ausencia de newSessionsServiceWithLiveConfig/SessionLiveEvent. GREEN: TestSessionsServiceLiveEndpointsAndEvents PASS (6.55s; re-ejecuci\u00f3n independiente 5.73s) cubriendo LiveSnapshot, WorktreeFileDiff (incluyendo rechazo ../escape), PendingDecisions, emisi\u00f3n de sessions:live, limpieza en Write, ciclo Stop/Open/Remove con RemovedSessionIDs, aislamiento de sessions.json y apagado limpio en ServiceShutdown con decisi\u00f3n activa."},"readonly-boundary":{"status":"passed","command":"CGO_ENABLED=0 go test -v -count=1 ./... -run TestServicesExposeNoProjectWrites (en app/)","observed_at":"2026-12-12T00:39:44Z","version":"go1.27.1 windows/amd64","result":"PASS (0.00s): los 7 servicios de solo lectura e inventario serviceInventory siguen intactos y sin m\u00e9todos mutantes; sessionsServiceInventory registra \u00fanicamente LiveSnapshot, WorktreeFileDiff y PendingDecisions en solo lectura; &SessionsService{} y ctx cancelado fallan/degradan de forma segura."},"boundary-review":{"status":"passed","command":"quality_reviewer independiente (Ronda 1 CHANGES_REQUESTED -> Ronda 2 VERIFIED) sobre app/services.go y app/services_test.go","observed_at":"2026-12-12T00:39:44Z","version":"quality_reviewer","result":"VERIFIED en Ronda 2 tras corregir ambos hallazgos de Ronda 1 (corte temprano ante ctx.Err() en LiveSnapshot/WorktreeFileDiff y cobertura de &SessionsService{}, ctx cancelado, sessions.json sin transcripts/tokens y ServiceShutdown con PendingDecision activa). DAG de locks verificado sin ciclos AB-BA; re-ejecuci\u00f3n independiente go test 8.829s PASS, go vet windows/amd64 y -tags purego linux/darwin OK, validate_repository.py OK."}}}
- **Blocker:** none

### TASK-005 — Panel lateral plegable Plan | Archivos y visor diff en Sesiones
- **State:** DONE
- **Depends on:** TASK-004
- **Owner:** chuli_worker
- **Requirements:** REQ-006, REQ-007
- **Risk:** standard
- **Verification:** {"inspector":{"kind":"test","target":"app/frontend/src/sessions_live.test.tsx (plegar/expandir panel Plan | Archivos, estados textuales+símbolo, visor diff truncado o binario y aislamiento entre proyectos)"},"bundle":{"kind":"test","target":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build"}}
- **Acceptance:** La pestaña **Sesiones** muestra un panel lateral plegable `Plan | Archivos` con fuente/estado textual+símbolo en **Plan** y lista de cambios + visor diff solo lectura en **Archivos** (indicando `truncado` o `binario`), sin perder aislamiento entre proyectos ni fallar `tsc`/Vitest/build.
- **Scope:** ["app/frontend/src/api.ts", "app/frontend/src/LiveInspector.tsx", "app/frontend/src/Sessions.tsx", "app/frontend/src/App.css"]
- **Evidence:** {"candidate":"sha256:f2292365c0e2bfcab2d795984161f5496bbabaa0d83f5a15fede5ccead951a44","runs":{"inspector":{"status":"passed","command":"cd app/frontend && npx vitest run src/sessions_live.test.tsx","observed_at":"2026-12-12T03:05:13Z","version":"vitest 3.2.7","result":"RED previo por ausencia de bot\u00f3n Plan | Archivos e LiveInspector. GREEN: 3/3 pruebas PASS (601ms) cubriendo plegar/expandir con persistencia en localStorage, estados textuales+s\u00edmbolo, modo degradado, visor diff solo lectura (truncado 64 KiB, texto plano seguro sin script y binario) y aislamiento por proyecto/sesi\u00f3n en onLive."},"bundle":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build && python tests/validate_repository.py","observed_at":"2026-12-12T03:05:13Z","version":"vitest 3.2.7 / vite build","result":"tsc --noEmit exit 0; Vitest 12/12 archivos y 128/128 pruebas PASS en 7.73s (incluidas sessions.test.tsx 3/3 y sessions_live.test.tsx 3/3); npm run build OK en 23.11s; validate_repository.py OK (6 agents, 25 skills)."}}}
- **Blocker:** none

### TASK-006 — Bandeja global Decisiones con salto al foco de terminal
- **State:** DONE
- **Depends on:** TASK-005
- **Owner:** chuli_worker
- **Requirements:** REQ-004, REQ-006, REQ-008
- **Risk:** standard
- **Verification:** {"inbox":{"kind":"test","target":"app/frontend/src/sessions_live.test.tsx (badge numérico global en barra lateral, listado de decisiones pendientes y clic salta al proyecto/sesión enfocando TerminalPane sin llamar Write)"},"bundle":{"kind":"test","target":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build"}}
- **Acceptance:** La barra lateral izquierda muestra el acceso **Decisiones** con el contador de sesiones pendientes y al elegir un ítem navega al proyecto y sesión correspondientes enfocando `@xterm/xterm` sin escribir bytes automáticamente en el PTY.
- **Scope:** ["app/frontend/src/DecisionsInbox.tsx", "app/frontend/src/TerminalPane.tsx", "app/frontend/src/App.tsx", "app/frontend/src/sessions_live.test.tsx"]
- **Evidence:** {"candidate":"sha256:ea5a009baf145c525e565bc575121aa2f8b8463c71d4457fd3bdd91c8f9cc309","runs":{"inbox":{"status":"passed","command":"cd app/frontend && npx vitest run src/sessions_live.test.tsx","observed_at":"2026-12-12T03:12:50Z","version":"vitest 3.2.7","result":"RED previo por ausencia de bot\u00f3n Decisiones en barra lateral. GREEN: 4/4 pruebas PASS en src/sessions_live.test.tsx (1044ms) verificando contador global de decisiones pendientes en barra lateral, listado multi-proyecto sanitizado contra HTML, salto directo al proyecto/sesi\u00f3n/TerminalPane con focus() sin llamar SessionsApi.write (ASEP) y retorno a 0 al limpiarse las pendientes."},"bundle":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build && python tests/validate_repository.py","observed_at":"2026-12-12T03:12:50Z","version":"vitest 3.2.7 / vite build","result":"tsc --noEmit exit 0; Vitest 12/12 archivos y 129/129 pruebas PASS en 8.63s (App.test.tsx 6/6 823ms, sessions.test.tsx 3/3 1752ms, sessions_live.test.tsx 4/4 1044ms); npm run build OK en 23.34s; validate_repository.py OK (6 agents, 25 skills)."}}}
- **Blocker:** none

### TASK-007 — Validar CI multiplataforma sin cgo y presupuesto del perfil
- **State:** DONE
- **Depends on:** TASK-004, TASK-006
- **Owner:** test_engineer
- **Requirements:** REQ-008
- **Risk:** standard
- **Verification:** {"ci-gate":{"kind":"test","target":"python tests/validate_repository.py && package_release.py profile + verify_release.py + checks de validate.yml en windows-latest, ubuntu-latest y macos-latest"}}
- **Acceptance:** Todos los jobs de `validate.yml` (`chuli-go`, `chuli-app`, `security` con `govulncheck`, `structure`, `windows-installer`, `posix-installer`, `release-candidate`) pasan en los tres sistemas operativos y el paquete del perfil excluye `app/` e `internal/app/`.
- **Scope:** ["scripts/verify_release.py", "tests/validate_repository.py"]
- **Evidence:** {"candidate":"sha256:cdd0ba9b80e1191f0aa5d0415d9ce46c4cf37e3f88a8339a7a626e4231c45caa","runs":{"ci-gate":{"status":"passed","command":"gh run watch 48925574621 --exit-status + espejo local CI (gofmt, go test ./..., app go test, npm test && npm run build, validate_repository.py, unittest, package_release.py + verify_release.py)","observed_at":"2026-12-12T03:38:49Z","version":"GitHub Actions run 48925574621 (commit d6f6a56)","result":"Run https://github.com/AlejoPalavecino/codex-engineering-harness/actions/runs/48925574621: security=success (govulncheck, actionlint, gitleaks con Go 1.26.x parchado), structure=success, windows-installer=success, posix-installer(ubuntu-latest,macos-latest)=success, chuli-go(ubuntu-latest,windows-latest,macos-latest)=success, chuli-app(ubuntu-latest,windows-latest,macos-latest)=success, release-candidate=success, review-size=skipped (push sin PR). Espejo local en verde: gofmt limpio; app go test 9.969s PASS; frontend Vitest 129/129 PASS + vite build 24.07s; validate_repository.py OK; unittest 129 tests OK (3 skipped); chuli-profile-v2.1.7.zip = 1589722 bytes verificado con verify_release.verify_zip excluyendo app/ e internal/app/; raiz go test ./... PASS (cmd/chuli, internal/app, internal/eval, internal/integrations, internal/manager, internal/tui). Nota: govulncheck local con go1.27.1 reporta 15 CVEs de stdlib corregidas en parches posteriores; validado en CI."}}}
- **Blocker:** none

### TASK-008 — Validar recorrido real de Plan en vivo con chuli-app.exe
- **State:** DONE
- **Depends on:** TASK-007
- **Owner:** chuli_worker
- **Requirements:** REQ-009
- **Risk:** standard
- **Verification:** {"probe":{"kind":"test","target":"sonda real sobre clon descartable verificando archivos tocados, diff truncado, respaldo TTP y detección de decisión pendiente sin alterar checkout principal"},"walkthrough":{"kind":"review","target":"recorrido documentado con chuli-app.exe compilada sobre repo de prueba en docs/specs/chuli-app-v3.3-plan-en-vivo-recorrido.md"}}
- **Acceptance:** En `chuli-app.exe` real sobre un proyecto aislado se ven los archivos cambiados y diff del worktree sin ensuciar el checkout principal, se actualiza el panel `Plan` y la bandeja **Decisiones** salta al foco de `@xterm/xterm` sin inyectar teclas, registrado en `docs/specs/chuli-app-v3.3-plan-en-vivo-recorrido.md`.
- **Scope:** ["docs/specs/chuli-app-v3.3-plan-en-vivo-recorrido.md"]
- **Evidence:** {"candidate":"sha256:f1dfc7f78fd2e3fcc8fd49614710b4642bcfa3e97f10aa9d3436739eaa41a212","runs":{"probe":{"status":"passed","command":"CGO_ENABLED=0 go run ./cmd/chuli-v33-probe <scratch>/demo-clone <scratch>/probe-env (eliminando cmd/chuli-v33-probe al finalizar)","observed_at":"2026-12-12T03:50:41Z","version":"go1.27.1 windows/amd64","result":"Sonda real PASS sobre clon descartable de AlejoPalavecino/chuli-app-entornos-demo: clientes codex/claude/agy/shell detectados; ConPTY real con worktree-ttp (2 pasos, 4 archivos cambiados); diff normal +PROBE_V33_OK, large.txt truncado en 65536 bytes UTF-8 v\u00e1lidos, sample.bin binario vac\u00edo, escape ../README.md rechazado; pty-heuristic approval tras Read-Host con quietMs >= 2000 limpiado al responder; capa 2 rollout codex priorizada sobre worktree-ttp; sessions.json sin tokens/prompts/diffs y checkout principal intacto (mainCheckoutStatusSame=true, mainCheckoutHeadSame=true)."},"walkthrough":{"status":"passed","command":"Compilaci\u00f3n chuli-app.exe (26110976 bytes, frontend vite 2144 m\u00f3dulos 28.55s) + prueba interactiva aislada en escritorio (abrir-chuli-v33.cmd sobre WebView2 159.0.4402.55) + docs/specs/chuli-app-v3.3-plan-en-vivo-recorrido.md","observed_at":"2026-12-14T01:18:50Z","version":"chuli-app.exe / WebView2 159.0.4402.55","result":"Recorrido documentado en docs/specs/chuli-app-v3.3-plan-en-vivo-recorrido.md sin rutas personales (validate_repository.py OK). La persona responsable prob\u00f3 en escritorio la instancia aislada sobre demo-clone y confirm\u00f3 aprobaci\u00f3n el 2026-12-13."}}}
- **Blocker:** none
