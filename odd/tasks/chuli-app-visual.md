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
- **Evidence:** {"command":"go test -count=1 ./internal/app/; cd app && go vet . && go test -count=1 .; cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","result":"Reverificaci\u00f3n tras v3.1 TASK-005, PR 2 (pesta\u00f1a Trazabilidad en Trace.tsx; tipos y API en api.ts; pesta\u00f1a en App.tsx y main.tsx; foco opcional de tablero en Taskboards.tsx; reglas nuevas en App.css). go test ./internal/app/ y el m\u00f3dulo app/ OK (sin cambios de Go en este delta). tsc, 78 pruebas de vitest y build del frontend OK.","candidate":"sha256:fffd50686d522c04083e7f157d7ffc4b54d4ccab37d4796ff570ca1f130bd5fe"}
- **Blocker:** none
- **Reopen reason:** 3d6617d cambió Outline.tsx y docs-reading.test.tsx (arreglo del índice); repetir verificación
- **Reopen reason:** Reverificación tras v3.1 TASK-001: docs.go suma epic y listas de requirements al parser de frontmatter
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 1)
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)

### TASK-002 — Usar la app con el sistema visual Fósforo refinado
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Verification:** app/frontend/src/App.test.tsx, contraste calculado de la paleta y recorrido real de la app
- **Acceptance:** La barra lateral y el encabezado del proyecto no se desplazan al bajar en un documento; los colores de texto cumplen AA sobre su fondo; «Quitar proyecto…» queda como acción secundaria y conserva su confirmación.
- **Scope:** ["app/frontend/src/App.css", "app/frontend/src/App.tsx", "app/frontend/src/App.test.tsx", "app/frontend/src/projects.test.tsx"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build; chuli-app.exe real (Documentos y barra lateral) tras el Corte 2","result":"Reverificaci\u00f3n tras v3.1 TASK-005, PR 2 (pesta\u00f1a Trazabilidad en Trace.tsx; tipos y API en api.ts; pesta\u00f1a en App.tsx y main.tsx; foco opcional de tablero en Taskboards.tsx; reglas nuevas en App.css). tsc, 78 pruebas de vitest y build del frontend OK. No repetida la app real: el delta suma la pesta\u00f1a Trazabilidad con reglas nuevas en App.css y s\u00f3lo agrega .trace al selector de .boards y .github; la app real se recorre al cerrar v3.1 TASK-005. Observaci\u00f3n anterior: App real (Windows 11, maximizada): barra lateral, marca y vista Documentos del README igual que en el Corte 1 (marco fijo, \u00e1rbol, \u00edndice, imagen y estilos de lectura).","candidate":"sha256:eca4a9b18d708f7f6b9517a9af1879e5c8850231382070a937db19a541c42b5d"}
- **Blocker:** none
- **Reopen reason:** Corte 2 cambió App.css (vistas de Tableros, GitHub y Perfil; sin alias de compatibilidad); repetir verificación
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)

