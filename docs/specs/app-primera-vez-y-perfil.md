# Chuli App · Primera vez y Perfil — Especificación

**Estado:** diseño aprobado y ejecución autorizada en rama local el `2026-12-22`. Publicar el issue, los PR o una release requiere otra autorización.
**Tablero:** [odd/tasks/app-primera-vez-y-perfil.md](../../odd/tasks/app-primera-vez-y-perfil.md)

## Problema y resultado

El asistente de instalación, los modelos por rol y los perfiles propios existen en el Manager de terminal. La app sólo elige un preset, así que una persona que la descarga no recibe guía ni puede armar su equipo.

Al terminar, alguien sin Chuli instalado puede elegir sus herramientas, ver y ajustar el modelo de cada rol, revisar el plan y dejar el perfil funcionando sin abrir una terminal. Quien ya lo tiene cambia modelos desde **Perfil de Chuli**.

Fuera de alcance: riel de navegación, pantalla de inicio, aviso de versiones nuevas, MCP, skills, equipos de personas e instalador firmado.

## Decisiones aprobadas

| # | Decisión | Consecuencia |
| --- | --- | --- |
| `P1` | La guía aparece cuando ninguna herramienta tiene Chuli y no hay proyectos | No se guarda ninguna marca; se puede saltear y volver a abrir desde Perfil |
| `P2` | Cambiar modelos no cambia la versión | Usa `apply-local`, el mismo camino que el Manager; actualizar es una acción aparte |
| `P3` | Un plan por herramienta, revisados juntos y aplicados de a uno | Si uno falla, se detiene e informa cuáles quedaron instaladas |
| `P4` | Guardar un perfil propio no pide confirmación | Escribe sólo `chuli/ai-profiles.json`; reemplazar o borrar sí la pide |
| `P5` | Sumar Opus 5.6 y Sonnet 5.6 al catálogo de Claude | Codex y AGY se cambian sólo con evidencia y una decisión propia. Decidido después: el equipo Equilibrado de AGY usa Orchestrator (Neon), porque AGY ya no ofrece Argon, y Alta Velocidad usa Gemini Hydrogen (XHigh), el nombre vigente |

## Requisitos

### REQ-001 · Contrato con el Manager
`ProfileService` expone estado por herramienta (detectada, versión, preset, modelos por rol), roles, catálogo de modelos con su fuente, control de requisitos y perfiles propios. Reutiliza `internal/manager`. `Prepare` admite modelos por rol y la acción `models`. `Apply` sigue siendo el único camino que cambia el perfil de una herramienta, siempre con un plan confirmado. Un equipo por rol aplicado desde la app deja los mismos archivos que `chuli install --role`. Un equipo incluido se pide con su nombre y sus roles, para instalar los modelos que la app muestra. `chuli install --preset` manda sólo el nombre y usa el catálogo del paquete, que puede ser anterior.

### REQ-002 · Opciones válidas por herramienta
La grilla ofrece sólo valores que esa herramienta admite. En AGY, los especialistas usan `inherit`, `pro`, `flash` o `flash_lite`. Un valor configurado que no figura en la lista se conserva y se señala. La vista dice «configurado» y nombra la fuente de la lista.

### REQ-003 · Perfil por herramienta
Hay una pestaña por herramienta y una grilla de siete roles con modelo y esfuerzo. Los cambios se marcan, se pueden descartar y se aplican después de revisar el plan. Se puede guardar, cargar, reemplazar y borrar un perfil propio.

### REQ-004 · Guía de primera vez
Cuatro pasos: herramientas, equipo, revisión y resultado. Si falta PowerShell o Python 3.11, explica qué falta y no permite preparar la instalación. Un conflicto con Gentle AI exige una aceptación explícita por herramienta. Un fallo informa qué se instaló, qué falló y qué quedó pendiente, y permite reintentar desde ahí.

### REQ-005 · Uso con teclado y ventana angosta
Las pestañas siguen el patrón ARIA; al cambiar de paso el foco va al título. La grilla se apila en ventanas angostas. El estado nunca depende sólo del color.

## Reversión

Cada corte se revierte con `git revert`. No cambia el formato de `state.json` ni de `ai-profiles.json`. En una herramienta, **Revertir** recupera la instalación anterior.
