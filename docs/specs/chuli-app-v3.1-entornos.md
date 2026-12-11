# Chuli App v3.1 · Corte 2 · Entornos — Especificación

**Estado:** aprobada el 2026-12-08, con los requisitos de la sección 2 y las decisiones técnicas E1–E6 de la sección 4; implementación autorizada. Las decisiones de producto salen del relevamiento del mismo día. El umbral de rendimiento se confirma con la medición de TASK-002.
**Tablero:** [odd/tasks/chuli-app-v3.1-entornos.md](../../odd/tasks/chuli-app-v3.1-entornos.md)
**Antecedentes:** [visión v3](chuli-app-v3.md), decisiones D2, D3, D4 y D7, y [Corte 1 · Trazabilidad](chuli-app-v3.1.md).

## 1. Resultado de la entrega

En una pestaña **Entornos**, quien ya usa entornos ve en qué etapa está cada cambio, por ejemplo dev → preprod → prod, y qué le falta para pasar a la siguiente. Un arreglo urgente puede saltear etapas: queda marcado y la app avisa mientras no vuelva a las anteriores. Quien no usa entornos ve en qué nivel está su proyecto y qué le propone la app para subir uno.

La app sigue sin desplegar, sin manejar credenciales y sin escribir en el proyecto (D7). Las propuestas se muestran con un botón «Copiar»; las aplica la persona o un agente.

**Fuera de este corte:**
- ejecutar deploys o promociones;
- crear ramas, workflows o reglas en GitHub;
- otros proveedores Git;
- entornos efímeros por PR (preview environments).

## 2. Requisitos y criterios de aceptación

Los identificadores `REQ-###` de esta sección son los de este tablero. Fuera de él se citan calificados: `chuli-app-v3.1-entornos#REQ-001`.

### REQ-001 · Archivo de entornos

- El proyecto declara sus entornos en `.chuli/environments.json`, versionado en el repositorio. Ejemplo:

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

- `stages` está en orden de promoción y lleva al menos dos etapas. Cada etapa tiene:
  - `name`: único, con letras minúsculas, números y `-`.
  - **Una señal:** `branch` (una rama del remoto), `tag` (un patrón de tag como `v*`) o `deployment` (un GitHub Environment).
  - Con `deployment` puede declarar también `branch`, que es la rama desde la que se despliega. La usan las puertas (REQ-003).
- Cada error aparece como problema con el motivo exacto, y la pestaña sigue funcionando con las etapas válidas:
  - JSON ilegible
  - `version` desconocida
  - falta la señal de una etapa
  - una etapa con dos señales
  - nombre repetido o con formato inválido
  - campo desconocido
- Sin el archivo, la pestaña muestra los niveles guiados (REQ-006) en lugar del pipeline.

### REQ-002 · En qué etapa está cada PR

- La unidad que se sigue es el **PR mergeado**: el commit que GitHub informa como su merge (`mergeCommit`), sea un merge, un squash o un rebase. Se toman los mismos PRs que lee el Corte 1, hasta 200.
- Para cada etapa, la app resuelve el commit que la representa:
  - **`branch`:** la punta de esa rama en el remoto.
  - **`tag`:** el tag más reciente que cumple el patrón, según su fecha de commit.
  - **`deployment`:** el commit del último deployment con estado `success` en ese Environment.
- Un PR **está** en una etapa cuando su commit es ancestro del commit de la etapa, o es ese mismo commit.
- Un PR también cuenta como presente en una etapa si un PR mergeado hacia la rama de esa etapa lo nombra en su sección `## Trazabilidad` con `Back-merge: #N` o `Promoción: #N`. Este caso cubre promociones y back-merges hechos con squash o cherry-pick, donde el commit original no queda como ancestro.
- La **etapa actual** de un PR es la más avanzada en la que está. Una historia o una tarea está en una etapa cuando todos sus PRs vinculados lo están.
- Si el commit de una etapa no existe en el clon local, la app no lo busca: no hace `fetch`, porque escribe en `.git`. La etapa queda «sin comprobar» con la causa y la solución (`git fetch`). Nunca se informa que un PR está o no está en una etapa sin haberlo comprobado.

### REQ-003 · Qué falta para avanzar

