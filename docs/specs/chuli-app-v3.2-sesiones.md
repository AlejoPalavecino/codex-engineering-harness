# Chuli App v3.2 · Sesiones de agente — Especificación

**Estado:** diseño aprobado y ejecución autorizada el `2026-12-11` ([issue #120](https://github.com/AlejoPalavecino/codex-engineering-harness/issues/120), `status:approved`). Deriva de la [visión v3](chuli-app-v3.md#5-alcance-por-entrega-propuesto) y de las decisiones `S1`–`S6` aprobadas por la persona responsable el `2026-12-11`.
**Tablero:** [odd/tasks/chuli-app-v3.2-sesiones.md](../../odd/tasks/chuli-app-v3.2-sesiones.md)

---

## 1. Problema y resultado observable

Hoy Chuli App permite recorrer documentación, tableros TTP, GitHub, trazabilidad y entornos de varios proyectos locales en solo lectura. Para ejecutar cambios asistidos por un agente (**Codex**, **Claude Code** o **AGY CLI**), la persona todavía sale a terminales externas, arma worktrees a mano y corre el riesgo de pisar la rama principal o mezclar ediciones entre tareas paralelas.

**Resultado de v3.2:** dentro de cada proyecto registrado aparece una pestaña **Sesiones** (`Documentos | Tableros | GitHub | Trazabilidad | Entornos | Sesiones`). Desde allí la persona puede crear, operar, detener, reabrir y eliminar sesiones concurrentes de **Codex**, **Claude Code**, **AGY CLI** o una **shell interactiva**, cada una ejecutándose dentro de una **terminal embebida real** (`@xterm/xterm` + PTY) y aislada en su propio **worktree de Git** bajo `<UserCacheDir>/chuli-app/worktrees/`.

**Fuera de v3.2:**
- Adaptadores de eventos por cliente, árbol de plan en vivo, archivos tocados en vivo y bandeja común de decisiones pendientes (**`v3.3 · Plan en vivo`**).
- Vista de **Arquitectura** y tipos opcionales `adr`/`diagram` en el grafo.
- Edición integrada de documentos en la app o soporte para proveedores Git distintos de GitHub.

---

## 2. Decisiones acordadas (`2026-12-11`)

| # | Decisión | Consecuencia verificable |
| --- | --- | --- |
| `S1` | **Ubicación y ciclo de vida de worktrees.** Cada sesión crea su worktree bajo `<UserCacheDir>/chuli-app/worktrees/<projectID>/<sessionID>` (sobreescribible por `CHULI_APP_WORKTREES` en pruebas) con una rama nueva `chuli/<slug>` desde la rama base elegida. | Nunca se escriben carpetas `.worktrees` ni archivos temporales dentro del checkout principal del proyecto; quitar el proyecto o borrar una sesión nunca toca el repositorio origen salvo la limpieza controlada del worktree tras confirmación. |
| `S2` | **Acceso por proyecto.** **Sesiones** se agrega como pestaña dentro de la vista del proyecto (`Documentos | Tableros | GitHub | Trazabilidad | Entornos | Sesiones`), manteniendo la lista/selector de sesiones activas y detenidas de ese proyecto. | Permite trabajar con múltiples sesiones concurrentes en el mismo proyecto sin perder contexto ni mezclar sesiones de repositorios distintos. |
| `S3` | **Clientes soportados sin escalamiento de permisos (`ASEP`).** La app detecta `codex`, `claude`, `agy` y la shell del sistema en `PATH` (`powershell.exe`/`pwsh` o `cmd.exe` en Windows; `$SHELL` o `/bin/sh` en macOS/Linux). | Si un binario no está instalado, la pestaña lo marca como no disponible con causa e indicación sin bloquear el resto; la app jamás inyecta flags para saltar aprobaciones, sandbox ni políticas del CLI. |
| `S4` | **Terminal interactiva sin `cgo`.** `@xterm/xterm` en frontend conectado por eventos Wails v3 a un PTY real en `internal/app/` (ConPTY en Windows 10/11 y PTY nativo en macOS/Linux). | Mantiene `go test ./...` del módulo raíz libre de `cgo`, soporta salida ANSI/TUIs de los tres clientes, redimensionado (`Cols`/`Rows`), entrada por teclado, copiar/pegar y señales (`Ctrl+C`). |
| `S5` | **Persistencia y cierre seguro.** Metadatos guardados en `<UserConfigDir>/chuli-app/sessions.json` (sobreescribible por `CHULI_APP_SESSIONS`). Al reiniciar Chuli App, las sesiones existentes pasan a estado «detenida» listas para reabrir en su worktree; cerrar la app con sesiones activas pide confirmación antes de terminar procesos hijos. | No se pierde el trabajo ni la ruta del worktree entre reinicios, y no quedan procesos huérfanos en segundo plano al salir. |
| `S6` | **Frontera de solo lectura y Criticidad (`C`).** `v3.2` introduce el primer servicio con efecto sobre Git y subprocesos (`SessionsService`). Las pestañas previas (`Documentos`, `Tableros`, `GitHub`, `Trazabilidad`, `Entornos`) y sus servicios conservan la prohibición estricta de escritura. | `app/services_test.go` separa el inventario de solo lectura del inventario auditado de `SessionsService`; toda mutación de worktree exige confirmación explícita y validación estricta de rutas y nombres de rama. |

---

## 3. Requisitos y criterios verificables

### REQ-001 · Descubrimiento de clientes y degradación
- Al consultar los clientes disponibles para iniciar una sesión, el backend verifica `codex`, `claude`, `agy` y la shell interactiva del sistema operativo sin lanzar ninguno todavía.
- Cada entrada devuelve `id`, nombre visible, `available`, ruta resuelta si existe y una causa + sugerencia breve si falta en `PATH`.
- Si ningún cliente de IA está instalado, la pestaña sigue funcionando con la shell interactiva y muestra qué CLI falta.
- Los comandos construidos para cada cliente nunca agregan flags que desactiven confirmaciones, aprobaciones ni sandbox del CLI (`--dangerously-skip-permissions`, `--yolo` o equivalentes).

### REQ-002 · Worktree aislado y rama nueva por sesión
- Al crear una sesión sobre un proyecto disponible, se elige cliente, nombre/slug legible y rama base (por defecto la rama actual o `HEAD` del proyecto); el backend valida la ruta de destino dentro de `<UserCacheDir>/chuli-app/worktrees/` y verifica el nombre de rama resultante `chuli/<slug>` con `git check-ref-format`.
- Ejecuta `git -c core.fsmonitor=false -C <repo> worktree add -b chuli/<slug> <worktreePath> <baseRef>` y registra la sesión en `sessions.json`.
- El directorio raíz del checkout principal (`<repo>`) mantiene intactos su rama actual, sus archivos modificados y su `git status --porcelain`.
- Rechaza crear sesiones sobre proyectos no disponibles, slugs vacíos/duplicados con rama existente, nombres de rama inválidos o rutas que escapen de `<UserCacheDir>/chuli-app/worktrees/` (incluidos enlaces simbólicos o *junctions* externos).

### REQ-003 · Terminal PTY real multiplataforma sin `cgo`
- Al iniciar o reabrir una sesión, el backend arranca el proceso elegido dentro del directorio de su worktree conectado a un PTY real (ConPTY en Windows; `ptmx`/PTY en macOS y Linux), sin usar `cgo` en el módulo raíz.
- La salida estándar y de error llega en streaming al frontend por eventos etiquetados con `sessionId` (con manejo de secuencias UTF-8/ANSI y cierre limpio al finalizar el proceso, informando el código de salida).
- `Write(sessionId, data)` entrega entrada del usuario en tiempo real; `Resize(sessionId, cols, rows)` acota dimensiones válidas (`> 0`) y propaga `SIGWINCH`/resize de ConPTY al proceso hijo.
- `Stop(sessionId)` termina primero de forma ordenada y, tras un tiempo límite acotado, fuerza la terminación del árbol de procesos para evitar procesos huérfanos.

### REQ-004 · Persistencia, estado del worktree y reanudación
- `sessions.json` persiste por sesión: `id`, `projectID`, `title`, `client`, `branch`, `baseRef`, `worktreePath`, `createdAt` y `lastActiveAt` (formato JSON atómico con archivo temporal).
- Al iniciar Chuli App tras un cierre previo, ninguna sesión se declara activa hasta que arranque un proceso: todas las sesiones guardadas aparecen como «detenida» o «worktree ausente» si su carpeta ya no existe en disco.
- Para cada sesión, la app informa el estado real de su worktree mediante comandos Git de solo lectura (`core.fsmonitor=false`): cambios sin commitear (`dirty`), cantidad de archivos modificados y si tiene commits locales respecto de `baseRef`.
- Una sesión detenida cuyo worktree existe puede reabrirse en el mismo `worktreePath` y rama `chuli/<slug>` conservando todos sus archivos y commits previos.

### REQ-005 · Eliminación segura con confirmación explícita
- Eliminar una sesión ejecuta `git -c core.fsmonitor=false -C <repo> worktree remove` (con `--force` únicamente cuando la persona confirmó explícitamente descartar cambios locales sin commitear) y opcionalmente borra la rama `chuli/<slug>` si así se solicita en la confirmación; luego elimina el registro de `sessions.json`.
- Antes de ejecutar el borrado, el backend devuelve un resumen previo (`dirty`, cantidad de archivos sin commitear, commits adelantados sobre `baseRef` y si el proceso está activo).
- Si la carpeta del worktree ya no existe en disco, la app sanea el registro con `git worktree prune` y la quita de `sessions.json` sin fallar.
- Ninguna operación de eliminación puede borrar archivos dentro del repositorio principal ni fuera de `<UserCacheDir>/chuli-app/worktrees/`.

### REQ-006 · Pestaña Sesiones por proyecto y cierre de la app
- En la vista del proyecto aparece la pestaña **Sesiones** integrada al sistema visual «Fósforo refinado» y navegable con el mismo patrón de pestañas por teclado (`←`/`→`/`Home`/`End`).
- La pestaña muestra la lista de sesiones del proyecto seleccionado (con cliente, rama, estado vivo/detenido y estado *dirty*/commits del worktree), formulario acotado para crear una nueva sesión, acciones por sesión (**Abrir/Conectar**, **Detener**, **Eliminar** con diálogo de confirmación) y la terminal embebida `@xterm/xterm` adaptada a la paleta «Fósforo refinado».
- Cambiar entre proyectos o pestañas **mantiene vivos** los procesos activos de las sesiones en segundo plano y conserva el buffer reciente de la terminal sin mezclar salida entre sesiones ni entre proyectos.
- Al intentar cerrar Chuli App mientras exista al menos una sesión con proceso activo, la app intercepta el cierre para pedir confirmación explícita y, si se confirma, detiene limpiamente todas las sesiones activas antes de salir (`ServiceShutdown`).

### REQ-007 · Frontera de seguridad, solo lectura en otras vistas y Criticidad (`C`)
- Las pestañas `Documentos`, `Tableros`, `GitHub`, `Trazabilidad` y `Entornos`, así como `ProjectsService`, `DocsService`, `TaskboardsService`, `GitHubService`, `TraceService`, `EnvironmentsService` y `ProfileService`, mantienen su contrato intacto de **cero escrituras sobre proyectos**.
- `app/services_test.go` verifica de forma explícita tanto el inventario de solo lectura como la lista cerrada de métodos de `SessionsService`, exigiendo que cualquier método mutante quede restringido al espacio `<UserCacheDir>/chuli-app/worktrees/` o `<UserConfigDir>/chuli-app/sessions.json`.
- La pestaña **Entornos** y las pruebas existentes de `readonly_test.go` no sufren regresiones y los worktrees creados fuera del repo nunca disparan comandos desde `.git/config` gracias a `core.fsmonitor=false`.

### REQ-008 · Compilación multiplataforma e independencia del paquete del perfil
- `go test ./...` en el módulo raíz y `go vet . && go test -count=1 .` en `app/` compilan y pasan en Windows, Linux y macOS sin agregar dependencia de `cgo` al módulo raíz ni requerir binarios de `codex`/`claude`/`agy` instalados en CI.
- `cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build` compila y pasa con pruebas sobre el componente de **Sesiones** (simulando PTY/servicios).
- `python tests/validate_repository.py`, `python scripts/verify_release.py` y los artefactos del perfil portable siguen excluyendo por completo archivos de `app/` y respetan el presupuesto de tamaño vigente.

### REQ-009 · Recorrido real sobre el repositorio de prueba
- Sobre el repositorio de prueba conservado (`AlejoPalavecino/chuli-app-entornos-demo`) o un clon local descartable de prueba, el recorrido real con `chuli-app.exe` comprueba de punta a punta:
  1. Detección real de los clientes presentes en la máquina y aviso claro por cualquiera ausente.
  2. Creación de al menos una sesión interactiva con worktree bajo `<UserCacheDir>/chuli-app/worktrees/`, creación/edición de un archivo en ese worktree mientras el checkout principal queda sin cambios en `git status`.
  3. Reinicio de la app mostrando la sesión como «detenida» y reapertura sobre el mismo worktree conservando el archivo editado.
  4. Diálogo de advertencia y confirmación explícita al intentar eliminar la sesión con cambios sin commitear, limpieza del worktree y confirmación de que el checkout principal no fue alterado.

---

## 4. Calidad transversal

- **Accesibilidad:** pestaña y lista de sesiones navegables por teclado, foco visible fuera y dentro de la terminal (atajo documentado para salir del foco de `xterm` o volver a la barra de sesión), estados anunciados con texto e ícono (no solo color) y contraste AA en «Fósforo refinado».
- **Rendimiento:** listar sesiones e inspeccionar el estado `dirty` de hasta 10 sesiones de un proyecto en menos de 1 s en local; la emisión de salida del PTY al frontend agrupa/limita ráfagas sin congelar la UI ante logs continuos.
- **Datos no confiables:** títulos de sesión, nombres de rama y salida cruda del PTY se tratan como texto/secuencias de terminal; jamás se evalúan como shell ni se insertan como HTML sin sanitizar.
- **Sin secretos:** `sessions.json` no almacena tokens ni variables de entorno de los procesos lanzados; el ambiente heredado se pasa directamente al proceso hijo del usuario sin copiarlo a disco.

---

## 5. Diseño técnico preliminar

| Ruta | Responsabilidad |
| --- | --- |
| `internal/app/clients.go` (+ `clients_test.go`) | Descubrimiento seguro en `PATH` de `codex`, `claude`, `agy` y shell del sistema; construcción de comandos sin flags de bypass. |
| `internal/app/worktrees.go` (+ `worktrees_test.go`) | Validación de rutas bajo `<UserCacheDir>/chuli-app/worktrees/`, `git worktree add/remove/prune`, cálculo de estado (`dirty`, commits adelantados), con `core.fsmonitor=false`. |
| `internal/app/pty.go`, `pty_windows.go`, `pty_unix.go` (+ `pty_test.go`) | Abstracción PTY multiplataforma sin `cgo` (ConPTY en Windows, PTY Unix en Linux/macOS), streaming de salida, `Write`, `Resize` y terminación de árbol de procesos. |
| `internal/app/sessions.go` (+ `sessions_test.go`) | `SessionManager` + `SessionStore` (`sessions.json`), ciclo de vida completo (crear, listar, inspeccionar, iniciar/reabrir, detener, eliminar con resumen previo, `CloseAll`), buffer acotado de historial reciente por sesión activa. |
| `app/services.go`, `app/main.go`, `app/services_test.go` | `SessionsService` expuesto a Wails + emisión de eventos `sessions:output` / `sessions:exit`; hook de confirmación de cierre cuando hay sesiones vivas; inventario auditado en `services_test.go`. |
| `app/frontend/src/Sessions.tsx`, `TerminalPane.tsx`, `api.ts`, `App.tsx`, `App.css`, `sessions.test.tsx` | Pestaña **Sesiones** por proyecto, terminal `@xterm/xterm` con tema «Fósforo refinado», diálogo de creación, diálogo de eliminación con advertencia de cambios locales, y pruebas con Testing Library. |

*(La elección concreta del paquete PTY puro Go para Windows/Unix se validará antes de implementar `TASK-003`, priorizando librerías auditadas sin `cgo` y compatibles con `govulncheck` en CI.)*

---

## 6. Matriz de verificación y reversión

| Capa | Cómo se prueba | Requisitos |
| --- | --- | --- |
| Backend Git & Worktrees | Repositorios Git temporales con escapes de ruta, *junctions*, ramas inválidas, cambios *dirty* y `core.fsmonitor` armado como trampa. | REQ-002, 004, 005, 007 |
| Descubrimiento de clientes | `LookPath` simulado con subconjunto de CLIs y verificación negativa de ausencia de flags de bypass. | REQ-001, 007 |
| PTY y concurrencia | Procesos interactivos reales de eco/señal/resize/terminación en `pty_test.go` sin depender de CLIs de IA en CI (`test` estándar). | REQ-003, 008 |
| Frontera de servicios | `app/services_test.go` distingue inventarios de lectura vs `SessionsService`. | REQ-007 |
| Frontend | Vitest + Testing Library con `@xterm/xterm` / PTY simulados, navegación por teclado, concurrencia entre proyectos y confirmaciones. | REQ-006 |
| App real y CI | `validate.yml` multiplataforma (`windows-latest`, `ubuntu-latest`, `macos-latest`) + `govulncheck` + recorrido real en `chuli-app.exe`. | REQ-008, 009 |

- **Reversión:** `v3.2` vive aislada en los archivos nuevos de sesiones/worktrees/PTY más la pestaña en `App.tsx` y `SessionsService` en `app/`. Quitarla o deshabilitar el servicio en `app/main.go` restaura el comportamiento de solo lectura `v3.1` sin alterar `internal/manager` ni el perfil instalado en los clientes.
