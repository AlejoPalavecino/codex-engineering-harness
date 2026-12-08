# Chuli App v3 — Visión y criterios de la primera entrega

**Estado:** visión aprobada. Las decisiones de las secciones 2 y 6 fueron aprobadas por el usuario el 2026-12-03. No hay ejecución autorizada: este documento es la base para la especificación de v3.0.
**Fuente:** conversación de diseño del 2026-12-03 y [Trayectoria de Chuli](../ROADMAP.md) (v2.1.5).

## 1. Problema y propósito

Hoy Chuli instala un perfil de ingeniería en Codex, Claude Code o AGY CLI. Ese perfil ya produce artefactos valiosos (tableros TTP en `odd/tasks/`, especificaciones, ADRs, requisitos `REQ-###`, criterios con evidencia), pero quedan dispersos en archivos markdown y en la terminal. Leerlos es tedioso y no hay una vista que conecte requisito, tarea, PR, prueba y entorno.

**Chuli App** es una aplicación local de escritorio que concentra esa información para varios proyectos a la vez. Muestra qué se está construyendo, en qué estado está, cómo se relaciona y si cumple la calidad acordada. Además guía buenas prácticas de ingeniería a quien todavía no las aplica.

**No es** un IDE, un reemplazo de Codex o Claude Code, un gestor de tickets en la nube ni una herramienta de deploy.

## 2. Decisiones tomadas

| # | Decisión | Consecuencia |
| --- | --- | --- |
| D1 | Público: el autor, desarrolladores individuales y equipos. | Lo que la app muestra debe poder reconstruirse desde el repositorio y GitHub, sin depender de la instalación local de otra persona. |
| D2 | Entornos configurables por proyecto (por ejemplo `dev → preprod → prod`, o más etapas) con promoción por puertas de calidad. | La app modela un pipeline de promoción y muestra dónde está cada cambio y qué le falta para avanzar. |
| D3 | Guía para quien no usa entornos, por niveles. | La app detecta la situación del proyecto y **propone** (nunca aplica sola) el siguiente nivel con su explicación. |
| D4 | Carril de hotfix que saltea etapas. | Exige motivo, queda marcado en la trazabilidad y genera una tarea obligatoria de back-merge hacia las etapas anteriores. |
| D5 | Visibilidad de PRs e issues abiertos. | Se leen de GitHub y se cruzan con épicas, historias y tareas. |
| D6 | Documentación **solo lectura** en las primeras entregas, con renderizado de Mermaid en vivo. La edición llega más adelante. | El visor es la prioridad de v3.0; la edición la hacen los agentes o el editor de la persona. |
| D7 | **Opción A:** la app modela, guía y observa entornos y deploys; no despliega. | Genera configuración de CI/CD como propuesta, lee el estado real (ramas, tags, checks, deployments) y nunca maneja credenciales de producción. Las puertas efectivas viven en el CI y en la protección de ramas. |

## 3. Principios

1. **Local-first.** Todo funciona sin servidor propio. La única red es la del proveedor Git (GitHub) y la que usen los agentes.
2. **La app no inventa estado.** Lo que muestra sale del repositorio, de Git o de GitHub. Si un dato no se puede comprobar, se muestra como desconocido, no como correcto.
3. **Proponer antes de aplicar.** Toda escritura en el repositorio o en GitHub (ramas, workflows, protecciones) se presenta como diff o resumen y requiere aprobación explícita.
4. **Los agentes siguen siendo los motores.** La app los lanza y observa; no reimplementa sus capacidades.
5. **Degradación elegante.** Si falla la integración con un cliente o con GitHub, el resto de la app sigue funcionando y el fallo se informa con su causa.

## 4. Mapa de la experiencia

```mermaid
flowchart LR
  subgraph App[Chuli App]
    P[Barra de proyectos] --> V[Vista de proyecto]
    V --> T[Trazabilidad]
    V --> D[Documentación]
    V --> A[Arquitectura]
    V --> E[Entornos y promoción]
    V --> G[PRs e issues]
    P --> S[Sesiones de agente]
    P --> M[Manager del perfil]
    S --> B[Bandeja de decisiones]
  end
  R[(Repositorio: docs, odd/tasks, código)] --> V
  GH[(GitHub: PRs, issues, checks, deployments)] --> G
  GH --> E
  CLI[Codex / Claude Code / AGY] <--> S
```

## 5. Alcance por entrega (propuesto)

