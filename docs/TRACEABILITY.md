# Convención de trazabilidad

Esta guía explica cómo escribir épicas, historias, requisitos, tareas y PRs para que la pestaña **Trazabilidad** de Chuli App los conecte. Todo vive como texto dentro del repositorio. La app solo lee esos archivos y nunca los modifica.

Los ejemplos de esta página forman un proyecto mínimo. La prueba `TestTraceabilityDocExamplesAreValid` (`internal/app/trace_test.go`) los copia a un proyecto vacío y comprueba dos cosas: que la app los vincula sin problemas y que el tablero pasa `taskboard.py check`. La prueba `TestEnvironmentsDocExamplesAreValid` (`internal/app/pipeline_test.go`) comprueba también el archivo de entornos y las líneas de promoción, hotfix y back-merge. Si cambiás la convención, el ejemplo y las pruebas tienen que cambiar juntos.

## La cadena

| Eslabón | Dónde vive | Identificador |
| --- | --- | --- |
| Épica | Markdown con `type: epic`; se recomienda `docs/product/epics/` | `EP-###` |
| Historia | Markdown con `type: story`; se recomienda `docs/product/stories/` | `US-###` |
| Requisito | Tablero TTP `odd/tasks/<tablero>.md`, con `Trace mode: requirements-v1` | `<tablero>#REQ-###` |
| Tarea | El mismo tablero | `<tablero>#TASK-###` |
| PR | Sección `## Trazabilidad` del cuerpo del PR | Número del PR |
| Prueba | Campo `Evidence` de la tarea, comprobado con `taskboard.py check --current` | — |
| Entorno | `.chuli/environments.json` más ramas, tags o GitHub Environments | Nombre de etapa (p. ej. `dev`, `preprod`, `prod`) |

Las épicas y las historias se buscan en todos los markdown que Git no ignora, estén en la carpeta que estén. Las carpetas recomendadas solo ordenan el proyecto. Tienen un efecto: cuando la app propone un frontmatter, usa la carpeta para elegir el tipo.

## IDs calificados

Un requisito o una tarea solo es único dentro de su tablero: `REQ-001` existe en muchos. Fuera del tablero se los nombra **calificados**, con el nombre del archivo sin `.md` delante:

- `reservas#REQ-001` es el requisito `REQ-001` de `odd/tasks/reservas.md`.
- `reservas#TASK-002` es la tarea `TASK-002` de ese mismo tablero.

El nombre del tablero admite letras, números, `.`, `_` y `-`. Los números tienen al menos tres dígitos. Dentro del propio tablero, los requisitos y las tareas se siguen escribiendo sin calificar, como pide TTP.

## Épicas

Una épica agrupa historias. Lleva cuatro campos obligatorios:

| Campo | Valor |
| --- | --- |
| `id` | `EP-` seguido de tres o más dígitos, único en el proyecto |
| `type` | `epic` |
| `title` | Texto libre |
| `status` | `draft`, `ready`, `in_progress`, `done` o `cancelled` |

<!-- ejemplo: docs/product/epics/EP-001.md -->
```markdown
---
id: EP-001
type: epic
title: Reservas en línea
status: in_progress
---

# Reservas en línea

Las personas reservan y cancelan turnos sin llamar por teléfono.
```

## Historias

Una historia lleva los mismos cuatro campos, con `id` de la forma `US-###` y `type: story`. Además tiene:

- **`epic`** (obligatorio): el `id` de una épica existente.
- **`requirements`** (opcional): los requisitos que la historia pide, siempre calificados. Se escribe como lista en línea (`[a, b]`) o como lista en bloque (una línea `- a` por requisito).

<!-- ejemplo: docs/product/stories/US-001.md -->
```markdown
---
id: US-001
type: story
title: Reservar un turno libre
status: ready
epic: EP-001
requirements: [reservas#REQ-001]
---

# Reservar un turno libre

Como paciente, quiero elegir un turno libre para no tener que llamar.
```

<!-- ejemplo: docs/product/stories/US-002.md -->
```markdown
---
id: US-002
type: story
title: Cancelar una reserva propia
status: draft
epic: EP-001
requirements:
  - reservas#REQ-002
---

# Cancelar una reserva propia
```

