# Recorrido de Chuli App v3.4 (Arquitectura) en repositorio real

Registro de verificación de [`TASK-005`](../../odd/tasks/chuli-app-v3.4-arquitectura.md#task-005--validar-recorrido-real-de-arquitectura-con-chuli-appexe) sobre un clon local descartable de `AlejoPalavecino/chuli-app-entornos-demo`, al que se agregaron ADRs, diagramas y referencias a requisitos TTP en un commit local que no se publica.

- **Repositorio de prueba:** `https://github.com/AlejoPalavecino/chuli-app-entornos-demo` (clon local descartable `demo-clone` en `e7ebb0e` + commit local de fixtures `f4bd4fa`, sin mutar el remoto)
- **Especificación verificada:** [Chuli App v3.4 · Arquitectura](chuli-app-v3.4-arquitectura.md) (`REQ-007`)
- **Estado actual:** completo. Sonda automática del servicio sobre el clon (sección 2), vista previa de la interfaz con esos datos en Chromium (sección 3) y prueba en escritorio con `chuli-app.exe`, aprobada por la persona responsable el `2026-12-19` (sección 4).

---

## 1. Fixtures del clon descartable

Sobre `demo-clone` (tablero existente `odd/tasks/demo.md` con `REQ-001`–`REQ-003`) se agregaron:

| Archivo | Qué ejercita |
| --- | --- |
| `docs/adr/0001-monolito.md` | `ADR-001`, `superseded`, `superseded_by: ADR-002`, requisito `demo#REQ-001`. |
| `docs/adr/0002-hotfix-separado.md` | `ADR-002`, `accepted`, `supersedes: ADR-001`, requisitos `demo#REQ-001` y `demo#REQ-002`, tabla en el cuerpo. |
| `docs/adr/0003-colas.md` | `ADR-003`, `proposed`, `supersedes: [ADR-002, docs/adr/0099-no-existe.md]` (un reemplazo inexistente) y `demo#REQ-404` (requisito inexistente). |
| `docs/adr/0004-sin-frontmatter.md` | ADR sin frontmatter: la app debe proponer uno copiable. |
| `docs/diagrams/flujo.md` | `DG-001`, dos bloques Mermaid (fence con backticks y con tildes, el primero precedido por un comentario `%%`). |
| `docs/diagrams/estados.mmd` | Archivo `.mmd` con saltos de línea CRLF. |
| `docs/diagrams/contexto.svg` | SVG con un `<script>` que cambiaría el título del documento si se ejecutara. |
| `docs/architecture/sin-tipo.md` | Markdown con Mermaid sin `type`: la app debe proponer un frontmatter de diagrama. |
| `docs/diagrams/fuera.svg` (sin versionar) | Enlace simbólico hacia un archivo fuera del clon. |

Para repetirlo en Windows, alcanza con crear esos archivos (el contenido exacto no importa mientras conserve los campos de la tabla), hacer un commit local y **no** hacer push. El enlace simbólico es opcional en Windows: los casos de junction y alias NTFS ya están cubiertos por pruebas que solo corren en ese sistema.

---

## 2. Sonda del servicio sobre el clon

Se llamó a `BuildArchitecture` y `ReadDiagramAsset` (el código que usa `ArchitectureService`) con `go1.26.0 linux/amd64`, el `2026-12-19`, sobre `demo-clone`:

1. **ADRs y cadena de reemplazos:** se indexaron `ADR-001`, `ADR-002` y `ADR-003`. La cadena resuelve en los dos sentidos: `ADR-001` → reemplazado por `ADR-002`; `ADR-002` reemplaza a `ADR-001` y queda reemplazado por `ADR-003` (deducido del `supersedes` de `ADR-003`).
2. **Requisitos TTP:** `demo#REQ-001`, `demo#REQ-002` y `demo#REQ-003` quedan `known` con `boardPath: odd/tasks/demo.md`; `demo#REQ-404` queda `missing`.
3. **Avisos:** exactamente dos, ambos en `docs/adr/0003-colas.md`: `requisito inexistente: demo#REQ-404` y `supersedes apunta a un ADR inexistente: docs/adr/0099-no-existe.md`.
4. **Diagramas:** cuatro. `DG-001` (`markdown`, bloques `flowchart` y `sequenceDiagram`, un requisito); `sin-tipo.md` (`markdown`, bloque `graph`); `estados.mmd` (`mermaid`); `contexto.svg` (`image`). El enlace `fuera.svg` no aparece en el índice.
5. **Propuestas copiables:** `ADR-004` para `docs/adr/0004-sin-frontmatter.md` (título con comillas, escapado en YAML) y `DG-002` para `docs/architecture/sin-tipo.md`.
6. **Lectura de activos:** `estados.mmd` devuelve el texto con los CRLF normalizados; `contexto.svg` devuelve una `data:image/svg+xml;base64,…` URL. Se rechazan `docs/diagrams/fuera.svg` (pasa por un enlace), `../outside.svg` (sale del proyecto), `.git/config` y un `.md` (no es un diagrama). Ningún mensaje de error incluye rutas absolutas.
7. **Solo lectura:** `git status --porcelain`, `HEAD` y el hash de todos los archivos fuera de `.git` quedaron iguales antes y después de la sonda.

---

## 3. Vista previa de la interfaz con los datos de la sonda

La salida de la sonda se cargó en `ArchitectureView` mediante una API simulada y se abrió en Chromium (Playwright, servidor de desarrollo Vite, con la misma Content-Security-Policy de `index.html`). Esto **no** sustituye la prueba en `chuli-app.exe`: no pasa por Wails ni por WebView2.

- **ADRs:** lista con estado en texto y símbolo (`↷ superseded`, `● accepted`, `○ proposed`); la ficha de `ADR-002` muestra "Reemplaza a" y "Reemplazado por" navegables, los dos requisitos como enlaces y la tabla del cuerpo renderizada.
- **Avisos:** el panel general lista los dos avisos; la ficha de `ADR-003` los repite arriba y marca en línea el reemplazo no encontrado y el requisito que no existe en el tablero.
- **Diagramas:** Mermaid renderizado para `DG-001` (selector de bloque `1 · flowchart` / `2 · sequenceDiagram`), `sin-tipo.md` y `estados.mmd`; zoom `−`/`100%`/`+` llevado al 150 %; "Ver fuente" y "Copiar" disponibles.
- **SVG:** `contexto.svg` se muestra como imagen y el `<script>` no se ejecuta (el título del documento siguió siendo `Chuli`).
- **Sin clasificar:** las dos propuestas aparecen con su botón "Copiar".

Los archivos temporales de la vista previa se borraron; no forman parte del repositorio.

---

## 4. Prueba en escritorio con `chuli-app.exe`

Pasos del recorrido:

1. Compilar con `cd app/frontend && npm ci && npm run build` y luego `cd app && CGO_ENABLED=0 go build -trimpath -o <scratch>/chuli-app.exe .`.
2. Abrir la app con un perfil aislado (`CHULI_APP_PROJECTS` apuntando a una carpeta descartable) y agregar `demo-clone` como proyecto.
3. En **Arquitectura → ADRs**: recorrer la cadena `ADR-001` → `ADR-002` → `ADR-003` con los enlaces, filtrar por estado, buscar sin tildes, abrir un requisito en **Tableros** y un ADR en **Documentos**.
4. En **Arquitectura → Diagramas**: cambiar de bloque en `DG-001`, usar zoom y "Restablecer", copiar la fuente Mermaid, abrir `contexto.svg` y `estados.mmd`.
5. Editar un ADR en el clon con la app abierta y comprobar que la vista se recarga sola.
6. Al cerrar, confirmar con `git status --porcelain` y `git rev-parse HEAD` que el clon no cambió.

| Campo | Valor |
| --- | --- |
| Fecha | `2026-12-19` |
| Binario (bytes) | no informado |
| WebView2 | no informado |
| Resultado | Aprobado: la persona responsable informó que el recorrido en `chuli-app.exe` "salió todo bien". |
| Observaciones | Sin observaciones. No se registraron por separado el tamaño del binario, la versión de WebView2 ni la salida de `git status` posterior: la aprobación cubre el recorrido completo de la lista. |

---

## 5. Checklist

| Requisito | Estado | Evidencia |
| --- | --- | --- |
| `REQ-007` · sonda sobre repositorio real | Cumplido | Sección 2: índice, cadena, cruce TTP, avisos, propuestas, lectura y rechazo de activos, clon intacto. |
| `REQ-007` · interfaz con datos reales | Cumplido en navegador | Sección 3; no reemplaza la prueba en WebView2. |
| `REQ-007` · recorrido en `chuli-app.exe` aprobado en escritorio | Cumplido | Sección 4: aprobación de la persona responsable el `2026-12-19`. |

## Límites conocidos

- El rechazo de `.git/config` informa "la ruta sale de la carpeta del proyecto", que es seguro pero impreciso: la ruta está dentro del proyecto, en una carpeta excluida.
- `ReadDiagramAsset` acepta `.gif`, pero el índice no lista `.gif` bajo `docs/diagrams/`. Así lo define la especificación; queda anotado por si se quiere alinear.
