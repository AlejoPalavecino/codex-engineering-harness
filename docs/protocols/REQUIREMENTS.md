# Requisitos: consultar, documentar y recién después desarrollar

Un requisito que solo vive en el chat se pierde al cerrar la sesión. Esta guía explica cómo pasar de un pedido a una definición aprobada y cómo mantener la documentación al día, para que cualquiera sepa qué hace el proyecto y en qué estado está. Aplica igual en Codex, Claude Code y Antigravity.

## Cuándo aplica

Aplica a un requisito, una regla de negocio, un proyecto nuevo o un cambio de comportamiento. Un cambio **trivial** va directo y cumple estas tres condiciones:

1. El pedido define el resultado exacto.
2. No toca reglas de negocio, datos, permisos, contratos, flujos ni documentación de requisitos o diagramas.
3. No quedan dudas.

| Pedido | Camino |
| --- | --- |
| «Cambiá el título a "Mis turnos"» | Directo |
| «Subí el máximo de 3 a 5 préstamos por persona» | Consulta: es una línea, pero cambia una regla de negocio |
| «Corregí la cancelación: la especificación permite hasta 24 h antes y acepta hasta 12» | Directo: el comportamiento correcto ya está documentado |
| «La cancelación anda mal» | Investigá la causa. Si hay que deducir el comportamiento correcto, consultá |
| «Agregá descuentos para clientes frecuentes» | Consulta |

En un cambio trivial, informá al cerrar los detalles técnicos que elegiste. La criticidad se evalúa aparte: un arreglo directo puede necesitar los controles de C.

## El recorrido

1. **Leer.** Instrucciones, requisitos, diagramas, decisiones y código relacionados. Lo que se puede comprobar se investiga, no se pregunta.
2. **Presentar el resumen.** Todavía sin escribir código.
3. **Documentar.** Con las respuestas, actualizar requisitos y diagramas afectados y mostrar el cambio.
4. **Esperar el OK.** Cubre implementación, pruebas y correcciones hasta verificar el resultado.
5. **Cerrar.** Comprobar que requisitos y diagramas describen lo entregado. Si quedaron viejos, la tarea sigue abierta.

Una respuesta parcial habilita solo lo resuelto y el silencio no aprueba. Si durante el desarrollo aparece una ambigüedad nueva, frená lo que depende de ella, preguntá y actualizá el requisito. En una consulta o en modo de solo lectura, mostrá el borrador en el chat sin escribir archivos.

### Ejemplo de resumen

```text
Entendí: quien alquila seguido paga menos.

Confirmado
- El precio se calcula en un solo lugar (src/precios.py).
- REQ-004 dice que el precio nunca baja del costo.

Supongo (corregime si no es así)
- El descuento se aplica antes de impuestos.
- Técnico: lo agrego en precios.py, sin tabla nueva.

Necesito que definas
1. ¿Qué es un cliente frecuente? Cambia qué datos hay que consultar.
   Recomiendo 5 alquileres en 12 meses, porque ese historial ya existe.
2. ¿Se suma a otras promociones? Si se suma, puede chocar con REQ-004.

Documentación afectada: docs/requisitos.md y el diagrama de cobro.
```

Mostrá todas las ambigüedades que encontraste, agrupadas por tema. No inventes preguntas para llenar secciones: si un punto no tiene nada, decilo.

## Dónde se escribe

Usá la documentación que ya tenga el proyecto, con su formato y su ubicación. Si hay dos lugares para lo mismo, preguntá cuál manda.

Si el proyecto no tiene documentación, proponé esta convención, que Chuli App sabe leer. Crear los archivos necesita el OK.

| Qué | Dónde | Identificador |
| --- | --- | --- |
| Épica: objetivo que agrupa historias | `docs/product/epics/EP-001.md` | `EP-###` |
| Historia: qué necesita una persona y para qué | `docs/product/stories/US-001.md` | `US-###` |
| Requisito y tarea | `odd/tasks/<tablero>.md` | `REQ-###`, `TASK-###` |

Una épica y una historia empiezan con estos campos. `status` admite `draft`, `ready`, `in_progress`, `done` y `cancelled`; `epic` solo va en historias.

```markdown
---
id: US-001
type: story
title: Reservar un turno libre
status: draft
epic: EP-001
requirements: [reservas#REQ-001]
---

Como paciente, quiero elegir un turno libre para no tener que llamar.
```

El tablero declara `Trace mode: requirements-v1` y define cada requisito como `- **REQ-001:** …`. El formato completo está en [TTP](TTP.md#consultar-el-impacto-de-un-requisito). En trabajo no trivial que no necesita épicas ni historias, alcanza con el requisito en el tablero.

## Cómo se escribe un requisito

- **ID estable.** No se reutiliza ni se renumera. Si cambia la regla, se edita el texto y se conserva el ID; si se retira, se marca como retirado.
- **Fuente.** Quién lo decidió y cuándo, o el documento de origen.
- **Criterio comprobable.** Actor, condición y efecto. Tiene que existir un resultado que lo cumpla y otro que no.
- **Estado.** Actualizalo cuando cambie de verdad, para que la documentación muestre dónde está el proyecto.

Antes de modificar uno, buscá qué tareas, pruebas y documentos lo usan.

## Diagramas

Un diagrama queda afectado si el cambio agrega, quita o reordena un paso, actor, componente, dato o relación que muestra. Editá la fuente y volvé a exportar sus versiones; no edites solo la imagen. Si falta la fuente o la herramienta, avisá y acordá cómo seguir. No crees un diagrama nuevo si el texto alcanza.
