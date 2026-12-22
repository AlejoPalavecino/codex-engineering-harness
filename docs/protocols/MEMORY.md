# Memoria útil con Engram

La memoria sirve para que otra sesión no vuelva a pagar un descubrimiento. Un recuerdo de más también cuesta: aparece en búsquedas futuras, compite con el código actual y puede llevar a una decisión vieja. Por eso se consulta y se guarda con un motivo.

Esta guía aplica cuando el cliente expone las herramientas de Engram. Si faltan, trabajá con el repositorio y el tablero; nada de esto bloquea una tarea.

## Consultar

| Consultá cuando | No hace falta cuando |
| --- | --- |
| La persona alude a trabajo pasado: «como hicimos», «lo que decidimos», «otra vez este error» | El pedido es un R1 claro y el código alcanza |
| Vas a tomar una decisión de arquitectura, contrato o flujo | Es una pregunta general |
| Retomás una tarea o hubo una compactación y falta contexto | Tablero, especificación y diff ya responden |

1. Llamá `mem_current_project` con la carpeta de trabajo y usá exactamente el proyecto que devuelve. Si es ambiguo, preguntá. Si no resuelve, seguí sin memoria. Buscar en otros proyectos requiere que la persona lo pida.
2. Usá `mem_search` con dos o tres términos concretos. Usá `mem_context` para recuperar una sesión reciente.
3. Leé con `mem_get_observation` lo que vaya a influir en el trabajo. La búsqueda muestra un extracto y puede omitir la excepción que importa.
4. Tras dos búsquedas sin resultado útil, pasá al código. No encontrar un recuerdo no prueba que algo no exista.

Contrastá el recuerdo con las fuentes vigentes. Manda la decisión humana actual, después la especificación o el ADR, el comportamiento comprobado y al final la memoria. Si se contradicen, decilo y usá la fuente vigente. Un recuerdo `needs_review` es una pista vieja: mostralo como tal y comprobalo. Llamá `mark_reviewed` sólo cuando la persona lo confirme.

## Decidir si se guarda

Guardá cuando las tres respuestas sean sí:

1. **¿Está comprobado o decidido?** Una hipótesis todavía no es un recuerdo.
2. **¿Va a cambiar lo que haga otra sesión?**
3. **¿Cuesta reconstruirlo** desde el código, Git, la especificación o el tablero?

| Guardar | Dejar afuera |
| --- | --- |
| «Se eligió SQLite porque la instalación debe funcionar sin red» | «Se agregó la tabla `loans`»: está en el diff |
| «El test falla en Windows si dos procesos comparten la caché; se comprobó aislándola» | «Quizás sea la caché» |
| «La persona quiere que los PR queden en borrador» | «Pasaron 42 pruebas»: es evidencia del tablero |
| Causa raíz no evidente y cómo reconocerla | Cada archivo editado, paso o commit |

Nunca guardes secretos, datos personales de terceros, conversaciones completas ni el contenido de otros servicios. Para una tarea en curso alcanza el tablero; el espejo en Engram necesita un pedido explícito.

## Cuándo guardar

- **Al cerrar una unidad de trabajo:** reuní lo aprendido por tema en uno o pocos recuerdos.
- **En el momento:** una decisión o preferencia de la persona que se perdería si la sesión se corta.
- **Resumen de sesión:** usá `mem_session_summary` en un cierre significativo, un traspaso o tras una compactación. Terminar una tarea no lo requiere.

El orquestador es el único que consulta y escribe. Un especialista devuelve sus hallazgos bajo «Para recordar» y el orquestador aplica las tres preguntas. Así se evitan duplicados y recuerdos sin comprobar.

## Cómo guardar

Buscá primero si el tema ya existe.

- **Tema nuevo:** `mem_save` con título de verbo y objeto, tipo y, si va a evolucionar, un `topic_key` estable como `architecture/auth-model`.
- **Tema existente:** leé el recuerdo completo antes. Guardar con el mismo `topic_key` reemplaza el contenido, así que integrá lo que sigue vigente. Si tenés el identificador, usá `mem_update`.

```text
What: qué se decidió o descubrió.
Why: motivo y alternativa descartada, si importa.
Where: rutas, especificación o commit.
Learned: excepción o síntoma útil. Omitilo si no hay.
```

Pasá `session_id` sólo si el cliente te dio uno; no lo inventes. Si `mem_save` avisa que hay un posible conflicto, resolvelo con las herramientas de juicio disponibles. Preguntá cuando tengas poca confianza o cuando el recuerdo nuevo reemplace o contradiga una decisión, política o arquitectura.

Guardá antes de escribir la respuesta final. La persona no ve la memoria: guardar no reemplaza contestar. Si la herramienta falla, contestá igual y mencioná el fallo.

## Si hay otro protocolo de Engram

Gentle AI instala su propio bloque de memoria, con guardados y resúmenes más frecuentes. Chuli lo conserva y avisa en la vista previa. Mientras convivan, este criterio decide cuándo consultar, guardar y resumir; las reglas del otro bloque para identificar proyecto y sesión siguen siendo útiles. Dos juegos de reglas pueden dar resultados desparejos.

Para dejar sólo el de Chuli, revisá `chuli --client claude install --adopt-gentle-memory` y agregá `--apply` si el plan es correcto. Se respalda el archivo y `chuli rollback` lo restaura mientras no hayas editado lo que está antes o dentro del bloque de Chuli; si cambió, se detiene e indica el respaldo. Los recuerdos guardados no cambian.

En AGY CLI el bloque de Gentle AI vive en `~/.gemini/GEMINI.md`, compartido con Gemini CLI y fuera del perfil de Chuli. Se informa y no se modifica.
