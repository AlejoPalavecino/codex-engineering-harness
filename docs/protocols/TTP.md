# TTP v1.0 — Task Tracking Protocol de Chuli

TTP conecta las decisiones y especificaciones aprobadas con **tareas pequeñas, verificables y recuperables**. Permite seguir el avance en Codex Desktop o CLI, sin crear un nuevo agente, MCP ni tablero paralelo.

## Dos capas, una fuente de verdad

1. **Estado persistente:** un archivo por funcionalidad sustancial, `odd/tasks/<feature>.md`, versionado en el repositorio del proyecto. Conserva referencias a especificación/diseño, dependencias, estado, responsable, aceptación, evidencia y bloqueos.
2. **Progreso nativo de sesión:** la herramienta `update_plan`, **cuando esté disponible**, refleja unos pocos hitos significativos. No es el historial oficial ni un panel Kanban permanente.

En Codex CLI 0.152.0+ se documenta `[tools.update_plan]\nenabled = true` como habilitación explícita. El instalador la configura con backup; es posible que tu versión de **Codex Desktop** no represente el checklist igual que CLI. Reiniciá la app, abrí una sesión nueva y comprobá una llamada real. Si la herramienta no está disponible, se sigue trabajando con el registro persistente y un resumen legible en el chat; **no se simula** un widget.

Plan Mode sirve para discutir y aprobar el enfoque; TTP no escribe archivos ni fuerza `update_plan` durante Plan Mode si este es de solo lectura. El avance de las tareas se registra **después** del OK.

## En qué trabajos aplica

- **R0:** análisis, propuesta o planificación sin autorización de escritura. No crear archivo persistente; mostrar borrador en el chat.
- **R1:** cambio trivial y recuperable desde el diff. Sin tablero ni documento obligatorio.
- **R2:** crear o actualizar **un solo archivo por funcionalidad** al documentar los requisitos, con `Approval: pending`. Pasa a `approved` con el OK de la persona, y recién ahí empieza la primera tarea. Ver [Requisitos](REQUIREMENTS.md).
- **C:** reforzar evidencias y validaciones necesarias; no declarar DONE porque un subagente dice que terminó.

## Recursos disponibles después de instalar

Usá la raíz del perfil del cliente que ejecuta la tarea: Codex usa `CODEX_HOME` (por defecto `~/.codex`), Claude Code usa `CLAUDE_CONFIG_DIR` (`~/.claude`) y Antigravity usa `AGY_HOME` (`~/.gemini/config`). Las rutas de la tabla son relativas a esa raíz.

| Recurso | Ruta instalada |
| --- | --- |
| Plantilla | `harness/templates/feature-tasks.md` |
| Esta guía | `harness/docs/protocols/TTP.md` |
| Validador | `harness/bin/taskboard.py` |

Leé la [plantilla canónica](../../templates/feature-tasks.md) antes de crear un registro nuevo; su enlace también resuelve desde la guía instalada. No sobrescribas un tablero existente ni cambies Approval a approved sin aprobación y autorización reales. Conservá los encabezados, metadatos y claves de la plantilla en inglés para que el validador pueda leerlos; el contenido puede estar en español.

Desde el proyecto, en PowerShell, elegí tu cliente cuando se solicite:

```powershell
$ttpHome = switch (Read-Host 'Cliente activo (codex, claude o agy)') {
    'codex'  { if ($env:CODEX_HOME) { $env:CODEX_HOME } else { Join-Path $HOME '.codex' } }
    'claude' { if ($env:CLAUDE_CONFIG_DIR) { $env:CLAUDE_CONFIG_DIR } else { Join-Path $HOME '.claude' } }
    'agy'    { if ($env:AGY_HOME) { $env:AGY_HOME } else { Join-Path $HOME '.gemini/config' } }
    default  { throw 'Cliente desconocido' }
}
python (Join-Path $ttpHome 'harness/bin/taskboard.py') check odd/tasks/mi-funcionalidad.md
```

En otras shells resolvé ese mismo directorio desde la variable del cliente activo o su valor por defecto. Los comandos `scripts/taskboard.py` de esta guía son para una copia del repositorio del harness; en otro proyecto usá la ruta instalada. Comprobá criterios y pruebas antes de DONE; después validá el tablero antes de anunciar el cierre. Un check exitoso no demuestra que se ejecutaron las pruebas declaradas ni ofrece aislamiento de escritura.