- Para cada PR, la pestaña lista las puertas hacia la etapa siguiente. Cada puerta dice si viene de GitHub o del tablero:
  - **CI del PR:** el resultado de sus checks en el último commit antes del merge.
  - **Evidencia:** cada tarea vinculada tiene evidencia vigente, según el estado del Corte 1 (REQ-004 de ese corte).
  - **Reglas del destino:** lo que GitHub exige en la rama o el Environment de la etapa siguiente: checks requeridos, revisiones requeridas, revisores del Environment y tiempo de espera. Se leen de las reglas de rama (rulesets) y de la configuración del Environment.
- Cada puerta toma uno de estos estados: **cumplida**, **pendiente**, **fallida** o **sin comprobar**. Si falta permiso o un dato, queda «sin comprobar» con su causa; nunca «cumplida».
- La app informa; no bloquea ni dispara nada.
- **Estados acordados el 2026-12-08** (relevamiento de TASK-004):
  - **Reglas del destino:** GitHub las exige sobre la promoción, no sobre el PR. Por eso quedan «pendiente», con la lista de lo que va a exigir. Son «cumplida» solo si se comprobó que no exige nada. Lo que no se pudo leer queda «sin comprobar», y lo mismo pasa con una etapa siguiente por tag o una rama o Environment que no existe (la diferencia la marca REQ-005).
  - **CI del PR:** si algún check falló o fue cancelado, la puerta queda «fallida»; si alguno no terminó, «pendiente»; si todos terminaron bien, neutrales u omitidos, «cumplida». Un PR sin checks queda «sin comprobar».
  - **Evidencia:** un PR sin tareas vinculadas queda «sin comprobar». Entre las tareas gana el peor estado: vencida da «fallida», luego «sin comprobar», luego sin evidencia da «pendiente». Solo con todas vigentes es «cumplida».
  - Un PR en la última etapa no tiene puertas.

### REQ-004 · Hotfix y back-merge

- Un PR es un hotfix si su sección `## Trazabilidad` tiene la línea `Hotfix: <etapa> — <motivo>`, donde `<etapa>` es una etapa del archivo. El motivo es obligatorio.
- Un hotfix aparece marcado en la pestaña Entornos y en la Trazabilidad, con su motivo.
- Mientras el hotfix no esté en todas las etapas anteriores a la que declara, la app muestra un hueco «hotfix sin back-merge» por cada etapa que le falta. Esa presencia se comprueba con la misma regla de REQ-002, ancestros o `Back-merge: #N`.
- El hueco ofrece copiar una tarea de back-merge para el tablero:
  - el título nombra el PR y la etapa;
  - `Acceptance` exige que el cambio esté en esa etapa;
  - `Verification` es la comprobación de la app.
- Son problemas del PR:
  - un hotfix sin motivo;
  - un hotfix con una etapa que no existe;
  - un `Back-merge: #N` o `Promoción: #N` que nombra un PR inexistente.

### REQ-005 · Diferencias entre el archivo y GitHub

Manda el archivo; la app no corrige nada. Cada diferencia se muestra como problema con su causa y lo que habría que revisar:
- una rama o un Environment declarado que no existe en el remoto;
- un patrón de tag que no coincide con ningún tag;
- una rama de etapa sin reglas de protección ni rulesets, que se informa como aviso.

### REQ-006 · Niveles guiados

- La app ubica el proyecto en uno de cuatro niveles. Cada uno se detecta leyendo el repositorio y GitHub:

  | Nivel | Se cumple cuando |
  | --- | --- |
  | 0 · Sin CI | No hay workflows en `.github/workflows/` que corran en `pull_request`. |
  | 1 · CI en PRs | Hay al menos un workflow que corre en `pull_request`. |
  | 2 · Rama principal protegida | La rama por defecto exige checks antes de mergear, por ruleset o por protección. |
  | 3 · Entornos | El archivo de entornos es válido y tiene dos o más etapas. |

