# Chuli App · Conexiones MCP y skills — Especificación

**Estado:** el `2026-12-23` la persona responsable pidió completar los cortes pendientes de la app. No revisó este diseño por separado: las decisiones `H1`–`H5` quedan a su confirmación antes de integrar.
**Tablero:** [odd/tasks/app-conexiones-y-skills.md](../../odd/tasks/app-conexiones-y-skills.md)
**Criticidad:** cambia la configuración real de cada herramienta, que puede contener credenciales. Requiere revisión independiente.

## Problema y resultado

Para saber qué conexiones y skills tiene cada herramienta hay que abrir el Manager. Al terminar, Perfil las muestra y permite conectar las del catálogo revisado y agregar una skill propia, con plan y confirmación.

Fuera de alcance: conexiones MCP escritas a mano, borrar o desactivar skills e instalar programas. Las primeras tres siguen en el Manager (`chuli`).

## Decisiones

| # | Decisión | Motivo y consecuencia |
| --- | --- | --- |
| `H1` | Reusar el servicio de integraciones del Manager | Mismo registro de reversión y mismas reglas: conserva lo existente y sólo quita lo que agregó, si sigue intacto |
| `H2` | De una conexión ajena sólo se muestra el servidor o el programa, y sólo cuando es seguro que lo es | Los argumentos y las URL pueden llevar claves. Ante la duda dice «programa local» |
| `H3` | No borrar skills desde la app | El borrado del Manager es definitivo |
| `H4` | La confirmación vale sólo para los archivos revisados | Si la carpeta de la skill cambia, se rechaza |
| `H5` | Nunca se pide ni se muestra una credencial | Se nombra la variable de entorno y se indica si la app la ve |

## Requisitos

### REQ-001 · Ver
Perfil lista por herramienta las conexiones del catálogo con su estado, las demás configuradas y las skills, separando las propias. Un fallo al leer una parte no oculta la otra.

### REQ-002 · Conectar y desconectar
Cada cambio muestra su plan y se aplica una sola vez, al confirmar. No corre mientras el instalador trabaja. Si la configuración cambió desde el plan, se rechaza.

### REQ-003 · Agregar una skill
Se elige una carpeta con `SKILL.md`, se ven sus archivos y se confirma. Una carpeta con enlaces, demasiado grande, cambiada o con un nombre ya ocupado se rechaza sin tocar lo que había.

## Reversión

Una conexión se quita con «Desconectar». Una skill agregada se quita desde `chuli` o borrando su carpeta. El cambio se revierte con `git revert`.
