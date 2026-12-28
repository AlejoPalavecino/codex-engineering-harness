# README visual

- **Spec:** #alcance
- **Design:** #alcance
- **Approval:** approved
- **Evidence mode:** candidate-v1

## Alcance

Pedido el 2026-12-26: README más claro y actualizado, capturas reales de la app y del Manager, diagramas nuevos y mejor estilo en los existentes. El estilo elegido es la pantalla de fósforo de Chuli App; reemplaza al papel beige y queda descrito en docs/BRAND.md. No cambia el producto. Se revierte quitando esta unidad. Commit y publicación requieren otra autorización.

## Tasks

### TASK-001 — README con capturas reales y diagramas renovados
- **State:** DONE
- **Depends on:** none
- **Owner:** orchestrator
- **Acceptance:** El README explica qué instalar y si hacen falta ambas piezas; cada imagen carga y tiene texto alternativo; no hay enlaces rotos; ninguna captura muestra datos personales; los cuatro diagramas pasan self_check y tienen su SVG exportado.
- **Scope:** ["README.md", "docs/BRAND.md", "CHANGELOG.md", "assets/diagrams/chuli-architecture.html", "assets/diagrams/chuli-architecture.svg", "assets/diagrams/chuli-odd.html", "assets/diagrams/chuli-odd.svg", "assets/diagrams/chuli-sesiones.html", "assets/diagrams/chuli-sesiones.svg", "assets/diagrams/chuli-workflow.html", "assets/diagrams/chuli-workflow.svg", "assets/screenshots/chuli-app-arquitectura.png", "assets/screenshots/chuli-app-inicio.png", "assets/screenshots/chuli-app-perfil.png", "assets/screenshots/chuli-app-sesiones.png", "assets/screenshots/chuli-app-tableros.png", "assets/screenshots/chuli-app-trazabilidad.png", "assets/screenshots/chuli-manager-inicio.png"]
- **Evidence:** {"command": "self_check.py --offline en 4 diagramas; revisión de enlaces e imágenes en tema claro y oscuro; validate_repository.py y tests/test_*.py", "result": "4 diagramas OK; 0 enlaces rotos y 12 imágenes con texto alternativo; validador y pruebas Python en verde", "candidate": "sha256:16dcd6e6ce8d5422b459e2e5bbbca7324f9600092d3b9937b979717df61c3f6b"}
- **Blocker:** none

### TASK-002 — Capturas con la interfaz actual de la app
- **State:** DONE
- **Depends on:** TASK-001
- **Owner:** orchestrator
- **Acceptance:** Las seis capturas de la app muestran la barra, la consola y los controles integrados en #155; el texto que las acompaña coincide con lo que se ve; ninguna muestra datos personales.
- **Scope:** ["README.md", "assets/screenshots/chuli-app-arquitectura.png", "assets/screenshots/chuli-app-inicio.png", "assets/screenshots/chuli-app-perfil.png", "assets/screenshots/chuli-app-sesiones.png", "assets/screenshots/chuli-app-tableros.png", "assets/screenshots/chuli-app-trazabilidad.png"]
- **Evidence:** {"command": "app compilada desde main (1173d9b; Perfil desde 404e345, que cambió esa vista) y servida en navegador con un proyecto de ejemplo; revisión visual de las seis capturas; validate_repository.py y tests/test_*.py", "result": "seis capturas de 1920 px con el mismo contenido que las anteriores; sin rutas ni nombres personales; validador y pruebas Python en verde", "candidate": "sha256:4e93999e957cafca9ecb73ab465255b87b67154b72ee13e3132e6875863b7c25"}
- **Blocker:** none