### TASK-003 — Leer documentos largos con índice y columna de lectura
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-003
- **Verification:** app/frontend/src/docs-reading.test.tsx y recorrido real con teclado
- **Acceptance:** Un documento con frontmatter muestra su título y la ruta navegable; el índice lista sus `##`/`###`, activar una entrada lleva a esa sección y la entrada visible queda marcada con `aria-current`.
- **Scope:** ["app/frontend/src/Docs.tsx", "app/frontend/src/Outline.tsx", "app/frontend/src/docs-reading.test.tsx", "app/frontend/src/live.test.tsx", "app/frontend/src/App.css"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build; go test -count=1 ./internal/app/; chuli-app.exe real sobre el fixture gamma","result":"Reverificaci\u00f3n tras v3.1 TASK-005, PR 2 (pesta\u00f1a Trazabilidad en Trace.tsx; tipos y API en api.ts; pesta\u00f1a en App.tsx y main.tsx; foco opcional de tablero en Taskboards.tsx; reglas nuevas en App.css). go test ./internal/app/ y el m\u00f3dulo app/ OK (sin cambios de Go en este delta). tsc, 78 pruebas de vitest y build del frontend OK. No repetida la app real: el delta suma la pesta\u00f1a Trazabilidad con reglas nuevas en App.css y s\u00f3lo agrega .trace al selector de .boards y .github; la app real se recorre al cerrar v3.1 TASK-005. Observaci\u00f3n anterior: Bug encontrado en la app real: al final de un documento corto, el clic en \u00abHTML no confiable\u00bb dejaba marcada \u00abDiagrama inv\u00e1lido\u00bb. RED: prueba nueva en docs-reading.test.tsx (con la secci\u00f3n elegida visible, el scroll no la manten\u00eda marcada). GREEN: Outline conserva la entrada elegida mientras su t\u00edtulo siga visible en el panel y vuelve a decidir por posici\u00f3n cuando sale. tsc OK, 71 pruebas OK, build OK. App real (fixture gamma, maximizada): el clic en \u00abHTML no confiable\u00bb y en \u00abSecci\u00f3n final\u00bb deja marcada la elegida.","candidate":"sha256:8796c752408b3b14798b5a4b61185f392cec905c176944643ca72c5d9044dba3"}
- **Blocker:** none
- **Reopen reason:** TASK-001 cambió Docs.tsx (caché de imágenes) y docs-reading.test.tsx
- **Reopen reason:** Corte 2 cambió App.css (vistas de Tableros, GitHub y Perfil; sin alias de compatibilidad); repetir verificación
- **Reopen reason:** 3d6617d cambió Outline.tsx y docs-reading.test.tsx (arreglo del índice); repetir verificación
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)

### TASK-004 — Encontrar documentos en un árbol plegable con filtro
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-004
- **Verification:** app/frontend/src/docs-reading.test.tsx
- **Acceptance:** Plegar una carpeta oculta sus documentos y lo anuncia con `aria-expanded`; filtrar muestra solo los documentos que coinciden y un mensaje cuando no hay ninguno; el documento actual lleva `aria-current` y un marcador visible.
- **Scope:** ["app/frontend/src/Docs.tsx", "app/frontend/src/DocTree.tsx", "app/frontend/src/docs-reading.test.tsx", "app/frontend/src/projects.test.tsx", "app/frontend/src/App.css"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build; go test -count=1 ./internal/app/; chuli-app.exe real sobre el fixture gamma","result":"Reverificaci\u00f3n tras v3.1 TASK-005, PR 2 (pesta\u00f1a Trazabilidad en Trace.tsx; tipos y API en api.ts; pesta\u00f1a en App.tsx y main.tsx; foco opcional de tablero en Taskboards.tsx; reglas nuevas en App.css). go test ./internal/app/ y el m\u00f3dulo app/ OK (sin cambios de Go en este delta). tsc, 78 pruebas de vitest y build del frontend OK. No repetida la app real: el delta suma la pesta\u00f1a Trazabilidad con reglas nuevas en App.css y s\u00f3lo agrega .trace al selector de .boards y .github; la app real se recorre al cerrar v3.1 TASK-005. Observaci\u00f3n anterior: App real: el \u00e1rbol de gamma agrupa docs y odd/tasks, marca el documento abierto y suma o quita documentos al crearlos o borrarlos.","candidate":"sha256:c76b3c24e8d52d72e76e3a11eb6156b4ec4ab761bf74ae2f571e5c6de5119f31"}
- **Blocker:** none
- **Reopen reason:** TASK-001 cambió Docs.tsx (caché de imágenes) y docs-reading.test.tsx
- **Reopen reason:** Corte 2 cambió App.css (vistas de Tableros, GitHub y Perfil; sin alias de compatibilidad); repetir verificación
- **Reopen reason:** 3d6617d cambió Outline.tsx y docs-reading.test.tsx (arreglo del índice); repetir verificación
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)

