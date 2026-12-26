# Feature: Chuli App · Espacio de trabajo y consola

- **Spec:** docs/specs/app-espacio-y-consola.md
- **Design:** docs/specs/app-espacio-y-consola.md#decisiones-aprobadas
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

> El 2026-12-26 la persona responsable eligió `E1` (sesiones en la barra) y `E2` (todo en una tanda) y autorizó la ejecución local.

## Especificacion

- **REQ-001:** docs/specs/app-espacio-y-consola.md#req-001--barra-lateral-ajustable
- **REQ-002:** docs/specs/app-espacio-y-consola.md#req-002--sesiones-en-la-barra
- **REQ-003:** docs/specs/app-espacio-y-consola.md#req-003--consola-ajustable
- **REQ-004:** docs/specs/app-espacio-y-consola.md#req-004--controles-con-estilo-propio

## Seguimiento Git

- **Issue:** por crear.
- **Estado:** rama `feat/app-espacio-consola`, creada desde `main` (`37c08bf`) y actualizada con #153. PR contra `main`.

## Tasks

### TASK-001 — Repartir el espacio entre la barra, las sesiones y la consola
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002, REQ-003
- **Verification:** app/frontend/src/layout.test.tsx
- **Acceptance:** La barra se contrae y cambia de ancho con mouse o teclado y lo recuerda; las sesiones se abren y crean desde ella o, contraída, desde el selector; con los tamaños iniciales la consola muestra al menos 80 columnas y 28 filas en 1264×782; ningún cambio de tamaño reinicia la terminal.
- **Scope:** ["app/frontend/src/App.tsx", "app/frontend/src/Sidebar.tsx", "app/frontend/src/SessionNav.tsx", "app/frontend/src/useSessions.ts", "app/frontend/src/Sessions.tsx", "app/frontend/src/TerminalPane.tsx", "app/frontend/src/LiveInspector.tsx", "app/frontend/src/Splitter.tsx", "app/frontend/src/prefs.ts", "app/frontend/src/Icon.tsx", "app/frontend/src/test-setup.ts", "app/frontend/src/layout.test.tsx", "app/frontend/src/App.test.tsx", "app/frontend/src/navigation.test.tsx", "app/frontend/src/sessions_live.test.tsx"]
- **Evidence:** {"command":"cd app/frontend && tsc --noEmit && vitest run && vite build","result":"234 passed; ventana WebView2 real en Windows, 1266x783: consola de 90x34, 112x33 con la barra contraida y 158x33 ampliada; con tamanos emulados, 81x29 en 1024x730 y 100x12 en 884x560; arrastre de bordes y Ctrl con la rueda probados en esa ventana; sin probar con un agente real, ni en macOS o Linux","candidate":"sha256:ef21ac497bd925d8390d1390444454e03e003bdec2c965d4b3e3036d4377761b"}
- **Blocker:** none

### TASK-002 — Dar estilo propio a los controles y documentar los cambios
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-004
- **Verification:** recorrido de las nueve vistas en la ventana WebView2
- **Acceptance:** Las listas desplegables, casillas, secciones plegables, campos y barras de desplazamiento usan la paleta de la app en todas las vistas, conservan foco visible y teclado, y ninguna vista desborda a lo ancho.
- **Scope:** ["app/frontend/src/App.css", "docs/APP.md", "docs/specs/app-espacio-y-consola.md", "docs/specs/app-inicio-y-navegacion.md", "CHANGELOG.md"]
- **Evidence:** {"command":"recorrido por CDP de las nueve vistas en la ventana WebView2 real, con capturas","result":"sin errores de consola ni desborde horizontal; lista de Perfil abierta con estilo propio y usada con teclado; despues se corrigio un corte de linea en la pestana Archivos, visto en navegador; en motores sin base-select la lista abierta es la del sistema","candidate":"sha256:632f89b7752999e63aa0b3b4720243a8c6d62c0190073372526ed3d7508f8fb4"}
- **Blocker:** none