- Cada nivel muestra qué se gana al subir al siguiente y una propuesta para copiar:
  - **0 → 1:** un workflow mínimo. Si el repositorio tiene `go.mod`, `package.json` o `pyproject.toml`, lleva el comando de pruebas correspondiente; si no, un paso con un comentario donde va el comando.
  - **1 → 2:** el comando `gh` que crea el ruleset de la rama por defecto con los checks de ese workflow. La app no lo ejecuta.
  - **2 → 3:** un `.chuli/environments.json` armado con las ramas y los Environments que ya existen.
- Si un dato no se puede comprobar, por ejemplo las reglas sin acceso, el nivel se muestra como «al menos N» con la causa.
- **Decisiones acordadas el 2026-12-08:**
  - Los niveles son una escalera: el nivel es el más alto con todos los anteriores cumplidos. Un archivo de entornos válido sin CI en PRs deja el proyecto en 0.
  - Los checks del ruleset son los que pasaron en el PR mergeado más reciente que tiene checks, porque son los nombres que GitHub compara. Sin ese PR se usan los jobs del workflow, con un aviso para que se comprueben los nombres.
  - La propuesta 1 → 2 son dos bloques: un `ruleset.json` que apunta a `~DEFAULT_BRANCH` y `gh api --method POST repos/<owner>/<repo>/rulesets --input ruleset.json`. Funciona igual en PowerShell y en bash, y ningún nombre viaja por la línea de comandos.
  - La propuesta 2 → 3 arma las etapas con las ramas de nombre conocido, en este orden: `develop`/`dev`/`development` → `qa`/`test`/`testing` → `staging`/`release`/`preprod` → la rama por defecto. Si existe el Environment `production`, la última etapa se sigue por deployment. Con menos de dos etapas detectadas se propone un ejemplo y se dice qué ramas faltan.

### REQ-007 · Pestaña Entornos y eslabón en Trazabilidad

- **Pestaña Entornos:**
  - Muestra una columna por etapa, en orden, con los PRs cuya etapa actual es esa. Cada PR muestra número, título, sus tareas y las puertas hacia la siguiente.
  - Un panel de huecos lista los hotfixes sin back-merge, las etapas sin comprobar y los problemas de REQ-001, REQ-004 y REQ-005. Cada caso lleva al elemento con un clic.
  - Un filtro por texto busca en número, título e ID, con la misma regla del Corte 1.
- **Trazabilidad:** cada PR y cada tarea muestran su etapa actual. Una historia muestra la etapa a la que llegaron todos sus PRs.
- **Comportamiento:**
  - La pestaña se actualiza sola cuando cambia el archivo de entornos.
  - Los datos remotos se refrescan con «Actualizar», como la pestaña GitHub.
  - Sin `gh`, sin sesión o sin remoto, las etapas quedan «sin comprobar» con la misma causa y solución que la pestaña GitHub (v3.0 REQ-008).
- **Accesibilidad:** las columnas y las tarjetas se recorren con teclado, y los estados no dependen solo del color.
- **Decisiones acordadas el 2026-12-09:**
  - Las etapas se muestran como columnas en orden de promoción, con scroll horizontal si no entran. La cabecera de cada columna dice el commit de la etapa, o «sin comprobar» con su causa.
  - Una primera columna «Sin etapa» junta los PRs mergeados que no llegaron a ninguna etapa, con sus puertas hacia la primera. Nada desaparece en silencio.
  - Una tarjeta cerrada muestra número, título, tareas y el estado de las tres puertas, con ícono y palabra. Al activarla con clic o Enter se expande en el lugar: muestra el detalle de cada puerta, la presencia en cada etapa y «Abrir en GitHub».
  - Teclado: ←/→ cambian de columna, ↑/↓ cambian de tarjeta y Enter expande o pliega.
  - Cada hueco con un elemento en la pestaña lleva a él: el PR, o la cabecera de la etapa. Los problemas del archivo de entornos se listan sin enlace, porque el archivo no se muestra en la pestaña; su ruta y su posición, como `stages[3]`, dicen dónde corregirlos.
  - Va en tres PRs encadenados: el servicio, la pestaña del pipeline, y los niveles con la etapa en Trazabilidad. TASK-007 cierra con el último.
