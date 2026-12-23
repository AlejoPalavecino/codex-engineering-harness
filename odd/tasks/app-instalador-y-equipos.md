# Feature: Chuli App · Instalador y equipos compartidos

- **Spec:** docs/specs/app-instalador-y-equipos.md
- **Design:** docs/specs/app-instalador-y-equipos.md#decisiones
- **Approval:** approved
- **Evidence mode:** candidate-v1
- **Trace mode:** requirements-v1

> `Approval` registra la autorización de ejecución: el 2026-12-23 la persona responsable pidió completar los cortes pendientes. No revisó por separado las decisiones `I1`–`I5`; se le presentan antes de integrar.

## Especificacion

- **REQ-001:** docs/specs/app-instalador-y-equipos.md#req-001--instalar-actualizar-y-quitar
- **REQ-002:** docs/specs/app-instalador-y-equipos.md#req-002--publicación
- **REQ-003:** docs/specs/app-instalador-y-equipos.md#req-003--compartir-un-equipo

## Seguimiento Git

- **Issue:** por crear.
- **Estado:** rama `feat/app-installer`, creada desde `feat/app-task-sessions`.

## Tasks

### TASK-001 — Instalar, actualizar y quitar la app en Windows con un comando
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-001, REQ-002
- **Verification:** tests/windows-app-install.ps1
- **Acceptance:** En una carpeta descartable instala, actualiza y quita con su acceso directo; la vista previa no cambia nada; una suma incorrecta, un ZIP inesperado, un archivo modificado o ajeno y la app abierta se rechazan sin cambios; un fallo a mitad del reemplazo restaura la versión anterior; la release se rechaza si falta el script o difiere del revisado.
- **Scope:** ["scripts/install-app.ps1", "scripts/package_release.py", "scripts/verify_release.py", "tests/windows-app-install.ps1", "tests/test_verify_release.py", "tests/test_manager_installer_package.py", ".github/workflows/validate.yml"]
- **Evidence:** {"command":"tests/windows-app-install.ps1 (PowerShell 7 y 5.1) && python -m unittest discover -s tests && python tests/validate_repository.py","result":"todo ok; tambi\u00e9n instalado y quitado en 5.1 el ZIP real que arma package_release; sin probar la descarga desde una release, porque la 3.0.0 no incluye el script","candidate":"sha256:607f226e38aae21a0b454a254397f4b99c6515d9e2cac0e41839b0ea08f49583"}
- **Blocker:** none

### TASK-002 — Pasarle a otra persona un equipo de modelos
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Requirements:** REQ-003
- **Verification:** app/frontend/src/teamtext.test.tsx
- **Acceptance:** Un equipo copiado y pegado queda igual en la grilla, sin aplicarse ni guardarse; un texto inválido, de otra herramienta o incompleto se rechaza con su motivo.
- **Scope:** ["app/frontend/src/Profile.tsx", "app/frontend/src/teamRoles.ts", "app/frontend/src/teamtext.test.tsx", "app/frontend/src/App.css", "docs/APP.md", "docs/RELEASING.md", "CHANGELOG.md"]
- **Evidence:** {"command":"cd app/frontend && tsc --noEmit && vitest run","result":"tsc sin errores; 214 passed; panel visto en la app real en navegador; copiar al portapapeles s\u00f3lo con prueba autom\u00e1tica","candidate":"sha256:6620b81dbd610dd93d30710ce14cffab8e797f0a41b8da4ceb228b14b3543d4b"}
- **Blocker:** none
