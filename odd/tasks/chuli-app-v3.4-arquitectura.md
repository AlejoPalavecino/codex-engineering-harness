# Feature: Chuli App v3.4 · Arquitectura

- **Spec:** docs/specs/chuli-app-v3.4-arquitectura.md
- **Design:** docs/specs/chuli-app-v3.4-arquitectura.md#4-diseño-técnico-preliminar-y-plan-por-cortes
- **Approval:** approved
- **Evidence mode:** quality-v1
- **Trace mode:** requirements-v1

> Relevamiento R2 del 2026-12-14: la persona responsable aprobó las decisiones `A1`–`A4`, el diseño, la creación del issue #126 (`status:approved`), la actualización de `docs/ROADMAP.md` y autorizó la ejecución de `TASK-001`–`TASK-005`.
> Criterio de `Scope`: cada tarea incluye únicamente el código, pruebas o documentos propios de su unidad sin modificar artefactos cerrados de entregas previas ni tareas anteriores.

## Especificacion

- **REQ-001:** docs/specs/chuli-app-v3.4-arquitectura.md#req-001--descubrimiento-solo-lectura-de-adrs-y-metadatos-extendidos
- **REQ-002:** docs/specs/chuli-app-v3.4-arquitectura.md#req-002--cadena-de-reemplazos-y-cruce-con-tableros-ttp
- **REQ-003:** docs/specs/chuli-app-v3.4-arquitectura.md#req-003--descubrimiento-de-diagramas-extracción-mermaid-y-activos-seguros
- **REQ-004:** docs/specs/chuli-app-v3.4-arquitectura.md#req-004--architectureservice-read-only-e-inventario-cerrado
- **REQ-005:** docs/specs/chuli-app-v3.4-arquitectura.md#req-005--ui-adrs--diagramas-accesible-interactiva-y-segura-fósforo-refinado
- **REQ-006:** docs/specs/chuli-app-v3.4-arquitectura.md#req-006--compilación-multiplataforma-sin-cgo-y-aislamiento-del-perfil
- **REQ-007:** docs/specs/chuli-app-v3.4-arquitectura.md#req-007--validación-end-to-end-sobre-repositorio-real-en-chuli-appexe

## Seguimiento Git

- **Issue:** #126 (`status:approved`, `type:feature`).
- **Estrategia:** PR inicial documental (`docs/app-v3.4-architecture-spec` → `main`, `type:docs`) con `ROADMAP.md` v3.3 + esta especificación y tablero; luego cortes en `feat/app-v3.4-architecture`.

## Tasks