- **Decisiones del 2026-12-10 (parte C):**
  - Los niveles se consultan solo cuando no hay pipeline. Con el archivo presente pero incompleto, la pestaña lista sus problemas y debajo muestra los niveles, porque la propuesta 2 → 3 es justamente el arreglo.
  - Cada propuesta muestra su ganancia, cada archivo con su propio «Copiar», el comando con «Copiar comando» y las notas. Ningún control ejecuta ni escribe.
  - En Trazabilidad la etapa se calcula como `StageOfAll`: la etapa más avanzada en la que están todos los PRs mergeados de la fila. Una tarea toma los PRs que la nombran; una historia, los de las tareas de sus requisitos.
  - Se distinguen tres casos: «sin etapa» (los PRs no llegaron juntos a ninguna, o alguno no está mergeado), «etapa sin comprobar» con la causa (faltan datos de GitHub o del clon) y nada (ningún PR de la fila está en el pipeline, o el proyecto no tiene pipeline).
  - Trazabilidad lee el pipeline aparte de los PRs, sin bloquear el árbol, con «Actualizar PRs» y cuando cambia el archivo de entornos. Si la lectura falla, el árbol queda igual y sin etapas.

### REQ-008 · Sin escrituras en el proyecto

- Ninguna operación de este corte escribe dentro del proyecto ni en `.git`:
  - Git se consulta con `ls-remote`, `rev-list` y `cat-file`, siempre con `core.fsmonitor=false`, como en v3.0.
  - Nunca se ejecutan `fetch`, `pull` ni comandos que cambien referencias.
- El inventario de servicios de `app/services_test.go` incluye los métodos nuevos.
- Recorrer las pestañas Entornos y Trazabilidad sobre un fixture con etapas, hotfix y propuestas deja iguales la huella SHA-256 del proyecto, con `.git` incluido, y `git status --porcelain`.

### REQ-009 · Convención documentada

- `docs/TRACEABILITY.md` suma tres cosas, con ejemplos que la app valida sin problemas, como en el Corte 1:
  - el archivo de entornos;
  - las líneas `Hotfix:`, `Back-merge:` y `Promoción:`;
  - la etapa como eslabón de la cadena.
- [GIT-GITHUB](../protocols/GIT-GITHUB.md) pide esas líneas en los PRs de hotfix, back-merge y promoción, y sus pruebas lo comprueban.

## 3. Calidad transversal

- **Accesibilidad:** igual que en el Corte 1: navegación por teclado, foco visible, conteos anunciados y contraste AA con los roles de color de «Fósforo refinado».
- **Rendimiento:** con 200 PRs y 3 etapas, la posición de los PRs se calcula en menos de 2 s, sin contar las llamadas a `gh` ni `ls-remote`. El cálculo usa un `rev-list` por etapa, no uno por PR. **El umbral se confirma con la medición de TASK-002:** si no se alcanza, se informa y se decide antes de cerrarla.
- **Datos no confiables:** el archivo de entornos, los cuerpos de PR y las respuestas de GitHub se leen como texto. Nunca se interpretan como HTML ni se ejecutan. Las propuestas se generan con plantillas fijas: un nombre de rama o de Environment se escapa y nunca se interpola sin validar.
- **Sin secretos:** la app no lee ni muestra variables, secretos ni protecciones de los Environments más allá de revisores y tiempo de espera.

## 4. Diseño técnico

| Ruta | Cambio |
| --- | --- |
| `internal/app/environments.go` | Lee y valida `.chuli/environments.json`. |
| `internal/app/pipeline.go` | Resuelve el commit de cada etapa, calcula la posición de cada PR, puertas, hotfix y back-merge. Es Go puro y se prueba con repos Git temporales. |
| `internal/app/github.go` | Suma consultas de solo lectura: deployments y estados por Environment, rulesets de una rama, configuración de un Environment, checks del PR y `mergeCommit` en la lista de PRs. |
| `internal/app/git.go` | Suma `ls-remote` y `rev-list` con las mismas protecciones de v3.0. |
| `internal/app/levels.go` | Detecta el nivel y arma las propuestas. |
| `internal/app/trace.go` | `parseTraceSection` suma las líneas `Hotfix:`, `Back-merge:` y `Promoción:`; el grafo suma la etapa. |
| `app/services.go` | `EnvironmentsService.Pipeline(projectID)` y `EnvironmentsService.Levels(projectID)`, ambos de solo lectura. |
| `app/frontend/src/Environments.tsx` | La pestaña: columnas, tarjetas, puertas, huecos, filtro y niveles. |