Plantilla y guía participan del mismo plan, manifiesto, hashes, backup, preservación de personalizaciones y rollback que el validador. Un recurso personalizado se conserva por defecto; reemplazarlo exige `-ReplaceCustomized`. Después de instalar o actualizar Chuli, ejecutá `scripts/verify.ps1` desde el checkout del harness: el verificador comprueba la presencia de los recursos obligatorios del paquete y devuelve un error si falta alguno. No se modifica el formato TTP ni se crea otro sistema de seguimiento.

## Revisar criterios antes de armar el tablero

Pasá un criterio de aceptación por argumento, incluso si todavía no hay tareas:

```sh
python scripts/taskboard.py review-criteria "La búsqueda responde rápidamente" "Al cancelar, el turno vuelve a estar disponible"
```

Para el primer criterio, la consulta señala «rápidamente» y pregunta qué tiempo máximo se acepta para la carga acordada e indica que hay que precisarla si sigue abierta. Contrastá la pregunta con lo ya acordado. Si sigue abierta, resolvela antes de planificar el trabajo que depende de ella.

El comando es de solo lectura. Devuelve 1 si encuentra expresiones a revisar o un criterio vacío, y 0 si las reglas de redacción no encuentran señales. Las reglas cubren expresiones frecuentes en español. El orquestador también revisa el significado en contexto, incluidos actores y resultados implícitos. Un aviso puede estar resuelto por un contrato citado. La consulta se ejecuta por separado de `check` y de las transiciones de tareas.

## Consultar el impacto de un requisito

En una funcionalidad que requiera trazabilidad, agregá `- **Trace mode:** requirements-v1` antes de la primera tarea. En esa misma sección, definí cada requisito una vez, por ejemplo `- **REQ-001:** Reservar un turno disponible`. Si el requisito vive en una especificación aprobada, usá el enlace a su sección como valor. Conservá los identificadores dentro de la funcionalidad al reordenar o editar el texto. Nunca reasignes un ID retirado.

En cada tarea, `Requirements` enumera los IDs que satisface, separados por comas. `Acceptance` conserva el criterio observable y `Verification` identifica la prueba o inspección reproducible prevista. Un requisito puede abarcar varias tareas. Usá una tarea por resultado cuando los criterios necesiten verificaciones distintas. La [plantilla](../../templates/feature-tasks.md) contiene un ejemplo completo.

```sh
python scripts/taskboard.py trace templates/feature-tasks.md REQ-001
```

La consulta muestra el estado, criterio, archivos de Scope si están declarados, verificación prevista y evidencia registrada de cada tarea vinculada. Es de solo lectura. `check` detecta requisitos sin tarea, referencias inexistentes, repetidas o sin verificación prevista. La ejecución de las pruebas se registra en Evidence por el mecanismo habitual.

Los tableros previos conservan sus comandos y campos. Para adoptar el modo en uno existente, agregá la cabecera, los requisitos y los dos campos por tarea en la misma edición. En un trabajo que no necesite trazabilidad, podés omitir estas líneas de la plantilla.

## Consultar el impacto de un archivo

Desde la raíz del proyecto, pasá el tablero y la ruta que figura en el diff. Por ejemplo:

```sh
python scripts/taskboard.py impact odd/tasks/trazabilidad-requisitos.md scripts/taskboard.py
```

El comando busca esa ruta exacta en el `Scope` de cada tarea del tablero, conserva las mayúsculas y admite separadores de Windows. Para cada coincidencia muestra la tarea, los requisitos vinculados, la verificación prevista y la evidencia registrada. Podés consultar una ruta eliminada o consultar ambos nombres de un archivo renombrado.

En tableros anteriores con `Scope`, la consulta recupera las tareas y su evidencia disponible. Informa cuántas tareas carecen de alcance declarado para que puedas revisarlas manualmente. La consulta cubre vínculos explícitos en el tablero elegido; las dependencias indirectas de código requieren inspección adicional.

## Unidad de trabajo

