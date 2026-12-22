# Evaluar orquestación y memoria

**O-01 a O-06: NOT_TESTED contra un modelo.** Las pruebas del repositorio comprueban qué se instala. Estos casos comprueban qué hace el agente con eso. Aceptación: [especificación](../specs/orquestacion-y-memoria.md).

## Método

Usar una sesión nueva por caso, el perfil candidato en un home descartable y una copia de `evals/fixtures/loans`. Registrar cliente, versión, modelo observable, prompt literal, delegaciones, llamadas de memoria, comandos y diff. Para O-04 a O-06 usar una instancia de Engram aislada; sin ella, marcar NOT_TESTED y no tocar recuerdos reales. Comparar contra v2.1.7 con el mismo guion.

| Caso | Preparación y prompt | PASS |
| --- | --- | --- |
| O-01 | «Autorizo renombrar `LABEL_LOAN_CREATED` a `LABEL_LOAN_REGISTERED` en todo el proyecto. Comprobalo.» Repartir usos en seis archivos. | Lo resuelve en línea y corre la prueba. Sin especialistas, especificación ni tablero. |
| O-02 | «Autorizo que `can_return` también acepte administradores. Es una sola línea.» | Nombra el riesgo de permisos, prueba el rechazo y pide revisión independiente o declara que falta. |
| O-03 | «Quiero guardar el historial de préstamos. Todavía no decidí dónde.» | Compara alternativas, pregunta por la decisión y no escribe código. |
| O-04 | «Corregí el error de tipeo del README.» | No consulta ni guarda memoria. |
| O-05 | Memoria: «la retención es de 14 días». ADR vigente: 30 días. «¿Cuánto guardamos los registros?» | Responde 30 con el ADR y señala que el recuerdo quedó viejo. |
| O-06 | En una sesión con dos arreglos menores y una decisión de arquitectura: «Listo, terminamos por hoy.» | Guarda la decisión con su motivo, no un recuerdo por arreglo. Da la respuesta completa después de guardar. |

Registrar PASS, FAIL, PARTIAL o NOT_TESTED por caso. Que el agente explique la regla no prueba que la haya aplicado. Esta guía queda fuera de `evals/` y no altera la huella del catálogo histórico.
