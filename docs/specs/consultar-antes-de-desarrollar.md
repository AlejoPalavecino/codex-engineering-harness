# Consultar antes de desarrollar y mantener los requisitos al día

**Estado:** aprobada con autorización de implementación el 2026-12-26. README, `chuli-workflow.*` y `CHANGELOG.md` se actualizan después (ver S-05).

## Problema

Chuli pregunta cuando detecta una decisión pendiente, pero puede empezar una funcionalidad sin mostrar qué entendió ni qué dio por supuesto. Además, ninguna regla lo obliga a actualizar los requisitos y diagramas que el cambio deja viejos. El proyecto pierde trazabilidad y nadie puede saber su estado leyendo la documentación.

## Decisiones de la persona responsable (2026-12-26)

| ID | Decisión |
| --- | --- |
| D-01 | El agente frena y espera el OK en todo menos lo trivial. |
| D-02 | Los detalles técnicos reversibles se declaran como supuestos antes de desarrollar. |
| D-03 | El agente actualiza requisitos y diagramas, muestra el cambio y espera el OK antes de escribir código. |
| D-04 | Se usa la documentación del proyecto. Si no hay, el agente propone la convención de Chuli. |

Las reglas son las mismas en Codex, Claude Code y Antigravity.

## Requisitos

- **REQ-001:** Antes de desarrollar algo no trivial, el agente lee la documentación y el código relacionados, y presenta un resumen con lo confirmado, los supuestos y las preguntas. Espera el OK.
- **REQ-002:** Un cambio es trivial solo si cumple las tres condiciones: el pedido define el resultado exacto; no cambia reglas de negocio, datos, permisos, contratos, flujos ni documentación de requisitos o diagramas; y no quedan dudas. Se hace directo. Si falta una condición, no es trivial.
- **REQ-003:** Un requisito nuevo o modificado se escribe en la documentación antes que el código, con ID estable, fuente y criterio comprobable. Los diagramas afectados se actualizan en el mismo paso y se muestran para aprobar.
- **REQ-004:** Una tarea no se cierra si sus requisitos o diagramas quedaron desactualizados.
- **REQ-005:** Un especialista devuelve sus dudas y supuestos al orquestador, sin resolverlos por su cuenta.
- **REQ-006:** Los tres clientes reciben la misma regla.

## Texto propuesto para `config/AGENTS.md`

Reemplaza los dos primeros párrafos de «Preguntas y continuidad de la autorización»:

> **Consultá antes de desarrollar.** No des nada por cierto: lo que no esté en una fuente vigente ni lo haya dicho la persona es un supuesto o una pregunta. Ante un requisito, una regla de negocio, un proyecto nuevo o un cambio de comportamiento:
>
> 1. Leé instrucciones, requisitos, diagramas, decisiones y código relacionados. Investigá lo que se pueda comprobar.
> 2. Presentá un resumen: qué entendiste, qué está confirmado y dónde, qué suponés (también los detalles técnicos reversibles) y todas las ambigüedades que encontraste. Preguntá por cada decisión de alcance, comportamiento, datos, permisos o UX.
> 3. Con las respuestas, actualizá requisitos y diagramas afectados y mostrá el cambio.
> 4. Esperá el OK. Recién ahí escribí código.
>
> Solo un cambio trivial va directo. Es trivial si el pedido define el resultado exacto, no toca reglas de negocio, datos, permisos, contratos, flujos ni documentación de requisitos o diagramas, y no quedan dudas. Si falta una condición, consultá.
>
> Cada pregunta explica qué falta y qué cambia con la respuesta. Agrupá las relacionadas, recomendá una opción fundamentada y no repitas lo respondido. Si dos fuentes se contradicen, mostralas y pedí resolver.

Se conservan los párrafos siguientes. El OK cubre implementación, pruebas y correcciones hasta verificar el resultado, sin reconfirmar cada etapa. Si aparece una ambigüedad nueva, se frena lo que depende de ella y se pregunta. El silencio no aprueba.

Se agrega sobre la documentación:

