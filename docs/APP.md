# Chuli App

App de escritorio para seguir varios proyectos: documentación, tableros TTP, GitHub, trazabilidad, entornos, arquitectura y sesiones de agente. El Manager (`chuli`) no la instala ni la actualiza: se descarga aparte.

## Descargar y abrir

1. Descargá `chuli-app_v<versión>_<sistema>` desde la [última release](https://github.com/AlejoPalavecino/codex-engineering-harness/releases/latest) y compará su SHA-256 con `SHA256SUMS.txt`.
2. Descomprimilo en una carpeta tuya y ejecutá `chuli-app.exe` en Windows o `./chuli-app` en Linux y macOS.
3. Elegí **Agregar proyecto** y seleccioná la carpeta de un repositorio.

| Sistema | Necesita |
| --- | --- |
| Windows x64 | WebView2, incluido en Windows 11 |
| Linux x64 | GTK 4, WebKitGTK 6 y glibc 2.38 o posterior (Ubuntu 24.04 o equivalente) |
| macOS ARM64 | Permitir la app en Privacidad y seguridad si el sistema la bloquea |

La app no está firmada. Si el sistema muestra una advertencia, abrila sólo cuando la suma coincida con la publicada. Para actualizarla, reemplazá el ejecutable: tus proyectos y sesiones se guardan aparte.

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

La lista de proyectos se guarda en tu perfil. Para usar otra, definí `CHULI_APP_PROJECTS` con la ruta de un archivo descartable antes de abrir la app. `CHULI_APP_SESSIONS` (archivo) y `CHULI_APP_WORKTREES` (carpeta) hacen lo mismo con las sesiones. Las sesiones de agente crean worktrees y ramas `chuli/<nombre>` en el proyecto elegido: probalas sobre un clon.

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
