# Feature: Orquestación por complejidad y memoria útil

- **Spec:** docs/specs/orquestacion-y-memoria.md
- **Design:** docs/specs/orquestacion-y-memoria.md#diseño
- **Approval:** approved
- **Evidence mode:** candidate-v1

Tres cortes apilados: delegación, memoria y controles. Comparten `config/AGENTS.md`, así que las tres tareas se cierran juntas sobre el candidato del último corte. La entrega autorizada llega hasta los PR; merge y release quedan para la persona responsable.

## Tasks

### TASK-001 — Saber cuándo entra cada especialista y qué devuelve
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Acceptance:** OM-01 y OM-02: los tres clientes instalan los mismos motivos y contratos con el modelo de cada rol, y una tabla incompleta detiene el render.
- **Scope:** ["config/AGENTS.md", "agents/chuli_explorer.toml", "agents/chuli_worker.toml", "agents/quality_reviewer.toml", "agents/solution_architect.toml", "agents/test_engineer.toml", "docs/protocols/MRP.md", "docs/protocols/VERIFICATION.md", "scripts/client_targets.py", "tests/test_client_targets.py"]
- **Evidence:** {"command": "python -m unittest discover -s tests; go test -p 1 ./...; tests/windows-{smoke,regression,ttp-resources,multiclient}.ps1", "result": "136 pruebas de Python OK (3 omitidas), Go OK y suites de PowerShell OK en perfiles temporales. O-01 a O-03 NOT_TESTED.", "candidate": "sha256:462095472d7bfadd46a63a94e111d1af4836c5c53045018c8c97242d23a9c3fc"}
- **Blocker:** none

### TASK-002 — Recordar lo que sirve y evitar dos reglas de memoria
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Acceptance:** OM-06 a OM-08: la guía de memoria llega a los tres clientes; el bloque ajeno se conserva con aviso y sólo la opción explícita lo reemplaza, con rollback exacto.
- **Scope:** ["config/AGENTS.md", "agents/chuli_worker.toml", "agents/product_designer.toml", "agents/test_engineer.toml", "docs/protocols/MEMORY.md", "docs/protocols/TKA.md", "skills/_shared/engram-convention.md", "skills/_shared/persistence-contract.md", "scripts/profile_resources.py", "scripts/install.ps1", "internal/manager/manager.go", "cmd/chuli/main.go", "tests/test_profile_resources.py", "tests/windows-ttp-resources.ps1", "tests/windows-multiclient.ps1", "internal/manager/manager_test.go", "internal/manager/archive_test.go", "cmd/chuli/main_test.go"]
- **Evidence:** {"command": "python -m unittest discover -s tests; go test -p 1 ./...; tests/windows-{smoke,regression,ttp-resources,multiclient}.ps1", "result": "Mismas suites OK, ttp-resources en PowerShell 7 y 5.1; reemplazo y rollback byte a byte. Prueba de release instalada agregada después: TestOfficialProfileLifecycle OK. O-04 a O-06 NOT_TESTED.", "candidate": "sha256:242c60f943a6d792ed6f37f48ccf6f0d1f2cf392f44dd70bba161a899b105f1e"}
- **Blocker:** none

### TASK-003 — Activar controles reales en un proyecto cuando hagan falta
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Acceptance:** OM-09: la guía explica qué controla cada cliente y sus límites, y la instalación no cambia permisos ni hooks.
- **Scope:** ["docs/protocols/CONTROLS.md", "docs/protocols/ASEP.md", "config/AGENTS.md", "tests/test_profile_resources.py", "tests/windows-multiclient.ps1"]
- **Evidence:** {"command": "python -m unittest discover -s tests; go test -p 1 ./...; tests/windows-{smoke,regression,ttp-resources,multiclient}.ps1", "result": "Mismas suites OK; permisos de Claude y AGY intactos y sin hooks agregados. Los controles de la guía no se ejecutaron en cada cliente.", "candidate": "sha256:724f9e08495089cdf6157f1b0f1773110a29fb51a1d7a169650fe1bc7b6f66e5"}
- **Blocker:** none