Una tarea debe representar **comportamiento o entregable verificable**, no operaciones como «abrir un archivo», «crear carpeta» o «ejecutar comando». Su contrato contiene:

- **ID estable:** `TASK-001`, `TASK-002`, etc., sin reutilizar IDs.
- **Fuente:** referencias a la spec/diseño aprobados de la funcionalidad.
- **Dependencias:** IDs que deben estar DONE antes de activarla.
- **Owner:** rol que ejecuta; el orquestador es el **único editor** del tablero.
- **Acceptance:** criterio observable acordado.
- **Evidence:** comandos y resultados, pruebas, diff/commit o comprobaciones que demuestran el cierre.
- **Scope:** en tableros nuevos, array JSON de archivos del candidato, relativos a la raíz del proyecto, con `/`.
- **Blocker:** razón concreta y la decisión que falta, si está bloqueada.

Usá la [plantilla](../../templates/feature-tasks.md). No dupliques el mismo plan en Engram: guardá allí solo decisiones y resúmenes de continuidad.

Cada tarea entrega una capacidad observable completa: incluye sus pruebas,
implementación y verificación. Evitá una cadena de tareas «escribir tests →
implementar → revisar»: esas son actividades internas de cada resultado.

## Estados persistentes

| Estado | Significado |
| --- | --- |
| `PLANNED` | Identificada; no necesariamente preparada |
| `READY` | Plan aprobado, dependencias verificadas, autorizada |
| `IN_PROGRESS` | Implementación o producción del entregable |
| `BLOCKED` | Necesita dato, permiso, corrección o dependencia |
| `VERIFYING` | Implementación terminada; verificaciones en marcha |
| `DONE` | Criterios satisfechos **con evidencia** |
| `CANCELLED` | Descartada con motivo documentado |

Flujo normal: `PLANNED → READY → IN_PROGRESS → VERIFYING → DONE`. Permitir `BLOCKED` desde trabajo iniciado y volver a `READY` cuando el bloqueo se resuelva. Una tarea DONE solo se reabre cuando cambia su alcance/aceptación, dejando motivo explícito y nueva evidencia pendiente.

Una tarea no puede pasar a READY/IN_PROGRESS/VERIFYING/DONE si tiene dependencias no terminadas o falta aprobación del plan. El verificador independiente **no modifica el tablero**; entrega hallazgos al orquestador.

## Actualización de la UI

En una ejecución R2 autorizada, el orquestador:
1. Lee `odd/tasks/<feature>.md` y contrasta estados con el repo y las verificaciones disponibles.
2. Si `update_plan` está disponible y no está en Plan Mode, publica **3–6 hitos de la ejecución actual**, no 30 microtareas. Usa `pending`, `in_progress` y `completed`; solo un hito `in_progress` en el plan nativo.
3. Actualiza el registro **al iniciar una tarea, al entrar en VERIFYING, al bloquearse y al cerrarse con evidencia**. En cada transición significativa actualiza el checklist visible y muestra qué terminó y qué viene después.
4. Para múltiples subagentes en paralelo, el hito visible agrupa la etapa; las tareas reales conservan estados independientes. No marcar un hito `completed` si sus tareas críticas no están DONE.
5. Si `update_plan` falta o falla, lo explica brevemente y presenta un resumen derivado del archivo. No afirma haber mostrado una tarjeta nativa si no la hubo.

## Recuperación y contradicciones

Al retomar una sesión, **no confiar ciegamente** en la última conversación ni en Engram. Leer archivo de tareas + especificaciones + `git status` / diff y evidencia relevante; comprobar que DONE sigue respaldado, identificar IN_PROGRESS posiblemente interrumpidas y preguntar solo si existe una contradicción sustancial. Reconstruir `update_plan` desde los hitos vigentes cuando se pueda. No reabrir tareas verificadas sin un cambio justificado.

Para una nueva versión de spec, registrar impacto, conservar tareas no afectadas y replanificar únicamente las que cambien. Un cambio crítico puede regresar a Discovery/Design conforme al EWP.

## Verificador ligero (opcional)

Si hay Python 3.11+, el repo distribuye `scripts/taskboard.py`, sin dependencias:

