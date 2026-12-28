# Changelog

## [Sin publicar]

- El agente consulta antes de desarrollar: muestra lo confirmado, los supuestos y todas las ambigüedades, y espera el OK. Solo un cambio trivial va directo. La regla es la misma en Codex, Claude Code y Antigravity.
- Los requisitos y diagramas afectados se actualizan antes del código, y una tarea no se cierra si quedaron viejos. Se suma la guía `REQUIREMENTS.md`, que se instala con el perfil.
- Los seis especialistas devuelven sus dudas y supuestos en lugar de resolverlos.
- **Chuli App** da más lugar a la consola: ocupa casi la mitad de la ventana inicial, antes un cuarto. El panel **Plan | Archivos** y la letra cambian de tamaño, y **Ampliar** deja sólo la consola.
- **Chuli App:** la barra lateral se contrae a íconos (Ctrl B) y cambia de ancho. Las sesiones pasan a la barra, en una sección plegable.
- **Chuli App:** si no puede leer los archivos modificados de una sesión, el panel **Archivos** lo avisa con la causa. Antes decía que no había cambios.
- **Chuli App:** listas desplegables, casillas, secciones plegables y barras de desplazamiento tienen estilo propio en todas las pantallas.
- README renovado: capturas de la app y del Manager, instalación por la app o por la terminal, y diagramas con el estilo de la app. Suma uno sobre las copias de trabajo de cada sesión y otro sobre la evidencia de una tarea.
- **Selector de modelos** más corto en la app y en el Manager: nombres legibles, agrupados por familia, con las dos versiones más recientes de cada una. Una versión anterior sigue visible si un rol la usa, y `chuli models list` conserva la lista completa.
- **AGY** muestra un modelo por línea en lugar de repetirlo por esfuerzo; el esfuerzo elige la variante exacta. El catálogo incluido suma Gemini Neon, Carbon, Helium e Hydrogen con sus nombres vigentes y deja de ofrecer Argon.
- Nuevo equipo de AGY **Gemini Neon** (`agy-neon`): Gemini Neon en esfuerzo alto coordina y los especialistas usan Pro, Flash y Flash Lite.
- Los equipos de Codex usan GPT-6.3 Astra y GPT-6.2 Sol. Los de AGY asignan a los especialistas los niveles que AGY acepta (Pro, Flash y Flash Lite). Un perfil instalado conserva sus modelos hasta que se vuelva a elegir el equipo.

## [3.1.0] — 2026-12-23

- **Chuli App** muestra las conexiones MCP y las skills de cada herramienta. Conecta las del catálogo y agrega skills propias, con plan y confirmación.
- **Manager:** agregar una skill ya no escribe ni borra dentro de una carpeta existente con el mismo nombre.
- **Chuli App** se instala, actualiza y quita en Windows con `install-chuli-app-windows.ps1`, que comprueba la suma publicada. Perfil copia un equipo de modelos como texto y acepta uno recibido.
- **Chuli App** abre una sesión desde una tarea del tablero, agrupa las sesiones por tarea y muestra en Inicio qué le toca a cada responsable.
- **Chuli App** avisa cuando hay una versión publicada más nueva que la app o que un perfil instalado. Consulta GitHub al abrir, se puede apagar y no instala nada por su cuenta.
- **Chuli App** abre cada proyecto en **Inicio**, con lo que necesita atención y lo que está en curso. Una barra lateral reemplaza las pestañas y Ctrl K busca vistas, tareas, documentos y sesiones.
- **Tableros** separa activos y terminados y agrupa las tareas por estado. Los diagramas se pueden ampliar a toda la ventana.
- **Chuli App** guía la primera instalación: herramientas, equipo, revisión del plan y resultado. Aparece cuando ninguna herramienta tiene Chuli y no hay proyectos.
- **Perfil de Chuli** muestra una pestaña por herramienta con el modelo y el esfuerzo de cada rol. Cambiar modelos conserva la versión instalada y las skills apagadas; actualizar es una acción aparte. Los perfiles propios se comparten con el Manager.
- El catálogo de Claude suma Opus 5.6 y Sonnet 5.6, y los presets con versión exacta los usan. Los modelos 5.5 siguen disponibles.
- El equipo Equilibrado de AGY pasa de Orchestrator (Argon), que AGY ya no ofrece, a Orchestrator (Neon). Alta Velocidad usa el nombre vigente, Gemini Hydrogen (XHigh). Un perfil instalado conserva el modelo anterior hasta que se vuelva a elegir el equipo.

