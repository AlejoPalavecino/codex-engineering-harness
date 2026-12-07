# Chuli App v3.1 · Corte 1 · Trazabilidad — Especificación

**Estado:** aprobada el 2026-12-07, con los requisitos de la sección 2 y las decisiones T1–T5 de la sección 4; implementación autorizada. La convención de documentos quedó cerrada en la [visión v3 §6.4](chuli-app-v3.md#64-convención-de-documentos) el mismo día, junto con el corte de v3.1 en dos partes.
**Tablero:** [odd/tasks/chuli-app-v3.1.md](../../odd/tasks/chuli-app-v3.1.md)

## 1. Resultado de la entrega

Una persona abre un proyecto en Chuli App y, en una pestaña **Trazabilidad**, ve cómo se conectan sus épicas, historias, requisitos, tareas, PRs y pruebas. La pestaña también muestra los huecos: lo que quedó sin vincular o sin evidencia. La app sigue sin escribir en el proyecto.

**Fuera de este corte:** entornos, promoción y hotfix (Corte 2 de v3.1), ADRs y diagramas como tipos del grafo, edición de documentos y otros proveedores Git.

## 2. Requisitos y criterios de aceptación

Los identificadores `REQ-###` de esta sección son los de este tablero. Fuera de él se citan calificados: `chuli-app-v3.1#REQ-001`.

### REQ-001 · Épicas e historias desde el frontmatter

- Un markdown con frontmatter cuyo `type` es `epic` o `story` entra en el grafo, esté donde esté dentro de los documentos que la app ya lista (los que Git no ignora, sin `.git`, `node_modules` ni `vendor`). La ubicación recomendada es `docs/product/epics/` y `docs/product/stories/`.
- Campos obligatorios en los dos tipos: `id`, `type`, `title` y `status`.
  - `id` sigue el formato `EP-###` en épicas y `US-###` en historias.
  - `status` toma uno de estos valores: `draft`, `ready`, `in_progress`, `done` o `cancelled`.
- Una historia exige además `epic`, con el `id` de una épica existente.
- Una historia puede declarar `requirements` con IDs calificados (`<tablero>#REQ-###`). Acepta lista en línea (`[a, b]`) o lista en bloque (`- a`).
- Cada documento que no cumple aparece en la lista de problemas con su ruta y el motivo exacto:
  - falta el campo X
  - `id` con formato inválido
  - `id` duplicado en A y B
  - épica inexistente
  - requisito con formato inválido (no sigue `<tablero>#REQ-###`)
  - requisito inexistente
  - `status` desconocido
- Un documento con problemas igual se muestra en el grafo con los datos válidos que tenga. Nunca hace fallar la pestaña.

### REQ-002 · Requisitos y tareas de los tableros

- Cada tablero de `odd/tasks/<tablero>.md` con `Trace mode: requirements-v1` aporta sus `REQ-###` como `<tablero>#REQ-###`, con el texto o enlace de su definición.
- Cada tarea aporta `<tablero>#TASK-###` con su título y su estado, y se vincula con los requisitos que lista en `Requirements`.
- Un tablero sin `Trace mode` aporta sus tareas sin requisitos, y la pestaña lo indica como «tablero sin trazabilidad».
- Una tarea que nombra un requisito que su tablero no define aparece como problema.

### REQ-003 · PRs vinculados por su cuerpo

- La app lee los PRs abiertos, mergeados y cerrados del repositorio con `gh`, hasta los 200 más recientes. Los vincula por la sección `## Trazabilidad` de su cuerpo:

  ```markdown
  ## Trazabilidad

  Tareas: chuli-app-visual#TASK-006, chuli-app-v3.0#TASK-009
  Requisitos: chuli-app-visual#REQ-006
  ```

- Cada ID calificado que existe en el proyecto queda vinculado al PR, con su número, título, estado y fecha de merge.
- Un ID que no existe aparece como problema del PR. Un PR sin la sección no genera problema: queda fuera del grafo.
- Sin `gh`, sin sesión o sin remoto, la pestaña sigue funcionando sin PRs. Muestra la misma causa y la misma solución que la pestaña GitHub (v3.0 REQ-008).
- La plantilla de PR de este repositorio incluye la sección `## Trazabilidad`.

### REQ-004 · Estado de prueba de cada tarea

- Cada tarea muestra uno de estos estados de evidencia:
  - **sin evidencia:** `Evidence: none`.
  - **vigente:** el tablero pasa `taskboard.py check --current` para esa tarea.
  - **desactualizada:** la huella cambió.
  - **sin comprobar:** no hay `taskboard.py` o Python; se muestra la causa, como en v3.0 REQ-006.
- En tableros `quality-v1` también se listan los casos de `Verification` con su estado registrado (`passed`, `failed`, `incomplete` o `not-run`).
- La app nunca muestra «vigente» si el validador no lo confirmó.

### REQ-005 · Pestaña Trazabilidad

- La pestaña muestra un árbol épica → historia → requisito → tarea, con los PRs y el estado de evidencia en cada tarea.
  - Los requisitos que ninguna historia nombra quedan bajo «Requisitos sin historia», agrupados por tablero.
  - Las tareas sin requisito quedan bajo «Tareas sin requisito».
- Un panel de huecos cuenta y lista los casos siguientes. Cada uno lleva al elemento con un clic:
  - historia sin requisitos
  - requisito sin tareas
  - tarea DONE sin PR vinculado
  - tarea DONE con evidencia desactualizada o sin evidencia
  - problemas de REQ-001 a REQ-003
- Al hacer clic en una épica o historia se abre su documento en la pestaña Documentos. Al hacer clic en una tarea, se abre su tablero en Tableros. Al hacer clic en un PR, se abre en el navegador, igual que en v3.0.
- Un filtro por texto busca en ID y título sin distinguir acentos, con la misma regla que el árbol de documentos.
- La navegación funciona con teclado: el árbol usa `role="tree"` con flechas para moverse y para plegar o desplegar. Los estados no dependen solo del color.
- Un proyecto sin épicas, historias ni tableros con trazabilidad muestra un estado vacío. Ese estado explica la convención y enlaza la spec.
- Cuando cambia un documento o un tablero, la pestaña se actualiza sola (observador de v3.0). Los PRs se actualizan con «Actualizar».

### REQ-006 · Documentos sin clasificar

- Los markdown sin frontmatter con `type` se listan como «sin clasificar». Se excluyen los tableros de `odd/tasks/`, `README.md`, `CHANGELOG.md`, `AGENTS.md`, `CLAUDE.md`, `LICENSE*` y `CONTRIBUTING.md`.
- Cada uno muestra una **propuesta** de frontmatter:
  - `type` según la carpeta: `epics/` propone `epic`, `stories/` propone `story`; en cualquier otra carpeta propone `doc`.
  - `id` con el siguiente número libre del tipo.
  - `title` tomado del primer `#` o del nombre del archivo.
  - `status: draft`.
- El botón «Copiar» de cada propuesta copia el bloque al portapapeles. La app no escribe el archivo.
- `type: doc` marca un documento de referencia que no entra en el grafo. Con ese tipo, el documento deja de figurar como «sin clasificar».

### REQ-007 · Sin escrituras en el proyecto

- Ninguna operación de este corte escribe dentro del proyecto. El inventario de servicios de `app/services_test.go` incluye los métodos nuevos.
- Recorrer la pestaña Trazabilidad sobre un fixture deja iguales la huella SHA-256 del árbol de trabajo y `git status --porcelain`.

### REQ-008 · Convención documentada

- Un documento de referencia describe la convención con ejemplos que la propia app valida sin problemas: tipos, campos, IDs calificados, sección de trazabilidad del PR y `type: doc`.
- El protocolo de Git del perfil ([GIT-GITHUB](../protocols/GIT-GITHUB.md)) pide la sección `## Trazabilidad` en los PRs de trabajo con tablero, y sus pruebas lo comprueban.

## 3. Calidad transversal

- **Accesibilidad:** árbol navegable por teclado, foco visible y conteos anunciados. Contraste AA con los roles de color del sistema «Fósforo refinado».
- **Rendimiento:** con 500 documentos, 50 tableros y 200 PRs, la pestaña se arma en menos de 2 s, sin contar la llamada a `gh`. Los PRs llegan después sin bloquear el resto.
- **Datos no confiables:** el frontmatter, los tableros y los cuerpos de PR del proyecto se leen como texto. Nunca se interpretan como HTML ni se ejecutan.

## 4. Diseño técnico

| Ruta | Cambio |
| --- | --- |
| `internal/app/trace.go` | Arma el índice y el grafo: documentos, tableros, PRs y problemas. Es Go puro y se prueba con fixtures temporales. |
| `internal/app/docs.go` | El parser de frontmatter suma listas (`[a, b]` y `- a`) para `requirements`, más el campo `epic`. Lo demás se ignora. |
| `internal/app/taskboards.go` | `ParseBoard` suma `Trace mode`, las definiciones `REQ-###` y el campo `Requirements` de cada tarea. |
| `internal/app/github.go` | Agrega una consulta de PRs en todos los estados (`gh pr list --state all --limit 200 --json number,title,state,url,body,mergedAt`) con el mismo manejo de errores. |
| `app/services.go` | `TraceService.Graph(projectID)` y `TraceService.PullRequests(projectID)`, ambos de solo lectura. |
| `app/frontend/src/Trace.tsx` | La pestaña: árbol, panel de huecos, filtro y lista de sin clasificar. |

### Decisiones técnicas a aprobar con esta especificación

| # | Decisión recomendada | Alternativa | Motivo |
| --- | --- | --- | --- |
| T1 | Ampliar el parser propio de frontmatter, que lee solo escalares y listas de los campos conocidos. | Usar `gopkg.in/yaml.v3`. | No suma dependencias y evita alias y anclas de YAML en contenido no confiable. La convención solo necesita esos dos tipos de dato. |
| T2 | Calcular la evidencia vigente invocando `taskboard.py check --current` del perfil, una vez por tablero. | Recalcular las huellas en Go. | Las reglas TTP siguen teniendo una sola fuente, como T4 de v3.0. |
| T3 | Leer los PRs con un tope de 200 y sin paginar. | Paginar todo el historial. | Alcanza para el trabajo activo, acota el tiempo y el volumen de `gh`, y la pestaña dice cuántos PRs leyó. |
| T4 | Agregar `type: doc` para documentos de referencia. | Tratar todo lo que no tenga tipo como «sin clasificar» para siempre. | Sin `doc`, un repo con mucha documentación nunca deja de tener pendientes. |
| T5 | Que la sección `## Trazabilidad` sea parte del protocolo GIT-GITHUB del perfil (REQ-008). | Usarla solo en la plantilla de este repositorio. | La app sirve en cualquier proyecto de la persona; si el protocolo no la pide, los agentes no la escriben. |

## 5. Estrategia de verificación

| Nivel | Herramienta | Cubre |
| --- | --- | --- |
| Backend | `go test ./internal/app/...` con fixtures de épicas, historias, tableros con y sin `Trace mode`, y problemas de cada tipo | REQ-001, 002, 004, 006 |
| GitHub | `gh` simulado en `PATH` con cuerpos de PR válidos, con IDs inexistentes y sin sección; más una comprobación real contra este repositorio | REQ-003 |
| Frontend | Vitest + Testing Library: árbol con teclado, huecos, filtro, navegación y copiar propuesta | REQ-005, 006 |
| Solo lectura | Inventario de servicios y huella de fixture antes y después | REQ-007 |
| Aplicación | Recorrido real con checklist por requisito sobre un fixture y sobre este repositorio | Flujo completo |
| Perfil | `tests/validate_repository.py` comprueba la sección en GIT-GITHUB | REQ-008 |

## 6. Cortes de entrega y Git

- Issue aprobado antes de abrir el primer PR. PRs encadenados de unas 400 líneas de autoría, con el orden del tablero.
- Este documento, el ajuste de la visión y el tablero van en el primer PR.

## 7. Reversión

Las partes nuevas viven en archivos nuevos (`trace.go`, `Trace.tsx`) y en extensiones aditivas de los parsers. Revertir los PRs devuelve la app a v3.0 sin migrar datos. La sección de trazabilidad en los PRs ya abiertos queda como texto inofensivo.