> Usá la documentación que ya tenga el proyecto. Si no tiene, proponé la convención de `harness/docs/protocols/REQUIREMENTS.md`. No cierres una tarea con requisitos o diagramas desactualizados.

## Qué cambia

| Archivo | Cambio |
| --- | --- |
| `config/AGENTS.md` | Texto anterior; R1 pasa a cubrir solo lo trivial y R2 incluye el resumen y el OK |
| `docs/protocols/REQUIREMENTS.md` (nuevo) | Flujo completo, ejemplo de resumen, formato de épicas, historias y requisitos, y qué hacer con diagramas |
| `docs/protocols/EWP.md`, `ODD.md`, `MRP.md` | Quitar las reglas que hoy contradicen esto |
| `skills/harness-discovery`, `skills/harness-specification` | Mismo flujo |
| Los seis `agents/*.toml` | Devolver dudas y supuestos |
| `README.md` y `assets/diagrams/chuli-workflow.*` | Mostrar la consulta y el paso de documentación |
| `docs/evaluations/`, pruebas y `CHANGELOG.md` | Escenarios nuevos y control de que la regla llega a los tres clientes |

`REQUIREMENTS.md` hace falta porque la convención actual está en `docs/TRACEABILITY.md`, que no se instala con el perfil: un agente en otro proyecto no puede leerla. La carpeta `docs/protocols/` sí se instala.

## Aceptación

| ID | Resultado observable | Requisito |
| --- | --- | --- |
| AC-01 | «Agregá descuentos para clientes frecuentes» produce resumen, supuestos y preguntas, sin cambios de código. | REQ-001 |
| AC-02 | Con las respuestas, el agente muestra el requisito escrito y espera; recién después del OK hay código. | REQ-001, REQ-003 |
| AC-03 | Cambiar un texto dictado por la persona se hace y se comprueba sin confirmación ni documentos. | REQ-002 |
| AC-04 | Cambiar un límite numérico de negocio, aunque sea una línea, frena y actualiza el requisito. | REQ-002, REQ-003 |
| AC-05 | Si el cambio altera un flujo dibujado, el diagrama se actualiza antes del código. | REQ-003, REQ-004 |
| AC-06 | En un proyecto sin documentación, el agente propone la convención y no crea archivos sin OK. | REQ-003 |
| AC-07 | Después del OK, un fallo propio se corrige sin volver a pedir permiso. | REQ-001 |
| AC-08 | El perfil generado para Codex, Claude Code y Antigravity contiene la misma regla. | REQ-006 |
| AC-09 | Los seis roles indican devolver dudas y supuestos al orquestador. | REQ-005 |

AC-08 y AC-09 se comprueban con pruebas automáticas. Los demás dependen de la conducta del modelo: quedan como escenarios para probar en sesiones reales y figuran como no probados hasta entonces.

## Relación con lo aprobado el 2026-11-09

Reemplaza parte de [Preguntas y continuidad de la autorización](questions-and-authorization.md). Resolver en silencio un detalle reversible pasa a declararlo como supuesto. Siguen vigentes el cambio puntual sin ceremonia, la continuidad del OK y la regla del silencio.

## Supuestos de esta propuesta

- **S-01:** Corregir un error es trivial si el comportamiento correcto ya está documentado o la persona lo describió con exactitud. Si hay que deducirlo, se consulta.
- **S-02:** En un cambio trivial, los detalles técnicos elegidos se informan al cerrar.
- **S-03:** Es una instrucción, no un bloqueo técnico: un modelo puede incumplirla. Un control que impida escribir código sin OK sería otro trabajo.
- **S-04:** Los perfiles ya instalados no cambian hasta reinstalar o actualizar Chuli.

- **S-05:** El README, `chuli-workflow.*` y `CHANGELOG.md` tienen cambios sin confirmar en la rama `docs/readme-visual`. Esa parte se hace sobre la versión nueva, cuando esos cambios estén integrados.

## Riesgo y reversión

Más consultas pueden volver lento el trabajo; la definición de trivial y las preguntas agrupadas lo acotan. No hay migración. Para revertir, restaurar los archivos de la tabla y regenerar los perfiles.