### Decisiones técnicas a aprobar con esta especificación

| # | Decisión recomendada | Alternativa | Motivo |
| --- | --- | --- | --- |
| E1 | Archivo `.chuli/environments.json`, leído con `encoding/json` y campos desconocidos rechazados. | YAML con `gopkg.in/yaml.v3`. | No suma dependencias ni las trampas de YAML (anclas, tipos implícitos) sobre contenido no confiable, como T1 del Corte 1. El archivo es corto y lo escriben agentes o la propuesta de la app. |
| E2 | Si el archivo y GitHub no coinciden, manda el archivo y la diferencia es un problema visible. | Que mande GitHub, o fusionar ambas fuentes. | Mantiene D1: lo que dice el repo se puede revisar en un PR. La app no corrige nada sola. |
| E3 | Leer las puntas remotas con `git ls-remote` y calcular ancestros con el clon local; si falta un commit, la etapa queda «sin comprobar» con la solución `git fetch`. | Calcular ancestros con la API de GitHub (`compare`); o hacer `fetch`. | `ls-remote` no escribe (menos de 1 s medido en este repo); `fetch` rompe REQ-008; `compare` cuesta una llamada por PR y etapa. |
| E4 | Un `rev-list` por etapa, con el conjunto de commits en memoria. | `merge-base --is-ancestor` por PR. | 200 PRs × 3 etapas serían 600 procesos; un `rev-list` tarda unos 70 ms en este repo. |
| E5 | Promociones y back-merges por squash o cherry-pick se reconocen con `Back-merge: #N` y `Promoción: #N` en la sección `## Trazabilidad`. | Comparar diffs o `patch-id`. | Es explícito y verificable; `patch-id` falla cuando hubo conflictos y es caro sobre 200 PRs. |
| E6 | Reglas de la rama destino por rulesets (`repos/{o}/{r}/rules/branches/{b}`), y la protección clásica si hay permiso; si no, «sin comprobar». | Exigir permiso de administrador. | Las rulesets se leen con permiso de lectura, comprobado en este repo. La protección clásica exige administrador. |

## 5. Estrategia de verificación

| Nivel | Herramienta | Cubre |
| --- | --- | --- |
| Backend | `go test ./internal/app/...` con repos Git temporales: ramas por etapa, tags, squash, cherry-pick con `Back-merge: #N`, hotfix y commits ausentes | REQ-001, 002, 004, 005, 006 |
| GitHub | `gh` simulado en `PATH` con deployments, rulesets, Environments, checks y errores de permiso; más una comprobación real contra el repo de prueba | REQ-002, 003, 005 |
| Frontend | Vitest + Testing Library: columnas con teclado, puertas, huecos, filtro, niveles y copiar propuestas | REQ-006, 007 |
| Solo lectura | Inventario de servicios y huella con `.git` antes y después | REQ-008 |
| Aplicación | Recorrido real con checklist por requisito sobre el **repo de prueba** con dev → preprod → prod, un hotfix con back-merge pendiente y deployments simulados por CI | Flujo completo |
| Convención | Ejemplos de `TRACEABILITY.md` validados por la prueba y `tests/validate_repository.py` sobre GIT-GITHUB | REQ-009 |

**Repo de prueba:** crearlo en GitHub es una acción externa. Requiere autorización específica de la persona responsable antes de TASK-010. Hasta entonces, el recorrido real queda pendiente.

## 6. Cortes de entrega y Git

- Hace falta un issue aprobado antes del primer PR. Se planean PRs encadenados de unas 400 líneas de autoría, en el orden del tablero.
- Esta especificación, el ajuste de la visión y el tablero van en el primer PR, después de aprobarse.

## 7. Reversión

Las partes nuevas viven en archivos nuevos (`environments.go`, `pipeline.go`, `levels.go` y `Environments.tsx`) y en extensiones aditivas de `github.go`, `git.go` y `trace.go`. Revertir los PRs devuelve la app al Corte 1. Los proyectos conservan su `.chuli/environments.json` y sus líneas de PR como texto inofensivo.
