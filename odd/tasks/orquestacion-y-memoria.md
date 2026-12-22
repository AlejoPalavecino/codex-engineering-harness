# Feature: Orquestación por complejidad y memoria útil

- **Spec:** docs/specs/orquestacion-y-memoria.md
- **Design:** docs/specs/orquestacion-y-memoria.md#diseño
- **Approval:** approved
- **Evidence mode:** candidate-v1

Tres cortes apilados: delegación, memoria y controles. Comparten `config/AGENTS.md`, así que las tres tareas se cierran juntas sobre el candidato del último corte. La entrega autorizada llega hasta los PR; merge y release quedan para la persona responsable.

## Tasks

### TASK-001 — Saber cuándo entra cada especialista y qué devuelve
- **State:** VERIFYING
- **Depends on:** none
- **Owner:** orchestrator
- **Acceptance:** OM-01 y OM-02: los tres clientes instalan los mismos motivos y contratos con el modelo de cada rol, y una tabla incompleta detiene el render.
- **Scope:** ["config/AGENTS.md", "agents/chuli_explorer.toml", "agents/chuli_worker.toml", "agents/quality_reviewer.toml", "agents/solution_architect.toml", "agents/test_engineer.toml", "docs/protocols/MRP.md", "docs/protocols/VERIFICATION.md", "scripts/client_targets.py", "tests/test_client_targets.py"]
- **Evidence:** none
- **Blocker:** none

### TASK-002 — Recordar lo que sirve y evitar dos reglas de memoria
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Acceptance:** OM-06 a OM-08: la guía de memoria llega a los tres clientes; el bloque ajeno se conserva con aviso y sólo la opción explícita lo reemplaza, con rollback exacto.
- **Scope:** ["config/AGENTS.md", "docs/protocols/MEMORY.md", "docs/protocols/TKA.md", "skills/_shared/engram-convention.md", "skills/_shared/persistence-contract.md", "scripts/profile_resources.py", "scripts/install.ps1", "internal/manager/manager.go", "cmd/chuli/main.go", "tests/test_profile_resources.py", "tests/windows-ttp-resources.ps1", "tests/windows-multiclient.ps1", "internal/manager/manager_test.go", "cmd/chuli/main_test.go"]
- **Evidence:** none
- **Blocker:** none

### TASK-003 — Activar controles reales en un proyecto cuando hagan falta
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Acceptance:** OM-09: la guía explica qué controla cada cliente y sus límites, y la instalación no cambia permisos ni hooks.
- **Scope:** ["docs/protocols/CONTROLS.md", "docs/protocols/ASEP.md", "config/AGENTS.md", "tests/test_profile_resources.py", "tests/windows-multiclient.ps1"]
- **Evidence:** none
- **Blocker:** none
