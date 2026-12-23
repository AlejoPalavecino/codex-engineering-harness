# Chuli App · Trabajo por tarea — Especificación

**Estado:** el `2026-12-23` la persona responsable pidió completar los cortes pendientes de la app. No revisó este diseño por separado: las decisiones `W1`–`W4` quedan a su confirmación antes de integrar.
**Tablero:** [odd/tasks/app-trabajo-por-tarea.md](../../odd/tasks/app-trabajo-por-tarea.md)

## Problema y resultado

Las sesiones se listan sueltas y no dicen a qué tarea pertenecen, y para saber qué le toca a cada persona hay que abrir cada tablero. Al terminar, una tarea abre su propia sesión, las sesiones se ordenan por tarea e Inicio muestra lo que tiene cada responsable.

Fuera de alcance: escribir el tablero desde la app, asignar responsables y enviar pedidos al agente sin que la persona los confirme.

## Decisiones

| # | Decisión | Motivo y consecuencia |
| --- | --- | --- |
| `W1` | La sesión guarda la ruta del tablero y el ID de la tarea | Son estables y no duplican contenido. Las sesiones anteriores siguen abriendo, sin tarea |
| `W2` | «Vos» es el `user.name` de Git en el proyecto | Es la identidad que el equipo ya usa. Se compara con `Owner` sin distinguir mayúsculas ni acentos |
| `W3` | El pedido se escribe en la terminal sin enviarlo | El tablero es texto del proyecto: la persona lo revisa y aprieta Enter. Se quitan los caracteres de control |
| `W4` | El tablero sigue siendo de sólo lectura | Su único escritor es el orquestador (TTP) |

## Requisitos

### REQ-001 · Sesión de una tarea
Una tarea abierta permite crear una sesión con el título ya puesto. Si la tarea ya tiene una, la rama nueva se numera. La sesión recuerda la tarea, vuelve a ella y, si es de un agente, ofrece escribir el pedido. Una referencia incompleta o fuera de `odd/tasks/` se rechaza sin crear nada.

### REQ-002 · Sesiones agrupadas
Sesiones agrupa por tarea y deja al final las que no tienen. Si ninguna tiene tarea, la lista queda como antes.

### REQ-003 · Te toca
Inicio lista las tareas abiertas cuyo `Owner` es la persona y, plegado, las de cada responsable. Si Git no tiene nombre o ninguna coincide, lo dice.

## Reversión

`sessions.json` suma dos campos opcionales y mantiene la versión 1: una app anterior los ignora, y los pierde si vuelve a guardar la lista. Se revierte con `git revert`.
