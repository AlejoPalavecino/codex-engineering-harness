# Feature: Flujo Git y GitHub en tres clientes

- **Spec:** https://github.com/AlejoPalavecino/codex-engineering-harness/issues/64
- **Design:** #diseno
- **Approval:** approved
- **Evidence mode:** candidate-v1

## Diseno

Distribuir el protocolo desde los recursos compartidos existentes. El usuario eligió aviso y justificación para este repo. Refs #64, base origin/main, rama feat/64-git-github-workflow. Un PR cohesivo previsto. El [PR #65](https://github.com/AlejoPalavecino/codex-engineering-harness/pull/65) se publicó como borrador con Refs #64. El [CI del head d4b4e78](https://github.com/AlejoPalavecino/codex-engineering-harness/actions/runs/44620447559) pasó. La ejecución en sesiones quedó no disponible en este entorno. Pendientes revisión humana, etiquetas, CI del próximo candidato e integración.

### TASK-001 — Recuperar y aplicar el flujo desde cada perfil
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Acceptance:** Los tres perfiles resuelven el protocolo, sus seis escenarios y las cuatro skills. La guía de cortes usa autoría y bases inmediatas.
- **Scope:** ["config/AGENTS.md","docs/protocols/GIT-GITHUB.md","docs/protocols/SKILLS.md","skills/branch-pr/SKILL.md","skills/chained-pr/SKILL.md","skills/chained-pr/references/chaining-details.md","skills/issue-creation/SKILL.md","skills/work-unit-commits/SKILL.md","templates/feature-tasks.md","tests/test_git_workflow.py"]
- **Evidence:** {"command":"python -m unittest discover -s tests -p test_git_workflow.py","result":"Reverificado 2026-12-07 tras cambios de CES, OPERATIONS y trazabilidad en config/AGENTS.md y templates/feature-tasks.md: OK, 2 pruebas (referencias, seis escenarios, cuatro skills, autor\u00eda y bases inmediatas en tres perfiles).","candidate":"sha256:8fc9b7b6db742a9b7a939228cef400d16657f27a2a17fbe166c8d6c0daf6f720"}
- **Blocker:** none
- **Reopen reason:** Scope cambió desde 1179426 (CES, OPERATIONS, trazabilidad); reverificar candidato

### TASK-002 — Avisar cuando la revisión exceda el presupuesto
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Acceptance:** El check conserva la verificación del candidato y superar 400 produce aviso; la plantilla pide justificar la estrategia.
- **Scope:** [".github/workflows/validate.yml",".github/PULL_REQUEST_TEMPLATE.md","CONTRIBUTING.md","docs/ISSUE_WORKFLOW.md","tests/test_review_budget.py"]
- **Evidence:** {"command":"python -m unittest discover -s tests -p test_review_budget.py","result":"Reverificado 2026-12-07 tras sumar el job chuli-app a validate.yml y la gu\u00eda de riesgos al PR template: OK, 2 pruebas (400, 401, SHA distinto y estad\u00edsticas incompletas; API simulada). El paso de presupuesto y su aviso >400 siguen en validate.yml.","candidate":"sha256:4995629fc78bda46563f072e81a4f8a32636d68bd401caf96842794ee4ecccce"}
- **Blocker:** none
- **Reopen reason:** Scope cambió desde 1179426 (CES, OPERATIONS, trazabilidad y CI de Chuli App); reverificar candidato

### TASK-003 — Comparar escenarios y registrar disponibilidad de cada cliente
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Acceptance:** La batería común aporta evidencia de estado Git local por perfil. El informe registra la disponibilidad de ejecución de cada cliente y los límites que impone el host.
- **Scope:** ["docs/evaluations/git-github-parity.md","tests/git_workflow_fixtures.py"]
- **Evidence:** {"command":"pwsh scripts/install.ps1 -Apply -Client {codex,claude,agy} -CodexHome <tmp>; python tests/git_workflow_fixtures.py --codex-home <tmp/codex> --claude-home <tmp/claude> --agy-home <tmp/agy>","result":"Reverificado 2026-12-07 en cadena tras TASK-001: tres perfiles temporales instalados desde este checkout, mismo hash de protocolo en los tres y 18 casos Git locales OK (6 por perfil). Informe docs/evaluations/git-github-parity.md sin cambios.","candidate":"sha256:c4a7032a4f011aae185176bf3fcc50d6082a5c803fa7132d2e3c5553e7899629"}
- **Blocker:** none
- **Reopen reason:** Depende de TASK-001, cuyo Scope cambió; reverificar en cadena

