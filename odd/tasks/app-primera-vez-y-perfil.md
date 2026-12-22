# Feature: Chuli App · Primera vez y Perfil

- **Spec:** docs/specs/app-primera-vez-y-perfil.md
- **Design:** docs/specs/app-primera-vez-y-perfil.md#decisiones-aprobadas
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

> El 2026-12-22 la persona responsable aprobó el diseño y las decisiones `P1`–`P5`, y autorizó implementarlo en una rama local. Publicar issue o PR queda pendiente de autorización.

## Especificacion

- **REQ-001:** docs/specs/app-primera-vez-y-perfil.md#req-001--contrato-con-el-manager
- **REQ-002:** docs/specs/app-primera-vez-y-perfil.md#req-002--opciones-válidas-por-herramienta
- **REQ-003:** docs/specs/app-primera-vez-y-perfil.md#req-003--perfil-por-herramienta
- **REQ-004:** docs/specs/app-primera-vez-y-perfil.md#req-004--guía-de-primera-vez
- **REQ-005:** docs/specs/app-primera-vez-y-perfil.md#req-005--uso-con-teclado-y-ventana-angosta

## Seguimiento Git

- **Issue:** sin crear; requiere autorización.
- **Estado:** el corte completo está en un único commit de la rama local `feat/app-profile-backend`, creada desde `main` (`66cf3ce`). Sin publicar.
- **Publicación:** pendiente de autorización. Si se divide en PR encadenados, los cortes son contrato y catálogo (TASK-001, TASK-002), grilla de Perfil (TASK-003) y guía (TASK-004).

## Tasks

### TASK-001 — Aplicar desde la app un equipo de modelos por rol
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002
- **Verification:** internal/app/profile_test.go, internal/app/profile_team_test.go, app/services_test.go
- **Acceptance:** Un equipo por rol preparado y confirmado en la app deja los mismos archivos que `chuli install --role`; cambiar modelos conserva la versión y las skills apagadas; nada cambia en la herramienta sin un plan confirmado; guardar sobre un perfil propio existente se rechaza sin la opción de reemplazo.
- **Scope:** ["internal/app/profile.go", "internal/app/profile_team.go", "internal/app/profile_test.go", "internal/app/profile_team_test.go", "internal/manager/catalog.go", "internal/manager/model_discovery.go", "internal/manager/agy_models.go", "internal/manager/agy_models_test.go", "internal/manager/profiles.go", "internal/tui/models.go", "app/main.go", "app/services.go", "app/services_test.go"]
- **Evidence:** {"command":"go test -count=1 ./internal/app ./internal/manager ./internal/tui ./cmd/... ; cd app && go vet . && go test -count=1 .","result":"Todos los paquetes ok en Windows. Revisi\u00f3n independiente previa: un bloqueante y tres observaciones corregidos con pruebas; ni esas correcciones ni los nombres vigentes de AGY tuvieron otra revisi\u00f3n independiente. App en modo servidor con perfiles temporales y paquete 3.0.0. Sin comprobar: Linux y macOS.","candidate":"sha256:253885e2c987dbdfc35f805c86655689067e38c35fa73cac66d02d360842c9c1"}
- **Blocker:** none
- **Reopen reason:** Nombres vigentes de AGY por pedido del usuario: Equilibrado usa Neon y Alta Velocidad, Gemini Hydrogen (XHigh)

