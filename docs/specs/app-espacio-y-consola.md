# Chuli App · Espacio de trabajo y consola — Especificación

**Estado:** diseño aprobado y ejecución local autorizada el `2026-12-26`. Subir la rama, integrar o publicar requiere otra autorización.
**Tablero:** [odd/tasks/app-espacio-y-consola.md](../../odd/tasks/app-espacio-y-consola.md)

## Problema y resultado

Con la ventana inicial (1280×820), la consola mide unos 652×381 px: un cuarto de la superficie y 19 filas. Comparte el lugar con la barra lateral, una columna de sesiones y el panel de plan, y ninguno se puede achicar. Los desplegables, casillas y barras de desplazamiento son los del navegador.

Al terminar, la consola ocupa la mayor parte de la ventana, cada persona reparte el espacio a su gusto y la app lo recuerda. Los controles comparten el estilo Fósforo refinado.

Fuera de alcance: tema claro, varias consolas a la vista, reordenar sesiones y cambios en los servicios de la app.

## Decisiones aprobadas

| # | Decisión | Consecuencia |
| --- | --- | --- |
| `E1` | Las sesiones van dentro de la barra lateral, como subsección desplegable | Desaparece la columna de sesiones. Con la barra contraída se cambia de sesión desde un selector sobre la consola |
| `E2` | Todo entra en una tanda, con commits por tema | Barra, consola y controles se revisan juntos |

Son detalles de implementación: los tamaños por defecto, los límites y los atajos. Los `<select>` siguen siendo nativos para conservar teclado y accesibilidad; la lista abierta toma el estilo propio donde el motor web lo admite, y en los demás sólo cambia el control cerrado.

## Requisitos

### REQ-001 · Barra lateral ajustable
Un botón y Ctrl B (Cmd B) contraen la barra a íconos y la vuelven a abrir. Dentro de una terminal el atajo es Ctrl Shift B, porque Ctrl B le pertenece. El ancho se cambia arrastrando el borde o con las flechas. La app recuerda ambas cosas. Con 1100 px o menos la barra empieza contraída y se puede abrir igual; esto ajusta `N1` y `REQ-006` de [Inicio y navegación](app-inicio-y-navegacion.md).

### REQ-002 · Sesiones en la barra
«Sesiones» se despliega y muestra las del proyecto, agrupadas por tarea, con su estado en texto accesible y cuáles esperan respuesta. Desde ahí se abre o se crea una. Sin una preferencia guardada, la lista está abierta sólo en la vista Sesiones. Con la barra contraída, un selector sobre la consola permite cambiar de sesión y crear otra.

### REQ-003 · Consola ajustable
El panel Plan | Archivos se redimensiona con mouse o teclado y se puede ocultar. El tamaño de letra cambia con botones o Ctrl y la rueda, sin quitarle teclas a la terminal. **Ampliar** deja sólo la consola y su encabezado. Cambiar tamaños no reinicia la terminal ni pierde su contenido.

Con el tamaño de letra inicial y la barra en su ancho inicial, la consola muestra al menos 80 columnas y 28 filas en 1264×782, con el panel abierto.

### REQ-004 · Controles con estilo propio
Listas desplegables, casillas, opciones, secciones plegables, campos y barras de desplazamiento usan la paleta de la app en todas las pantallas. Conservan foco visible, uso con teclado y nombre accesible.

## Reversión

Sólo cambia la interfaz. Las preferencias se guardan en el almacenamiento local de la ventana con claves `chuli.*`; si faltan o son inválidas se usan los valores iniciales. Se revierte con `git revert`.
