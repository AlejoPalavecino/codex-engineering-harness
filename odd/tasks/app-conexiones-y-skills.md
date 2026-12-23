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
- **State:** IN_PROGRESS
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002, REQ-003
- **Verification:** internal/app/profile_tools_test.go
- **Acceptance:** En Codex, Claude y AGY una conexión se agrega y se quita sólo con su plan; una ajena no se puede quitar; ninguna respuesta contiene valores de argumentos, rutas de URL o variables; una skill se copia sólo si no cambió desde la revisión y nunca sobre una carpeta existente.
- **Scope:** ["internal/app/profile_tools.go", "internal/app/profile_tools_test.go", "internal/app/profile.go", "internal/integrations/config.py", "internal/integrations/service.go", "internal/integrations/proc_windows.go", "internal/integrations/proc_other.go", "internal/manager/skills.go", "internal/manager/skills_dest_test.go", "app/services.go", "app/services_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-002 — Administrar conexiones y skills desde Perfil
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002, REQ-003
- **Verification:** app/frontend/src/tools.test.tsx
- **Acceptance:** La persona ve el estado de cada conexión y skill, revisa el plan antes de confirmar y puede cancelarlo sin cambios; un error de una parte no oculta la otra.
- **Scope:** ["app/frontend/src/Tools.tsx", "app/frontend/src/tools.test.tsx", "app/frontend/src/Profile.tsx", "app/frontend/src/profileFixtures.ts", "app/frontend/src/api.ts", "app/frontend/src/App.css", "docs/APP.md", "CHANGELOG.md"]
- **Evidence:** none
- **Blocker:** none
