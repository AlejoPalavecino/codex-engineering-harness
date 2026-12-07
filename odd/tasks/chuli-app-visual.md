# Feature: Chuli App · Diseño visual y lectura de documentos

- **Spec:** #especificacion
- **Design:** #diseno-tecnico
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

> Diseño aprobado el 2026-12-06: dirección «Fósforo refinado», imágenes locales incluidas y entrega en dos cortes (Corte 1: sistema visual + documentos; Corte 2: Tableros, GitHub y Perfil). Implementación del Corte 1 autorizada el 2026-12-06.

## Especificacion

- **REQ-001:** Las imágenes locales referenciadas por un documento (png, jpg, gif, webp, svg) se ven dentro de la app. Las rutas fuera del proyecto, los enlaces que salen de él, las extensiones no admitidas y los archivos mayores al límite se rechazan sin leerse, y la app muestra una tarjeta con el texto alternativo y el motivo. Leer imágenes no escribe en el proyecto.
- **REQ-002:** La app usa un sistema visual con roles de color fijos (verde: acción, foco y estado correcto; beige: títulos y marcas; ámbar: advertencia; rojo: error) con contraste AA, monoespaciada para la interfaz y sans para la lectura. La barra lateral y el encabezado del proyecto quedan fijos y solo el contenido se desplaza. «Quitar proyecto…» deja de competir con el título.
- **REQ-003:** Un documento abierto muestra su ruta navegable, el título del frontmatter cuando existe, una columna de lectura de ~72 caracteres y un índice de sus títulos `##`/`###` que marca la sección visible y salta a ella con mouse o teclado.
- **REQ-004:** El árbol de documentos agrupa por carpeta con carpetas plegables, permite filtrar por nombre o ruta y marca el documento actual con algo más que color.
- **REQ-005:** Los bloques de código muestran su lenguaje y un botón «Copiar» con aviso accesible; los avisos de GitHub (`> [!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]`, `[!CAUTION]`) se muestran como recuadros con título; Mermaid usa la paleta de la app.
- **REQ-006:** (Corte 2) Tableros, GitHub y Perfil usan el mismo sistema visual; las acciones de riesgo del Perfil (Revertir) se distinguen de las demás.

Se excluyen: tema claro, fuentes descargadas, edición de documentos.

## Diseno tecnico

- **Imágenes:** `internal/app.ReadImage(root, docPath, src)` resuelve `src` relativo al documento (sin `?`/`#`, con percent-encoding decodificado), rechaza esquemas y rutas absolutas, y recorre el camino con `resolveFileInside` (el mismo control de enlaces que `ReadDoc`). Rechaza las carpetas `.git`, `node_modules` y `vendor` por identidad de archivo (`os.SameFile`), así que también bajo otra capitalización, con punto final o con alias 8.3; exige archivo regular, admite solo extensiones de imagen, limita a 8 MiB y devuelve un `data:` URL. `DocsService.ReadImage` lo expone; el frontend lee una vez cada imagen por versión del documento. El frontend lo muestra en `<img>` (un SVG en `<img>` no ejecuta scripts); la CSP ya admite `img-src data:`. URLs remotas no se cargan.
- **Estilos:** solo CSS en `App.css` con variables por rol; sin dependencias nuevas.
- **Índice y árbol:** se calculan en el frontend a partir del DOM renderizado y de `ListDocs`; el filtro no consulta el backend.
- **Copiar:** `navigator.clipboard.writeText`; si falla, el aviso lo dice.

## Seguimiento Git

- **Issue:** #91 (`status:approved`, 2026-12-06). Los PRs usan `Refs #91`: el Corte 2 queda pendiente.
- **Estrategia:** dos PRs encadenados, cada uno con código, pruebas y su estado en este tablero.
  1. #92 · `feat/app-local-images` → `main`: TASK-001 (imágenes locales; backend, renderizado y caché).
  2. #93 · `feat/app-visual-docs` → `feat/app-local-images`: TASK-002…005 (sistema visual y lectura de documentos). Vuelve a registrar la evidencia de TASK-001 porque comparte `Markdown.tsx`, `Docs.tsx` y sus pruebas.
- **Próximo paso:** revisión de ambos PRs, en orden. TASK-006 (Corte 2) después de integrarlos.

## Tasks

