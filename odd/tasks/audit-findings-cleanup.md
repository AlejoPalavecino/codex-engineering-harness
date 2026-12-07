# Feature: Resolución de hallazgos técnicos de auditoría (v2.1.2)

- **Spec:** #especificacion
- **Design:** #diseno-tecnico
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

## Especificacion

- **REQ-001:** `config/models.json` es la única fuente de verdad del catálogo de roles, clientes, modelos, esfuerzos y presets para Go (`internal/manager`) y Python (`scripts/client_targets.py`), sin duplicación manual y sin incluir archivos `.go` dentro del paquete de release `chuli-profile-v*.zip`.
- **REQ-002:** Los scripts de instalación, verificación y rollback con `pwsh` + Python se ejecutan en CI también sobre Linux y macOS (`ubuntu-latest`, `macos-latest`), preservando la compatibilidad POSIX (incluidos los alias del sistema `/tmp` y `/var` en macOS).
- **REQ-003:** `docs/ROADMAP.md` refleja con precisión la trayectoria real del proyecto hasta `v2.1.2` (multi-cliente Codex/Claude/AGY, consola CRT, integraciones MCP, gestión de skills y cierre del roadmap de ciclo de vida `#63`).
- **REQ-004:** `internal/tui` separa su estado por dominio y divide `wizard.go` por flujo sin cambiar atajos ni comportamiento observable; `internal/manager` permite un ciclo rápido con `go test -short ./...` omitiendo solo las pruebas pesadas de PowerShell mientras `go test ./...` mantiene la corrida completa.
- **REQ-005:** `scripts/verify_release.py` conserva intacto el pin upstream de `skills/diagram-design` y valida presupuestos de tamaño y cantidad de entradas del paquete `chuli-profile-v*.zip` alineados con los límites de `internal/manager/archive.go` (`maxArchive`, `maxExpanded`, `maxEntry`, `maxEntries`).

## Diseno tecnico

- **Catálogo único (`REQ-001`):** Exponer `config/models.json` embebido en Go mediante `config/models_embed.go` (`package config`, `//go:embed models.json`), excluir `*.go` del empaquetado de `config/` en `scripts/package_release.py`, y parsear el JSON en `internal/manager/catalog.go` preservando el orden de clientes y presets. Agregar test unitario en Go que verifica la carga y la paridad exacta contra `../../config/models.json`.
- **Cobertura cross-platform (`REQ-002`):** Añadir la excepción segura de `/tmp` y `/var` en macOS en `Assert-ChuliSafeRegularTarget` (`scripts/profile.ps1`), agregar un job `posix-installer` en `.github/workflows/validate.yml` (`ubuntu-latest` y `macos-latest`) que ejecute `tests/windows-smoke.ps1` y `tests/windows-multiclient.ps1`, y documentar el alcance en `docs/TESTING.md`.
- **Roadmap actualizado (`REQ-003`):** Actualizar `docs/ROADMAP.md` manteniendo las referencias verificables a releases, PRs e issues ya integradas.
- **Modularización TUI y tests rápidos (`REQ-004`):** Agrupar los campos de `model` en `internal/tui/tui.go` en sub-structs embebidos por dominio (`integrationState`, `updateState`, `wizardState`, `modelPickerState`, `skillsState`, `progressState`) y extraer las pantallas de actualizaciones y gestión de versiones de `internal/tui/wizard.go` a `internal/tui/versions.go`. En `internal/manager`, marcar los tests que lanzan PowerShell real con `if testing.Short()` y documentar `go test -short ./...` en `docs/TESTING.md`.
- **Guardrails de paquete (`REQ-005`):** Validar en `scripts/verify_release.py` el presupuesto del ZIP del perfil contra las constantes de `internal/manager/archive.go` (16 MiB comprimido, 32 MiB expandido, 4 MiB por archivo, 2048 entradas) y cubrir casos de rechazo en `tests/test_verify_release.py`.

## Tasks