### TASK-001 — Indexador solo lectura de ADRs, cadenas, diagramas y guardas de ruta
- **State:** DONE
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001, REQ-002, REQ-003
- **Risk:** standard
- **Verification:** {"architecture":{"kind":"test","target":"internal/app/architecture_test.go (indexación ADR-###, cadenas supersedes/supersededBy con detección de ciclos/huecos, diagramas DG-###/.mmd/imagen, cruce con odd/tasks/*.md y propuestas copiables)"},"guards":{"kind":"negative","target":"internal/app/architecture_test.go (rechazo de escapes .., rutas absolutas, enlaces/junctions, límites de tamaño en ReadDiagramAsset y no mutación del repo)"}}
- **Acceptance:** `BuildArchitecture` indexa ADRs con estados válidos, cadenas `supersedes`/`supersededBy` y diagramas locales (`.md` con Mermaid, `.mmd` e imágenes en `docs/diagrams/`) cruzando `<tablero>#REQ-###` con TTP, genera propuestas copiables sin escribir y `ReadDiagramAsset` rechaza escapes o enlaces externos.
- **Scope:** ["internal/app/docs.go", "internal/app/architecture.go", "internal/app/architecture_test.go"]
- **Evidence:** {"candidate":"sha256:182f683614b1ef65f8dc5220e80921138fc517c6de32a3a87bc20c705424f4fe","runs":{"architecture":{"status":"passed","command":"CGO_ENABLED=0 go test -count=1 -v ./internal/app -run 'TestReadDocParsesArchitectureFields|TestBuildArchitecture'","observed_at":"2026-12-18T12:42:19Z","version":"go1.26.0 linux/amd64","result":"10/10 PASS. Reverificacion tras los cambios pedidos por la revision independiente de TASK-002: ademas de la indexacion de ADR/diagramas, cadenas, cruce TTP y propuestas, cubre ciclos como componentes fuertemente conexas con un aviso acotado por ADR y tope de 500 avisos (150 ADRs todos contra todos), campos y listas de frontmatter acotados (200 runas, 50 entradas, aviso de lista recortada; JSON < 8 MiB con un ID de 500.000 caracteres), IDs absurdos ignorados en propuestas, rutas versionadas que atraviesan un enlace a carpeta externa fuera del indice, y ls-files sin transporte (indice disperso con arbol faltante y remoto promisor: core.sshCommand del repo no se ejecuta). Las dos pruebas de seguridad se comprobaron por mutacion: fallan sin la correccion. Suite completa ./internal/app PASS (34.9s); go vet OK en linux, windows/amd64 y darwin/arm64; -race OK."},"guards":{"status":"passed","command":"CGO_ENABLED=0 go test -count=1 -v ./internal/app -run 'TestReadDiagramAsset|TestArchitectureRejectsLinksLeavingTheProject|TestArchitectureLeavesTheProjectUnchanged'","observed_at":"2026-12-18T12:42:19Z","version":"go1.26.0 linux/amd64","result":"5/5 PASS: rechazo de .., barras invertidas, rutas absolutas, .git/node_modules/vendor, extensiones no admitidas, carpetas, UTF-8 invalido y tamanos > 512 KiB (.mmd) / 8 MiB (imagen) sin rutas absolutas en errores; enlaces a archivo y carpeta externos no se leen ni se indexan; snapshot del fixture hostil identico. ReadDiagramAsset abre ahora por os.OpenRoot y exige SameFile con el Lstat previo; la revision independiente midio 0 fugas en 618.867 lecturas con cambio del archivo final y 0 en 409.002 con cambio de carpeta intermedia. Casos de junction y alias NTFS solo corren en Windows y no se ejecutaron aqui."}}}
- **Blocker:** none
- **Reopen reason:** La revisión independiente de TASK-002 pidió cambios en internal/app/architecture.go (git local sin transporte, ciclos acotados, rutas por enlaces, TOCTOU con os.Root, límites de campos); la evidencia previa quedó desactualizada

