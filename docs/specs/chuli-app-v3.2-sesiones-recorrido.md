# Recorrido de Chuli App v3.2 (Sesiones de agente) en repositorio real

Registro de verificación de [`TASK-008`](../../odd/tasks/chuli-app-v3.2-sesiones.md#task-008--validar-ci-multiplataforma-y-presupuesto-del-paquete-del-perfil) (CI multiplataforma + empaquetado portable del perfil) y [`TASK-009`](../../odd/tasks/chuli-app-v3.2-sesiones.md#task-009--recorrer-sesiones-reales-en-worktree-aislado-sobre-repo-de-prueba) sobre un clon local descartable del repositorio real conservado para pruebas, con compilación de `chuli-app.exe` y sonda real de `SessionManager` + PTY.

- **Repositorio de prueba:** `https://github.com/AlejoPalavecino/chuli-app-entornos-demo` (clon local descartable, sin mutar el remoto)
- **Fecha:** `2026-12-11`
- **Especificación verificada:** [Chuli App v3.2 · Sesiones de agente](chuli-app-v3.2-sesiones.md) (`REQ-001`–`REQ-009`)
- **Estado de cierre:** completo (`DONE: 9/9`). La corrida de GitHub Actions [`48866114496`](https://github.com/AlejoPalavecino/codex-engineering-harness/actions/runs/48866114496) sobre `feat/app-v3.2-sessions-manager` pasó en los tres sistemas operativos y la revisión interactiva en `chuli-app.exe` (WebView2) fue aprobada el `2026-12-11`.

---

## 1. Presupuesto y aislamiento del paquete del perfil (`TASK-008` local)

Se generó el paquete portable del perfil mediante `python scripts/package_release.py profile` y se validó con `scripts/verify_release.py` (`verify_zip` + `verify_profile_budget`):

- **Versión del perfil:** `2.1.7` (`chuli-profile-v2.1.7.zip`).
- **Archivos de `app/` o `internal/app/` incluidos:** `0` (`APP_ENTRIES: []`).
- **Tamaño comprimido:** `1.589.722` bytes (límite máximo `16.777.216` bytes).
- **Tamaño descomprimido:** `6.011.832` bytes (límite máximo `33.554.432` bytes).
- **Cantidad de entradas:** `382` (límite máximo `2.048`).
- **Validación estructural:** `python tests/validate_repository.py` → `OK: 6 agents, 25 skills, EWP/CES and install scripts`.

---

## 2. Compilación de `chuli-app.exe` y arranque descartable

- **Compilación embebida:** `cd app/frontend && npx tsc --noEmit && npm run build` (`2.142` módulos) seguido de `cd app && go build -o <scratch>/chuli-app.exe .` → binario de `25.899.520` bytes compilado sin errores.
- **Arranque aislado:** ejecutado con variables descartables `CHULI_APP_PROJECTS`, `CHULI_APP_SESSIONS` y `CHULI_APP_WORKTREES` en almacenamiento temporal; permaneció activo tras 2 s sin abortar ni ensuciar la configuración real del usuario.
- **Revisión interactiva en escritorio (`2026-12-11`):** la persona responsable abrió la instancia aislada de `chuli-app.exe` sobre WebView2 con `demo-clone` precargado, probó la pestaña **Sesiones** en vivo y dejó aprobada la aplicación.

---

## 3. Sonda real sobre clon de `chuli-app-entornos-demo` (`REQ-001`–`REQ-005`, `REQ-009`)

Con `ProjectStore`, `SessionStore` y `WorktreesRoot` apuntando a carpetas temporales aisladas (simulando `<UserConfigDir>/chuli-app/sessions.json` y `<UserCacheDir>/chuli-app/worktrees/`), se ejecutó la sonda de punta a punta contra el clon local:

1. **Descubrimiento real de clientes (`REQ-001`):**
   - `codex` (`Codex`): `available: true` (`<APPDATA>/npm/codex.cmd`)
   - `claude` (`Claude Code`): `available: true` (`<HOME>/.local/bin/claude.exe`)
   - `agy` (`AGY CLI`): `available: true` (`<LOCALAPPDATA>/agy/bin/agy.exe`)
   - `shell` (`Shell` / `pwsh`): `available: true` (`<LOCALAPPDATA>/Microsoft/WindowsApps/pwsh.exe`)
   - La degradación cuando falta uno o todos los CLIs de IA y la ausencia de flags de bypass quedaron además cubiertas en [clients_test.go](../../internal/app/clients_test.go) y [sessions.test.tsx](../../app/frontend/src/sessions.test.tsx).
2. **Creación y escritura real en worktree aislado (`REQ-002`, `REQ-003`, `REQ-009`):**
   - Proyecto registrado: `projectID = b3c39eca90579686`.
   - `SessionManager.Create` creó la sesión `sess-54374815accb` sobre la rama `chuli/recorrido-v32` bajo `<scratch>/cache/chuli-app/worktrees/b3c39eca90579686/sess-54374815accb`.
   - Por stdin del PTY real (`PowerShell 7.7.1` en ConPTY) se envió `echo PROBE_V32_OK > probe-sesion.txt`; el archivo se creó dentro del worktree mientras `git status --porcelain` y `HEAD` del clon principal permanecieron idénticos al estado inicial (`mainCheckoutStatusSame: true`, `mainCheckoutHeadSame: true`).
3. **Reinicio simulado y reapertura sobre el mismo worktree (`REQ-004`, `REQ-009`):**
   - Tras `CloseAll`, un nuevo `SessionManager` cargado desde el mismo `sessions.json` listó la sesión con `state: "stopped"` y `worktree.changedFiles: 1` (`dirty: true`).
   - `SessionManager.Open` reabrió el proceso en la **misma carpeta y rama** (`reopenedState: "running"`) conservando `probe-sesion.txt`.
4. **Confirmación de borrado y limpieza completa (`REQ-005`, `REQ-009`):**
   - `RemoveSummary` informó `running: true`, `dirty: true`, `changedFiles: 1` y `requiresForce: true`.
   - `Remove` con `Confirm: true, Force: false` rechazó el borrado sin alterar el worktree (`el worktree tiene cambios sin guardar; confirmá con force para descartarlos`).
   - `Remove` con `Confirm: true, Force: true, DeleteBranch: true` detuvo el proceso, borró el worktree (`worktreeRemoved: true`), eliminó la rama `chuli/recorrido-v32` (`branchDeleted: true`), vació `sessions.json` (`afterSessionCount: 0`) y dejó intactos `git status --porcelain` y `HEAD` del checkout principal.

---

## 4. Checklist por requisito y límites conocidos

| Requisito | Resultado | Evidencia principal |
| --- | --- | --- |
| `REQ-001` | Cumplido | Detección real de `codex`, `claude`, `agy` y `pwsh` en máquina local; degradación sin CLIs y cero bypass en `clients_test.go` y `sessions.test.tsx`. |
| `REQ-002` | Cumplido | Worktree `chuli/recorrido-v32` creado bajo caché temporal; checkout principal intacto; guardas de rutas/enlaces/trampas en `worktrees_test.go` (`VERIFIED`). |
| `REQ-003` | Cumplido | ConPTY real con `PowerShell 7.7.1`, entrada/salida interactiva, resize y cierre de árbol en `pty_test.go` (`VERIFIED`) + sonda real. |
| `REQ-004` | Cumplido | Reinicio simulado sobre `sessions.json` marcando `stopped` + `changedFiles: 1` y reapertura conservando `probe-sesion.txt`. |
| `REQ-005` | Cumplido | Rechazo de `Force: false` en worktree `dirty` y limpieza completa con `Force: true` + `DeleteBranch: true` (`VERIFIED` en Ronda 2). |
| `REQ-006` | Cumplido | Pestaña **Sesiones**, `@xterm/xterm`, aislamiento entre proyectos y diálogos de confirmación en `sessions.test.tsx` (`125/125` Vitest) + `ConfirmClose` en `app/services_test.go` (`VERIFIED`). |
| `REQ-007` | Cumplido | Los 7 servicios previos conservan su inventario de solo lectura y `TestEveryReadViewLeavesTheProjectUnchanged` pasa sin regresiones (`4.165s`). |
| `REQ-008` | Cumplido | Corrida CI [`48866114496`](https://github.com/AlejoPalavecino/codex-engineering-harness/actions/runs/48866114496) en verde (`chuli-go` y `chuli-app` en `windows-latest`, `ubuntu-latest` y `macos-latest`, `security`/`govulncheck`, `structure`, instaladores y `release-candidate`) + paquete local del perfil (`382` entradas, `0` rutas `app/`). |
| `REQ-009` | Cumplido | Sonda real de ciclo completo sobre `demo-clone`, compilación y arranque aislado de `chuli-app.exe` y prueba interactiva en WebView2 aprobada por la persona responsable el `2026-12-11`. |
