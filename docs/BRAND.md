# Identidad del producto

**Chuli** es un perfil personal de ingeniería para Codex, Claude Code y AGY CLI. **Chuli Manager** lo instala y administra desde la terminal. **Chuli App** muestra los proyectos, abre sesiones de agente y también puede instalar el perfil.

La comunicación del orquestador emplea español argentino claro. El idioma de cada entrega respeta al proyecto y a su audiencia. El nombre de cada skill importada conserva su identidad y atribución de origen. [Licencias y procedencia](../THIRD_PARTY_NOTICES.md).

## Identidad visual

La dirección del README toma la PC personal de fines de los ochenta y principios de los noventa: gabinete beige, monitor CRT, fósforo verde y letras pixeladas. El motivo conecta el trabajo en terminal con el perfil de ingeniería; no representa un fabricante de hardware.

El [logo de Chuli](../assets/brand/chuli-logo.png) es un PNG con transparencia, generado con la herramienta integrada de imágenes. Se conserva el [prompt de generación](../assets/brand/logo-prompt.txt) para revisar su procedencia y explorar futuras variantes. El archivo original tiene 2172×724 píxeles; el README lo muestra a una anchura menor sin alterar la imagen.

Usar el logo completo con sus proporciones y margen. Mantener instrucciones, requisitos, enlaces y nombres de comandos como texto accesible, en lugar de incrustarlos en ilustraciones. Los títulos numerados y el diagrama del README evocan un manual de computación; no son una salida real del Manager.

## Diagramas de documentación

Las figuras usan la misma pantalla de fósforo que Chuli App, para que diagramas y capturas se lean como un solo producto. Reemplazan a la versión en papel beige.

| Uso | Color |
| --- | --- |
| Fondo · caja · borde | `#0c110d` · `#121913` · `#4d6352` |
| Texto · texto secundario · conectores | `#e6eee4` · `#b3c2b1` · `#9aab98` |
| Títulos y etiquetas | `#e9d8b4` |
| Elemento principal, uno por figura | borde `#5fe07c`, fondo `#18301e` |
| Vuelta atrás o evidencia vencida | `#f2c14e`, línea punteada |

Cada figura lleva la PC pixelada en el encabezado y su propio fondo, así se ve igual en el tema claro y el oscuro de GitHub. Los nombres usan Segoe UI/Arial; la monoespaciada queda para títulos, etiquetas y ramas. No se descargan fuentes.

La fuente es el HTML de `assets/diagrams`. El SVG se exporta con `skills/diagram-design/scripts/export_svg.py --system-fonts`, después de pasar `self_check.py --offline`. Ambos conservan título y descripción accesibles, y el README repite la idea en texto. El HTML mantiene un scroll local para no achicar la letra en el teléfono.

## Capturas

Son de la app y el Manager reales, con un proyecto de ejemplo y perfiles descartables. No deben mostrar nombres de usuario, rutas personales ni proyectos ajenos. La del Manager se dibuja con la salida real de la terminal. [Cómo abrir la app sin tocar tus datos](APP.md#probar-sin-tocar-tus-datos).

## Consola CRT del Manager

Dirección aprobada para el rediseño: una PC y CHULI dibujados como texto, sin requerir protocolos de imágenes en la terminal. Fondo oscuro `#101713`, verde fósforo `#9BE79B`, beige `#E6D8B8` y texto `#F2F4EB`. El marcador de selección, títulos de estado y atajos conservan significado sin color. En anchos de 100 columnas o más, la explicación acompaña al menú en una segunda columna; en anchos menores se apila. La cabecera compacta la ruta larga, mientras que las vistas previas mantienen el destino completo dentro del contenido desplazable.