### TASK-001 — Ver las imágenes locales de un documento
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Verification:** internal/app/images_test.go, internal/app/readonly_test.go, app/services_test.go, app/frontend/src/markdown.test.tsx
- **Acceptance:** Una imagen png/svg dentro del proyecto se muestra en el documento; `../` (también percent-encoded), rutas absolutas, URLs remotas, enlaces que salen del proyecto, las carpetas `.git`/`node_modules`/`vendor` bajo cualquier nombre equivalente, extensiones no admitidas y archivos de más de 8 MiB se rechazan con un motivo visible; la huella del proyecto no cambia tras leer imágenes.
- **Scope:** ["internal/app/images.go", "internal/app/images_test.go", "internal/app/docs.go", "internal/app/readonly_test.go", "app/services.go", "app/services_test.go", "app/frontend/src/api.ts", "app/frontend/src/Markdown.tsx", "app/frontend/src/Docs.tsx", "app/frontend/src/markdown.test.tsx", "app/frontend/src/docs-reading.test.tsx"]
- **Evidence:** {"command": "go test -count=1 ./internal/app/ + cd app && go test -count=1 . + npx vitest run (app/frontend) + revisión independiente (quality_reviewer, 2 rondas) + chuli-app.exe real en Windows 11", "result": "Go: internal/app ok (images_test: resolución relativa al documento con ?/# y %20; rechazo de ../, %2e%2e, absolutas, UNC, esquemas, data:, extensiones, >8 MiB con límite exacto, junction afuera y .git/node_modules incluidas .GIT, Node_Modules, .git., .git%2e y GIT~1 vía os.SameFile; readonly_test: EveryReadView lee una imagen y la huella SHA-256 + git status quedan iguales; PathsOutside rechaza escapes de imagen); app: inventario incluye DocsService.ReadImage. RED previo: variantes de .git leídas sin error. Frontend: 68 pruebas OK (imagen local, tarjeta con motivo, remotas sin descarga, una lectura por imagen repetida y relectura al cambiar el .md). Revisión ronda 1: CAMBIOS NECESARIOS (MEDIA carpetas excluidas por variantes de nombre en Windows; BAJAS callout [!constructor], FIFO/no regular y lecturas repetidas, tablero desalineado), todo corregido; ronda 2: APROBADO con sondeos repetidos y mutaciones (throughExcludedDir, IsRegular, hasOwn, caché) detectadas. App real: el README muestra el logo PNG y el diagrama SVG del repo. Límites: FIFO en Linux/macOS razonado, no ejecutado; una imagen editada sin tocar el .md se ve vieja hasta releer el documento (el observador mira solo .md); hardlinks como en v3.0.", "candidate": "sha256:c04312c7e911d805a9700b36b35637429fb59b81c4004e0c5aae8c42e2b007c0"}
- **Blocker:** none

### TASK-002 — Usar la app con el sistema visual Fósforo refinado
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Verification:** app/frontend/src/App.test.tsx, contraste calculado de la paleta y recorrido real de la app
- **Acceptance:** La barra lateral y el encabezado del proyecto no se desplazan al bajar en un documento; los colores de texto cumplen AA sobre su fondo; «Quitar proyecto…» queda como acción secundaria y conserva su confirmación.
- **Scope:** ["app/frontend/src/App.css", "app/frontend/src/App.tsx", "app/frontend/src/App.test.tsx", "app/frontend/src/projects.test.tsx"]
- **Evidence:** {"command": "npx vitest run (app/frontend: 8 archivos) + contraste WCAG calculado de la paleta + chuli-app.exe real maximizado en Windows 11", "result": "65 pruebas OK (App y projects incluidas: el orden de foco empieza en Agregar proyecto y Quitar proyecto conserva su confirmación). Contraste de texto/muted/verde/beige/ámbar/rojo entre 6.8:1 y 16.5:1 sobre bg, surface, surface-2 y sunken; texto sobre botón verde 10.1:1. App real: al saltar a la sección 4 de una spec larga, barra lateral, nombre del proyecto y pestañas quedan fijos y solo el documento se desplaza; Quitar proyecto pasó a acción secundaria a la derecha del encabezado. No probado: macOS/Linux ni ventanas menores a 860 px.", "candidate": "sha256:9639fbf075d80905be7199c94f7dffdaac28aa2a389e5c49608b20a06c651046"}
- **Blocker:** none

### TASK-003 — Leer documentos largos con índice y columna de lectura
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-003
- **Verification:** app/frontend/src/docs-reading.test.tsx y recorrido real con teclado
- **Acceptance:** Un documento con frontmatter muestra su título y la ruta navegable; el índice lista sus `##`/`###`, activar una entrada lleva a esa sección y la entrada visible queda marcada con `aria-current`.
- **Scope:** ["app/frontend/src/Docs.tsx", "app/frontend/src/Outline.tsx", "app/frontend/src/docs-reading.test.tsx", "app/frontend/src/live.test.tsx", "app/frontend/src/App.css"]
- **Evidence:** {"command": "npx vitest run (app/frontend, 8 archivos) + chuli-app.exe real maximizado en Windows 11", "result": "67 pruebas OK; docs-reading.test.tsx: ruta navegable con aria-current y carpeta que filtra el árbol, título del frontmatter en la ficha, índice con ## y ### que salta (scrollIntoView), enfoca el título y marca aria-current=location, sin índice con menos de dos secciones; live.test.tsx conserva la posición desplazando el panel del documento. Mutación: sin setActive al pulsar, falla. App real: docs/specs/chuli-app-v3.0.md muestra docs › specs › archivo, índice lateral con 25 entradas; pulsar 4. Diseño técnico salta a la sección y la marca. No probado: ventanas menores a 1180 px (el índice se oculta por CSS). Revalidado tras la caché de imágenes de TASK-001 (Docs.tsx y docs-reading.test.tsx): 68 pruebas OK.", "candidate": "sha256:2c9a943e56f832fb4b431c7bd5ae52ca597c3721e041627b702a341e12d12d9a"}
- **Blocker:** none
- **Reopen reason:** TASK-001 cambió Docs.tsx (caché de imágenes) y docs-reading.test.tsx

