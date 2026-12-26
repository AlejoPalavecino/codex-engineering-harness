# Feature: Consultar antes de desarrollar

- **Spec:** docs/specs/consultar-antes-de-desarrollar.md
- **Design:** docs/specs/consultar-antes-de-desarrollar.md
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

## Requisitos

- **REQ-001:** Resumen, supuestos, preguntas y OK antes de desarrollar algo no trivial.
- **REQ-002:** Lo trivial cumple tres condiciones y va directo.
- **REQ-003:** Requisitos y diagramas se actualizan y aprueban antes del código.
- **REQ-004:** Una tarea no se cierra con documentación desactualizada.
- **REQ-005:** Los especialistas devuelven dudas y supuestos.
- **REQ-006:** Misma regla en los tres clientes.

## Tasks

### TASK-001 — Los tres clientes reciben la regla de consultar y documentar antes de desarrollar
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006
- **Verification:** python -m unittest discover -s tests; python tests/validate_repository.py
- **Acceptance:** AC-08 y AC-09 pasan en pruebas automáticas, ningún protocolo o skill contradice la regla y los escenarios AC-01 a AC-07 se pueden reproducir y figuran NOT_TESTED.
- **Scope:** ["config/AGENTS.md","docs/protocols/REQUIREMENTS.md","docs/protocols/EWP.md","docs/protocols/ODD.md","docs/protocols/MRP.md","docs/protocols/TTP.md","skills/harness-discovery/SKILL.md","skills/harness-specification/SKILL.md","agents/chuli_explorer.toml","agents/chuli_worker.toml","agents/product_designer.toml","agents/quality_reviewer.toml","agents/solution_architect.toml","agents/test_engineer.toml","docs/AGENTS.md","docs/EVALUATION.md","docs/evaluations/consultar-antes-de-desarrollar.md","docs/specs/questions-and-authorization.md","tests/test_consult_before_build.py"]
- **Evidence:** {"result": "144 pruebas Python (3 omitidas); internal/app 185 pasan y 10 omitidas, en partes porque la corrida única superó los 10 minutos; paquete app con el frontend ya generado; instalación smoke, multiclient y ttp-resources en perfiles temporales de Windows. Antes de la última corrección de textos también pasaron regression y Go de manager, eval y cmd. Escenarios C-01 a C-07 NOT_TESTED; instalador POSIX sin ejecutar.", "command": "python -m unittest discover -s tests; python tests/validate_repository.py; go test ./internal/app/... (por partes); go test . en app; tests/windows-{smoke,multiclient,ttp-resources}.ps1", "candidate": "sha256:5ef015891d3b6a36a21e2ba88c5034f4f2595a8d1964386ea4f81c2c692b6b87"}
- **Blocker:** none

### TASK-002 — La persona ve el flujo nuevo en el README y el diagrama
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-003
- **Verification:** python tests/validate_repository.py; inspección visual del diagrama
- **Acceptance:** README y diagrama muestran consulta, documentación y OK antes del código, y el CHANGELOG registra el cambio.
- **Scope:** ["README.md","assets/diagrams/chuli-workflow.html","assets/diagrams/chuli-workflow.svg","CHANGELOG.md"]
- **Evidence:** {"result": "self_check OK y SVG exportado; figura inspeccionada en una captura de 960x592, sin cortes ni textos superpuestos; 144 pruebas Python y validador sin fallos; README sin enlaces rotos.", "command": "python skills/diagram-design/scripts/self_check.py --offline assets/diagrams/chuli-workflow.html; python -m unittest discover -s tests; python tests/validate_repository.py", "candidate": "sha256:c0d542cd9cd74dad6941a535a71b5443b808f18649986d9b8343daec6bd61e97"}
- **Blocker:** none