### TASK-002 — Exponer ArchitectureService en solo lectura y auditar inventario
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-004, REQ-006
- **Risk:** critical
- **Verification:** {"service":{"kind":"test","target":"app/services_test.go (ArchitectureService.Index y ReadDiagram en solo lectura, validación de disponibilidad de proyecto y ausencia de mutaciones en el checkout)"},"readonly-boundary":{"kind":"negative","target":"app/services_test.go (TestServicesExposeNoProjectWrites valida los 8 servicios read-only en serviceInventory + main.go + rechazo en ReadDiagram fuera del proyecto)"},"boundary-review":{"kind":"review","target":"quality_reviewer independiente sobre fronteras de solo lectura, SVG data URL y paths en app/services.go y app/main.go"}}
- **Acceptance:** `ArchitectureService` expone únicamente `Index` y `ReadDiagram` en solo lectura registrados en `app/main.go`; `TestServicesExposeNoProjectWrites` valida los 8 servicios de solo lectura sin regresiones y `quality_reviewer` emite veredicto `VERIFIED`.
- **Scope:** ["app/services.go", "app/main.go", "app/services_test.go"]
- **Evidence:** {"candidate":"sha256:143011e48e1d8eabc1dc27d8ff94e654d3a1942b8d60dc66af10cce8672faa88","runs":{"service":{"status":"passed","command":"cd app && go test -count=1 -v ./... -run TestArchitectureServiceReadsWithoutWriting","observed_at":"2026-12-18T12:42:37Z","version":"go1.26.0 linux/amd64 (wails v3.1.0, webkitgtk-6.0)","result":"PASS: Index devuelve 2 ADRs con supersededBy calculado, 2 diagramas y 1 propuesta; ReadDiagram lee .mmd como texto y SVG como data: URL sin texto; rechaza ../, rutas absolutas, barras invertidas, .git, config.toml, un .md y archivos faltantes sin contenido ni rutas absolutas; proyecto desconocido, contexto cancelado, &ArchitectureService{} y carpeta borrada fallan sin panico ni recrear la carpeta; huella del arbol (incluido .git) y git status identicos antes y despues. Suite del modulo app PASS (0.71s), go vet OK linux y windows/amd64."},"readonly-boundary":{"status":"passed","command":"cd app && go test -count=1 -v ./... -run 'TestServicesExposeNoProjectWrites|TestServiceInventoryRejectsUnreviewedMethod'","observed_at":"2026-12-18T12:42:37Z","version":"go1.26.0 linux/amd64","result":"PASS: serviceInventory revisa 8 servicios de solo lectura (ArchitectureService solo con Index y ReadDiagram) mas SessionsService; main.go registra 9 servicios contados por el prefijo application.NewService (detecta tambien NewServiceWithOptions) y contiene el registro de ArchitectureService. Mutaciones del revisor: un tercer metodo, un metodo promovido por struct embebido, quitar el registro y NewServiceWithOptions hacen fallar la prueba."},"boundary-review":{"status":"passed","command":"quality_reviewer independiente en 3 rondas (Ronda 1 CHANGES_REQUESTED -> Ronda 2 CHANGES_REQUESTED -> Ronda 3 VERIFIED) sobre internal/app/architecture.go, app/services.go, app/main.go y app/services_test.go","observed_at":"2026-12-18T12:42:37Z","version":"quality_reviewer (subagente independiente)","result":"VERIFIED en Ronda 3. Ronda 1: .git hostil ejecutaba core.sshCommand via lazy fetch de ls-files (corregido con --sparse y GIT_NO_LAZY_FETCH/GIT_ALLOW_PROTOCOL=none), ciclos multiplicaban memoria hasta OOM (corregido con Tarjan y tope de 500 avisos), rutas versionadas a traves de enlaces (resolveFileInside por componente), TOCTOU, overflow de IDs propuestos y registro textual en main.go. Ronda 2: amplificacion del payload por campos largos (251 MB -> 0,02 MB al acotar a 200 runas y 50 entradas) y TOCTOU de carpeta intermedia (os.OpenRoot: 0 fugas en 409.002 lecturas). Pendientes no bloqueantes aceptados: carrera hacia .git/node_modules/vendor del mismo proyecto con escritor concurrente local, FIFO sin O_NONBLOCK, colision de propuesta con IDs absurdos. Tras la Ronda 3 se agregaron dos ajustes menores pedidos por el revisor (aviso de lista recortada y titulo de propuesta acotado), cubiertos por pruebas pero no re-revisados. Hallazgo preexistente fuera de alcance: ListDocs/gitCommand ejecutan el mismo lazy fetch hostil."}}}
- **Blocker:** none