### TASK-001 — Unificar catálogo de modelos desde config/models.json en Go y Python
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001
- **Verification:** go test ./internal/manager -run TestCatalogMatchesConfigModelsJSON; python -B -m unittest tests/test_verify_release.py
- **Acceptance:** `internal/manager` carga roles, clientes, modelos, esfuerzos y presets directamente desde `config/models.json` embebido preservando su orden; un test comprueba paridad exacta con el archivo en disco y `package_release.py` no incluye archivos `.go` en el ZIP del perfil.
- **Scope:** ["config/models_embed.go", "config/models.json", "internal/manager/catalog.go", "internal/manager/catalog_test.go", "scripts/package_release.py", "tests/test_verify_release.py", ".github/workflows/validate.yml"]
- **Evidence:** {"command":"go vet ./...; go test -short ./...; go test ./internal/manager -run 'TestCatalogMatchesConfigModelsJSON|TestParseCatalogRejectsInvalidPayload' -v; python -B -m unittest tests/test_verify_release.py tests/test_diagram_design_resources.py","result":"Reverificado 2026-12-07 tras el job chuli-app en validate.yml y el rechazo de archivos de Chuli App en test_verify_release.py: TestCatalogMatchesConfigModelsJSON y TestParseCatalogRejectsInvalidPayload PASS; go vet sin errores; 20 pruebas Python OK, incluida test_profile_files_excludes_go_sources.","candidate":"sha256:8ada5acb413be107c774c7b6e52e7a5931170d49d0c02a801c68fa1935da017d"}
- **Blocker:** none
- **Reopen reason:** Scope cambió desde f7ff619 (v2.1.3–v2.1.7 y CI de Chuli App); reverificar candidato

### TASK-002 — Agregar cobertura funcional cross-platform (pwsh) en CI y soporte POSIX
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-002
- **Verification:** pwsh -NoProfile -File tests/windows-smoke.ps1; pwsh -NoProfile -File tests/windows-multiclient.ps1; python tests/validate_repository.py
- **Acceptance:** `.github/workflows/validate.yml` ejecuta pruebas funcionales de instalación, verificación y rollback con `pwsh` en `ubuntu-latest` y `macos-latest`; `Assert-ChuliSafeRegularTarget` contempla los alias del sistema `/tmp` y `/var` en macOS y las suites `windows-smoke.ps1` y `windows-multiclient.ps1` pasan localmente.
- **Scope:** ["scripts/profile.ps1", ".github/workflows/validate.yml", "docs/TESTING.md"]
- **Evidence:** {"command":"pwsh -NoProfile -File tests/windows-smoke.ps1; pwsh -NoProfile -File tests/windows-multiclient.ps1; python tests/validate_repository.py","result":"Reverificado 2026-12-07 tras sumar el job chuli-app a validate.yml: SMOKE TESTS OK, MULTICLIENT INSTALL, VERIFY AND ROLLBACK TESTS OK y validate_repository OK; el job posix-installer (ubuntu-latest, macos-latest) y la excepci\u00f3n /tmp y /var de profile.ps1 siguen presentes. No se repiti\u00f3 el chequeo StrictMode de PS 5.1; la ejecuci\u00f3n en runners Linux/macOS depende de CI remoto.","candidate":"sha256:18b593a6ca88404b1c7ea82bf287475d1d545a549cb86fa804563fe4fffb4718"}
- **Blocker:** none
- **Reopen reason:** Scope cambió desde f7ff619 (v2.1.3–v2.1.7 y CI de Chuli App); reverificar candidato

### TASK-003 — Actualizar docs/ROADMAP.md hasta v2.1.2
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-003
- **Verification:** python tests/validate_repository.py
- **Acceptance:** `docs/ROADMAP.md` documenta las decisiones vigentes multi-cliente y los hitos verificados desde v0.1 hasta v2.1.2, enlazando únicamente archivos e issues existentes.
- **Scope:** ["docs/ROADMAP.md"]
- **Evidence:** {"command":"python tests/validate_repository.py; test -f de los tableros enlazados","result":"Reverificado 2026-12-07 tras ordenar en forma ascendente las filas 2.1.3\u20132.1.7: ROADMAP conserva los hitos v0.1\u2013v2.1.2 y suma hasta v2.1.7; validate_repository OK (6 agents, 25 skills) y los tableros enlazados (roadmap-ciclo-de-vida, github-rate-limit-fallback, tui-install-ux-flow) existen.","candidate":"sha256:12839fc926622eae16db716c71b3dd190902b32fd13a3d997451b40b253719c3"}
- **Blocker:** none
- **Reopen reason:** Scope cambió desde f7ff619 (v2.1.3–v2.1.7 y CI de Chuli App); reverificar candidato
- **Reopen reason:** ROADMAP: filas 2.1.3–2.1.7 reordenadas en forma ascendente; reverificar candidato

