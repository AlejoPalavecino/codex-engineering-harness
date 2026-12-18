# Feature: Chuli App v3.4 · Arquitectura

- **Spec:** docs/specs/chuli-app-v3.4-arquitectura.md
- **Design:** docs/specs/chuli-app-v3.4-arquitectura.md#4-diseño-técnico-preliminar-y-plan-por-cortes
- **Approval:** approved
- **Evidence mode:** quality-v1
- **Trace mode:** requirements-v1

> Relevamiento R2 del 2026-12-14: la persona responsable aprobó las decisiones `A1`–`A4`, el diseño, la creación del issue #126 (`status:approved`), la actualización de `docs/ROADMAP.md` y autorizó la ejecución de `TASK-001`–`TASK-005`.
> Criterio de `Scope`: cada tarea incluye únicamente el código, pruebas o documentos propios de su unidad sin modificar artefactos cerrados de entregas previas ni tareas anteriores.

## Especificacion

- **REQ-001:** docs/specs/chuli-app-v3.4-arquitectura.md#req-001--descubrimiento-solo-lectura-de-adrs-y-metadatos-extendidos
- **REQ-002:** docs/specs/chuli-app-v3.4-arquitectura.md#req-002--cadena-de-reemplazos-y-cruce-con-tableros-ttp
- **REQ-003:** docs/specs/chuli-app-v3.4-arquitectura.md#req-003--descubrimiento-de-diagramas-extracción-mermaid-y-activos-seguros
- **REQ-004:** docs/specs/chuli-app-v3.4-arquitectura.md#req-004--architectureservice-read-only-e-inventario-cerrado
- **REQ-005:** docs/specs/chuli-app-v3.4-arquitectura.md#req-005--ui-adrs--diagramas-accesible-interactiva-y-segura-fósforo-refinado
- **REQ-006:** docs/specs/chuli-app-v3.4-arquitectura.md#req-006--compilación-multiplataforma-sin-cgo-y-aislamiento-del-perfil
- **REQ-007:** docs/specs/chuli-app-v3.4-arquitectura.md#req-007--validación-end-to-end-sobre-repositorio-real-en-chuli-appexe

## Seguimiento Git

- **Issue:** #126 (`status:approved`, `type:feature`).
- **Estrategia:** PR inicial documental (`docs/app-v3.4-architecture-spec` → `main`, `type:docs`) con `ROADMAP.md` v3.3 + esta especificación y tablero; luego cortes en `feat/app-v3.4-architecture`.

## Tasks

### TASK-001 — Indexador solo lectura de ADRs, cadenas, diagramas y guardas de ruta
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001, REQ-002, REQ-003
- **Risk:** standard
- **Verification:** {"architecture":{"kind":"test","target":"internal/app/architecture_test.go (indexación ADR-###, cadenas supersedes/supersededBy con detección de ciclos/huecos, diagramas DG-###/.mmd/imagen, cruce con odd/tasks/*.md y propuestas copiables)"},"guards":{"kind":"negative","target":"internal/app/architecture_test.go (rechazo de escapes .., rutas absolutas, enlaces/junctions, límites de tamaño en ReadDiagramAsset y no mutación del repo)"}}
- **Acceptance:** `BuildArchitecture` indexa ADRs con estados válidos, cadenas `supersedes`/`supersededBy` y diagramas locales (`.md` con Mermaid, `.mmd` e imágenes en `docs/diagrams/`) cruzando `<tablero>#REQ-###` con TTP, genera propuestas copiables sin escribir y `ReadDiagramAsset` rechaza escapes o enlaces externos.
- **Scope:** ["internal/app/docs.go", "internal/app/architecture.go", "internal/app/architecture_test.go"]
- **Evidence:** {"candidate":"sha256:05bd02915a3a1463ef3e0aea07a234e48e826bac8e37beabe1ec6155edef0ad1","runs":{"architecture":{"status":"passed","command":"CGO_ENABLED=0 go test -count=1 -v ./internal/app -run 'TestReadDocParsesArchitectureFields|TestBuildArchitecture'","observed_at":"2026-12-18T12:21:12Z","version":"go1.26.0 linux/amd64","result":"5/5 PASS: frontmatter date/supersedes/superseded_by/kind en lista inline y de bloque; ADR-### por tipo en cualquier carpeta, cadena supersedes/supersededBy por ID y por ruta, ciclo, auto-referencia, destino inexistente, accepted ya reemplazado, superseded sin reemplazo, ids duplicados o invalidos y status/date invalidos sin abortar el indice; diagramas DG-###, bloques mermaid en orden con tipo, .mmd e imagenes solo bajo docs/diagrams/; cruce <tablero>#REQ-### (known/missing/invalid/unchecked) y propuestas copiables que se leen de vuelta. Sin fase RED previa: las pruebas se escribieron junto con la implementacion. Suite completa ./internal/app PASS (33.4s) y go vet OK en linux, windows/amd64 y darwin/arm64."},"guards":{"status":"passed","command":"CGO_ENABLED=0 go test -count=1 -v ./internal/app -run 'TestReadDiagramAsset|TestArchitectureRejectsLinksLeavingTheProject|TestArchitectureLeavesTheProjectUnchanged'","observed_at":"2026-12-18T12:21:12Z","version":"go1.26.0 linux/amd64","result":"5/5 PASS: ReadDiagramAsset rechaza .., barras invertidas, rutas absolutas, .git/node_modules/vendor, extensiones que no son .mmd o imagen, carpetas, UTF-8 invalido, .mmd > 512 KiB e imagen > 8 MiB, y no expone rutas absolutas en sus errores (la primera corrida lo detecto y se corrigio); enlaces simbolicos a archivo y a carpeta fuera del proyecto no se leen ni entran al indice; snapshot de readOnlyFixture (worktree sucio, core.fsmonitor trampa) identico tras BuildArchitecture y ReadDiagramAsset. Los casos de junction y alias NTFS solo corren en Windows y no se ejecutaron en esta corrida."}}}
- **Blocker:** none