## Requisitos y tareas en el tablero

Los requisitos no tienen archivo propio: se definen en el tablero TTP, que ya tiene las tareas. El tablero entra en la trazabilidad cuando declara `Trace mode: requirements-v1`. Con ese modo:

- cada requisito se define una vez como `- **REQ-###:** <texto o enlace a la spec>`;
- cada tarea lista en `Requirements` los requisitos que cumple, sin calificar;
- cada tarea con requisitos declara en `Verification` la prueba prevista.

El detalle está en [TTP](protocols/TTP.md#consultar-el-impacto-de-un-requisito). Un tablero sin `Trace mode` aporta sus tareas, pero no sus requisitos, y la pestaña lo marca como «tablero sin trazabilidad».

<!-- ejemplo: odd/tasks/reservas.md -->
```markdown
# Feature: Reservas en línea

- **Spec:** docs/product/epics/EP-001.md
- **Design:** docs/product/epics/EP-001.md
- **Approval:** approved
- **Trace mode:** requirements-v1

## Especificación

- **REQ-001:** Reservar un turno libre desde la web
- **REQ-002:** Cancelar una reserva propia hasta 24 h antes

## Tasks

### TASK-001 — Reservar un turno libre
- **State:** READY
- **Depends on:** none
- **Owner:** chuli_worker
- **Requirements:** REQ-001
- **Verification:** {"reserva":{"kind":"test","target":"tests/reservas_test.go"}}
- **Acceptance:** Un turno libre queda reservado a nombre de quien lo pidió.
- **Evidence:** none
- **Blocker:** none

### TASK-002 — Cancelar una reserva propia
- **State:** PLANNED
- **Depends on:** TASK-001
- **Owner:** chuli_worker
- **Requirements:** REQ-002
- **Verification:** {"cancelacion":{"kind":"test","target":"tests/reservas_test.go"}}
- **Acceptance:** Una reserva propia se cancela hasta 24 h antes y el turno vuelve a estar libre.
- **Evidence:** none
- **Blocker:** none
```

## La sección del PR

Un PR se vincula con el trabajo mediante una sección `## Trazabilidad` en su cuerpo, con dos líneas: `Tareas:` y `Requisitos:`. Cada línea lleva IDs calificados separados por comas.

<!-- ejemplo: pr -->
```markdown
## Trazabilidad

Tareas: reservas#TASK-001
Requisitos: reservas#REQ-001
```

- La app lee hasta los 200 PRs más recientes en cualquier estado, con `gh`.
- Cada ID que existe en el proyecto queda vinculado al PR. Un ID que no existe o que no está calificado aparece como problema del PR.
- Un PR sin la sección queda fuera del grafo y no genera ningún problema. Si el trabajo no tiene tablero, borrá la sección.
- Los comentarios HTML (`<!-- ... -->`) se ignoran, así que el ejemplo de la plantilla nunca se vincula.
- El vínculo con el issue sigue siendo `Refs #N` o `Closes #N`.

El [protocolo de Git](protocols/GIT-GITHUB.md) del perfil les pide esta sección a los agentes, y la [plantilla de PR](../.github/PULL_REQUEST_TEMPLATE.md) de este repositorio la incluye.

### Hotfix, promoción y back-merge

Cuando el proyecto declara entornos en `.chuli/environments.json`, la misma sección `## Trazabilidad` del PR puede sumar tres directivas opcionales:

- **`Hotfix: <etapa> — <motivo>`:** marca un arreglo urgente que salteó etapas anteriores. El motivo es obligatorio y `<etapa>` debe existir en `.chuli/environments.json`. Mientras falte en alguna etapa previa, la pestaña **Entornos** muestra un hueco `hotfix sin back-merge` con la tarea propuesta para copiar.
- **`Promoción: #N`:** indica que este PR lleva los cambios del PR `#N` a la rama de una etapa posterior mediante *squash* o *cherry-pick* (cuando el commit original no queda como ancestro).
- **`Back-merge: #N`:** indica que este PR trae de vuelta un hotfix `#N` hacia una etapa anterior, cerrando el hueco pendiente aun si se aplicó con *squash* o *cherry-pick*.

<!-- ejemplo: pr:hotfix -->
```markdown
## Trazabilidad

Tareas: reservas#TASK-001
Requisitos: reservas#REQ-001
Hotfix: prod — Caída al confirmar un turno
```

<!-- ejemplo: pr:promocion -->
```markdown
## Trazabilidad

Promoción: #1
```

<!-- ejemplo: pr:back-merge -->
```markdown
## Trazabilidad

Back-merge: #2
```

## Entornos

El archivo `.chuli/environments.json` declara las etapas del pipeline en orden de promoción (al menos dos etapas) y vive versionado en el repositorio:

<!-- ejemplo: .chuli/environments.json -->
```json
{
  "version": 1,
  "stages": [
    { "name": "dev", "branch": "develop" },
    { "name": "preprod", "branch": "release" },
    { "name": "prod", "deployment": "production", "branch": "main" }
  ]
}
```

- Cada etapa tiene `name` (minúsculas, números y `-`, único) y **una señal**: `branch` (punta de la rama en el remoto), `tag` (patrón como `v*`, tomado por el tag más reciente según fecha de commit) o `deployment` (último deployment `success` de ese GitHub Environment; puede sumar `branch` para leer las reglas de la rama desde la que despliega).
- La etapa de cada PR es la más avanzada en la que está su commit de merge (por ancestros o por `Promoción:` / `Back-merge:`). En **Trazabilidad**, una tarea o historia muestra la etapa a la que llegaron todos sus PRs mergeados.
- Si el proyecto todavía no tiene `.chuli/environments.json`, la pestaña **Entornos** muestra los **niveles guiados** (0 a 3) y propuestas para copiar; la app nunca escribe en el proyecto ni ejecuta comandos.
- Si el archivo y GitHub no coinciden (rama o Environment inexistente, patrón sin tags, rama sin reglas), manda el archivo y la app muestra la diferencia sin corregir nada sola.

## Documentos de referencia: `type: doc`

Una guía, un manual o un acta no forman parte de la cadena. Con `type: doc` quedan fuera del grafo y dejan de figurar como «sin clasificar». Se recomienda completar igual `id` (`DOC-###`), `title` y `status`, que son los campos que la app propone.

<!-- ejemplo: docs/guias/uso.md -->
```markdown
---
id: DOC-001
type: doc
title: Guía de uso
status: done
---

# Guía de uso
```

## Proyectos que ya tienen documentación

Los markdown sin `type` en el frontmatter aparecen como **sin clasificar**. Para cada uno, la app propone un bloque:

- `type` según la carpeta más cercana: `epics/` propone `epic`, `stories/` propone `story`, cualquier otra propone `doc`;
- `id` con el siguiente número libre de ese tipo;
- `title` tomado del primer título `#`, o del nombre del archivo;
- `status: draft`.

«Copiar» lleva el bloque al portapapeles. Lo pega la persona o un agente, porque la app no escribe en el proyecto. No se proponen los tableros de `odd/tasks/` ni `README.md`, `CHANGELOG.md`, `AGENTS.md`, `CLAUDE.md`, `CONTRIBUTING.md` y `LICENSE*`.

## Problemas que marca la app

Un documento con problemas igual aparece en el grafo con los datos válidos que tenga. Los motivos posibles son:

| Dónde | Problema |
| --- | --- |
| Épica o historia | falta un campo obligatorio, `id` con formato inválido, `id` duplicado, `status` desconocido |
| Historia | épica inexistente, requisito con formato inválido, requisito inexistente |
| Tarea | requisito no definido en su tablero |
| PR | ID con formato inválido, ID inexistente, `Hotfix` sin motivo o con etapa inexistente, `Promoción` o `Back-merge` a un PR no leído |
| Archivo de entornos | JSON ilegible, `version` desconocida, campo desconocido, nombre repetido o inválido, falta de señal, dos señales o menos de dos etapas válidas |

Además, el panel de huecos cuenta:

- historias sin requisitos;
- requisitos sin tareas;
- tareas DONE sin PR;
- tareas DONE sin evidencia o con evidencia desactualizada;
- hotfixes sin back-merge hacia etapas anteriores;
- etapas sin comprobar (por ejemplo si el commit remoto no está en el clon local y hace falta `git fetch`) y diferencias entre `.chuli/environments.json` y GitHub.
