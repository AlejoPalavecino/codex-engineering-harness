# Chuli App · Inicio y navegación — Especificación

**Estado:** diseño aprobado y ejecución autorizada el `2026-12-22` (issue #141). Integrar el PR o publicar una release requiere otra autorización.
**Tablero:** [odd/tasks/app-inicio-y-navegacion.md](../../odd/tasks/app-inicio-y-navegacion.md)

## Problema y resultado

La app abre en el README y reparte el proyecto en siete pestañas iguales. Para saber qué está pendiente hay que recorrerlas. Tableros mezcla los terminados con los activos y los diagramas no se pueden ampliar.

Al terminar, abrir un proyecto muestra qué necesita atención y qué está en curso. Desde cualquier pantalla se llega a una tarea, un documento o una sesión con el teclado.

Fuera de alcance: asignar tareas a una persona, atar sesiones a tareas, aviso de versiones, administración de MCP y skills, e instalador firmado.

## Decisiones aprobadas

| # | Decisión | Consecuencia |
| --- | --- | --- |
| `N1` | Barra lateral con texto y grupos | Reemplaza las pestañas; ocupa ancho fijo y se reduce a íconos en ventanas angostas. Desde [Espacio y consola](app-espacio-y-consola.md), el ancho es ajustable |
| `N2` | **Inicio** es la primera pantalla de un proyecto | El README queda en Documentos. Al volver a un proyecto ya visitado en esa ejecución se conserva su última vista |
| `N3` | Tableros abre en los activos | Los terminados quedan en otro filtro y se comprueban al abrirlos |
| `N4` | El buscador compara nombres, títulos y rutas | No lee el contenido de los documentos. En una terminal se abre con Ctrl Shift K, porque Ctrl K le pertenece |
| `N5` | MCP y skills van en un corte propio | Esta entrega no agrega permisos ni escrituras |

La continuidad de la última vista (`N2`) y la comprobación diferida de los terminados (`N3`) son detalles de implementación, no parte del diseño presentado.

## Requisitos

### REQ-001 · Navegación
La barra lateral muestra el selector de proyecto, la búsqueda, **Inicio** y dos grupos: Trabajo (Tableros, Sesiones, GitHub, Entornos) y Conocimiento (Documentos, Arquitectura, Trazabilidad). **Decisiones** y **Perfil de Chuli** son de todos los proyectos. Sólo aparecen las vistas disponibles. La vista actual se marca con `aria-current`. Desde el selector se cambia de proyecto y se agrega uno.

### REQ-002 · Buscador
Ctrl K (o Cmd K) abre un diálogo que busca vistas, tareas, documentos y sesiones del proyecto actual, y otros proyectos. Ignora mayúsculas y tildes. Flechas, Enter y Escape alcanzan para usarlo. Si una fuente no se puede leer, lo dice y muestra el resto.

### REQ-003 · Inicio
Cada bloque carga y falla por separado: atención (decisiones pendientes, tareas bloqueadas y tableros ilegibles), en curso, sesiones, pull requests abiertos y entornos. «Nada necesita tu atención» aparece sólo si los tableros y las decisiones se pudieron leer. Inicio no ejecuta el validador de tableros ni afirma a quién le toca una tarea.

### REQ-004 · Tableros
Lista a la izquierda y detalle a la derecha, con las tareas agrupadas por estado. Un estado desconocido se muestra tal como está escrito. Un tablero nunca figura como válido sin una comprobación aprobada. Un enlace a un tablero terminado abre el filtro que lo contiene.

### REQ-005 · Diagramas ampliados
Un diagrama de Documentos o Arquitectura se abre a toda la ventana, con zoom, ajuste y cierre con Escape. Al cerrar, el foco vuelve al botón que lo abrió.

### REQ-006 · Teclado y ventana angosta
Todo se maneja con teclado y conserva un foco visible. Con 1100 px o menos, la barra muestra íconos con su nombre accesible. El estado nunca depende sólo del color.

## Reversión

Sólo cambia la interfaz: no hay formatos ni servicios nuevos. Se revierte con `git revert`.
