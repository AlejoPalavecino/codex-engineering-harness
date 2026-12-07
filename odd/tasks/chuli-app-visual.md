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
- **Integración:** #92 y #93 mergeados en `main` el 2026-12-07 (merge commits 7d46625 y 4460490).
- **Corte 2:** TASK-006 en la rama `feat/app-visual-rest`; cierra #91.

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
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build; chuli-app.exe real (Documentos y barra lateral) tras el Corte 2","result":"Reverificaci\u00f3n tras el Corte 2, que solo cambi\u00f3 las reglas de Tableros, GitHub y Perfil en App.css y quit\u00f3 los alias --panel/--accent/--warn/--danger sin usos (grep sin resultados). tsc OK, 70 pruebas OK (incluidas las de TASK-002), build OK. App real (Windows 11, maximizada): barra lateral, marca y vista Documentos del README igual que en el Corte 1 (marco fijo, \u00e1rbol, \u00edndice, imagen y estilos de lectura).","candidate":"sha256:eaa8e2bd974714cdd7ef864ecffb03dfbaf0ee81d143f8232c5e6225a5f49e1c"}
- **Blocker:** none
- **Reopen reason:** Corte 2 cambió App.css (vistas de Tableros, GitHub y Perfil; sin alias de compatibilidad); repetir verificación