### TASK-003 — Pestaña Arquitectura (ADRs | Diagramas), zoom Mermaid y pruebas UI
- **State:** DONE
- **Depends on:** TASK-002
- **Owner:** chuli_worker
- **Requirements:** REQ-005, REQ-006
- **Risk:** standard
- **Verification:** {"ui":{"kind":"test","target":"app/frontend/src/architecture.test.tsx (subvistas ADRs | Diagramas, filtros por estado/texto, cadena supersedes navegable, zoom/copia Mermaid, salto a Documentos/Tableros y aislamiento entre proyectos)"},"bundle":{"kind":"test","target":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build"}}
- **Acceptance:** La pestaña **Arquitectura** muestra subvistas accesibles `ADRs` y `Diagramas` con estado texto+símbolo, cadena de reemplazos navegable, visor con zoom/reset/copia Mermaid, render seguro de imágenes (`<img>`), recarga ante `docs:changed`, aislamiento multi-proyecto y `tsc`/Vitest/build en verde.
- **Scope:** ["app/frontend/src/api.ts", "app/frontend/src/Architecture.tsx", "app/frontend/src/App.tsx", "app/frontend/src/App.css", "app/frontend/src/architecture.test.tsx"]
- **Evidence:** {"candidate":"sha256:a2ac9b0b0593a67698a86c5efd69af370d5030baf4eddb12fec56d82051bc2a2","runs":{"ui":{"status":"passed","command":"cd app/frontend && npx vitest run src/architecture.test.tsx","observed_at":"2026-12-18T12:43:57Z","version":"vitest 3.2.7 / node 22.23.5","result":"15/15 PASS: subpestanas ADRs | Diagramas con ArrowLeft/ArrowRight/Home/End y tabindex itinerante; estado con simbolo+texto; filtro por estado y busqueda sin acentos por ID/titulo/ruta; ficha con avisos; cadena supersedes/supersededBy navegable aunque el filtro oculte el destino; referencias rotas sin boton; requisitos clicables a Tableros (texto sin servicio de tableros); Abrir en Documentos y enlaces markdown; bloques Mermaid con selector, zoom -/100%/+ con limites, ver y copiar fuente; .mmd leido a pedido; imagenes solo en <img> con data:image (una URL javascript: no se muestra) y sin SVG inyectado; Mermaid invalido explicado con la fuente visible; avisos sin ruta como texto; propuestas copiables; recarga por docs:changed del mismo proyecto, descarte de lecturas de otro proyecto y aislamiento al cambiar de proyecto en App. Sin fase RED previa: las pruebas se escribieron junto con el componente."},"bundle":{"status":"passed","command":"cd app/frontend && npx tsc --noEmit && npx vitest run && npm run build","observed_at":"2026-12-18T12:43:57Z","version":"vitest 3.2.7 / vite build / node 22.23.5","result":"tsc --noEmit exit 0; Vitest 13/13 archivos y 144/144 pruebas PASS (antes 12 y 129); vite build OK (2145 modulos, 36.9s); go build del binario chuli-app con el frontend embebido OK en linux (24,6 MB). El aviso de jsdom sobre canvas proviene de @xterm/xterm al importarse App y ya existia."}}}
- **Blocker:** none

### TASK-004 — Validar CI multiplataforma sin cgo y presupuesto del perfil
- **State:** DONE
- **Depends on:** TASK-003
- **Owner:** test_engineer
- **Requirements:** REQ-006
- **Risk:** standard
- **Verification:** {"ci-gate":{"kind":"test","target":"python tests/validate_repository.py && package_release.py profile + verify_release.py + checks de validate.yml en windows-latest, ubuntu-latest y macos-latest"}}
- **Acceptance:** Todos los jobs de `validate.yml` (`chuli-go`, `chuli-app`, `security`, `structure`, `windows-installer`, `posix-installer`, `release-candidate`) pasan en los tres sistemas operativos sin `cgo` y el paquete del perfil excluye `app/` e `internal/app/`.
- **Scope:** ["scripts/verify_release.py", "tests/validate_repository.py"]
- **Evidence:** {"candidate":"sha256:ed10f8b98038847dcf5a34bfa4bc930ddff5f67290ec511d6975374b959addc2","runs":{"ci-gate":{"status":"passed","command":"GitHub Actions validate.yml sobre el PR #128 (head e9f2cf7) + espejo local: python tests/validate_repository.py, python -m unittest discover -s tests, python scripts/package_release.py profile dist y verify_release.verify_zip(zip, VERSION)","observed_at":"2026-12-19T01:51:33Z","version":"GitHub Actions run 50299081786 (commit e9f2cf7); python3 local / go1.26.0 linux/amd64","result":"Run https://github.com/AlejoPalavecino/codex-engineering-harness/actions/runs/50299081786: security=success, structure=success, review-size=success, windows-installer=success, posix-installer (ubuntu-latest, macos-latest)=success, chuli-go (ubuntu-latest, windows-latest, macos-latest)=success, chuli-app (ubuntu-latest, windows-latest, macos-latest)=success, release-candidate=success. Espejo local: validate_repository.py OK (6 agents, 25 skills); unittest 129 tests OK; chuli-profile-v2.1.7.zip = 1588755 bytes, 382 entradas, verify_zip OK y 0 entradas bajo app/ o internal/app/. En windows-latest y macos-latest, chuli-go corrio go test ./... de la raiz (incluye internal/app con las pruebas de arquitectura) y chuli-app corrio go test del modulo app y la suite Vitest de v3.4. Los logs no usan -v, asi que no consta si los casos solo-Windows de junctions y alias NTFS se ejecutaron o se saltaron (se saltan si mklink /J no esta disponible)."}}}
- **Blocker:** none
- **Reopen reason:** Corregir la evidencia: atribuia a chuli-app pruebas de internal/app que corren en chuli-go y afirmaba sin respaldo la ejecucion de casos solo-Windows

### TASK-005 — Validar recorrido real de Arquitectura con chuli-app.exe
- **State:** DONE
- **Depends on:** TASK-004
- **Owner:** chuli_worker
- **Requirements:** REQ-007
- **Risk:** standard
- **Verification:** {"probe":{"kind":"test","target":"verificación real sobre clon descartable con ADRs (supersedes), diagramas Mermaid/imagen y requisitos TTP sin alterar el checkout"},"walkthrough":{"kind":"review","target":"recorrido documentado y prueba visual interactiva con chuli-app.exe en docs/specs/chuli-app-v3.4-arquitectura-recorrido.md"}}
- **Acceptance:** En `chuli-app.exe` real sobre clon descartable se navega la pestaña **Arquitectura** (`ADRs` + cadena `supersedes`, `Diagramas` con zoom/Mermaid e imagen segura) sin modificar el checkout, aprobado en escritorio y registrado en `docs/specs/chuli-app-v3.4-arquitectura-recorrido.md`.
- **Scope:** ["docs/specs/chuli-app-v3.4-arquitectura-recorrido.md"]
- **Evidence:** {"candidate":"sha256:60ee143e0cf057807f9841465d68eab3714596fd40485bc429cd0a98a686980e","runs":{"probe":{"status":"passed","command":"BuildArchitecture + ReadDiagramAsset sobre clon descartable de chuli-app-entornos-demo (e7ebb0e + commit local de fixtures f4bd4fa)","observed_at":"2026-12-19T01:56:42Z","version":"go1.26.0 linux/amd64","result":"3 ADRs con cadena supersedes en ambos sentidos, requisitos demo#REQ-001..003 known y demo#REQ-404 missing, 2 avisos esperados, 4 diagramas (2 bloques Mermaid en DG-001, .mmd, SVG), 2 propuestas copiables; enlace externo, ../, .git/config y .md rechazados sin rutas absolutas; git status, HEAD y hash del arbol iguales antes y despues. Vista previa de ArchitectureView en Chromium con esos datos: Mermaid, zoom, cadena navegable y SVG sin ejecutar su script."},"walkthrough":{"status":"passed","command":"Recorrido manual de la pesta\u00f1a Arquitectura en chuli-app.exe (Windows, escritorio) segun docs/specs/chuli-app-v3.4-arquitectura-recorrido.md seccion 4","observed_at":"2026-12-19T02:05:20Z","version":"chuli-app.exe compilado por la persona responsable desde la rama del PR #128","result":"Aprobado por la persona responsable: 'sali\u00f3 todo bien'. No se informaron por separado tama\u00f1o del binario, version de WebView2 ni git status posterior."}}}
- **Blocker:** none
