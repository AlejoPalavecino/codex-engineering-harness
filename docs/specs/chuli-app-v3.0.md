# Chuli App v3.0 · Visor — Especificación

**Estado:** aprobada el 2026-12-03, con los requisitos de la sección 2 y las decisiones técnicas T1–T5 de la sección 4; implementación autorizada y completada según su tablero. Deriva de la [visión v3](chuli-app-v3.md).
**Tablero:** [odd/tasks/chuli-app-v3.0.md](../../odd/tasks/chuli-app-v3.0.md)

## 1. Resultado de la entrega

Una persona abre Chuli App, agrega varios repositorios locales y, sin salir de la app, puede leer su documentación y sus tableros TTP renderizados, ver los PRs e issues abiertos y administrar su perfil de Chuli. En esta entrega la app no escribe nada en los proyectos.

**Fuera de v3.0:** grafo de trazabilidad, entornos y promoción (v3.1), sesiones de agente (v3.2), plan en vivo (v3.3) y edición de documentos.

## 2. Requisitos y criterios de aceptación

Cada requisito afina el criterio `APP-xx` de la visión. Los identificadores `REQ-###` son los que usa el tablero.

### REQ-001 · Agregar y quitar proyectos (APP-01)

- Agregar una carpeta que contiene un repositorio Git (`.git` presente o `git rev-parse` exitoso) la muestra en la barra de proyectos con su nombre de carpeta.
- Agregar una carpeta que no es un repositorio Git muestra el error «no es un repositorio Git» y no la registra.
- Agregar dos veces la misma ruta no crea un duplicado.
- La lista persiste tras cerrar y abrir la app. Se guarda en `<UserConfigDir>/chuli-app/projects.json`, que es configuración local y no fuente de verdad del proyecto.
- Quitar un proyecto lo saca de la lista y no modifica, mueve ni borra ningún archivo de su carpeta.
- Si una carpeta registrada deja de existir, el proyecto se muestra como «no disponible» con la opción de quitarlo; la app no falla.

### REQ-002 · Varios proyectos sin mezclar datos (APP-02)

- Con tres proyectos agregados, al seleccionar cada uno, las vistas de documentación, tableros y GitHub muestran solo datos de ese proyecto.
- Prueba de referencia: tres repositorios de fixture con documentos, tableros y remotos distintos; ningún título de un fixture aparece en la vista de otro.
- Volver a un proyecto ya abierto conserva el documento que se estaba leyendo.

### REQ-003 · Documentación renderizada (APP-03)

