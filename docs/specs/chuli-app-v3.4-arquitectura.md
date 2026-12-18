# Chuli App v3.4 · Arquitectura — Especificación

**Estado:** diseño aprobado y ejecución autorizada el `2026-12-14` ([issue #126](https://github.com/AlejoPalavecino/codex-engineering-harness/issues/126), `status:approved`). Deriva de la [visión v3](chuli-app-v3.md#4-mapa-de-la-experiencia), de [Chuli App v3.1 · Trazabilidad](chuli-app-v3.1.md) y de las decisiones `A1`–`A4` acordadas en el relevamiento EWP R2 del `2026-12-14`.
**Tablero:** [odd/tasks/chuli-app-v3.4-arquitectura.md](../../odd/tasks/chuli-app-v3.4-arquitectura.md)

---

## 1. Problema y resultado observable

Hasta **v3.3**, Chuli App ya muestra documentación Markdown/Mermaid (`Documentos`), tableros TTP (`Tableros`), PRs/issues (`GitHub`), grafo épica → historia → requisito → tarea → PR (`Trazabilidad`), promoción por entornos (`Entornos`) y terminal con inspector en vivo (`Sesiones`). Sin embargo, en el mapa original de [v3 §4](chuli-app-v3.md#4-mapa-de-la-experiencia) falta la vista dedicada a **Arquitectura**: hoy los ADRs (`ADR-###`) y diagramas (`DG-###`, archivos `.mmd` o imágenes en `docs/diagrams/`) quedan mezclados en el árbol genérico de documentos, sin visibilidad de su estado (`proposed` / `accepted` / `superseded` / `deprecated`), sin cadena navegable de reemplazos ni cruce con los requisitos `<tablero>#REQ-###`.

**Resultado de v3.4:**
1. La barra de pestañas de cada proyecto incorpora **Arquitectura** en **estrictamente solo lectura**, con dos subvistas: **`ADRs`** y **`Diagramas`**.
2. **`ADRs`:** lista filtrable (por estado y búsqueda de texto) de decisiones de arquitectura (`type: adr` o en carpetas de arquitectura), lector Markdown/Mermaid con tarjeta de metadatos (`ID`, estado con símbolo+texto, fecha, cadena navegable `supersedes` ↔ `superseded_by`, enlaces a requisitos `<tablero>#REQ-###`) y alertas claras ante cadenas rotas o ADRs vigentes ya reemplazados.
3. **`Diagramas`:** galería y visor dedicado para diagramas (`type: diagram`, archivos `.mmd`, bloques ````mermaid```` en carpetas de arquitectura e imágenes `.svg`/`.png`/`.jpg`/`.webp` en `docs/diagrams/`), con controles de **zoom / reset**, selector de bloque Mermaid dentro del archivo, botón para ver y **copiar fuente Mermaid**, render seguro por `<img>` `data:` URL sin ejecutar scripts y propuestas copiables de frontmatter cuando un Markdown en carpetas de arquitectura aún no esté clasificado.

**Fuera de v3.4:**
- Edición o escritura directa de ADRs, diagramas o frontmatter desde Chuli App (toda propuesta se entrega como bloque copiable).
- Cruce automático de PRs de GitHub que mencionen `ADR-###` o `DG-###` (queda para una iteración posterior).

---

## 2. Decisiones acordadas (`2026-12-14`)

| # | Decisión | Consecuencia verificable |
| --- | --- | --- |
| `A1` | **Descubrimiento híbrido en solo lectura + propuestas copiables.** Lee frontmatter `type: adr` (`ADR-###`) y `type: diagram` (`DG-###`) en cualquier `.md` del repositorio; además detecta carpetas convencionales (`docs/adr/`, `docs/adrs/`, `docs/diagrams/`, `docs/architecture/`) con bloques ````mermaid```` y archivos sueltos (`.mmd`, `.svg`, `.png`, `.jpg`, `.webp` bajo `docs/diagrams/`), proponiendo frontmatter copiable para `.md` sin clasificar en esas carpetas. | Funciona tanto en proyectos que ya siguen la convención `§6.4` como en repositorios existentes con ADRs o diagramas previos, sin escribir jamás en el proyecto. |
| `A2` | **Ciclo de vida ADR y cruce con requisitos TTP.** Soporta estados `proposed`, `accepted`, `superseded`, `deprecated`, arma la cadena bidireccional navegable `supersedes` ↔ `superseded_by` (con validación de ciclos y referencias inexistentes) y cruza `requirements` (`<tablero>#REQ-###`) contra `odd/tasks/*.md`. | Permite navegar por la historia de decisiones arquitectónicas y saltar directo al requisito/tablero vinculado sin acoplarse a `gh`. |
| `A3` | **Subvistas `ADRs \| Diagramas` («Fósforo refinado»).** La pestaña **Arquitectura** separa un lector especializado de ADRs con filtro de estado y un visor/galería de diagramas con zoom, fuente Mermaid copiable y enlace hacia **Documentos**. | Evita saturar una sola lista mezclada, respeta accesibilidad (teclado + texto junto a color/símbolo) y reutiliza `Mermaid`/`Markdown`. |
| `A4` | **Roadmap + especificación en el mismo PR inicial.** La actualización de [ROADMAP.md](../ROADMAP.md) con el hito `3.3` acompaña a esta especificación y su tablero en `docs/app-v3.4-architecture-spec`. | Mantiene la documentación de trayectoria al día desde el arranque de v3.4. |

---

## 3. Requisitos y criterios verificables

### REQ-001 · Descubrimiento solo lectura de ADRs y metadatos extendidos
- `DocMeta` (`internal/app/docs.go`) extiende de forma retrocompatible los campos opcionales de frontmatter: `date` (fecha texto ISO), `supersedes` (ID o ruta/lista de IDs), `superseded_by` (ID o ruta/lista de IDs) y `kind` (opcional para diagramas), conservando íntegro el comportamiento actual de `ListDocs`, `ReadDoc` e `IndexDocs`.
- `BuildArchitecture(ctx, root)` (`internal/app/architecture.go`) indexa todo Markdown con `type: adr` en el repositorio y detecta ADRs en `docs/adr/*.md` y `docs/adrs/*.md` con frontmatter faltante como entradas sin clasificar con propuesta copiable (`UnclassifiedArchDoc`), sin modificar archivos en disco.
- Los estados reconocidos para `type: adr` son `proposed`, `accepted`, `superseded` y `deprecated`; estados inválidos, IDs que no respetan `ADR-###` o duplicados quedan registrados en `problems` con ruta relativa sin abortar el resto del índice.

### REQ-002 · Cadena de reemplazos y cruce con tableros TTP
- `BuildArchitecture` resuelve la relación `supersedes` y su inversa calculada `supersededBy` entre ADRs del proyecto, detecta enlaces hacia IDs inexistentes, auto-referencias o ciclos, y advierte cuando un ADR con `status: accepted` ya figura reemplazado por otro ADR vigente.
- Cada ADR o diagrama conserva su lista `requirements` en formato `<tablero>#REQ-###`; cuando existen tableros locales (`odd/tasks/*.md`), `BuildArchitecture` valida si cada requisito existe en esos tableros y reporta requisitos inexistentes en `problems`.

### REQ-003 · Descubrimiento de diagramas, extracción Mermaid y activos seguros
- `BuildArchitecture` indexa todo Markdown con `type: diagram` (`DG-###`) y además detecta archivos Markdown bajo `docs/diagrams/` y `docs/architecture/` que contengan bloques ````mermaid```` (extrayendo los bloques en orden junto con su tipo de diagrama inicial) y archivos gráficos bajo `docs/diagrams/` con extensión `.mmd`, `.svg`, `.png`, `.jpg`, `.jpeg` o `.webp`.
- `ReadDiagramAsset(root, relPath)` lee en solo lectura el contenido de un archivo `.mmd` (UTF-8 acotado) o imagen (`.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.svg`) como `data:` URL dentro de límites acotados, validando estrictamente con `resolveFileInside` contra escapes `..`, rutas absolutas, enlaces simbólicos/junctions y carpetas excluidas (`.git`, `node_modules`, `vendor`).

### REQ-004 · `ArchitectureService` read-only e inventario cerrado
- `app/services.go` incorpora `ArchitectureService` (registrado en `app/main.go`) con únicamente dos métodos de **lectura pura**: `Index(ctx, projectID)` y `ReadDiagram(projectID, path)`.
- `app/services_test.go` agrega `ArchitectureService` al inventario cerrado `serviceInventory` de servicios de solo lectura, verifica por reflexión que no haya métodos no auditados ni mutaciones sobre proyectos y mantiene intactos los siete servicios de solo lectura previos más `SessionsService`.
- Un `quality_reviewer` independiente audita `ArchitectureService` y las guardas de `ReadDiagramAsset` antes de cerrar la tarea crítica correspondiente.

### REQ-005 · UI `ADRs | Diagramas` accesible, interactiva y segura («Fósforo refinado»)
- La vista **Arquitectura** presenta subpestañas accesibles (`ADRs` y `Diagramas`) navegables con teclado (`ArrowLeft`/`ArrowRight`, `Home`/`End`), manteniendo aislamiento estricto por `projectID` (al cambiar de proyecto se descartan lecturas pendientes y estado previo) y recarga en vivo ante eventos `docs:changed`.
- En **`ADRs`:** permite filtrar por estado (`todos`, `proposed`, `accepted`, `superseded`, `deprecated`) y búsqueda por ID/título/ruta; muestra la lista con símbolo+texto de estado y, al seleccionar un ADR, renderiza tarjeta de metadatos, enlaces clicables a su cadena `supersedes` / `supersededBy`, requisitos vinculados clicables (navegando a **Tableros** o **Trazabilidad** cuando el host lo provea) y el cuerpo completo usando `<MarkdownView>` + enlace **Abrir en Documentos**.
- En **`Diagramas`:** lista los diagramas encontrados (bloques Mermaid y archivos `.mmd`/imagen), ofrece visor dedicado con controles de **zoom (`-`, `100%`, `+`)**, toggle para ver y **copiar código fuente Mermaid**, render seguro vía `<img src="data:..." alt="...">` para imágenes/SVG (cero `dangerouslySetInnerHTML`) y diagnóstico explícito cuando un diagrama Mermaid tiene sintaxis inválida.

### REQ-006 · Compilación multiplataforma sin `cgo` y aislamiento del perfil
- `CGO_ENABLED=0 go vet ./... && go test ./...` en la raíz, `cd app && go vet ./... && go test -count=1 ./...` y `cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build` pasan en Windows, Linux y macOS.
- El paquete portable del perfil generado por `package_release.py` y verificado con `verify_release.py` sigue excluyendo por completo `app/` e `internal/app/`.

### REQ-007 · Validación end-to-end sobre repositorio real en `chuli-app.exe`
- Compilar `chuli-app.exe` con el frontend embebido, ejecutar una sonda/verificación real sobre un clon descartable con ADRs (con cadena `supersedes`), diagramas `.mmd`/Mermaid/SVG y tabla de requisitos TTP sin modificar un solo byte del checkout del proyecto, confirmar visualmente la pestaña **Arquitectura** en escritorio y documentar la evidencia en `docs/specs/chuli-app-v3.4-arquitectura-recorrido.md`.

---

## 4. Diseño técnico preliminar y plan por cortes

| Ruta | Responsabilidad |
| --- | --- |
| `internal/app/docs.go`, `internal/app/architecture.go`, `internal/app/architecture_test.go` | Extensión retrocompatible de `DocMeta` (`date`, `supersedes`, `superseded_by`, `kind`), indexador solo lectura `BuildArchitecture(ctx, root)` (ADRs, cadenas de reemplazos, diagramas Mermaid/`.mmd`/imágenes, cruce TTP y propuestas copiables), `ReadDiagramAsset` y pruebas unitarias + guardas de ruta. |
| `app/services.go`, `app/main.go`, `app/services_test.go` | Nuevo `ArchitectureService` (`Index`, `ReadDiagram`), registro en `main.go` e inventario cerrado auditado en `TestServicesExposeNoProjectWrites`. |
| `app/frontend/src/api.ts`, `Architecture.tsx`, `App.tsx`, `App.css`, `architecture.test.tsx` | Tipos y `architectureApi`, componente **Arquitectura** (`ADRs \| Diagramas`, zoom/copia Mermaid, cadena `supersedes`, saltos a Tableros/Documentos), integración de pestaña en `App.tsx` y pruebas Vitest/Testing Library. |
| `scripts/verify_release.py`, `tests/validate_repository.py` | Validación CI multiplataforma sin `cgo` (`validate.yml`) y presupuesto del perfil portable excluyendo `app/` e `internal/app/`. |
| `docs/specs/chuli-app-v3.4-arquitectura-recorrido.md` | Registro de compilación de `chuli-app.exe`, verificación real sobre clon descartable y aprobación visual interactiva en escritorio. |

### Cortes de tareas

| Tarea | Resultado verificable | Riesgo |
| --- | --- | --- |
| `TASK-001` | Descubrimiento read-only de ADRs, cadenas `supersedes`, diagramas Mermaid/`.mmd`/imagen, cruce TTP y guardas en `internal/app/docs.go` + `internal/app/architecture.go` | `standard` |
| `TASK-002` | `ArchitectureService` en `app/services.go` + `app/main.go`, inventario cerrado en `app/services_test.go` y auditoría independiente `quality_reviewer` | `critical` |
| `TASK-003` | Pestaña **Arquitectura** (`ADRs \| Diagramas`) en React, controles de zoom/copia, enlaces navegables y pruebas `architecture.test.tsx` | `standard` |
| `TASK-004` | Validación CI multiplataforma sin `cgo` (`validate.yml`) y presupuesto del perfil portable | `standard` |
| `TASK-005` | Recorrido real con `chuli-app.exe` compilada sobre repositorio de prueba en `docs/specs/chuli-app-v3.4-arquitectura-recorrido.md` | `standard` |

---

## 5. Calidad transversal y reversión

- **Rendimiento:** `BuildArchitecture` reutiliza `git ls-files` en una sola pasada y lecturas acotadas (`5 MiB` por `.md`, `8 MiB` por imagen, `512 KiB` para `.mmd`), sin lanzar subprocesos por cada archivo.
- **Seguridad y solo lectura:** jamás se escriben archivos dentro del proyecto analizado; cualquier SVG o imagen pasa por `resolveFileInside` y se muestra como `data:` URL dentro de `<img>` (sin scripts activos ni `dangerouslySetInnerHTML`).
- **Reversión:** las piezas de v3.4 viven en archivos nuevos y en una nueva pestaña aislada; quitar `ArchitectureService` y la pestaña **Arquitectura** devuelve la app al estado exacto de `v3.3`.