## [3.0.0] — 2026-12-22

- **Chuli App** se publica por primera vez para Windows x64, Linux x64 y macOS ARM64: documentos, tableros, GitHub, trazabilidad, arquitectura, entornos, sesiones de agente con plan en vivo y administración del perfil. Reúne los hitos internos 3.0 a 3.4. Cada archivo incluye las licencias de sus componentes.
- El módulo de Go pasa a `/v3`. Con la ruta `/v2`, `go install …@latest` se queda en 2.1.7.
- README reescrito: qué es Chuli, sus tres piezas y cómo empezar.
- El candidato de release incluye y verifica los tres paquetes de la app, que siguen fuera del perfil.
- El orquestador delega según la complejidad y un motivo concreto por especialista, con formato de encargo y devolución, límite de paralelo y de rondas de corrección. MRP pasa a v1.1 y se agrega un método de verificación independiente adaptado de Gentle AI.
- La tabla de modelos por rol se arma leyendo `config/AGENTS.md`. Si falta un especialista, el render falla en lugar de instalar el perfil sin esa información.
- Nueva guía de memoria para los tres clientes: cuándo consultar Engram, qué merece guardarse y cuándo resumir. El orquestador es el único que lee y escribe recuerdos.
- La vista previa avisa si las reglas de Engram de Gentle AI conviven con las de Chuli. `--adopt-gentle-memory` (CLI) o `-AdoptGentleMemory` (`install.ps1`) retira sólo ese bloque, con respaldo y rollback. `~/.gemini/GEMINI.md` se informa y no se edita.
- Nueva guía opcional de controles por proyecto: permisos, hooks y sandbox de cada cliente, con límites en Windows y forma de comprobarlos. La instalación no cambia permisos ni hooks.

## [2.1.7] — 2026-11-26

- Fallback automático en `Manager.Latest`: ante `HTTP 403` o `429` por límite de consultas anónimas en `api.github.com`, resuelve el tag siguiendo de forma segura la redirección HTTPS de `github.com/<repo>/releases/latest`.
- Resolución única de `latest` por lote multi-plataforma en el asistente TUI (`wizard.go`), evitando repetir consultas a `api.github.com` y reutilizando la caché local entre clientes.
- Soporte opcional de `GITHUB_TOKEN` o `GH_TOKEN` enviado únicamente a `https://api.github.com` y mensajes de error legibles con la hora de reinicio del rate limit cuando falla también el respaldo.

## [2.1.6] — 2026-11-26

- Vía rápida en el asistente de instalación (`Paso 1 → Paso 3` con `Enter` conservando personalizaciones o aplicando `Equilibrado`) junto a acceso explícito al `Paso 2` (`M` / `C` o fila dedicada).
- Navegación consistente en toda la TUI: `1`–`6` abren las acciones de la portada, `Tab`/`Shift+Tab`/`←`/`→` alternan el cliente sin prefijos numéricos en pestañas, breadcrumbs de una línea en subpantallas, barra de atajos con contraste y `q` acotado a portada y pantallas finales.
- `Paso 2` con pestañas de proveedor (`Tab`), perfiles propios guardados (`★`), navegación `↑`/`↓` no destructiva sobre configuraciones `custom`, y atajo `S`/`Ctrl+S` en el editor de roles.
- `Paso 3` con preflight asíncrono no destructivo de PowerShell/Python 3.11+ y detección de Gentle AI fuera de bloques de código con casilla opcional de respaldo previo; pantalla final (`result`) con próximos pasos navegables hacia MCPs, Skills o inicio.

