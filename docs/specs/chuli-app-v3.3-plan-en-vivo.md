# Chuli App v3.3 · Plan en vivo — Especificación

**Estado:** diseño aprobado y ejecución autorizada el `2026-12-11` ([issue #123](https://github.com/AlejoPalavecino/codex-engineering-harness/issues/123), `status:approved`). Deriva de la [visión v3](chuli-app-v3.md#5-alcance-por-entrega-propuesto), de [Chuli App v3.2 · Sesiones de agente](chuli-app-v3.2-sesiones.md) y de las decisiones `P1`–`P4` acordadas en el relevamiento EWP R2 del `2026-12-11`.
**Tablero:** [odd/tasks/chuli-app-v3.3-plan-en-vivo.md](../../odd/tasks/chuli-app-v3.3-plan-en-vivo.md)

---

## 1. Problema y resultado observable

En **v3.2**, cada proyecto de Chuli App puede lanzar, reabrir, detener y eliminar sesiones concurrentes de **Codex**, **Claude Code**, **AGY CLI** o una **shell interactiva**, aisladas en su propio worktree bajo `<UserCacheDir>/chuli-app/worktrees/`. Sin embargo, mientras varias sesiones corren en paralelo, la persona todavía tiene que scrollear cada terminal para enterarse de tres preguntas básicas: qué paso del plan está ejecutando el agente, qué archivos de su worktree modificó sin integrar y si alguna sesión quedó frenada esperando una respuesta o aprobación humana.

**Resultado de v3.3:**
1. Dentro de la pestaña **Sesiones**, a la derecha de `@xterm/xterm`, aparece un **panel lateral plegable `Plan | Archivos`** para la sesión activa:
   - **`Plan`:** muestra el foco actual, la lista de pasos en curso/completados/pendientes (priorizando señales nativas del CLI cuando existan, y cayendo sin romperse al tablero `odd/tasks/*.md` del worktree o a estado informativo cuando no haya plan declarado).
   - **`Archivos`:** lista en vivo los archivos modificados/agregados/eliminados en el worktree aislado de la sesión (`git status --porcelain` y estadísticas sin tocar el checkout principal) y permite abrir un **diff de solo lectura** por archivo.
2. En la barra lateral izquierda aparece un acceso global **Decisiones pendientes** con contador en vivo de sesiones bloqueadas o esperando confirmación humana en cualquier proyecto registrado; hacer clic sobre una entrada salta al proyecto y sesión correspondientes y coloca el foco en su terminal `@xterm/xterm` para que la persona responda directamente en el CLI.

**Fuera de v3.3 (`P4`):**
- Responder, aprobar o inyectar texto/teclas a ciegas en el PTY desde la bandeja de decisiones (respetando `ASEP`: solo salto al foco de la terminal).
- Vista de **Arquitectura** (ADRs/diagramas del proyecto).
- Edición integrada de documentos en la app o soporte para otros proveedores Git.

---

## 2. Decisiones acordadas (`2026-12-11`)

| # | Decisión | Consecuencia verificable |
| --- | --- | --- |
| `P1` | **Fuente híbrida en 2 capas (solo lectura).** Capa 1 universal (archivos/diff de Git + tablero `odd/tasks/*.md` dentro del worktree, siempre disponible) + Capa 2 opcional (adaptadores incrementales de solo lectura sobre los logs locales de cada CLI: `~/.codex/sessions/**/*.jsonl`, `~/.claude/projects/*/*.jsonl` y `~/.gemini/antigravity/brain/*/transcript.jsonl` o sus rutas equivalentes vía `CHULI_LIVE_*` / variables de cliente). | Si un CLI cambia su esquema JSONL o la sesión corre en `Shell`, la app degrada limpiamente a la Capa 1 y sigue mostrando archivos tocados, diff y terminal sin errores fatales. |
| `P2` | **Bandeja común de solo observación + salto al foco.** La bandeja detecta sesiones activas que esperan decisión o aprobación humana (por eventos estructurados del adaptador o heurística acotada sobre la cola reciente del PTY) y al seleccionarla cambia de proyecto/pestaña y enfoca el `@xterm/xterm` de esa sesión. | Nunca envía bytes ni aprobaciones automáticas al PTY desde fuera de la terminal; la persona siempre ve y confirma la acción real dentro del TUI del agente (`ASEP`). |
| `P3` | **Ubicación lado a lado + acceso global.** El inspector **`Plan \| Archivos`** vive plegable junto a `@xterm/xterm` dentro de **Sesiones** (conservando la paleta «Fósforo refinado»), mientras **Decisiones pendientes** vive en la barra lateral izquierda como sección global multi-proyecto con contador vivo. | No agrega otra pestaña que tape la terminal al seguir una ejecución, y permite detectar agentes esperando respuesta incluso trabajando en otro proyecto o pestaña. |
| `P4` | **Frontera acotada de v3.3.** Alcance limitado exclusivamente a Plan en vivo, Archivos tocados + diff de solo lectura y Bandeja de decisiones pendientes. | Mantiene las entregas pequeñas y revisables; la vista **Arquitectura** y la edición de documentos quedan explícitamente fuera de v3.3. |

---

## 3. Requisitos y criterios verificables

### REQ-001 · Archivos tocados y diff de solo lectura en el worktree (`Capa 1 universal`)
- Dada una sesión con worktree existente bajo `<UserCacheDir>/chuli-app/worktrees/`, el backend calcula la lista de archivos cambiados mediante `git -c core.fsmonitor=false -C <worktreePath> status --porcelain=v1 -uall --no-optional-locks` junto con conteos agregados/modificados/eliminados respecto de `HEAD` (o estado `untracked`).
- Al seleccionar un archivo dentro del worktree (validando ruta relativa sin escapes `..`, sin enlaces simbólicos/junctions fuera de `worktreePath` y sin apuntar jamás al checkout principal), el backend devuelve un diff de solo lectura acotado a un máximo de `64 KiB` (`65.536` bytes), marcando `truncated: true` si excede ese umbral y `binary: true` sin volcar bytes binarios si detecta contenido binario.
- Ninguna consulta de archivos o diff modifica archivos ni el repositorio origen (`git status --porcelain` del proyecto principal intacto).

### REQ-002 · Proyección de tableros TTP del worktree como respaldo de plan
- Cuando un worktree contiene `odd/tasks/*.md` con tareas modificadas o activas, o cuando la Capa 2 de adaptador nativo no encontró un plan activo de sesión, la vista **Plan** puede proyectar las tareas del tablero relevante del worktree (`IN_PROGRESS`, `VERIFYING`, `BLOCKED`, `DONE`) identificando la fuente como `worktree-ttp`. El orden es: tablero modificado en el worktree, tablero con tareas en curso o bloqueadas y tablero con tareas sin empezar. Un tablero terminado que la sesión no modificó no se muestra como plan.
- Si no existe tablero TTP ni pasos reportados por adaptador de CLI, la UI muestra estado explícito («Sin pasos de plan reportados todavía») sin inventar progreso ni marcar pasos como completados.

### REQ-003 · Adaptadores incrementales de solo lectura por cliente (`Codex`, `Claude Code`, `AGY CLI`)
- Los adaptadores leen únicamente archivos JSONL de sesión en modo lectura (con lectura incremental por *offset* en bytes sin recargar archivos completos ni retener contenido confidencial en `sessions.json`):
  - **Codex CLI:** eventos JSONL bajo `$CODEX_HOME/sessions/` (o `~/.codex/sessions/`) asociando la sesión cuando el `cwd` registrado corresponde al `worktreePath` de la sesión (`sameCleanPath`) y momento posterior a `createdAt`, extrayendo plan/foco (`update_plan`, `task_started`, `task_complete`, mensajes/herramientas de pregunta pendiente) cuando aparezcan.
  - **Claude Code:** logs JSONL bajo `$CLAUDE_CONFIG_DIR/projects/` (o `~/.claude/projects/`) coincidiendo por `cwd` con `worktreePath`, extrayendo actualizaciones de plan (`TodoWrite` / `update_plan` / `TaskCreate`/`TaskUpdate`) y solicitudes de interacción/aprobación pendientes (`AskUserQuestion`, tool use esperando confirmación).
  - **AGY CLI:** registros `transcript.jsonl` bajo `$AGY_DATA_DIR/brain/` (o `~/.gemini/antigravity/brain/`) cuya metadata/ruta corresponda al workspace del `worktreePath`, extrayendo `update_steps`, `update_focus` y transiciones `enter_plan_mode`/`ask_question`.
- Todo adaptador acepta raíz configurable en pruebas (`CHULI_LIVE_CODEX_DIR`, `CHULI_LIVE_CLAUDE_DIR`, `CHULI_LIVE_AGY_DIR` o campos de configuración) y jamás accede a archivos de credenciales (`auth.json`, `.credentials.json`, `.env`, tokens).
- Si una línea JSONL está incompleta, malformada o pertenece a una versión nueva con campos desconocidos, el parser omite esa línea con `sourceStatus: "degraded"` y motivo breve sin abortar la lectura ni romper las demás sesiones.

### REQ-004 · Detección de decisiones pendientes y bandeja global (`ASEP`)
- Para cada sesión con proceso `running`, el monitor evalúa en orden:
  1. Señal estructurada del adaptador JSONL (pregunta pendiente, `enter_plan_mode`, herramienta esperando aprobación sin respuesta posterior en el stream).
  2. Señal secundaria sobre la cola reciente del stream PTY (últimos `4 KiB` limpios de secuencias ANSI): patrones acotados de solicitud de confirmación/entrada cuando el flujo lleva al menos `2 s` sin nueva salida (`quietMs >= 2000`), marcados con fuente `"pty-heuristic"` y menor precedencia que eventos explícitos.
- Cuando la sesión recibe nueva entrada por `Write`, produce nueva salida sustantiva o pasa a `stopped`/`removed`, la decisión pendiente asociada se limpia automáticamente (salvo que un nuevo bloqueo ocurra después).
- La bandeja muestra para cada ítem pendiente: proyecto, sesión, cliente, rama, origen de la señal (`adapter` vs `pty-heuristic`), resumen en texto plano de hasta `200` caracteres (sanitizado contra HTML/ANSI) y antigüedad.
- Al hacer clic en un ítem de la bandeja, la app navega al proyecto y pestaña **Sesiones**, selecciona la sesión y enfoca la instancia `@xterm/xterm` correspondiente; jamás escribe en el PTY automáticamente.

### REQ-005 · Monitor periódico acotado en backend y eventos Wails en tiempo real
- `LiveMonitor` corre únicamente mientras haya al menos una sesión `running` o cuando la UI solicita una lectura bajo demanda (`LiveState` / `FileDiff`), deteniendo sus *timers* y *watchers* cuando todas las sesiones se detienen o durante `ServiceShutdown`.
- Las actualizaciones de `Plan`, `Archivos` y `Decisiones pendientes` se emiten al frontend en el evento `sessions:live` (solo cuando cambia un resumen/hash por sesión para evitar *renders* redundantes en idle) dentro de un intervalo objetivo `<= 1.5 s` en local mientras haya actividad.
- Si una sesión termina o es eliminada, su estado en vivo y sus decisiones pendientes se limpian de memoria inmediatamente.

### REQ-006 · Panel lateral `Plan | Archivos` y bandeja global en UI («Fósforo refinado»)
- Dentro de **Sesiones**, el usuario puede expandir o plegar el panel lateral `Plan | Archivos` (estado guardado localmente en UI; cuando el área de la sesión no alcanza para unas 80 columnas de terminal junto al panel, este pasa debajo y se adapta sin tapar ni colapsar a cero la terminal `@xterm/xterm`, usando selector o apilado limpio).
- La subpestaña **`Plan`** muestra fuente activa (`codex`, `claude`, `agy`, `worktree-ttp` o `none`), aviso calmo si el adaptador está en modo `degraded`, foco actual y lista de pasos con estado textual+símbolo (`● en curso`, `✓ hecho`, `○ pendiente`, `▲ bloqueado`, nunca solo color).
- La subpestaña **`Archivos`** muestra cantidad de cambios, ruta relativa + tipo de cambio (`M`, `A`, `D`, `?`), y al seleccionar un archivo muestra un visor diff solo lectura (`+`/`-`) con aviso si fue truncado (`64 KiB`) o si es binario.
- En la barra lateral izquierda aparece el ítem global **`Decisiones`** con el badge numérico total de sesiones pendientes (`> 0` resaltado en `--amber` con texto accesible `"N decisiones pendientes"`), navegable con teclado junto a la lista de proyectos y Perfil.

### REQ-007 · Frontera de seguridad, privacidad y solo lectura intacta (`Criticidad C`)
- Los 7 servicios previos (`ProjectsService`, `DocsService`, `TaskboardsService`, `GitHubService`, `TraceService`, `EnvironmentsService`, `ProfileService`) permanecen sin cambios ni métodos mutantes.
- `SessionsService` amplía su lista cerrada inventariada en `app/services_test.go` únicamente con métodos de **lectura pura**: `LiveSnapshot(ctx, sessionID)`, `WorktreeFileDiff(ctx, sessionID, relPath)` y `PendingDecisions(ctx)`, restringidos al `worktreePath` validado bajo `<UserCacheDir>/chuli-app/worktrees/` y a rutas de logs habilitadas en modo solo lectura.
- Ningún adaptador ni `sessions:live` persiste logs de chat, prompts ni tokens en `sessions.json` ni en el repositorio del proyecto; todo contenido no confiable (mensajes de log, rutas de archivo, fragmentos de diff o prompts del agente) se limpia de secuencias de control ANSI y se renderiza como texto plano en React sin `dangerouslySetInnerHTML`.

### REQ-008 · Compilación multiplataforma sin `cgo` e independencia del perfil
- `go test ./...` en el módulo raíz y `cd app && go vet ./... && go test -count=1 ./...` compilan y pasan en Windows, Linux y macOS con `CGO_ENABLED=0` sin requerir archivos reales de `~/.codex`, `~/.claude` o `~/.gemini` instalados en CI.
- `cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build` compila y pasa con cobertura completa sobre `LiveInspector`, `DecisionsInbox` y navegación por teclado en `App`.
- `python tests/validate_repository.py`, `python scripts/verify_release.py` y el paquete portable del perfil siguen excluyendo completamente `app/` e `internal/app/`.

### REQ-009 · Validación end-to-end sobre entorno real
- En al menos una ejecución real sobre un proyecto de prueba aislado (por ejemplo clon local de `AlejoPalavecino/chuli-app-entornos-demo`), `chuli-app.exe` compilada muestra archivos tocados + diff real en el worktree sin alterar el checkout principal, actualiza el panel `Plan` ante pasos simulados/reales del cliente configurado y ejecuta el salto desde **Decisiones pendientes** al foco de la terminal `@xterm/xterm` sin inyectar teclas en el PTY.

---

## 4. Diseño técnico preliminar y plan por cortes

| Ruta | Responsabilidad |
| --- | --- |
| `internal/app/live_worktree.go` (+ `live_worktree_test.go`) | Listado solo lectura de archivos cambiados en worktree (`status --porcelain=v1 -uall --no-optional-locks`), validación estricta de `relPath` dentro de `worktreePath`, diff acotado a `64 KiB` + detección binaria, y proyección de respaldo `odd/tasks/*.md` (`worktree-ttp`). |
| `internal/app/live_adapters.go` (+ `live_adapters_test.go`) | Lectores incrementales por *offset* solo lectura para Codex (`sessions/**/*.jsonl`), Claude (`projects/*/*.jsonl`) y AGY (`brain/*/transcript.jsonl`), con *matching* estricto de `cwd` → `worktreePath`, tolerancia a JSON malformado (`degraded`), filtrado de credenciales y abstracción `LiveAdapter`. |
| `internal/app/live_monitor.go` (+ `live_monitor_test.go`) | Coordinador `LiveMonitor` sobre `SessionManager`: caché en memoria de último `LiveSnapshot`, detector de decisiones pendientes (`adapter` + heurística PTY ANSI-stripped con `quietMs >= 2000`), limpieza automática al escribir/salir y ciclo de vida ligado a sesiones activas (`Close`). |
| `app/services.go`, `app/services_test.go` | Exposición de `LiveSnapshot`, `WorktreeFileDiff` y `PendingDecisions` en `SessionsService` con emisión coalescida `sessions:live`, inventario cerrado en `services_test.go` y parada limpia en `ServiceShutdown`. |
| `app/frontend/src/api.ts`, `LiveInspector.tsx`, `DecisionsInbox.tsx`, `TerminalPane.tsx`, `Sessions.tsx`, `App.tsx`, `App.css`, `sessions_live.test.tsx` | Panel plegable `Plan \| Archivos` con visor diff seguro, vista/badge global `Decisiones`, método `focus()` hacia `TerminalPane` y pruebas Testing Library. |

### Cortes de tareas propuestos (cuando se apruebe la especificación)

| Tarea | Resultado verificable | Riesgo |
| --- | --- | --- |
| `TASK-001` | Inspección de archivos cambiados, diff seguro (<= 64 KiB / anti-escape / binario) y respaldo `worktree-ttp` (`internal/app/live_worktree.go`) | `critical` |
| `TASK-002` | Adaptadores incrementales de solo lectura para Codex, Claude Code y AGY CLI con degradación ante formato desconocido (`internal/app/live_adapters.go`) | `standard` |
| `TASK-003` | `LiveMonitor`: fusión de capas, detección de decisiones pendientes + heurística PTY ANSI-stripped y limpieza al escribir/salir (`internal/app/live_monitor.go`) | `standard` |
| `TASK-004` | `SessionsService.LiveSnapshot`, `WorktreeFileDiff` y `PendingDecisions`, evento `sessions:live` e inventario auditado en `app/services_test.go` | `critical` |
| `TASK-005` | UI del panel plegable `Plan \| Archivos` y visor de diff solo lectura en **Sesiones** (`LiveInspector.tsx`) | `standard` |
| `TASK-006` | Bandeja global **Decisiones** en barra lateral con salto de foco a `@xterm/xterm` (`DecisionsInbox.tsx`, `TerminalPane.tsx`, `App.tsx`) y pruebas `sessions_live.test.tsx` | `standard` |
| `TASK-007` | Gate CI multiplataforma (`windows-latest`, `ubuntu-latest`, `macos-latest`), `govulncheck` y presupuesto del paquete portable | `standard` |
| `TASK-008` | Recorrido real end-to-end en `chuli-app.exe` con captura/evidencia en `docs/specs/chuli-app-v3.3-plan-en-vivo-recorrido.md` | `standard` |

---

## 5. Calidad transversal y reversión

- **Rendimiento:** la lectura incremental por *offset* evita releer JSONLs completos en cada ciclo; `git status` corre con `--no-optional-locks` y `core.fsmonitor=false`; diffs se truncan en `64 KiB` para no saturar el puente IPC de Wails ni el DOM.
- **Accesibilidad:** panel plegable con `aria-expanded`, botones de archivo navegables con teclado, subpestañas `Plan | Archivos` con roles ARIA, estados siempre acompañados de texto + símbolo y retorno claro entre bandeja y terminal.
- **Reversión:** todas las piezas de v3.3 son de solo lectura sobre worktrees/logs y viven en módulos nuevos más la extensión acotada de `SessionsService` y `Sessions.tsx`. Desactivar `LiveMonitor` y ocultar el panel/bandeja restaura el comportamiento íntegro de v3.2 sin afectar sesiones ni worktrees.