### TASK-003 — Leer documentos largos con índice y columna de lectura
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-003
- **Verification:** app/frontend/src/docs-reading.test.tsx y recorrido real con teclado
- **Acceptance:** Un documento con frontmatter muestra su título y la ruta navegable; el índice lista sus `##`/`###`, activar una entrada lleva a esa sección y la entrada visible queda marcada con `aria-current`.
- **Scope:** ["app/frontend/src/Docs.tsx", "app/frontend/src/Outline.tsx", "app/frontend/src/docs-reading.test.tsx", "app/frontend/src/live.test.tsx", "app/frontend/src/App.css"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build; chuli-app.exe real (Documentos y barra lateral) tras el Corte 2","result":"Reverificaci\u00f3n tras el Corte 2, que solo cambi\u00f3 las reglas de Tableros, GitHub y Perfil en App.css y quit\u00f3 los alias --panel/--accent/--warn/--danger sin usos (grep sin resultados). tsc OK, 70 pruebas OK (incluidas las de TASK-003), build OK. App real (Windows 11, maximizada): barra lateral, marca y vista Documentos del README igual que en el Corte 1 (marco fijo, \u00e1rbol, \u00edndice, imagen y estilos de lectura).","candidate":"sha256:dea686454125314a6f4a2a02f70758b282a398a4cc0ffeebf68ed601b0ff06f6"}
- **Blocker:** none
- **Reopen reason:** TASK-001 cambió Docs.tsx (caché de imágenes) y docs-reading.test.tsx
- **Reopen reason:** Corte 2 cambió App.css (vistas de Tableros, GitHub y Perfil; sin alias de compatibilidad); repetir verificación

### TASK-004 — Encontrar documentos en un árbol plegable con filtro
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-004
- **Verification:** app/frontend/src/docs-reading.test.tsx
- **Acceptance:** Plegar una carpeta oculta sus documentos y lo anuncia con `aria-expanded`; filtrar muestra solo los documentos que coinciden y un mensaje cuando no hay ninguno; el documento actual lleva `aria-current` y un marcador visible.
- **Scope:** ["app/frontend/src/Docs.tsx", "app/frontend/src/DocTree.tsx", "app/frontend/src/docs-reading.test.tsx", "app/frontend/src/projects.test.tsx", "app/frontend/src/App.css"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build; chuli-app.exe real (Documentos y barra lateral) tras el Corte 2","result":"Reverificaci\u00f3n tras el Corte 2, que solo cambi\u00f3 las reglas de Tableros, GitHub y Perfil en App.css y quit\u00f3 los alias --panel/--accent/--warn/--danger sin usos (grep sin resultados). tsc OK, 70 pruebas OK (incluidas las de TASK-004), build OK. App real (Windows 11, maximizada): barra lateral, marca y vista Documentos del README igual que en el Corte 1 (marco fijo, \u00e1rbol, \u00edndice, imagen y estilos de lectura).","candidate":"sha256:4af218ca051761e816ebafec9e40d03933de7f28eae64af56c41cbd00a118203"}
- **Blocker:** none
- **Reopen reason:** TASK-001 cambió Docs.tsx (caché de imágenes) y docs-reading.test.tsx
- **Reopen reason:** Corte 2 cambió App.css (vistas de Tableros, GitHub y Perfil; sin alias de compatibilidad); repetir verificación

### TASK-005 — Copiar código y distinguir avisos en los documentos
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Verification:** app/frontend/src/markdown.test.tsx
- **Acceptance:** Un bloque ```go muestra «go» y al pulsar «Copiar» el portapapeles recibe el código y se anuncia «Copiado»; un fallo del portapapeles se anuncia; `> [!WARNING]` se muestra como recuadro «Advertencia» sin el marcador literal.
- **Scope:** ["app/frontend/src/Markdown.tsx", "app/frontend/src/markdown.test.tsx", "app/frontend/src/App.css"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build; chuli-app.exe real (Documentos y barra lateral) tras el Corte 2","result":"Reverificaci\u00f3n tras el Corte 2, que solo cambi\u00f3 las reglas de Tableros, GitHub y Perfil en App.css y quit\u00f3 los alias --panel/--accent/--warn/--danger sin usos (grep sin resultados). tsc OK, 70 pruebas OK (incluidas las de TASK-005), build OK. App real (Windows 11, maximizada): barra lateral, marca y vista Documentos del README igual que en el Corte 1 (marco fijo, \u00e1rbol, \u00edndice, imagen y estilos de lectura).","candidate":"sha256:a120bb19a0e9681804aa535bc0d42557544a23aa02139d1b119ec69d4b258161"}
- **Blocker:** none
- **Reopen reason:** Corte 2 cambió App.css (vistas de Tableros, GitHub y Perfil; sin alias de compatibilidad); repetir verificación

### TASK-006 — Tableros, GitHub y Perfil con el mismo sistema visual
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Verification:** app/frontend/src/taskboards.test.tsx, app/frontend/src/github.test.tsx, app/frontend/src/profile.test.tsx y recorrido real
- **Acceptance:** Las tres vistas usan los roles de color y tipografía de REQ-002; Revertir se distingue visualmente como acción de riesgo y conserva su confirmación.
- **Scope:** ["app/frontend/src/Taskboards.tsx", "app/frontend/src/GitHub.tsx", "app/frontend/src/Profile.tsx", "app/frontend/src/App.css", "app/frontend/src/taskboards.test.tsx", "app/frontend/src/github.test.tsx", "app/frontend/src/profile.test.tsx"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build; chuli-app.exe real en Windows 11 (maximizada) sobre este repositorio","result":"tsc OK, 70 pruebas OK (8 archivos), build OK. RED previo: taskboards.test (no exist\u00eda la barra de progreso) y profile.test (Actualizar sin clase primary). Mutaciones detectadas: sin el aviso de Revertir, sin la clase risk del plan y sin la clase danger de Revertir. App real: Tableros muestra t\u00edtulo beige, barra de progreso con \u00abN de M tareas hechas\u00bb, validez con \u2713 y chips de estado (DONE verde, PLANNED gris); GitHub lista el issue #91 con n\u00famero verde y etiqueta; Perfil muestra Actualizar como acci\u00f3n principal y Revertir aparte con borde rojo; al pulsar Revertir el plan (DRY-RUN, 0 archivos) tiene borde rojo, el aviso \u00abRevertir reemplaza el perfil actual por la instalaci\u00f3n anterior.\u00bb y Confirmar en rojo; Cancelar lo cierra sin aplicar. No probado: estado BLOCKED/IN_PROGRESS en la app real (cubierto por la prueba de chips) y GitHub con problema de gh.","candidate":"sha256:fee992fe1da01ed4959f7ec653f4de482a745695ff02769af5c2742ba2416813"}
- **Blocker:** none