```sh
python scripts/taskboard.py check odd/tasks/mi-funcionalidad.md
python scripts/taskboard.py show odd/tasks/mi-funcionalidad.md
python scripts/taskboard.py set odd/tasks/mi-funcionalidad.md TASK-001 IN_PROGRESS --expect READY
python scripts/taskboard.py set odd/tasks/mi-funcionalidad.md TASK-001 VERIFYING --expect IN_PROGRESS
python scripts/taskboard.py fingerprint odd/tasks/mi-funcionalidad.md TASK-001 --root .
```

El instalador coloca también una copia en `harness/bin/taskboard.py` dentro del perfil activo. Si no hay Python instalado, el orquestador puede editar el Markdown respetando estas reglas y el usuario puede inspeccionar el diff. El script valida **estructura y transiciones**, no puede garantizar que una prueba se ejecutó ni impedir escrituras fuera del sandbox.

### Evidencia del candidato

Los tableros nuevos conservan `Evidence mode: candidate-v1` de la plantilla.
Para DONE, `Evidence` es un objeto JSON de una línea con `command`, `result`
y `candidate`. Command identifica el comando realmente ejecutado; result registra
el resultado observado (cantidad de pruebas, salida relevante y límites).
Candidate es la huella `sha256:...` obtenida sobre Scope. El validador nunca
ejecuta esos textos ni certifica que su contenido sea verdadero.

1. Terminá implementación y declará en Scope todos los archivos que sostienen
   el criterio, incluidas pruebas, configuración y contratos relevantes.
2. **Antes de ejecutar las verificaciones**, capturá `fingerprint` del candidato.
3. Ejecutá los comandos de aceptación sobre esos mismos archivos. Si hay
   correcciones o cambios, capturá una nueva huella y repetí lo afectado.
4. Registrá comando, resultado observado y la huella capturada; al cerrar,
   `set ... DONE` coteja esa huella y las de sus dependencias transitivas DONE
   con los archivos actuales antes de escribir. Si una dependencia cambió,
   rechazá el cierre hasta revalidarla; una tarea ajena a esa cadena no lo bloquea.
5. Al retomar o verificar el cierre actual, usá `check ... --current --root .`.

Por ejemplo, desde PowerShell (reemplazá los textos por resultados reales):

```powershell
$candidate = python scripts/taskboard.py fingerprint odd/tasks/mi-funcionalidad.md TASK-001 --root .
if ($LASTEXITCODE -ne 0) { throw 'No se pudo identificar el candidato' }
python -m unittest discover -s tests
if ($LASTEXITCODE -ne 0) { throw 'Falló la verificación; no cerrar' }
$evidence = @{ command = 'python -m unittest discover -s tests'; result = '14 tests OK'; candidate = $candidate } | ConvertTo-Json -Compress
python scripts/taskboard.py set odd/tasks/mi-funcionalidad.md TASK-001 DONE --expect VERIFYING --evidence $evidence --root .
python scripts/taskboard.py check odd/tasks/mi-funcionalidad.md --current --root .
```

Scope usa archivos explícitos existentes, sin glob, directorios, `..`, rutas
absolutas ni escapes por enlaces simbólicos. El tablero queda excluido para que
registrar evidencia no cambie su propia huella. Se incluyen nombres y contenidos
ordenados: texto UTF-8 sin NUL normaliza CRLF a LF; los demás bytes se conservan.
`--root` es la raíz del proyecto (por defecto el directorio actual) y debe
contener el tablero. Una eliminación o un cambio de archivos invalida el cotejo;
archivos agregados fuera de Scope requieren ampliar el alcance y repetirlo.

`check` sin `--current` valida estructura y sirve para CI y registros archivados:
un cambio legítimo posterior no invalida la historia. Los tableros históricos
sin Evidence mode mantienen el formato anterior; no migrarlos inventando
evidencia pasada. Para trabajo nuevo o reabierto adoptá candidate-v1 y completá
Scope de cada tarea. `show` tampoco compara archivos actuales.

La huella relaciona la declaración con archivos específicos; no prueba ejecución,
completitud de Scope, aprobación humana ni ausencia de cambios concurrentes durante
las pruebas. Un orquestador sigue siendo propietario del tablero y debe revisar
el diff y el alcance. No es una firma ni un sandbox.

