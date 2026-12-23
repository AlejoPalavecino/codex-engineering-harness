# Feature: Chuli App · Conexiones MCP y skills

- **Spec:** docs/specs/app-conexiones-y-skills.md
- **Design:** docs/specs/app-conexiones-y-skills.md#decisiones
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

> `Approval` registra la autorización de ejecución: el 2026-12-23 la persona responsable pidió completar los cortes pendientes. No revisó por separado las decisiones `H1`–`H5`; se le presentan antes de integrar.

## Especificacion

- **REQ-001:** docs/specs/app-conexiones-y-skills.md#req-001--ver
- **REQ-002:** docs/specs/app-conexiones-y-skills.md#req-002--conectar-y-desconectar
- **REQ-003:** docs/specs/app-conexiones-y-skills.md#req-003--agregar-una-skill

## Seguimiento Git

- **Issue:** por crear.
- **Estado:** rama `feat/app-tools`, creada desde `feat/app-installer` (`29581da`).

## Tasks

### TASK-001 — Leer y cambiar conexiones y skills sin exponer claves
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002, REQ-003
- **Verification:** internal/app/profile_tools_test.go
- **Acceptance:** En Codex, Claude y AGY una conexión se agrega y se quita sólo con su plan; una ajena no se puede quitar; ninguna respuesta contiene valores de argumentos, rutas de URL o variables; una skill se copia sólo si no cambió desde la revisión y nunca sobre una carpeta existente.
- **Scope:** ["internal/app/profile_tools.go", "internal/app/profile_tools_test.go", "internal/app/profile.go", "internal/integrations/config.py", "internal/integrations/service.go", "internal/integrations/proc_windows.go", "internal/integrations/proc_other.go", "internal/manager/skills.go", "internal/manager/skills_dest_test.go", "app/services.go", "app/services_test.go"]
- **Evidence:** {"command":"go vet ./... && go test ./... && cd app && go test .","result":"todo ok; revisi\u00f3n independiente: 1 bloqueante y 3 importantes corregidos y recomprobados, el \u00faltimo caso (carpeta enlazada) con prueba propia; conexi\u00f3n real agregada y quitada en un perfil descartable de Codex","candidate":"sha256:8f4f8c481d12fe8f9c9c4b29a3be39341e66d8931ff0d312fa99eb85b20a9d4f"}
- **Blocker:** none

### TASK-002 — Administrar conexiones y skills desde Perfil
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002, REQ-003
- **Verification:** app/frontend/src/tools.test.tsx
- **Acceptance:** La persona ve el estado de cada conexión y skill, revisa el plan antes de confirmar y puede cancelarlo sin cambios; un error de una parte no oculta la otra.
- **Scope:** ["app/frontend/src/Tools.tsx", "app/frontend/src/tools.test.tsx", "app/frontend/src/Profile.tsx", "app/frontend/src/profileFixtures.ts", "app/frontend/src/api.ts", "app/frontend/src/App.css", "docs/APP.md", "CHANGELOG.md"]
- **Evidence:** {"command":"cd app/frontend && tsc --noEmit && vitest run","result":"tsc sin errores; 220 passed; conectar y desconectar vistos en la app real en navegador; el selector de carpetas y la ventana de escritorio no se probaron","candidate":"sha256:ef7e903a82e0760cccb7881dc11ef0654ab48d41660ea664bba038eec9d90228"}
- **Blocker:** none