### TASK-004 — Encontrar documentos en un árbol plegable con filtro
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-004
- **Verification:** app/frontend/src/docs-reading.test.tsx
- **Acceptance:** Plegar una carpeta oculta sus documentos y lo anuncia con `aria-expanded`; filtrar muestra solo los documentos que coinciden y un mensaje cuando no hay ninguno; el documento actual lleva `aria-current` y un marcador visible.
- **Scope:** ["app/frontend/src/Docs.tsx", "app/frontend/src/DocTree.tsx", "app/frontend/src/docs-reading.test.tsx", "app/frontend/src/projects.test.tsx", "app/frontend/src/App.css"]
- **Evidence:** {"command": "npx vitest run (app/frontend, 8 archivos) + chuli-app.exe real maximizado en Windows 11", "result": "67 pruebas OK; docs-reading.test.tsx: plegar y desplegar con clic y con Enter anuncia aria-expanded y oculta/muestra documentos; filtro por nombre o ruta sin distinguir acentos, mensaje sin coincidencias y Escape limpia; documento abierto con aria-current=page. Las carpetas arrancan abiertas para conservar la lista completa que esperan las pruebas de v3.0 (projects.test.tsx solo excluye los botones de carpeta). Mutaciones: sin plegar y sin quitar acentos fallan. App real: filtrar chuli-app-v3.0 deja docs/specs y odd/tasks con un documento cada uno; el actual lleva marcador ▸. Revalidado tras la caché de imágenes de TASK-001 (Docs.tsx y docs-reading.test.tsx): 68 pruebas OK.", "candidate": "sha256:60d33291710f624135a2d8a7de8187593e124704cde4d2da898f3174070b8fd5"}
- **Blocker:** none
- **Reopen reason:** TASK-001 cambió Docs.tsx (caché de imágenes) y docs-reading.test.tsx

### TASK-005 — Copiar código y distinguir avisos en los documentos
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Verification:** app/frontend/src/markdown.test.tsx
- **Acceptance:** Un bloque ```go muestra «go» y al pulsar «Copiar» el portapapeles recibe el código y se anuncia «Copiado»; un fallo del portapapeles se anuncia; `> [!WARNING]` se muestra como recuadro «Advertencia» sin el marcador literal.
- **Scope:** ["app/frontend/src/Markdown.tsx", "app/frontend/src/markdown.test.tsx", "app/frontend/src/App.css"]
- **Evidence:** {"command": "npx vitest run (app/frontend, 8 archivos) + chuli-app.exe real en Windows 11 (README, bloque sh) + Get-Clipboard", "result": "67 pruebas OK; markdown.test.tsx: etiqueta de lenguaje, Copiar entrega el código exacto y anuncia Copiado en role=status, un fallo del portapapeles anuncia No se pudo copiar; avisos NOTE/WARNING con título y sin el marcador; marcadores desconocidos o heredados de Object ([!constructor]) quedan como cita común. Mutaciones: sin rehypeCallouts y con kind in CALLOUTS fallan. App real (WebView2): el bloque sh muestra sh y Copiar; al pulsarlo aparece Copiado y Get-Clipboard devuelve las dos primeras líneas exactas del bloque. Mermaid en la app real: el diagrama de docs/specs/chuli-app-v3.md (sección 4) se dibuja con bordes verdes, fondo hundido y texto monoespaciado. No probado en la app real: avisos (ningún .md del repo los usa), cubiertos por pruebas.", "candidate": "sha256:780dd942395677f05f0a3aa8522f8c926e90ac6de0fcd20026ec6361b0ab12ee"}
- **Blocker:** none

### TASK-006 — Tableros, GitHub y Perfil con el mismo sistema visual
- **State:** PLANNED
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Verification:** app/frontend/src/taskboards.test.tsx, app/frontend/src/github.test.tsx, app/frontend/src/profile.test.tsx y recorrido real
- **Acceptance:** Las tres vistas usan los roles de color y tipografía de REQ-002; Revertir se distingue visualmente como acción de riesgo y conserva su confirmación.
- **Scope:** ["app/frontend/src/Taskboards.tsx", "app/frontend/src/GitHub.tsx", "app/frontend/src/Profile.tsx", "app/frontend/src/App.css"]
- **Evidence:** none
- **Blocker:** none
