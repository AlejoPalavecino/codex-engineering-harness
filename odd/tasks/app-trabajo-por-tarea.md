# Feature: Chuli App · Trabajo por tarea

- **Spec:** docs/specs/app-trabajo-por-tarea.md
- **Design:** docs/specs/app-trabajo-por-tarea.md#decisiones
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

> `Approval` registra la autorización de ejecución: el 2026-12-23 la persona responsable pidió completar los cortes pendientes. No revisó por separado las decisiones `W1`–`W4`; se le presentan antes de integrar.

## Especificacion

- **REQ-001:** docs/specs/app-trabajo-por-tarea.md#req-001--sesión-de-una-tarea
- **REQ-002:** docs/specs/app-trabajo-por-tarea.md#req-002--sesiones-agrupadas
- **REQ-003:** docs/specs/app-trabajo-por-tarea.md#req-003--te-toca

## Seguimiento Git

- **Issue:** por crear.
- **Estado:** rama `feat/app-task-sessions`, creada desde `feat/app-version-notice` (`cace729`).

## Tasks

### TASK-001 — Trabajar una tarea en su propia sesión
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002
- **Verification:** app/frontend/src/tasksessions.test.tsx
- **Acceptance:** Desde una tarea abierta se crea una sesión que la recuerda al volver a abrir la app, aparece agrupada y permite volver al tablero; el pedido queda escrito sin enviarse; una referencia inválida se rechaza sin crear nada; una lista guardada por una versión anterior sigue abriendo.
- **Scope:** ["internal/app/sessions.go", "internal/app/session_task_test.go", "app/frontend/src/Sessions.tsx", "app/frontend/src/Taskboards.tsx", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/api.ts", "app/frontend/src/boardState.ts", "app/frontend/src/tasksessions.test.tsx"]
- **Evidence:** {"command":"go vet ./... && go test ./... && (cd app && go vet . && go test .) && (cd app/frontend && tsc --noEmit && vitest run)","result":"todo ok; 202 passed en frontend; app real en navegador sobre un repo descartable: dos sesiones de una tarea, agrupadas, y el pedido escrito sin enviarse a un agente de prueba; sin probar con un agente real ni en la ventana de escritorio","candidate":"sha256:927ae6132a800970293b64c53e809c8cbec1a677bbf4bebbd4c6d9f855439726"}
- **Blocker:** none

### TASK-002 — Ver en Inicio qué le toca a cada responsable
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-003
- **Verification:** app/frontend/src/tasksessions.test.tsx
- **Acceptance:** Inicio muestra las tareas abiertas de la persona y las de cada responsable, y cada una abre su tablero; sin nombre en Git, sin coincidencias o con un error, lo dice.
- **Scope:** ["internal/app/taskboards.go", "app/services.go", "app/services_test.go", "app/frontend/src/Home.tsx", "docs/APP.md", "CHANGELOG.md"]
- **Evidence:** {"command":"go test ./internal/app && (cd app && go test .) && (cd app/frontend && vitest run)","result":"todo ok; app real en navegador: reconoce a la persona sin distinguir acentos y separa lo de otro responsable","candidate":"sha256:18be4aa5445057030b258502f459601ad4ad07b5b207c87d0b7efd0812ba8d6a"}
- **Blocker:** none