## [2.1.5] — 2026-11-24

- `chuli --client claude doctor` advierte, sin bloquear ni modificar nada, cuando `settings.json` tiene un `outputStyle` activo (por ejemplo `Neutral` de Gentle AI) que puede contradecir el tono CES de Chuli.

## [2.1.4] — 2026-11-24

- CES explica para que la persona aprenda mientras se trabaja: no da por sabido lo técnico, cuenta qué se rompe si no se atiende, qué significa un error, sus causas posibles, cuál aplica según la evidencia y por qué se elige la solución. La profundidad se sigue ajustando ante dominio demostrado o pedido de ir directo al código.
- Nuevo criterio VOZ-08, escenario de evaluación V-08 y comprobación en `tests/validate_repository.py` de que la regla se distribuye en `config/AGENTS.md` y `docs/protocols/CES.md`.

## [2.1.3] — 2026-11-20

- Unificación del catálogo de modelos: `internal/manager` embebe y parsea `config/models.json` como única fuente de verdad junto con Python, preservando el orden de clientes y presets sin incluir archivos `.go` en el paquete del perfil.
- Cobertura cross-platform en CI: nuevo job `posix-installer` con `pwsh` en `ubuntu-latest` y `macos-latest`, y soporte de los alias del sistema `/tmp` y `/var` en macOS dentro de `scripts/profile.ps1`.
- Guardrails de presupuesto en `scripts/verify_release.py` alineados con los límites de extracción de `internal/manager/archive.go` (16 MiB comprimido, 32 MiB expandido, 4 MiB por archivo, 2048 entradas), conservando íntegro el pin upstream de `diagram-design`.
- Modularización del estado de `internal/tui`, extracción de actualizaciones/versiones a `internal/tui/versions.go`, modo rápido `go test -short ./...` en `internal/manager` y actualización de `docs/ROADMAP.md` y `docs/TESTING.md`.

## [2.1.2] — 2026-11-19

- En Codex, la instalación y la actualización muestran los modelos y esfuerzos de los siete roles en AGENTS.md también cuando coinciden con el preset equilibrado.

## [2.1.1] — 2026-11-19

- TTP y la skill de especificación identifican la raíz del perfil de Codex, Claude Code y AGY para encontrar plantillas y ejecutar el validador.
- Antigravity carga completa la entrada de diagram-design y conserva la guía original junto a sus referencias. Codex y Claude Code reciben la distribución original.

## [2.1.0] — 2026-11-19

- Chuli revisa criterios ambiguos antes de planificar e identifica las decisiones necesarias para probarlos.
- El tablero permite consultar trazabilidad, impacto por archivo y decisiones de arquitectura. Los tableros anteriores siguen siendo compatibles.
- Los controles de calidad detectan evidencia vencida por cambios en archivos o dependencias. Los tres clientes comparten el flujo Git y GitHub.
- Se incorporan controles de revisión de seguridad, guías de operación y evaluación, y publicación desde el artefacto exacto validado por CI.

## [2.0.3] — 2026-11-17

- El preset equilibrado de Codex usa GPT-6.2 Astra para orquestación y arquitectura, y GPT-6.2 Sol para los demás roles.
- Claude Code usa los alias Opus, Sonnet y Haiku. Al configurar los modelos explícitamente, Chuli retira de `settings.json` la variable global que podía anular la elección por rol.
- AGY combina Orchestrator (Argon) con los niveles nativos `pro`, `flash` y `flash_lite`. El README detalla las asignaciones de los tres clientes.

## [2.0.2] — 2026-11-17

