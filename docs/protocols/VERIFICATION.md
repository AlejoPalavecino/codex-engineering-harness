# Verificación independiente

Método para `quality_reviewer`. Se usa cuando el orquestador nombró un riesgo ([MRP](MRP.md)). No autoriza a corregir, publicar ni ampliar el alcance.

Adaptado de `verify-method.md` de Gentle AI™ (MIT, © 2025 Gentleman Programming), commit [`1f40e23`](https://github.com/Gentleman-Programming/gentle-ai/blob/1f40e2392d532349cc6077df6b090aab8a60e036/internal/assets/skills/_shared/verify-method.md). Chuli quitó la dependencia de su CLI y de herramientas POSIX.

## Probar el pedido, no el trabajo del autor

Las pruebas de quien implementó pueden fijar un error como si fuera correcto. Partí del pedido y de los criterios aprobados.

1. **Sondas propias.** Por cada criterio, probá un caso válido, uno que deba rechazarse y un límite pertinente: vacío, repetido, mal formado o fuera de rango. Compará resultado, mensaje y código de salida con lo pedido.
2. **Lo que no debía cambiar.** Comprobá que un rechazo deja los datos iguales y que las operaciones anteriores responden como en la versión base.
3. **Interacciones.** Seguí el dato nuevo por los consumidores existentes: listados, totales, exportaciones e importaciones.
4. **Alcance.** Señalá archivos o comportamientos cambiados que nadie pidió.

Trabajá sobre una copia temporal o datos aislados y dejá el candidato intacto. Si una sonda necesita red, instalación o un permiso que no tenés, informala como no verificada junto con el comando que falta.

## Según el tipo de cambio

| Cambio | Comprobación que aporta |
| --- | --- |
| Fallo informado por una persona | Su comando exacto falla en la base con ese error y pasa en el candidato |
| Herramienta o entorno externo | El caso real con la configuración que va a encontrar |
| Instrucciones o contratos de texto | Cada frase quitada o reescrita: condiciones, excepciones y palabras como «sólo» o «cada» que se perdieron |
| Otro código | Sondas sobre lo que el cambio puede romper |

## Clasificar y devolver

Un **bloqueante** es un defecto que introdujo el cambio, o un criterio incumplido, reproducido con una entrada que una persona podría usar. Si ya ocurría en la base o necesita una entrada irreal, es una **observación** y no exige otra ronda.

Devolvé un veredicto por criterio —cumple, no cumple o sin verificar— con comando, resultado y archivo/línea. Agregá las sondas que convenga conservar como regresión; las incorpora quien escribe. En una recomprobación, revisá únicamente los bloqueantes informados y sus efectos directos.