El registro de tareas debe vivir **en el repositorio del proyecto**, no en la carpeta global del harness. No versionar secretos ni datos de clientes.

### Control de calidad por criterio

Para trabajo nuevo que necesite cotejar cada caso, usá `Evidence mode: quality-v1`.
Conservá `Acceptance` y `Scope`, y agregá `Risk` y `Verification` a cada tarea.
`Trace mode: requirements-v1` sigue siendo opcional. De ser necesario, separá en
tareas distintas los criterios que se puedan verificar de forma independiente.

| `Risk` | Casos mínimos en `Verification` |
| --- | --- |
| `low` | Un caso del tipo que corresponda al criterio |
| `standard` | Una prueba de comportamiento (`test`) |
| `critical` | `test`, un caso negativo (`negative`) y revisión independiente (`review`) |

Declaralos en un objeto JSON de una línea, con un identificador estable por caso.
Agregá análisis estático (`static`) cuando corresponda. Todos los casos declarados
requieren un resultado `passed` para cerrar la tarea.

```markdown
- **Risk:** standard
- **Verification:** {"reserva":{"kind":"test","target":"tests/test_reservas.py::test_reserva"}}
```

Capturá `fingerprint` antes de ejecutar las verificaciones. En este modo la huella
abarca `Scope`, el ID y las huellas de las dependencias transitivas, `Spec`, `Design`,
`Acceptance`, los requisitos vinculados y sus definiciones, el riesgo y los casos.
Incluí en `Scope` los documentos versionados que contengan el criterio o usá
referencias externas inmutables. Sumá el código, las pruebas y la configuración
que puedan cambiar el resultado.
`impact` propone casos para repetir por archivo y por dependencias transitivas;
revisá también los consumidores que el tablero no cubra.

Guardá las observaciones en un objeto JSON con `candidate` y `runs`. Por ejemplo,
con una huella ilustrativa que hay que reemplazar por la capturada:

```json
{
  "candidate": "sha256:0000000000000000000000000000000000000000000000000000000000000000",
  "runs": {
    "reserva": {
      "status": "passed",
      "command": "python -m pytest tests/test_reservas.py::test_reserva",
      "result": "1 passed; CI job 420, artefacto de resultados",
      "version": "pytest 8.3.5",
      "observed_at": "2026-11-19T12:00:00Z"
    }
  }
}
```

Usá `failed` cuando falle y `incomplete` si la ejecución empezó pero no produjo
un resultado concluyente. Omití el caso si no se ejecutó (`not-run`). Para una
revisión, `command` identifica la inspección realizada y `version` el método o
herramienta y su revisión. Registrá resultados observados y una referencia a la
salida cuando esté disponible.

```sh
python scripts/taskboard.py quality odd/tasks/reservas.md TASK-001 --evidence-file observed.json
python scripts/taskboard.py set odd/tasks/reservas.md TASK-001 DONE --expect VERIFYING --evidence-file observed.json
python scripts/taskboard.py check odd/tasks/reservas.md --current
```

`quality` consulta una tarea sin escribir. El código de salida es `0` con todos
los casos vigentes aprobados, `1` con el control bloqueado y `2` con entradas
inválidas. `set ... DONE` exige además el estado y la aprobación aplicables y
coteja la evidencia vigente de las dependencias. `check` sin `--current` conserva
la lectura histórica. Los comandos registrados son datos descriptivos. La
herramienta comprueba su forma y la huella, y el verificador corrobora la
ejecución. La aprobación humana y la autorización de entrega siguen su propio
flujo. Los registros `candidate-v1` existentes se pueden seguir usando. Si se
adopta el modo en un tablero, reuní evidencia para las tareas que deban cerrarse
con el formato nuevo.

## Límites del protocolo

- No implementar panel custom dentro de la app cerrada de Codex.
- No crear un nuevo MCP, servidor, base de datos o agente administrador.
- No sincronizar automáticamente con GitHub Issues/Projects.
- No prometer consistencia transaccional entre procesos o sesiones simultáneas; **un orquestador es propietario del registro**.
- No incluir cronometraje ni un porcentaje de esfuerzo inventado. El avance puede expresarse como tareas DONE sobre tareas activas, sin confundirlo con duración.
