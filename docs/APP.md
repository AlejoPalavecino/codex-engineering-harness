# Chuli App

App de escritorio para seguir varios proyectos: documentación, tableros TTP, GitHub, trazabilidad, entornos, arquitectura y sesiones de agente. Todavía no se distribuye en las releases: se compila desde el código. El Manager (`chuli`) no la instala.

## Compilar

Necesitás Git, Go 1.26 o posterior y Node 24.

| Sistema | Además | Compilación de Go |
| --- | --- | --- |
| Windows | WebView2 | `go build -trimpath -o chuli-app.exe .` |
| Linux | GTK 4 y WebKitGTK 6 (`pkg-config libgtk-4-dev libwebkitgtk-6.0-dev libx11-dev` en Ubuntu) | `go build -trimpath -o chuli-app .` |
| macOS | Xcode Command Line Tools | `go build -trimpath -o chuli-app .` |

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
