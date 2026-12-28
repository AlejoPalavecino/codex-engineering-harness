---
name: harness-discovery
description: "Relevamiento estructurado R2 de ideas o funcionalidades: usuarios, alcance, procesos, datos, permisos, reglas de negocio y riesgos. Se activa ante un requisito, una regla de negocio, un proyecto nuevo o un cambio de comportamiento, no en cambios triviales."
---

# Discovery & Scope (EWP R2)

1. Recuperar requisitos confirmados, diagramas, instrucciones aplicables, decisiones vigentes, código relevante y Engram del proyecto si está disponible, antes de preguntar.
2. Identificar problema, resultado esperado, actores, roles y frontera dentro/fuera.
3. Revisar procesos principales, excepciones, entradas y salidas, origen/validación/cambios/retención de datos, permisos por recurso, integraciones, restricciones no funcionales, seguridad y experiencia. Usar estos temas para detectar decisiones pendientes, sin convertirlos en un cuestionario obligatorio ni repetir contexto resuelto.
4. No dar nada por cierto. Investigar lo que se pueda comprobar, declarar como supuestos los detalles técnicos reversibles y preguntar por toda decisión de alcance, comportamiento, datos, permisos, UX o acción irreversible. Si dos fuentes se contradicen, mostrarlas y pedir resolver.
5. Separar **confirmado**, **supuesto explícito**, **pendiente** y **no aplica**.
6. Comparar alternativas relevantes sin imponer tecnología ni saltar a implementar.
7. Entregar un resumen con lo confirmado y su fuente, los supuestos y todas las ambigüedades encontradas. Usar el ejemplo de `harness/docs/protocols/REQUIREMENTS.md`, dentro del directorio del perfil.
8. Con las respuestas, actualizar requisitos y diagramas afectados, mostrar el cambio y esperar el OK. No implementar antes.

Cada pregunta explica qué decisión falta y qué cambia con la respuesta. Agrupar decisiones relacionadas y recomendar una opción fundamentada.

Conservar las aprobaciones vigentes: el OK cubre implementación, pruebas, correcciones y verificación del resultado acordado. No reconfirmar por cambio de etapa o fallo propio dentro del alcance. Reabrir solo decisiones afectadas por una ambigüedad nueva, un cambio de alcance o acciones con autorización específica. Aprobar diseño no autoriza ejecución. Una respuesta parcial habilita solo lo resuelto; el silencio no aprueba. Mientras se espera, avanzar únicamente con trabajo independiente y autorizado.

Usar la documentación que ya tenga el proyecto. Si no tiene, proponer la convención de esa guía y crear los archivos recién con el OK. No utilizar en R1 trivial.

## Requisitos y conflictos

En R2, registrá cada requisito en la documentación del proyecto con un ID estable y su fuente. Para funcionalidades, precisá actor, disparador y efecto. Para restricciones de calidad, precisá condición de operación, medida y umbral acordado. Vinculá dependencias entre requisitos y precondiciones externas. Buscá reglas que para el mismo actor y estado produzcan resultados incompatibles; contrastá las fuentes y pedí resolver solamente la decisión afectada. Señalá también el caso sin regla (por ejemplo, qué ocurre al importar dos veces el mismo SKU). Conservá como pendiente el umbral sin aprobar. Un R1 trivial no necesita registro.
