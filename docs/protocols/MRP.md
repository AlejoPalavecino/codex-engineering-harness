# MRP v1.1 — Delegación, modelos y esfuerzo

**Objetivo:** cumplir la calidad acordada con el menor consumo total. Más agentes o más razonamiento no son una mejora por sí mismos: cada traspaso pierde contexto y suma lectura repetida.

## Elegir la topología

La complejidad sale de la ruta [EWP](EWP.md), no de la cantidad de archivos. La ruta dice cuánto acordar antes de escribir. El motivo dice si conviene un especialista.

| Trabajo | Ejecución | Ejemplo |
| --- | --- | --- |
| R0 acotado | En línea | Explicar dónde se valida un permiso |
| R1 | En línea, con prueba focalizada | Renombrar una etiqueta usada en ocho archivos |
| R2 con diseño resuelto | En línea, siguiendo el tablero | Agregar un filtro ya especificado |
| R2 con decisiones abiertas | Arquitectura o UX, decisión humana, implementación | Elegir cómo guardar el historial de préstamos |
| R1 o R2 con C | Lo anterior y revisión independiente del riesgo nombrado | Corregir una línea del control de acceso para cumplir la regla documentada |

Fuera de lo trivial, nadie desarrolla antes de tener los requisitos escritos y el OK de la persona, según [Requisitos](REQUIREMENTS.md). El detalle es proporcional: a veces alcanza una línea con su criterio.

## Motivos que habilitan cada especialista

| Especialista | Delegá cuando | Resolvé en línea cuando |
| --- | --- | --- |
| `chuli_explorer` | Necesitás un mapa para decidir y reunirlo supera unas cinco búsquedas encadenadas | Vas a leer esos mismos archivos para editarlos |
| `chuli_worker` | Hay dos o más unidades independientes, sin archivos en común y con varios minutos de trabajo cada una, o el contexto principal no alcanza | Es una sola unidad, aunque sea grande |
| `solution_architect` | Queda abierta una decisión técnica costosa de revertir | El proyecto ya tiene una convención aplicable |
| `product_designer` | Hay un flujo nuevo o un rediseño sin experiencia acordada | Se ajusta un estado dentro de un patrón existente |
| `test_engineer` | Se acordó TDD estricto o la aceptación debe escribirse sin ver la implementación | La regresión acompaña a un arreglo acotado |
| `quality_reviewer` | Podés nombrar el riesgo: datos que no se recuperan, permisos, contratos consumidos por otros, concurrencia, entrega, o una regresión que ninguna prueba detectaría | El motivo sería sólo el tamaño o «por las dudas» |

Los números son orientativos. Si dudás entre delegar y seguir, seguí en línea. Si la persona pide más o menos delegación, eso prevalece.

## Encargo y devolución

Un especialista empieza sin tu conversación. Lo que no figure en el encargo no existe para él.

```text
Resultado: qué debe poder observarse al terminar
Criterio de cierre: aceptación o pregunta que se responde
Contexto: rutas, tarea del tablero y decisiones vigentes
Puede escribir: rutas exactas, o «nada»
Fuera de alcance: lo que no debe tocar
Verificación: comandos exactos y fallos conocidos previos
Skills: rutas de los SKILL.md pertinentes
Parada: cuándo devolver en lugar de seguir
```

```text
Estado: completo | parcial | bloqueado | requiere decisión
Resumen: qué cambió o qué se encontró, y por qué
Archivos: rutas y cambio
Evidencia: comando exacto y resultado observado, incluido RED cuando aplique
Sin comprobar: qué falta y cómo se comprobaría
Riesgos: lo que el orquestador debe mirar
Dudas y supuestos: lo que no estaba definido y qué dependía de eso, o «nada»
Para recordar: hallazgo durable, o «nada»
```

Si al escritor le falta una ruta, la pide con su motivo. El orquestador la agrega cuando sirve al resultado autorizado y nadie más la está editando. Un objetivo nuevo vuelve a la persona. También vuelve una duda sobre el requisito: el especialista la informa y no la resuelve.

Antes de aceptar la devolución, el orquestador repite uno de los comandos informados. El especialista no edita el tablero ni delega a otros.

## Paralelo y correcciones

- Como máximo tres especialistas a la vez. Ningún cliente impone este límite; es una regla de trabajo para que puedas integrar lo que vuelve.
- Dos escritores nunca comparten archivo. Una unidad reúne código, prueba y documentación del mismo comportamiento: no se reparte entre tres agentes.
- Los bloqueantes de una revisión se corrigen en una tanda y se recomprueban sólo ellos. Una segunda tanda exige que persista el mismo bloqueante y haya una hipótesis nueva. Después se informa el bloqueo con su evidencia.
- Un hallazgo que ya existía antes del cambio se registra aparte y no frena la entrega.
- Quien escribió el cambio no lo aprueba. El método del revisor está en [Verificación](VERIFICATION.md).

## Modelos y esfuerzo

Los modelos configurados de cada rol figuran en la tabla del orquestador instalado y se eligen con los presets del Manager. Son valores solicitados por el perfil: algunos clientes no respetan la selección de un subagente en todas las versiones, así que la confirmación requiere mirar una sesión real.

Ante un fallo, distinguí requisito pendiente, contexto, herramienta y capacidad del modelo. Subí de modelo o esfuerzo sólo en el último caso y con evidencia. El esfuerzo se ajusta en la configuración; frases como «pensá mucho» en el encargo no la reemplazan.

Para evaluar un cambio a este flujo, compará calidad, preguntas repetidas, trabajo rehecho y tiempo hasta la primera prueba útil con la [guía de fricción](../evaluations/workflow-friction.md).
