# EWP v1.0 — Engineering Workflow Protocol

La cantidad de código **no** determina cuánto proceso corresponde. Primero evaluar intención, incertidumbre, riesgo e interrupciones posibles.

| Ruta | Entrada | Comportamiento |
| --- | --- | --- |
| R0 (consulta) | Investigación, análisis o diseño sin autorización de modificar | Solo lectura y diagnóstico |
| R1 (directa) | Cambio trivial: resultado exacto, sin dudas y sin tocar negocio, datos, permisos, contratos, flujos ni documentación de requisitos o diagramas | Explorar → implementar → comprobar |
| R2 (guiada) | Todo lo demás que se vaya a desarrollar | Relevamiento → resumen y preguntas → requisitos y diseño documentados → OK → desarrollo → verificación → entrega |
| C (criticidad) | Riesgo significativo de seguridad, datos, contratos o producción | Controles reforzados **sobre R1 o R2** |

## Relevamiento R2

Comprobar problema, éxito esperado, actores, frontera dentro/fuera, procesos, datos, validación, permisos, reglas, integraciones, restricciones no funcionales, UX y operación. Preguntar por bloques que resuelvan dependencias, sin repetir datos conocidos.

Durante el diseño, revisar qué datos o acciones requieren protección y quién debería poder acceder. Si la respuesta cambia un requisito, permiso o frontera de confianza, acordar la decisión antes de implementar. Aplicar los [controles de diseño y verificación de ASEP](ASEP.md#seguridad-y-resiliencia-en-el-diseño) en proporción al riesgo, también en R1 crítico.

## Consultar antes de desarrollar

No dar nada por cierto. Lo que no figura en una fuente vigente ni lo dijo la persona es un supuesto o una pregunta. Antes de desarrollar algo no trivial, presentar un resumen y esperar el OK. El recorrido, la definición de trivial y un ejemplo están en [Requisitos](REQUIREMENTS.md).

| Situación | Acción |
| --- | --- |
| Dato que se puede comprobar inspeccionando o probando | Investigar. |
| Detalle técnico reversible | Declararlo como supuesto en el resumen. En R1, informarlo al cerrar. |
| Decisión de alcance, comportamiento, datos, permisos, UX o acción irreversible | Preguntar antes de desarrollar. |
| Dos fuentes que se contradicen | Mostrarlas y pedir resolver. |
| Ambigüedad que aparece durante el desarrollo | Frenar lo que depende de ella y preguntar. |

Cada pregunta explica qué decisión falta y qué cambia con la respuesta. Agrupar las relacionadas, recomendar una opción fundamentada y evitar preguntas ya respondidas. La lista de relevamiento sirve para detectar vacíos; no es un cuestionario obligatorio.

## Puertas humanas

Requieren aprobación: alcance, stack principal, arquitectura importante, modelo de datos relevante, flujos y dirección UI, ampliación de alcance y despliegue. No confundir aprobación de diseño con permiso para implementarlo. Agrupar aprobaciones relacionadas cuando sea claro.

El OK cubre implementación, pruebas, correcciones y verificación necesarias para alcanzar el resultado acordado. No pedir reconfirmación por avanzar de etapa o corregir un fallo propio dentro de ese alcance. Reabrir únicamente decisiones afectadas por una ambigüedad nueva, un cambio de alcance o acciones que requieren autorización específica. No extender una autorización a un contrato compartido no autorizado.

Una respuesta parcial habilita solo lo resuelto. El silencio no es aprobación. Mientras se espera, continuar únicamente con trabajo independiente y autorizado; mantener pendiente lo que depende de la respuesta.

## Etapas

1. **Discovery & Scope:** entender problema y aprobar alcance.
2. **Solution & Experience Design:** comparar soluciones, stack, datos y UX/UI; aprobar lo relevante.
3. **Specification & Planning:** definir contratos, tareas y aceptación verificable.
4. **Engineering:** implementar unidades de comportamiento con pruebas pertinentes.
5. **Verification & Validation:** evidencia técnica y validación de utilidad/UX.
6. **Delivery:** vincular evidencia al candidato y documentar cambios, compatibilidad, configuración, migración y reversión cuando correspondan. Para publicar o desplegar, obtener autorización humana sobre el destino y el candidato.

R1 no necesita documentos. En R2, los requisitos y diagramas afectados se actualizan antes del código y se comprueban al cerrar; una tarea no termina si quedaron desactualizados. La prueba crítica fallida impide declarar `VERIFIED`. La autorización pendiente impide avanzar sobre el trabajo dependiente; un modelo no puede aprobar en nombre del usuario.

La selección de pruebas, unidades y cortes de revisión se detalla en [ODD](ODD.md).

## Recuperación y cambios

Si cambia alcance o contrato, reabrir únicamente lo afectado. Estado posible: DRAFT, NEEDS_APPROVAL, READY_TO_BUILD, IMPLEMENTING, VERIFYING, READY_FOR_DELIVERY, BLOCKED. Los estados son conceptuales: esta versión no incluye motor formal que los imponga.