### TASK-002 — Exponer ArchitectureService en solo lectura y auditar inventario
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-004, REQ-006
- **Risk:** critical
- **Verification:** {"service":{"kind":"test","target":"app/services_test.go (ArchitectureService.Index y ReadDiagram en solo lectura, validación de disponibilidad de proyecto y ausencia de mutaciones en el checkout)"},"readonly-boundary":{"kind":"negative","target":"app/services_test.go (TestServicesExposeNoProjectWrites valida los 8 servicios read-only en serviceInventory + main.go + rechazo en ReadDiagram fuera del proyecto)"},"boundary-review":{"kind":"review","target":"quality_reviewer independiente sobre fronteras de solo lectura, SVG data URL y paths en app/services.go y app/main.go"}}
- **Acceptance:** `ArchitectureService` expone únicamente `Index` y `ReadDiagram` en solo lectura registrados en `app/main.go`; `TestServicesExposeNoProjectWrites` valida los 8 servicios de solo lectura sin regresiones y `quality_reviewer` emite veredicto `VERIFIED`.
- **Scope:** ["app/services.go", "app/main.go", "app/services_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-003 — Pestaña Arquitectura (ADRs | Diagramas), zoom Mermaid y pruebas UI
- **State:** PLANNED
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-005, REQ-006
- **Risk:** standard
- **Verification:** {"ui":{"kind":"test","target":"app/frontend/src/architecture.test.tsx (subvistas ADRs | Diagramas, filtros por estado/texto, cadena supersedes navegable, zoom/copia Mermaid, salto a Documentos/Tableros y aislamiento entre proyectos)"},"bundle":{"kind":"test","target":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build"}}
- **Acceptance:** La pestaña **Arquitectura** muestra subvistas accesibles `ADRs` y `Diagramas` con estado texto+símbolo, cadena de reemplazos navegable, visor con zoom/reset/copia Mermaid, render seguro de imágenes (`<img>`), recarga ante `docs:changed`, aislamiento multi-proyecto y `tsc`/Vitest/build en verde.
- **Scope:** ["app/frontend/src/api.ts", "app/frontend/src/Architecture.tsx", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/architecture.test.tsx"]
- **Evidence:** none
- **Blocker:** none

### TASK-004 — Validar CI multiplataforma sin cgo y presupuesto del perfil
- **State:** PLANNED
- **Depends on:** TASK-003
- **Owner:** test_engineer
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"ci-gate":{"kind":"test","target":"python tests/validate_repository.py && package_release.py profile + verify_release.py + checks de validate.yml en windows-latest, ubuntu-latest y macos-latest"}}
- **Acceptance:** Todos los jobs de `validate.yml` (`chuli-go`, `chuli-app`, `security`, `structure`, `windows-installer`, `posix-installer`, `release-candidate`) pasan en los tres sistemas operativos sin `cgo` y el paquete del perfil excluye `app/` e `internal/app/`.
- **Scope:** ["scripts/verify_release.py", "tests/validate_repository.py"]
- **Evidence:** none
- **Blocker:** none

### TASK-005 — Validar recorrido real de Arquitectura con chuli-app.exe
- **State:** PLANNED
- **Depends on:** TASK-004
- **Owner:** chuli_worker
- **Requirements:** REQ-007
- **Risk:** standard
- **Verification:** {"probe":{"kind":"test","target":"verificación real sobre clon descartable con ADRs (supersedes), diagramas Mermaid/imagen y requisitos TTP sin alterar el checkout"},"walkthrough":{"kind":"review","target":"recorrido documentado y prueba visual interactiva con chuli-app.exe en docs/specs/chuli-app-v3.4-arquitectura-recorrido.md"}}
- **Acceptance:** En `chuli-app.exe` real sobre clon descartable se navega la pestaña **Arquitectura** (`ADRs` + cadena `supersedes`, `Diagramas` con zoom/Mermaid e imagen segura) sin modificar el checkout, aprobado en escritorio y registrado en `docs/specs/chuli-app-v3.4-arquitectura-recorrido.md`.
- **Scope:** ["docs/specs/chuli-app-v3.4-arquitectura-recorrido.md"]
- **Evidence:** none
- **Blocker:** none
