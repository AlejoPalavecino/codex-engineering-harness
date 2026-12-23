# Chuli App · Instalador y equipos compartidos — Especificación

**Estado:** el `2026-12-23` la persona responsable pidió completar los cortes pendientes de la app. No revisó este diseño por separado: las decisiones `I1`–`I5` quedan a su confirmación antes de integrar.
**Tablero:** [odd/tasks/app-instalador-y-equipos.md](../../odd/tasks/app-instalador-y-equipos.md)

## Problema y resultado

Instalar la app en Windows exige descargar, comparar la suma, descomprimir y reemplazar archivos a mano. Y un equipo de modelos armado por una persona no se puede pasar a otra. Al terminar, un script instala, actualiza y quita la app, y un equipo se comparte como texto.

Fuera de alcance: firma digital, actualización automática e instaladores para Linux y macOS.

## Decisiones

| # | Decisión | Motivo y consecuencia |
| --- | --- | --- |
| `I1` | Script de PowerShell para el usuario actual, sin permisos de administrador | Sigue al instalador del Manager. Muestra una vista previa y sólo cambia algo con `-Apply` |
| `I2` | Sólo toca lo que instaló | Compara las sumas de lo instalado. Un archivo modificado, uno ajeno o un acceso directo a otro lugar detienen la operación |
| `I3` | Si algo falla al reemplazar, vuelve la versión anterior | No deja una instalación a medias |
| `I4` | La app se publica sin firma | Firmar necesita un certificado de la persona responsable. Windows puede mostrar una advertencia |
| `I5` | Un equipo recibido sólo llena la grilla | Aplicarlo o guardarlo sigue pidiendo revisión, con las comprobaciones de siempre |

## Requisitos

### REQ-001 · Instalar, actualizar y quitar
El script comprueba la suma publicada, instala en la carpeta del usuario y crea el acceso directo. Repetirlo actualiza. `-Uninstall` quita sólo lo instalado y conserva proyectos, sesiones y worktrees. Con la app abierta no cambia nada y pide cerrarla.

### REQ-002 · Publicación
La release incluye el script, idéntico al revisado, y la verificación de la release lo exige.

### REQ-003 · Compartir un equipo
Perfil copia el equipo visible como texto y acepta uno recibido. Un texto inválido, incompleto, de otra herramienta o de un formato posterior se rechaza con su motivo y no cambia la grilla.

## Reversión

`-Uninstall -Apply` quita la app. El cambio se revierte con `git revert`; no modifica formatos guardados.