- La vista de documentación lista los `.md` del proyecto agrupados por carpeta, excluyendo `.git`, `node_modules`, `vendor` y lo que ignore `.gitignore`.
- Un markdown con encabezados, tablas GFM, listas, bloques de código con resaltado y un bloque ` ```mermaid ` válido se muestra formateado y con el diagrama dibujado.
- Los documentos con frontmatter de la [convención](chuli-app-v3.md#64-convención-de-documentos) muestran `id`, `type`, `title` y `status` como ficha al principio; los que no tienen frontmatter se muestran igual, sin ficha.
- Los enlaces relativos entre markdown del mismo proyecto abren el documento destino dentro de la app. Los enlaces externos se abren en el navegador del sistema solo tras un clic de la persona.
- El HTML embebido en el markdown no ejecuta scripts (se sanea antes de mostrarlo) y Mermaid se usa con `securityLevel: "strict"`.

### REQ-004 · Diagramas inválidos (APP-04)

- Un bloque Mermaid con error de sintaxis muestra, en el lugar del diagrama, un aviso con el mensaje de error de Mermaid y la línea indicada por el parser cuando la informa.
- El resto del documento se sigue viendo, incluidos otros diagramas válidos del mismo documento.

### REQ-005 · Cambios en disco (APP-05)

- Si cambia en disco el documento abierto, la vista se actualiza en menos de 2 segundos desde que termina la escritura, sin reabrirlo y conservando la posición de scroll cuando el encabezado visible sigue existiendo.
- Si el documento abierto se borra, la vista lo indica y ofrece volver a la lista.
- Si se crea o borra un `.md`, la lista de documentos se actualiza en menos de 2 segundos.

### REQ-006 · Tableros TTP (APP-06)

- Cada `odd/tasks/*.md` aparece en una vista de tableros con su título, `Approval` y tareas (ID, título, `State`, `Depends on`, `Owner`, `Acceptance`, `Evidence`, `Blocker`), y un conteo de tareas DONE sobre activas (sin contar CANCELLED). Los tableros con trabajo pendiente se listan antes que los terminados.
- La validez se obtiene ejecutando `taskboard.py check` del perfil instalado (`harness/bin/taskboard.py`). Un tablero que falla se marca como inválido con la salida del validador.
- Sin Python o sin el validador, la validez se muestra como «no comprobada» con la causa. Nunca se muestra como válido un tablero no comprobado.

### REQ-007 · PRs e issues abiertos (APP-07)

- Con `gh` instalado y autenticado, para un proyecto cuyo remoto `origin` es de GitHub, la app lista los PRs e issues abiertos mediante `gh pr list` y `gh issue list` con salida JSON y el mismo límite por defecto (30).
- La lista coincide en números y títulos con esos comandos ejecutados en la carpeta del proyecto.
- Cada elemento muestra número, título, autor, etiquetas y fecha de actualización; un clic lo abre en el navegador.
- La app no pide ni guarda tokens propios: usa la sesión de `gh` existente.

### REQ-008 · Sin GitHub (APP-08)

- Si falta `gh`, no está autenticado, no hay red o el remoto no es de GitHub, la vista de GitHub muestra cuál de esas causas aplica y cómo resolverla.
- Las demás vistas siguen funcionando y la app no se bloquea mientras `gh` responde (consultas asíncronas con límite de 15 segundos).

### REQ-009 · Perfil de Chuli desde la app (APP-09)

- La app ofrece, por cliente (Codex, Claude Code, AGY CLI), las acciones instalar, actualizar, diagnosticar y revertir.
- Cada acción usa las mismas funciones de `internal/manager` que la TUI, con su preparación, resumen y confirmación.
- Prueba de equivalencia: sobre un perfil temporal, instalar y revertir desde el servicio de la app deja los mismos archivos, manifiesto y hashes que `chuli` por CLI con los mismos parámetros; `doctor` devuelve el mismo informe.
- Ninguna acción que modifique el perfil se ejecuta sin una confirmación explícita en la UI.

### REQ-010 · Sin escrituras en el proyecto (APP-10)

- Recorrer todas las vistas de v3.0 sobre un repositorio de fixture no cambia ningún archivo: la huella SHA-256 del árbol de trabajo y `git status --porcelain` son idénticos antes y después.
- El backend no expone operaciones de escritura sobre carpetas de proyecto.

### REQ-011 · Compilación y distribución separada

- CI compila la app para Windows, Linux y macOS y ejecuta sus pruebas de backend y frontend.
- El paquete del perfil de Chuli y `scripts/verify_release.py` no incluyen archivos de la app; el presupuesto de tamaño del paquete no cambia.

## 3. Calidad transversal

- **Accesibilidad:** navegación completa por teclado (barra de proyectos, lista de documentos, pestañas), foco visible y contraste AA en el tema de la app.
- **Rendimiento:** con un proyecto de 500 markdown, la lista aparece en menos de 3 segundos en el primer escaneo.
- **Errores:** todo fallo de una integración (git, gh, Python) se muestra con causa y acción sugerida; no se muestran trazas crudas salvo en un detalle desplegable.

## 4. Diseño técnico

### Ubicación en el repositorio

Los servicios viven en el módulo raíz y el punto de entrada Wails en un módulo anidado. Ajuste del 2026-12-03 durante TASK-001: Wails necesita cgo con GTK/WebKit en Linux, y el CI existente corre `go vet ./...` y `go test ./...` en Ubuntu y macOS; con Wails en el módulo raíz se rompería el CI del Manager. Un módulo anidado bajo la misma ruta puede importar `internal/` (la regla de Go es por ruta de importación) y `./...` del módulo raíz no lo recorre.

| Ruta | Módulo | Contenido |
| --- | --- | --- |
| `internal/app/` | raíz | Servicios del backend: `projects`, `docs`, `taskboards`, `github`, `profile`, `watch`. Go puro, sin Wails ni UI; los prueba el CI existente. |
| `app/` | `.../v2/app` (con `replace` a `../`) | Punto de entrada Wails (`main.go`) y adaptadores de servicio (`services.go`). |
| `app/frontend/` | — | Interfaz web con su propio `package.json`. `dist/` se genera con `npm run build` antes de compilar `app/`. |

La lista de proyectos puede redirigirse con `CHULI_APP_PROJECTS=<ruta>` para pruebas o instancias descartables.

### Decisiones técnicas a aprobar con esta especificación

| # | Decisión recomendada | Alternativa | Motivo |
| --- | --- | --- | --- |
| T1 | Versión estable de Wails disponible al empezar TASK-001. **Resuelto:** v3.1.0 (estable, publicada el 2026-11-01). | Fijar v3 alfa/beta. | No apoyar la base en una API que todavía cambia. |
| T2 | Frontend en TypeScript + React + Vite. | Svelte. | Ecosistema maduro para markdown (`react-markdown`, `remark-gfm`, `rehype-sanitize`) y para la terminal embebida de v3.2 (`xterm.js`). |
| T3 | `fsnotify` para observar cambios, con debounce de 300 ms. | Sondeo periódico. | Cumple REQ-005 sin consumo constante. |
| T4 | Validar tableros invocando `taskboard.py` del perfil; parsear la estructura en Go solo para mostrarla. | Reimplementar el validador en Go. | Una sola fuente de reglas TTP; evita divergencias. |
| T5 | GitHub vía `gh` como proceso hijo con salida JSON. | Cliente HTTP con token propio. | Reutiliza la sesión de la persona y no maneja credenciales. |

### Seguridad

- El backend solo lee dentro de las carpetas registradas: rechaza rutas absolutas, `..` y **cualquier** enlace simbólico o junction en la ruta (también los que apuntan dentro del proyecto, porque `filepath.EvalSymlinks` no resuelve junctions en Windows). Lee con tope de 5 MB sobre el archivo abierto.
- Contenido de los proyectos tratado como no confiable: HTML saneado (`rehype-sanitize`), Mermaid en `securityLevel: "strict"`, enlaces externos solo por clic explícito (el clic medio se bloquea), y un error de render queda contenido en el documento sin dejar la app en blanco.
- Content-Security-Policy en `app/frontend/index.html`: sin scripts inline ni externos y sin carga de recursos remotos. Una imagen remota en un markdown no se carga (evita píxeles de rastreo); se muestra su texto alternativo.
- Toda invocación de `git` pasa por `gitCommand` (`internal/app/git.go`), que antepone `-c core.fsmonitor=false`: una carpeta copiada o descomprimida trae su propio `.git/config`, y `core.fsmonitor` ahí puede nombrar un comando que `git ls-files` ejecutaría. La opción de línea de comando gana también sobre un `include.path` del repositorio.
- `gitCommand` además fija `GIT_NO_LAZY_FETCH=1`, `GIT_ALLOW_PROTOCOL=none`, `GIT_TERMINAL_PROMPT=0` y `GCM_INTERACTIVE=never`, y oculta la consola en Windows. Ese `.git/config` también puede declarar un clon parcial (`extensions.partialClone`, `remote.<n>.promisor`) y un `core.sshCommand` o un remoto `ext::`; si el índice necesita un objeto ausente (un árbol de un índice disperso, o un `.gitignore` con `skip-worktree` que no está en disco), `ls-files` o `status` lo traerían del remoto ejecutando ese comando. Con el entorno, git rechaza todo transporte (`GIT_ALLOW_PROTOCOL` gana sobre `protocol.allow` del repositorio) y la lectura sigue sin ese objeto o, según la versión de git, falla en un clon parcial real; en ese caso la app explica que falta un objeto y qué hacer si se confía en el proyecto (`ErrMissingGitObject`). `ListDocs` y el índice de Arquitectura listan con `gitListFiles`, que pasa además `--sparse` para no expandir un índice disperso: git 2.56 termina con un fallo de segmentación al expandirlo si falta un árbol que no puede traer; con git anterior a 2.35, que no conoce la opción, lista sin ella. Solo `gitRemoteCommand` conserva los transportes, sin pedir credenciales. Pruebas: `TestListDocsDoesNotFetchMissingSparseTree`, `TestListDocsDoesNotFetchMissingSkipWorktreeBlob`, `TestGitStatusDoesNotFetchMissingSkipWorktreeBlob` y `TestGitCommandEnvironments` en `internal/app/docs_test.go`.
- `ls-remote` (`lsRemote`, `defaultBranch`) corre con `lsRemoteOrigin` (`internal/app/git_untrusted.go`): lee la URL de `origin` y consulta el remoto desde una carpeta temporal vacía, sin cargar el `.git/config` del proyecto, y con `ext::` prohibido. Consecuencia: un `core.sshCommand` o un helper de credenciales definido solo en el proyecto, o un `includeIf "gitdir:"` de la persona, no se aplica a esa consulta; si el acceso depende de eso, la app informa que no pudo leer el remoto.
- `status`, `diff` y `worktree remove` corren con `gitContentCommand`: ejecutan los filtros `clean` que asigna `.gitattributes`, y el `.git/config` del proyecto puede definirlos como cualquier comando. Los filtros definidos en el proyecto se reemplazan por la definición propia de la persona con el mismo nombre (por ejemplo, Git LFS instalado para el usuario) o se desactivan. Requiere git 2.31 o posterior. Consecuencia: con un filtro definido solo en el proyecto (`git lfs install --local`, git-crypt), un archivo puede figurar como modificado. Pruebas: `internal/app/git_untrusted_test.go`.
- Riesgo residual: `git worktree add`, que la persona dispara al iniciar una sesión, conserva los transportes (en un clon parcial puede necesitar traer blobs) y los filtros `smudge` del proyecto.
- Procesos hijos (`git`, `gh`, `python`) con argumentos como lista, nunca con shell, y con límite de tiempo.
- El observador de cambios (`internal/app/watch.go`) observa solo el proyecto abierto, no sigue enlaces ni junctions, excluye `.git`, `node_modules` y `vendor`, y se limita a 4000 carpetas: si las supera, la app lo avisa y sigue funcionando sin actualización en vivo.

**Riesgos residuales aceptados (revisión independiente de TASK-003, 2026-12-03):** un hardlink preexistente dentro del proyecto puede apuntar a un archivo de afuera (git no los crea al hacer checkout); carreras locales entre validar y abrir una ruta requieren un atacante que ya ejecuta código en la máquina; el menú contextual de WebView2 puede ofrecer abrir un enlace en ventana propia; las anclas internas (`#titulo`) y las notas al pie todavía no navegan; las imágenes relativas del proyecto todavía no se muestran. En Windows, un `.git/config` copiado puede declarar `include.path` o `core.excludesFile` con rutas UNC (`//host/share/...`); git las lee al listar y esa conexión SMB puede exponer el hash NTLM del usuario a ese host. No ejecuta código, afecta a cualquier herramienta git sobre esa carpeta y `include.path` no se puede desactivar desde la línea de comando.

## 5. Estrategia de verificación

| Nivel | Herramienta | Cubre |
| --- | --- | --- |
| Backend | `go test ./internal/app/...` con repositorios de fixture en directorios temporales | REQ-001, 002, 005, 006, 008, 009, 010 |
| Frontend | Vitest + Testing Library | REQ-003, 004, ficha de frontmatter, estados de error |
| Integración GitHub | Prueba con `gh` simulado (ejecutable falso en `PATH`) y una comprobación manual contra un repositorio real | REQ-007, 008 |
| Aplicación | Ejecución real de la app con checklist por requisito, registrada en el tablero | Flujo completo, teclado y accesibilidad |
| CI | Workflow existente ampliado | REQ-011 |

**Límite conocido:** no hay prueba E2E automatizada de la ventana Wails en v3.0. La verificación del flujo completo es manual con checklist; automatizarla queda como mejora posterior.

## 6. Cortes de entrega y Git

- Rama base de trabajo: `feat/chuli-app-v3.0` desde `main`, con PRs encadenados por tarea según [GIT-GITHUB](../protocols/GIT-GITHUB.md).
- Cada tarea del tablero apunta a un PR de unas 400 líneas de autoría. Los archivos generados por Wails o Vite y los lockfiles se informan aparte.
- La visión y esta especificación van en el primer PR, junto con el tablero.

## 7. Reversión

La app vive en rutas nuevas (`internal/app/`, `app/`) y no cambia el perfil ni el Manager CLI. Revertir es revertir esos PRs. Los usuarios desinstalan la app sin afectar perfil ni proyectos; `projects.json` puede borrarse sin pérdida de datos de proyecto.