### TASK-002 — Ofrecer los modelos vigentes de Claude y AGY
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-002
- **Verification:** tests/test_client_targets.py, internal/manager/catalog_test.go, internal/tui/presentation_test.go
- **Acceptance:** El catálogo incluido lista `claude-opus-5-6` y `claude-sonnet-5-6`, los presets con versión exacta los usan y los IDs 5.5 siguen disponibles para quien los tenga configurados. El equipo Equilibrado de AGY instala `Orchestrator (Neon)` y Alta Velocidad, `Gemini Hydrogen (XHigh)`, también con un paquete anterior y sin consultar a AGY.
- **Scope:** ["config/models.json", "scripts/client_targets.py", "tests/test_client_targets.py", "tests/windows-multiclient.ps1", "internal/manager/catalog_test.go", "internal/tui/presentation_test.go"]
- **Evidence:** {"command":"go test -count=1 ./internal/manager ./internal/tui ; python -m unittest discover -s tests ; python tests/validate_repository.py ; tests/windows-multiclient.ps1","result":"Go ok; 139 pruebas Python OK (3 omitidas); repositorio OK; instalaci\u00f3n, verificaci\u00f3n y rollback multicliente OK. Con el paquete 3.0.0 publicado, la configuraci\u00f3n temporal de AGY qued\u00f3 con Orchestrator (Neon) en Equilibrado y Gemini Hydrogen (XHigh) en Alta Velocidad. No se abri\u00f3 una sesi\u00f3n de AGY con esos modelos.","candidate":"sha256:1d46ee4d096c1d53f82ba920289f4fa5b50ce73f6f7a0943c197662afcae1f37"}
- **Blocker:** none
- **Reopen reason:** Nombres vigentes de AGY por pedido del usuario: Equilibrado usa Neon y Alta Velocidad, Gemini Hydrogen (XHigh)

### TASK-003 — Ver y ajustar el equipo de cada herramienta en Perfil
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-002, REQ-003, REQ-005
- **Verification:** app/frontend/src/profile.test.tsx, app/frontend/src/team.test.tsx
- **Acceptance:** La persona cambia el modelo de un rol, ve el cambio marcado, revisa el plan y lo aplica; puede guardar, cargar y borrar un perfil propio, y recorrer las pestañas con teclado.
- **Scope:** ["app/frontend/src/Profile.tsx", "app/frontend/src/Team.tsx", "app/frontend/src/teamRoles.ts", "app/frontend/src/api.ts", "app/frontend/src/App.css", "app/frontend/src/profileFixtures.ts", "app/frontend/src/profile.test.tsx", "app/frontend/src/team.test.tsx"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run","result":"166 pruebas ok, tipos sin errores. En navegador: cambio, plan, aplicaci\u00f3n, guardado de perfil propio, flechas entre pesta\u00f1as y ventana de 900x600. Cargar y borrar un perfil propio y revertir: s\u00f3lo pruebas autom\u00e1ticas.","candidate":"sha256:52e678e1a6bad3ced63d9e299c5a23f18f6ae1f7b9f2f40f7bdf888e2acb734a"}
- **Blocker:** none
- **Reopen reason:** Nombres vigentes de AGY por pedido del usuario: Equilibrado usa Neon y Alta Velocidad, Gemini Hydrogen (XHigh)

### TASK-004 — Instalar Chuli por primera vez desde la app
- **State:** DONE
- **Depends on:** TASK-003
- **Owner:** orchestrator
- **Requirements:** REQ-004, REQ-005
- **Verification:** app/frontend/src/welcome.test.tsx
- **Acceptance:** Sin instalaciones ni proyectos aparece la guía; con requisitos completos instala las herramientas elegidas tras confirmar; con un requisito faltante no prepara planes; si falla la segunda, informa que la primera quedó instalada y permite reintentar.
- **Scope:** ["app/frontend/src/Welcome.tsx", "app/frontend/src/App.tsx", "app/frontend/src/welcome.test.tsx"]
- **Evidence:** {"command":"cd app/frontend && npx tsc --noEmit && npx vitest run","result":"166 pruebas ok. En navegador con perfiles temporales: gu\u00eda inicial e instalaci\u00f3n real de las tres herramientas. Requisito faltante y fallo de la segunda herramienta: s\u00f3lo pruebas autom\u00e1ticas. Ventana de escritorio: s\u00f3lo primera pantalla.","candidate":"sha256:54c96a9f71f208bee50e9bdd2e94552a4a41194c323e139be766072b1c68b865"}
- **Blocker:** none
- **Reopen reason:** Nombres vigentes de AGY por pedido del usuario: Equilibrado usa Neon y Alta Velocidad, Gemini Hydrogen (XHigh)