### TASK-004 — Modularizar internal/tui y agregar modo rápido testing.Short() en internal/manager
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-004
- **Verification:** go test -short ./...; go test ./internal/tui; go vet ./...
- **Acceptance:** `internal/tui/tui.go` organiza el estado en sub-structs por dominio y `wizard.go` separa las vistas/actualizaciones de versiones en `versions.go` manteniendo todas las pruebas TUI verdes; `go test -short ./...` corre sin invocar PowerShell mientras `go test ./...` sigue ejecutando la suite completa.
- **Scope:** ["internal/tui/tui.go", "internal/tui/wizard.go", "internal/tui/versions.go", "internal/tui/presentation.go", "internal/tui/integration_commands_test.go", "internal/tui/integrations_test.go", "internal/tui/model_discovery_test.go", "internal/tui/presentation_test.go", "internal/tui/ux_v21_test.go", "internal/tui/wizard_batch_test.go", "internal/manager/agy_models_test.go", "internal/manager/archive_test.go", "internal/manager/manager_v21_test.go", "internal/manager/profiles_skills_test.go", "docs/TESTING.md"]
- **Evidence:** {"command":"gofmt -l; go vet ./...; go test -short ./...; go test -count=1 ./internal/manager","result":"Reverificado 2026-12-07 tras el redise\u00f1o de instalaci\u00f3n y navegaci\u00f3n de la TUI (v2.1.6): gofmt limpio, go vet sin errores, 6/6 paquetes con tests verdes en -short (internal/manager 2.7 s, internal/tui 4.7 s); la suite completa de internal/manager pas\u00f3 en 212 s. tui.go conserva los seis sub-structs por dominio, versions.go sigue separado de wizard.go y los cuatro tests con PowerShell real conservan el guard testing.Short().","candidate":"sha256:669d3b3f44584adba0b8296ef9ff6cbf90f4da56dc029bcfebe177d5bbc64d71"}
- **Blocker:** none
- **Reopen reason:** Scope cambió desde f7ff619 (v2.1.3–v2.1.7 y CI de Chuli App); reverificar candidato

### TASK-005 — Agregar guardrails de presupuesto del paquete en verify_release.py
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Requirements:** REQ-005
- **Verification:** python -B -m unittest tests/test_verify_release.py tests/test_diagram_design_resources.py
- **Acceptance:** `scripts/verify_release.py` rechaza paquetes de perfil que excedan los límites de `internal/manager/archive.go` (16 MiB comprimido, 32 MiB expandido, 4 MiB por entrada, 2048 entradas), conserva intacto el pin upstream de `diagram-design` y cuenta con pruebas unitarias de rechazo y aceptación.
- **Scope:** ["scripts/verify_release.py", "tests/test_verify_release.py", "internal/manager/archive.go"]
- **Evidence:** {"command":"python -B -m unittest tests/test_verify_release.py tests/test_diagram_design_resources.py","result":"Reverificado 2026-12-07 tras sumar CHULI_APP_PATHS a verify_release.py: 20 pruebas OK (casos de l\u00edmite de presupuesto, paridad con internal/manager/archive.go, rechazo de archivos de Chuli App en el perfil y pin \u00edntegro de diagram-design).","candidate":"sha256:ab80043f3d0a5df1d1dc0a8b735e9bccde87c8de6581f277c89947a50e702858"}
- **Blocker:** none
- **Reopen reason:** Scope cambió desde f7ff619 (v2.1.3–v2.1.7 y CI de Chuli App); reverificar candidato