### TASK-005 — Copiar código y distinguir avisos en los documentos
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-005
- **Verification:** app/frontend/src/markdown.test.tsx
- **Acceptance:** Un bloque ```go muestra «go» y al pulsar «Copiar» el portapapeles recibe el código y se anuncia «Copiado»; un fallo del portapapeles se anuncia; `> [!WARNING]` se muestra como recuadro «Advertencia» sin el marcador literal.
- **Scope:** ["app/frontend/src/Markdown.tsx", "app/frontend/src/markdown.test.tsx", "app/frontend/src/App.css"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build; chuli-app.exe real (Documentos y barra lateral) tras el Corte 2","result":"Reverificaci\u00f3n tras v3.1 TASK-005, PR 2 (pesta\u00f1a Trazabilidad en Trace.tsx; tipos y API en api.ts; pesta\u00f1a en App.tsx y main.tsx; foco opcional de tablero en Taskboards.tsx; reglas nuevas en App.css). tsc, 78 pruebas de vitest y build del frontend OK. No repetida la app real: el delta suma la pesta\u00f1a Trazabilidad con reglas nuevas en App.css y s\u00f3lo agrega .trace al selector de .boards y .github; la app real se recorre al cerrar v3.1 TASK-005. Observaci\u00f3n anterior: App real (Windows 11, maximizada): barra lateral, marca y vista Documentos del README igual que en el Corte 1 (marco fijo, \u00e1rbol, \u00edndice, imagen y estilos de lectura).","candidate":"sha256:2976890e299f88a4766ac781c8185dc77b5668f3ad25482aa53092ea4aeb3c85"}
- **Blocker:** none
- **Reopen reason:** Corte 2 cambió App.css (vistas de Tableros, GitHub y Perfil; sin alias de compatibilidad); repetir verificación
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)

### TASK-006 — Tableros, GitHub y Perfil con el mismo sistema visual
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-006
- **Verification:** app/frontend/src/taskboards.test.tsx, app/frontend/src/github.test.tsx, app/frontend/src/profile.test.tsx y recorrido real
- **Acceptance:** Las tres vistas usan los roles de color y tipografía de REQ-002; Revertir se distingue visualmente como acción de riesgo y conserva su confirmación.
- **Scope:** ["app/frontend/src/Taskboards.tsx", "app/frontend/src/GitHub.tsx", "app/frontend/src/Profile.tsx", "app/frontend/src/App.css", "app/frontend/src/taskboards.test.tsx", "app/frontend/src/github.test.tsx", "app/frontend/src/profile.test.tsx"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build; chuli-app.exe real en Windows 11 (maximizada) sobre este repositorio","result":"Reverificaci\u00f3n tras v3.1 TASK-005, PR 2 (pesta\u00f1a Trazabilidad en Trace.tsx; tipos y API en api.ts; pesta\u00f1a en App.tsx y main.tsx; foco opcional de tablero en Taskboards.tsx; reglas nuevas en App.css). tsc, 78 pruebas de vitest y build del frontend OK. No repetida la app real: el delta suma la pesta\u00f1a Trazabilidad con reglas nuevas en App.css y s\u00f3lo agrega .trace al selector de .boards y .github; la app real se recorre al cerrar v3.1 TASK-005. Observaci\u00f3n anterior: tsc OK, 70 pruebas OK (8 archivos), build OK. RED previo: taskboards.test (no exist\u00eda la barra de progreso) y profile.test (Actualizar sin clase primary). Mutaciones detectadas: sin el aviso de Revertir, sin la clase risk del plan y sin la clase danger de Revertir. App real: Tableros muestra t\u00edtulo beige, barra de progreso con \u00abN de M tareas hechas\u00bb, validez con \u2713 y chips de estado (DONE verde, PLANNED gris); GitHub lista el issue #91 con n\u00famero verde y etiqueta; Perfil muestra Actualizar como acci\u00f3n principal y Revertir aparte con borde rojo; al pulsar Revertir el plan (DRY-RUN, 0 archivos) tiene borde rojo, el aviso \u00abRevertir reemplaza el perfil actual por la instalaci\u00f3n anterior.\u00bb y Confirmar en rojo; Cancelar lo cierra sin aplicar. No probado: estado BLOCKED/IN_PROGRESS en la app real (cubierto por la prueba de chips) y GitHub con problema de gh.","candidate":"sha256:30892a24525e585729115ef1d4fbe7cf4cf0e87f9e1c68260155270b7c09da36"}
- **Blocker:** none
- **Reopen reason:** Cambiaron archivos de su Scope con v3.1 TASK-005 (PR 2)