- Las tareas sustanciales se organizan por comportamiento y el cierre de un tablero nuevo vincula la prueba al contenido de los archivos declarados.
- La delegación identifica la pregunta, el trabajo independiente y la evidencia requerida. El comparador offline contrasta tres recorridos e informa fricción y calidad por separado.
- El selector descubre modelos en las cachés de Codex y Claude Code y en AGY CLI. Se incorporan GPT-6.2 Sol y Astra al catálogo de respaldo.
- El asistente informa el resultado de cada plataforma y permite retomar una instalación tras un conflicto con Gentle. Se corrigen los rótulos de `status` y una prueba de codificación en Windows.
- La distribución incluye la skill `frontend-design`. El README ilustra la arquitectura multicliente y el recorrido ODD.

## [2.0.1] — 2026-11-16

- Consola CRT renovada en `chuli` preservando el banner retro de la PC y bloque `CHULI`, con menú de 6 accesos directos (**Instalar**, **Actualizar**, **Gestionar versiones**, **Perfiles de AI**, **MCPs** y **Skills**) y alerta no bloqueante cuando hay una nueva release.
- Asistente guiado de instalación en 4 pasos (`1/4` detección y selección de plataformas, `2/4` preset o configuración de modelos proveedor por proveedor y rol por rol con flechas y `Enter`, `3/4` confirmación y `4/4` animación limpia que oculta los logs crudos del instalador).
- Pantalla **Actualizar** con resumen de novedades de la release y búsqueda cancelable con `Esc`/`q`, junto con **Gestionar versiones** para cambiar o restaurar (`rollback`) versiones en caché o publicadas.
- Gestión de **Perfiles de AI** guardados por proveedor en `~/.chuli/`, soporte multi-cliente para servidores **MCP** (incluidos servidores personalizados en Codex, Claude Code y AGY) y gestión de **Skills** con activación/desactivación y alta de skills propias.
- Corrección de tiers de subagentes AGY (`pro`, `flash`, `flash_lite`, `inherit`), sincronización de `~/.gemini/antigravity-cli/settings.json` con backup/rollback y cálculo SHA-256 portátil entre PowerShell 5.1 y PowerShell 7+.

## [2.0.0] — 2026-11-16

- Soporte multi-cliente completo para **OpenAI Codex (`~/.codex`)**, **Claude Code (`~/.claude`)** y **AGY CLI (`~/.gemini/config`)** desde una única fuente canónica (`config/models.json` y `scripts/client_targets.py`).
- Catálogo actualizado de modelos y 9 presets rápidos: familia **GPT-6.1 (`Sol`, `Terra`, `Luna`, `Astra`)**, **Claude 5.5 (`Opus 5.5`, `Sonnet 5.5`, `Haiku 5.5`) + `Fable 5.2`**, y **Gemini 4 (`Carbon`, `Argon`, `Hydrogen`, `Orchestrator`)**.
- Configurador interactivo de modelos y nivel de esfuerzo rol por rol en la consola CRT (`Modelos y presets`) y subcomando CLI `chuli [--client codex|claude|agy] models` / `install --preset ... --role ROL=MODELO[:ESFUERZO]`.
- Rediseño visual de la consola CRT con monitor enmarcado, selector rápido de cliente (`Tab` / `1`/`2`/`3`) y tarjeta de equipo activo en terminales anchas.
- Preservación de personalizaciones, validación estructural (`verify.ps1`) y `rollback.ps1` byte a byte para los tres clientes (`config.toml`, `settings.json` con soporte UTF-8 BOM, `AGENTS.md`, `CLAUDE.md` y plugin nativo `plugins/chuli/` en AGY).

## [1.1.2] — 2026-11-16

