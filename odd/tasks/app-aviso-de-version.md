# Feature: Chuli App · Aviso de versión nueva

- **Spec:** docs/specs/app-aviso-de-version.md
- **Design:** docs/specs/app-aviso-de-version.md#decisiones
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

> `Approval` registra la autorización de ejecución: el 2026-12-23 la persona responsable pidió completar los cortes pendientes. No revisó por separado las decisiones `V1`–`V4`; se le presentan antes de integrar.

## Especificacion

- **REQ-001:** docs/specs/app-aviso-de-version.md#req-001--comparación
- **REQ-002:** docs/specs/app-aviso-de-version.md#req-002--aviso
- **REQ-003:** docs/specs/app-aviso-de-version.md#req-003--control-de-la-consulta

## Seguimiento Git

- **Issue:** por crear.
- **Estado:** rama `feat/app-version-notice`, creada desde `feat/app-shell-home` (`0e6273d`), a la espera de #142.

## Tasks

### TASK-001 — Saber qué quedó atrás respecto de la última versión
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001
- **Verification:** internal/app/updates_test.go
- **Acceptance:** Con una release posterior informa la app y sólo los perfiles más viejos; al día, sin versión o con una versión ilegible no informa nada; repite la consulta a GitHub sólo al vencer el plazo o si se la piden.
- **Scope:** ["internal/app/updates.go", "internal/app/updates_test.go", "app/main.go", "app/services.go", "app/services_test.go", ".github/workflows/validate.yml"]
- **Evidence:** {"command":"go vet ./... && go test ./... && (cd app && go vet . && go test .)","result":"todo ok; el inventario de servicios declara Updates como solo lectura; app real contra la release v3.0.0 de GitHub","candidate":"sha256:11f0090ac613db0cfd4b77deb96dbb4935dc52f5d74a5b02d884c1fd62d4fa06"}
- **Blocker:** none

### TASK-002 — Enterarse en la app y decidir cuándo actualizar
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-002, REQ-003
- **Verification:** app/frontend/src/updates.test.tsx
- **Acceptance:** Perfil lleva una marca y dice qué actualizar; posponer la apaga hasta la versión siguiente; apagada la consulta automática no pregunta al abrir; un fallo sólo se muestra si la persona consultó.
- **Scope:** ["app/frontend/src/Updates.tsx", "app/frontend/src/updates.test.tsx", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/Sidebar.tsx", "app/frontend/src/Profile.tsx", "app/frontend/src/api.ts", "app/frontend/src/profileFixtures.ts", "docs/APP.md", "CHANGELOG.md"]
- **Evidence:** {"command":"cd app/frontend && tsc --noEmit && vitest run","result":"tsc sin errores; 194 passed; app real en navegador: marca en la barra angosta y panel con la v3.0.0 publicada; sin probar en la ventana de escritorio","candidate":"sha256:40a395ae18d5285b7264f5e9fe7bb960988e1dda64c4f99bff62a96b1db9b1b6"}
- **Blocker:** none
