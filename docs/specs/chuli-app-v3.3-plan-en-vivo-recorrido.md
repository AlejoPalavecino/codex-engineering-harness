# Recorrido de Chuli App v3.3 (Plan en vivo) en repositorio real

Registro de verificación de [`TASK-007`](../../odd/tasks/chuli-app-v3.3-plan-en-vivo.md#task-007--validar-ci-multiplataforma-sin-cgo-y-presupuesto-del-perfil) (CI multiplataforma + empaquetado portable del perfil) y [`TASK-008`](../../odd/tasks/chuli-app-v3.3-plan-en-vivo.md#task-008--validar-recorrido-real-de-plan-en-vivo-con-chuli-appexe) sobre un clon local descartable de `AlejoPalavecino/chuli-app-entornos-demo`, compilando `chuli-app.exe` y ejecutando la sonda de extremo a extremo sobre ConPTY, adaptadores y monitor en vivo.

- **Repositorio de prueba:** `https://github.com/AlejoPalavecino/chuli-app-entornos-demo` (clon local descartable `demo-clone`, sin mutar el remoto)
- **Fecha:** `2026-12-12`
- **Especificación verificada:** [Chuli App v3.3 · Plan en vivo](chuli-app-v3.3-plan-en-vivo.md) (`REQ-001`–`REQ-009`)
- **Estado actual:** completo (`DONE: 8/8`). Compilación, sonda real de extremo a extremo, CI multiplataforma (`48925574621` y `48926342486` en verde) y prueba visual interactiva en escritorio (`chuli-app.exe` sobre `WebView2`, aprobada por la persona responsable el `2026-12-13`) verificados.

---

## 1. Presupuesto, aislamiento y CI multiplataforma (`TASK-007`)

- **Paquete portable del perfil (`2.1.7`):** `chuli-profile-v2.1.7.zip` (`1.589.722` bytes comprimidos, por debajo del tope de `16 MiB` comprimido / `32 MiB` expandido / `2.048` entradas) verificado con `scripts/verify_release.py` (`verify_zip`), con **0 entradas** bajo `app/` o `internal/app/`.
- **GitHub Actions (`Validate harness`):**
  - Corrida [`48925574621`](https://github.com/AlejoPalavecino/codex-engineering-harness/actions/runs/48925574621) (`d6f6a56`): `security` (`govulncheck`, `actionlint`, `gitleaks`), `structure`, `windows-installer`, `posix-installer` (`ubuntu-latest`, `macos-latest`), `chuli-go` (`ubuntu-latest`, `windows-latest`, `macos-latest`), `chuli-app` (`ubuntu-latest`, `windows-latest`, `macos-latest`) y `release-candidate` concluyeron en `success` (`review-size` `skipped` por tratarse de push sin PR).
  - Corrida [`48926342486`](https://github.com/AlejoPalavecino/codex-engineering-harness/actions/runs/48926342486) (`7183e5a`, tras el cierre TTP de `TASK-007`): concluida en `success`.
- **Nota de `govulncheck` local:** sobre el toolchain local `go1.27.1`, `govulncheck` reportó `exit status 3` por `15` avisos de la biblioteca estándar corregidos en `go1.27.2`/`go1.27.5` (`0` llamadas vulnerables en código nuevo de v3.3); en CI, `security` con `go-version: "1.26.x"` (`check-latest: true`) pasó en `success`.

---

## 2. Compilación de `chuli-app.exe` y arranque descartable

- **Frontend embebido:** `npx tsc --noEmit && npm run build` (`vite v7.3.8`, `2.144` módulos transformados en `28.55s`, Vitest `129/129` en `12/12` archivos).
- **Binario nativo:** `CGO_ENABLED=0 go build -trimpath -buildvcs=false -o <scratch>/chuli-app.exe .` → binario de `26.110.976` bytes.
- **Instancia aislada en escritorio:** lanzada mediante `abrir-chuli-v33.cmd` con `CHULI_APP_PROJECTS`, `CHULI_APP_SESSIONS`, `CHULI_APP_WORKTREES` y `CHULI_LIVE_CODEX_DIR` apuntando a `<scratch>/probe-env`, sirviendo los assets desde WebView2 (`159.0.4402.55`) con título `Chuli` y la sesión `Sonda v3.3 Shell` precargada sobre `demo-clone`. La persona responsable probó la app en escritorio y confirmó su aprobación visual y funcional el `2026-12-13` sin alterar su configuración real ni el checkout principal.

---

## 3. Sonda real sobre clon de `chuli-app-entornos-demo` (`REQ-001`–`REQ-005`, `REQ-007`, `REQ-009`)

Ejecutada contra `<scratch>/demo-clone` con `ProjectStore`, `SessionStore`, `WorktreesRoot` y `LiveMonitor` apuntando a `<scratch>/probe-env`:

1. **Clientes detectados (`REQ-001`):** `codex`, `claude`, `agy` y `shell` todos detectados (`available: true`).
2. **Capa 1 (`Files`, `Diff`, `worktree-ttp`) sobre ConPTY real (`sess-d984287315a9`):**
   - Por stdin del PTY real (`PowerShell` en ConPTY) se creó `probe-live.txt` con contenido `PROBE_V33_OK`; además se agregaron `large.txt` (`> 80 KiB`), `sample.bin` (bytes binarios con `0x00`) y `odd/tasks/probe-v33.md` (`DONE` + `IN_PROGRESS`).
   - `LiveMonitor.LiveSnapshot` reportó `planSource: "worktree-ttp"`, `boardPath: "odd/tasks/probe-v33.md"`, `2` pasos y `4` archivos cambiados.
   - `WorktreeFileDiff`: `probe-live.txt` devolvió diff normal con `+PROBE_V33_OK` (`truncated: false`, `binary: false`); `large.txt` devolvió `truncated: true` acotado exactamente a `65.536` bytes UTF-8 válidos; `sample.bin` devolvió `binary: true` y `diff: ""`; `../README.md` fue rechazado por las guardas de ruta.
3. **Detección de decisión pendiente por heurística PTY y limpieza al escribir (`REQ-004`):**
   - Al ejecutar `Read-Host "¿Confirmar deploy? [y/N]"` en el ConPTY real y dejar transcurrir el umbral de silencio (`quietMs >= 2000`), `PendingDecisions` detectó la sesión con `source: "pty-heuristic"` y `kind: "approval"`.
   - Al responder por `Write` + `NotifyWrite`, la alerta pendiente se limpió de inmediato (`ptyClearedOnWrite: true`).
4. **Prioridad de Capa 2 (adaptador incremental Codex) y fronteras de privacidad (`REQ-003`, `REQ-007`):**
   - En la sesión `sess-c9bfdd74c175` con rollout JSONL en `CHULI_LIVE_CODEX_DIR` asociado por `cwd == worktreePath` (`update_plan` + `ask_user_question` + campo `token` de prueba), `LiveSnapshot` priorizó `planSource: "codex"` (`2` pasos) y `PendingDecisions` reportó `source: "adapter"`.
   - `sessions.json` no persistió tokens, prompts ni fragmentos de diff (`sessionsJSONClean: true`), y tanto `git status --porcelain` como `HEAD` de `<scratch>/demo-clone` permanecieron intactos (`mainCheckoutStatusSame: true`, `mainCheckoutHeadSame: true`).

---

## 4. Checklist por requisito

| Requisito | Estado | Evidencia verificada |
| --- | --- | --- |
| `REQ-001` | Cumplido | `list` de `4` archivos cambiados, diff normal `+PROBE_V33_OK`, `large.txt` truncado en `65.536` bytes UTF-8, `sample.bin` (`binary: true`), escape `../README.md` rechazado y `demo-clone` intacto (`live_worktree_test.go` + sonda). |
| `REQ-002` | Cumplido | Respaldo `worktree-ttp` proyectando `odd/tasks/probe-v33.md` (`2` pasos) y estado explícito sin pasos (`live_worktree_test.go`, `sessions_live.test.tsx` + sonda). |
| `REQ-003` | Cumplido | Adaptadores incrementales por offset (`live_adapters_test.go`), prioridad `planSource: "codex"` sobre `worktree-ttp`, modo `degraded` y exclusión de credenciales/`sessions.json`. |
| `REQ-004` | Cumplido | Detección `adapter` y `pty-heuristic` (`approval`, `quietMs >= 2000`), limpieza inmediata en `Write`/`Output`/`Exit` (`live_monitor_test.go` + sonda) y salto al foco de `@xterm/xterm` sin inyección (`sessions_live.test.tsx`). |
| `REQ-005` | Cumplido | `LiveMonitor` activo solo con sesiones corriendo, eventos coalescidos `sessions:live` y parada limpia en `ServiceShutdown` (`services_test.go`). |
| `REQ-006` | Cumplido | Panel plegable `Plan | Archivos` con estado texto+símbolo, aviso `degraded`, visor diff seguro y acceso global **Decisiones** en barra lateral (`sessions_live.test.tsx` + UI compilada). |
| `REQ-007` | Cumplido | 7 servicios de solo lectura sin cambios y auditoría `quality_reviewer` `VERIFIED` en Ronda 2 sobre `SessionsService` (`app/services_test.go`). |
| `REQ-008` | Cumplido | CI `48925574621` y `48926342486` en verde multiplataforma (`windows-latest`, `ubuntu-latest`, `macos-latest`) sin `cgo` + `chuli-profile-v2.1.7.zip` con `0` rutas `app/`/`internal/app/`. |
| `REQ-009` | Cumplido | Sonda real automatizada sobre `demo-clone` (`worktree-ttp`, diff normal/truncado/binario, `pty-heuristic` y capa 2 `codex` sin mutar el checkout principal) + prueba interactiva en `chuli-app.exe` (`WebView2`) aprobada en escritorio el `2026-12-13`. |