| Entrega | Resultado observable | Depende de |
| --- | --- | --- |
| **v3.0 · Visor** | Abrir varios proyectos, leer su documentación y tableros TTP renderizados, ver PRs e issues abiertos y administrar el perfil de Chuli desde la app. | Decisiones 6.1, 6.2 y 6.4 (aprobadas) |
| **v3.1 · Trazabilidad y entornos** | Dos cortes (decisión del 2026-12-07). **Corte 1 · Trazabilidad:** grafo épica → historia → requisito → tarea → PR → prueba ([especificación](chuli-app-v3.1.md)). **Corte 2 · Entornos:** pipeline de promoción, niveles guiados, carril de hotfix y el eslabón → entorno del grafo; relevado el 2026-12-08 ([especificación](chuli-app-v3.1-entornos.md), aprobada el mismo día). | Convención de documentos (cerrada en 6.4) |
| **v3.2 · Sesiones de agente** | Lanzar Codex, Claude Code o AGY en terminal embebida, un worktree por sesión. | v3.0 |
| **v3.3 · Plan en vivo** | Ver el plan del agente, archivos tocados y decisiones pendientes en una bandeja común. | Adaptadores de eventos por cliente |
| **Posterior** | Edición de documentos en la app; otros proveedores Git. | Demanda comprobada |

### Fuera de alcance de v3.x

- Ejecutar deploys o guardar secretos de producción (D7).
- Base de datos propia de requisitos como fuente de verdad (ver 6.1).
- Sincronización en la nube entre instalaciones.
- Edición de documentos (D6).

## 6. Decisiones de diseño aprobadas

Las cuatro opciones recomendadas fueron aprobadas el 2026-12-03. Las alternativas descartadas quedan como registro del motivo.

### 6.1 Fuente de verdad: el repositorio

**Aprobado:** épicas, historias, requisitos, ADRs y diagramas viven como markdown dentro del repositorio; la app solo los indexa en una caché local descartable.

| Alternativa | Beneficio | Costo |
| --- | --- | --- |
| Repo como fuente de verdad (recomendada) | El equipo trabaja con o sin la app; los agentes leen y escriben los mismos archivos; el historial queda en Git. | Hay que definir y validar una convención de archivos. |
| Base local de la app | Edición y consultas ricas desde el primer día. | Rompe D1: otra persona no ve lo mismo; los agentes no la leen. |

### 6.2 Stack de escritorio

**Aprobado:** Wails (backend Go + frontend web).

| Alternativa | Beneficio | Costo |
| --- | --- | --- |
| Wails (recomendada) | Reutiliza `internal/manager` sin reescribir; el frontend web resuelve markdown y Mermaid. | Ecosistema más chico que Electron. |
| Tauri | Binarios livianos, ecosistema activo. | Backend en Rust: obliga a duplicar o envolver la lógica Go existente. |
| Electron | Ecosistema enorme, terminal embebida madura. | Peso y consumo altos; backend Node separado del Manager Go. |

### 6.3 Orden de entregas

**Aprobado:** el orden de la sección 5. Lo más frágil (lectura de eventos de CLIs de terceros) queda al final, y cada entrega sirve por sí sola.

### 6.4 Convención de documentos

**Aprobada como base:** cada artefacto es un markdown con frontmatter y un identificador estable. Reutiliza los `REQ-###` que ya usa TTP.

```yaml
---
id: US-012            # EP-###, US-###, REQ-###, ADR-###, DG-###
type: story           # epic | story | requirement | adr | diagram
title: Promover un cambio de dev a preprod
epic: EP-03
requirements: [REQ-021, REQ-022]
status: in_progress   # draft | ready | in_progress | done | cancelled
---
```

Ubicación sugerida: `docs/product/{epics,stories,requirements}/`, `docs/adr/`, `docs/diagrams/`. Los tableros TTP siguen en `odd/tasks/` y enlazan requisitos por ID. Quedan por cerrar en la especificación de v3.0/v3.1 los detalles de la convención: tipos mínimos, campos obligatorios, cómo se vincula un PR (rama, título o cuerpo con IDs) y cómo se importa un proyecto que ya tiene documentación con otra forma. v3.0 solo necesita leer y renderizar; el grafo de trazabilidad que depende de esos detalles llega en v3.1.

#### Detalles cerrados para v3.1 (2026-12-07)

Relevamiento con la persona responsable; las cuatro decisiones eligen la opción recomendada.

| Decisión | Elegida | Alternativas descartadas |
| --- | --- | --- |
| Tipos mínimos | **Épica, historia y requisito.** Las tareas siguen siendo los tableros TTP. ADR y diagrama quedan como tipos opcionales posteriores. | Los cinco tipos desde el inicio; solo requisitos y tareas. |
| Identificador de requisito | **Calificado por tablero:** `<tablero>#REQ-###` (por ejemplo `chuli-app-visual#REQ-006`), donde `<tablero>` es el nombre de `odd/tasks/<tablero>.md`. Los requisitos se siguen definiendo en el tablero (`Trace mode: requirements-v1`); no se renumera nada. | `REQ-###` global (obliga a renumerar y a coordinar entre ramas: hoy `REQ-001` existe en 6 tableros); un archivo por requisito. |
| Vínculo PR ↔ trabajo | **IDs en el cuerpo del PR:** una sección de trazabilidad en la plantilla del PR con tareas (`<tablero>#TASK-###`) y requisitos calificados; la app la lee de GitHub con `gh`. El vínculo con el issue sigue siendo `Refs`/`Closes #N`. | Campo `PR` en cada tarea (exige un commit después de abrir el PR); nombre de rama (frágil). |
| Proyectos existentes | **Sin clasificar + propuesta:** los markdown sin frontmatter se muestran como «sin clasificar» y la app propone el frontmatter de cada uno; lo aplica la persona o un agente. La app no escribe en el proyecto. | Archivo de mapeo `.chuli/docs.yml`; exigir la migración antes de usar la trazabilidad. |

