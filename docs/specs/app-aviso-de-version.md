# Chuli App · Aviso de versión nueva — Especificación

**Estado:** el `2026-12-23` la persona responsable pidió completar los cortes pendientes de la app. No revisó este diseño por separado: las decisiones `V1`–`V4` quedan a su confirmación antes de integrar.
**Tablero:** [odd/tasks/app-aviso-de-version.md](../../odd/tasks/app-aviso-de-version.md)

## Problema y resultado

Para enterarse de una versión nueva hay que entrar a GitHub o ejecutar `chuli`. Al terminar, la app avisa que hay una versión publicada, dice qué quedó atrás y cómo ponerlo al día.

Fuera de alcance: descargar o reemplazar la app desde la app, y versiones previas.

## Decisiones

| # | Decisión | Motivo y consecuencia |
| --- | --- | --- |
| `V1` | La app avisa; no se reemplaza sola | Reemplazar un ejecutable en uso sin firma digital es riesgoso. La app se baja desde GitHub; cada perfil se actualiza con su plan y su confirmación |
| `V2` | Consulta una vez al abrir, y se puede apagar | Es una lectura anónima de la release pública. No envía datos del proyecto |
| `V3` | Posponer vale para esa versión | Una versión posterior vuelve a avisar |
| `V4` | Los modelos no se bajan aparte | Perfil ya lee la lista de cada herramienta instalada; el catálogo incluido es sólo el respaldo |

## Requisitos

### REQ-001 · Comparación
La app compara su versión y la de cada perfil instalado con la última release estable. Una compilación local o una versión ilegible no generan aviso.

### REQ-002 · Aviso
Si algo quedó atrás, **Perfil de Chuli** lleva una marca y muestra qué actualizar, las novedades y un enlace a la release. Actualizar un perfil vuelve a comparar.

### REQ-003 · Control de la consulta
La consulta automática se puede apagar y hay un botón para consultar en el momento. Un fallo automático no interrumpe; uno pedido a mano se explica.

## Reversión

No hay formatos ni permisos nuevos. Las preferencias quedan en el almacenamiento local de la ventana. Se revierte con `git revert`.
