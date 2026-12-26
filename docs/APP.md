# Chuli App

App de escritorio para seguir varios proyectos: documentación, tableros TTP, GitHub, trazabilidad, entornos, arquitectura y sesiones de agente. El Manager (`chuli`) no la instala ni la actualiza: se descarga aparte.

## Instalar en Windows

Descargá `install-chuli-app-windows.ps1` desde la [última release](https://github.com/AlejoPalavecino/codex-engineering-harness/releases/latest). Sin `-Apply` sólo muestra qué va a hacer.

```powershell
powershell -ExecutionPolicy Bypass -File .\install-chuli-app-windows.ps1 -Apply
```

Comprueba la suma publicada, instala en `%LOCALAPPDATA%\Programs\ChuliApp` y crea el acceso directo en el menú Inicio. No necesita permisos de administrador. Con la app cerrada, el mismo comando la actualiza; con `-Uninstall -Apply` la quita y conserva tus proyectos, sesiones y worktrees.

Está disponible desde la 3.1.0. En otros sistemas, o con una versión anterior, descargala a mano.

## Descargar y abrir

1. Descargá `chuli-app_v<versión>_<sistema>` desde la [última release](https://github.com/AlejoPalavecino/codex-engineering-harness/releases/latest) y compará su SHA-256 con `SHA256SUMS.txt`.
2. Descomprimilo en una carpeta tuya y ejecutá `chuli-app.exe` en Windows o `./chuli-app` en Linux y macOS.
3. Si ninguna herramienta tiene Chuli, seguí la guía para instalarlo o elegí **Ahora no, ir a proyectos**.
4. Elegí **Agregar proyecto** y seleccioná la carpeta de un repositorio.

| Sistema | Necesita |
| --- | --- |
| Windows x64 | WebView2, incluido en Windows 11 |
| Linux x64 | GTK 4, WebKitGTK 6 y glibc 2.38 o posterior (Ubuntu 24.04 o equivalente) |
| macOS ARM64 | Permitir la app en Privacidad y seguridad si el sistema la bloquea |

La app no está firmada. Si el sistema muestra una advertencia, abrila sólo cuando la suma coincida con la publicada. Si la descargaste a mano, para actualizarla reemplazá el ejecutable: tus proyectos y sesiones se guardan aparte.

## Moverse por un proyecto

Un proyecto abre en **Inicio**: lo que espera tu respuesta o está bloqueado, los tableros activos, las sesiones, los pull requests abiertos y las etapas de cada cambio. Al volver a un proyecto que ya abriste, seguís en la última vista.

- El selector de arriba cambia de proyecto o agrega otro. **Quitar proyecto** está en Inicio.
- **Ctrl B** (Cmd B) contrae la barra lateral a íconos y la vuelve a abrir. Dentro de una terminal es **Ctrl Shift B**. Arrastrá su borde para cambiar el ancho. Con 1100 px o menos empieza contraída.
- **Sesiones** se despliega en la barra para abrir una sesión o crear otra. Con la barra contraída, se eligen desde el selector sobre la consola.
- **Ctrl K** (Cmd K en macOS) busca vistas, tareas, documentos y sesiones por nombre o ruta, no por contenido. Dentro de una terminal se abre con **Ctrl Shift K**.
- **Tableros** separa activos y terminados. Los activos se comprueban al entrar; un terminado, al abrirlo.
- **Ampliar** muestra un diagrama en toda la ventana. `+` y `-` cambian el zoom, `0` lo ajusta y Escape lo cierra.
- Inicio reutiliza por dos minutos lo leído de GitHub y de los entornos. **Actualizar** vuelve a consultarlo.

En una sesión podés repartir el espacio:

- Arrastrá el borde entre la consola y el panel **Plan | Archivos**, o enfocalo y usá las flechas. Doble clic o Enter vuelve al tamaño inicial. **Plan | Archivos** oculta el panel.
- `A−` y `A+`, o Ctrl y la rueda, cambian el tamaño de la letra.
- **Ampliar** deja sólo la consola; el mismo botón deshace el cambio.

La app recuerda los tamaños, no el modo ampliado. Ninguno de estos cambios reinicia la terminal.

En **Tableros**, «Trabajar en una sesión» crea una sesión para esa tarea. «Escribir el pedido» lo deja en la terminal del agente sin enviarlo. La sesión parte de un commit: si el tablero todavía no tiene commit, el agente no lo va a encontrar. **Inicio** compara el responsable de cada tarea (`Owner`) con el `user.name` de Git para mostrar qué te toca.

## Instalar y cambiar el equipo de modelos

Al abrir, la app consulta la última versión publicada en GitHub. Si la app o un perfil quedaron atrás, **Perfil de Chuli** lo marca y dice qué actualizar. La consulta es anónima y se apaga desde ahí. Una compilación local no conoce su versión, así que sólo compara los perfiles.

«Compartir o traer un equipo», en Perfil, copia los modelos de cada rol como texto para pasárselos a otra persona. Uno recibido sólo llena la grilla: todavía tenés que revisarlo y aplicarlo o guardarlo.

«Conexiones y skills», en Perfil, muestra a qué servicios MCP llega cada herramienta y qué skills tiene. Podés conectar las del catálogo de Chuli y agregar una skill desde una carpeta; antes de cambiar algo ves el plan. De las conexiones que no agregó Chuli sólo muestra el servidor o el programa, porque el resto puede contener claves. Para escribir una conexión a mano o quitar una skill, usá `chuli`.

La guía de primera vez y **Perfil de Chuli** usan el mismo instalador que `chuli`. Necesitan PowerShell y Python 3.11 o posterior.

- Elegís un equipo incluido, uno propio o el modelo y esfuerzo de cada rol. En AGY, los especialistas usan niveles (`pro`, `flash`, `flash_lite`, `inherit`).
- Nada cambia en la herramienta hasta que confirmás el plan. Un plan sin confirmar vence a los 15 minutos.
- **Revisar cambios** aplica modelos sobre la versión instalada. **Actualizar** cambia la versión y conserva los modelos.
- Con varias herramientas, la guía instala de a una. Si una falla, se detiene, conserva las que terminaron y permite reintentar el resto.
- **Revertir** recupera la instalación anterior de esa herramienta.
- Los perfiles propios se guardan en `chuli/ai-profiles.json`, dentro de tu carpeta de configuración, y también aparecen en el Manager.

La columna **Modelo configurado** muestra lo que Chuli registró al instalar. Una sesión puede usar otro modelo si lo cambiaste en la herramienta.

## Compilar

Necesitás Git, Go 1.26 o posterior y Node 24.

| Sistema | Además | Compilación de Go |
| --- | --- | --- |
| Windows | WebView2 | `go build -tags production -trimpath -ldflags="-H windowsgui" -o chuli-app.exe .` |
| Linux | GTK 4 y WebKitGTK 6 (`pkg-config libgtk-4-dev libwebkitgtk-6.0-dev libx11-dev` en Ubuntu) | `go build -tags production -trimpath -o chuli-app .` |
| macOS | Xcode Command Line Tools | `go build -tags production -trimpath -o chuli-app .` |

Primero se compila la interfaz, porque queda dentro del ejecutable:

```sh
cd app/frontend
npm ci
npm run build
cd ..
```

Después ejecutá, desde `app/`, la compilación de Go de tu sistema.

## Probar sin tocar tus datos

La lista de proyectos se guarda en tu perfil. Para usar otra, definí `CHULI_APP_PROJECTS` con la ruta de un archivo descartable antes de abrir la app. `CHULI_APP_SESSIONS` (archivo) y `CHULI_APP_WORKTREES` (carpeta) hacen lo mismo con las sesiones. Para probar la guía o Perfil, definí también `CODEX_HOME`, `CLAUDE_CONFIG_DIR` y `AGY_HOME` con carpetas descartables, y `APPDATA` en Windows (`XDG_CONFIG_HOME` en Linux, `HOME` en macOS) para los perfiles propios. Las sesiones de agente crean worktrees y ramas `chuli/<nombre>` en el proyecto elegido: probalas sobre un clon.

Python 3.11 o posterior habilita la validación de tableros; `gh` autenticado, las vistas que leen GitHub. Si faltan, la app explica la causa.

## Pruebas

```sh
cd app/frontend && npm test
```

```sh
cd app && go vet ./... && go test ./...
```

El backend compartido está en `internal/app` y se prueba desde la raíz con `go test ./internal/app`.

## Límites

- Las especificaciones y los recorridos de cada versión están en el [roadmap](ROADMAP.md).
- Iniciar una sesión en un proyecto ajeno puede ejecutar comandos definidos en su configuración de Git. Hacelo solo si confiás en su origen; el detalle está en [Seguridad](specs/chuli-app-v3.0.md#seguridad).