Consecuencias para el ejemplo de arriba: en épicas e historias, `requirements` usa IDs calificados (`requirements: [reservas#REQ-021]`), y `docs/product/requirements/` deja de ser necesario porque los requisitos viven en los tableros. Los campos obligatorios y la validación se fijan en la especificación de v3.1.

## 7. Criterios de aceptación de v3.0 (borrador)

Cada criterio indica cómo distinguir éxito de fallo. Se ajustarán al cerrar la sección 6.

| ID | Criterio | Éxito | Fallo |
| --- | --- | --- | --- |
| APP-01 | Agregar y quitar proyectos locales. | Al agregar una carpeta con repositorio Git aparece en la barra, y persiste tras reiniciar la app. Quitarla no borra archivos del disco. | La carpeta no aparece, se pierde al reiniciar, o quitarla modifica el disco. |
| APP-02 | Trabajar con varios proyectos abiertos. | Con al menos tres proyectos agregados, cambiar entre ellos muestra los datos de cada uno sin mezclar documentos, tableros ni PRs. | Algún dato de un proyecto aparece en otro. |
| APP-03 | Leer documentación renderizada. | Un markdown con encabezados, tablas, código y un bloque Mermaid válido se muestra formateado y con el diagrama dibujado. | Se ve texto plano o el diagrama no se dibuja. |
| APP-04 | Informar un diagrama inválido. | Un bloque Mermaid con error de sintaxis muestra un mensaje con la línea del error, y el resto del documento se sigue viendo. | La vista queda en blanco o falla sin explicación. |
| APP-05 | Reflejar cambios en disco. | Si un documento cambia en disco mientras está abierto, la vista se actualiza en menos de 2 segundos sin reiniciar. | Hay que reiniciar o reabrir para ver el cambio. |
| APP-06 | Ver tableros TTP. | Cada `odd/tasks/*.md` se muestra con sus tareas, estado, dependencias y evidencia; un tablero que no pasa `taskboard.py check` se marca como inválido con el motivo. | El tablero no aparece, o uno inválido se muestra como válido. |
| APP-07 | Ver PRs e issues abiertos. | Con `gh` autenticado, la app lista los PRs e issues abiertos del remoto del proyecto, y coinciden con `gh pr list` y `gh issue list`. | Faltan elementos o aparecen de otro repositorio. |
| APP-08 | Funcionar sin GitHub. | Sin `gh` o sin red, la sección de GitHub explica la causa y el resto de la app funciona. | La app falla o bloquea otras vistas. |
| APP-09 | Administrar el perfil desde la app. | Instalar, actualizar, diagnosticar y revertir el perfil producen el mismo resultado que `chuli` por CLI sobre un perfil temporal. | Algún resultado difiere del CLI. |
| APP-10 | No escribir sin aprobación. | En v3.0 ninguna acción modifica el repositorio del proyecto; las del Manager piden confirmación antes de tocar el perfil. | Algún archivo del proyecto cambia sin confirmación. |

## 8. Riesgos

| Riesgo | Mitigación |
| --- | --- |
| El alcance crece hasta volverse un IDE + gestor de tickets. | Entregas que sirven por sí solas; la sección "Fuera de alcance" se revisa en cada entrega. |
| Los formatos de eventos de los CLIs cambian entre versiones. | Un adaptador por cliente con pruebas de contrato; si falla, sigue la terminal sin vista de plan (v3.3). |
| La convención de documentos no encaja con proyectos existentes. | Modo de importación que no exige migrar todo; documentos sin frontmatter se muestran igual, fuera del grafo. |
| Competencia con apps de agentes en paralelo. | Diferencial: método, trazabilidad y entornos guiados, no la cantidad de agentes. |

## 9. Reversión

Esta entrega es solo documentación. Para revertirla alcanza con eliminar este archivo. La app se distribuirá aparte del perfil: desinstalarla no debe afectar el perfil de Chuli ni los repositorios de los proyectos.

## 10. Próximos pasos

1. ~~Aprobar o ajustar las decisiones 6.1 a 6.4.~~ Aprobadas el 2026-12-03.
2. Afinar los criterios APP-01 a APP-10 según esas decisiones.
3. Abrir la especificación de v3.0 y su tablero TTP. Borradores creados: [especificación v3.0](chuli-app-v3.0.md) y [tablero](../../odd/tasks/chuli-app-v3.0.md), pendientes de aprobación.