- Instalación multiplataforma con un comando mediante `go install github.com/AlejoPalavecino/codex-engineering-harness/cmd/chuli@v1.1.2` (o `@latest`) y detección automática de la versión del módulo desde `runtime/debug.ReadBuildInfo()`.
- Fijación de `LF` para `tests/fixtures/**` en `.gitattributes` y ejecución de `tests/validate_repository.py` en el job de Windows en CI para asegurar validación nativa con `core.autocrlf=true`.
- Reintentos acotados en `scripts/install-manager.ps1` (`Restore-ManagerFile`) ante bloqueos transitorios `IO.IOException` durante el rollback, con detalle de error en advertencia y prueba determinista en `tests/windows-manager-install.ps1`.
- Limpieza de `.github/workflows/release.yml` retirando el disparador residual `workflow_run` y el valor por defecto `'1.0.0'`, conservando únicamente `workflow_dispatch`.

## [1.1.1] — 2026-11-09

- Instalador opcional de Chuli Manager para Windows por usuario: descarga oficial, SHA-256, registro de `chuli` en PATH y vista previa/confirmación (#58, issue #57).
- Preservación del PATH y archivos existentes, rechazo de destinos ambiguos y recuperación ante fallos; pruebas en PowerShell 7 y Windows PowerShell 5.1.
- `install-chuli-windows.ps1` incluido como archivo descargable de la release con su checksum, generado desde la fuente revisada por CI. Los ZIP/TAR portables permanecen disponibles.
- Sin instalación permanente automática en la PC del usuario ni cambios al perfil Codex al ejecutar la vista previa.

## [1.1.0] — 2026-11-09

- Asistente opcional de integraciones en TUI y CLI: Context7, Engram, Exa, GitHub y Egolite; vista previa, confirmación, comprobación y reversión de conexiones propias (#52–#56, issue #51).
- Consola CRT: marca en texto inspirada en el logo, verde fósforo/beige, explicación contextual, anchos adaptables y contenido paginado con destino completo.
- Diagram Design 2.6 fijada a 6a7f19f: 293 recursos originales y licencia MIT, integridad verificable y activación condicional para documentación. Catálogo de 24 skills.
- README ampliado, logo retro y diagramas de arquitectura y recorrido con fuentes HTML/SVG.
- Pruebas del asistente con perfiles temporales, handshake MCP sin tools/call y compatibilidad de fixtures con macOS. Sin nuevos modelos ni permisos automáticos.
- El perfil se actualiza desde el Manager existente; el diseño CRT y el asistente requieren descargar el ejecutable v1.1.0. No hay autoactualización del ejecutable.

## [1.0.1] — 2026-11-09

- Preguntas enfocadas en decisiones pendientes, investigación del contexto disponible y continuidad de la autorización hasta verificar el resultado (#45, issue #47).
- Voz argentina más cercana y explicaciones cotidianas antes de introducir conceptos técnicos cuando aportan aprendizaje (#46, issue #48).
- Diseño UX/UI por tareas y guion de revisión con egolite: apariencia, interacción y resultado comprobados por separado; referencias portables y fixture sintético (#50, issue #49).
- Escenarios complementarios separados del catálogo histórico. Su entrega no acredita por sí sola comportamiento observado del modelo ni comprensión humana.
- Distribución por el CI del SHA final, con perfil y Managers nativos versionados y sumas SHA-256. Sin nuevos modelos, agentes, dependencias ni cambios de permisos.

## [1.0.0] — Perfil personal para Codex

- Manager orientado a instalar y mantener el perfil del usuario. El paquete del perfil y los binarios publicados provienen del CI del commit etiquetado.
- Orquestación ODD/TDD, seis especialistas y 23 skills con inventario, atribución y referencias instalables.
- Actualización del perfil, conservación del contexto personal y recuperación desde el paquete oficial.
- La [trayectoria](docs/ROADMAP.md) registra la sustitución del diseño de runtime separado.

## [0.2.1] — Mantenimiento integrado en main, incluido en 1.0.0

### Fixed
- Conserva un inventario completo de hashes administrados aunque una reinstalación no modifique archivos.
- Recupera los baselines oficiales de instalaciones v0.1.3 y v0.2.0 cuyos manifiestos quedaron vacíos por la regresión de reinstalación.
- verify.ps1 comprueba la presencia de los 13 recursos obligatorios y devuelve código distinto de cero si falta alguno.
- El rollback valida versión del ejecutor, esquema del manifiesto, rutas, duplicados y JSON anterior antes de modificar archivos.
- Chuli Manager rechaza checkouts anteriores a v0.2.1 para ejecutar rollback y no delega la recuperación a scripts conocidos como inseguros.

### Added
- managed_files, schema_version y rollback_schema_version en el estado de instalación.
- Baselines SHA-256 históricos y pruebas de migración desde manifiestos v0.1.3/v0.2.0.
- Regresiones Windows para reinstalación, recursos obligatorios ausentes, backups faltantes y manifiestos anteriores corruptos.
- Criterios de compatibilidad de rollback en las pruebas Go del Manager.

### Validation scope
- CI valida estructura, pruebas Python/Go, instalador y rollback en Windows PowerShell 5.1 y PowerShell 7.
- Los baselines históricos son una migración acotada a v0.1.3 y v0.2.0; futuras versiones deben agregar sus propios hashes antes de retirar archivos del estado.
- La candidata no publica binarios ni declara soporte de instalación/rollback fuera de Windows.

## [0.2.0] — 2026-11-06

### Added
- Evaluation Protocol v1.0 con 11 escenarios sintéticos R0/R1/R2/C, UX/UI, TDD, TTP, Engram y MRP; baseline anclado a v0.1.3.
- Biblioteca Go de catálogo/rúbricas, huella reproducible, snapshots SHA-256 y reportes comparativos derivados de observaciones por criterio.
- Comandos `chuli eval check|list|fingerprint|snapshot|diff|assert-unchanged|report`.
- Preflight offline de procedencia, permisos declarados, probes y eventos; distingue READY, BLOCKED y NOT_VERIFIABLE.
- Plantilla y guía TTP instaladas junto a taskboard.py, con manifiesto, hashes, preservación de personalizaciones, backup y rollback.
- Formulario de issues, catálogo de etiquetas y plantilla de PR para revisión trazable.

### Limitations
- El evaluador no ejecuta Codex ni valida por sí solo modelos, permisos efectivos o sandbox.
- Las muestras conductuales corresponden a Codex CLI en Windows; no certifican Codex Desktop, éxito universal, ahorro de tokens ni aislamiento global.
- El preflight no autentica fuentes y las comprobaciones TTP verifican estructura, no la autenticidad de pruebas declaradas.
- Los binarios Linux/macOS se compilan; la instalación y el rollback funcionales se validaron solo en Windows.

## [0.1.3] — 2026-11-03

### Added
- Identidad Chuli; comando `chuli` y Manager TUI en Go (Bubble Tea v2).
- Preview/confirmación para instalar desde release estable o checkout local, diagnóstico y rollback en Codex Windows.
- Tests de unidad y compilaciones cruzadas en CI.

### Compatibility
- Repositorio GitHub y módulo Go conservan temporalmente la ruta previa.
- No se alteran agentes ni skills existentes ni se autoactualiza el binario de Chuli.

## [0.1.2] — 2026-11-02

### Fixed
- P1-1: parseo TOML real y validación previa; encabezados con comentarios no generan tablas duplicadas.
- P1-2: rollback con prevalidación de todos los backups y manifiesto anterior.
- P1-3: plan de actualizaciones explícito y preservación de archivos y claves personalizadas salvo autorización.
- P2-1: verificación distingue sintaxis y deriva de claves administradas de cambios válidos en claves ajenas.

### Added
- Regression fixtures Windows y tests de TOML sin dependencias externas de Python.
- Workflow de publicación manual por SHA aprobado y CI exitoso.

## [0.1.1] — 2026-11-02

### Added
- TTP v1.0 con tareas, dependencias y evidencias.
- Seguimiento nativo `update_plan` configurable, validador de tareas y scripts de reversión.
