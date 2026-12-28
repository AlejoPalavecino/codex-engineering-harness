<div align="center">

<img src="assets/brand/chuli-logo.png" width="740" alt="Chuli: una PC retro con monitor de fósforo verde y el nombre del proyecto en letras pixeladas">

# Chuli

**Un método de ingeniería para trabajar con agentes de código, y una app para seguir lo que hacen.**

Funciona sobre Codex, Claude Code y AGY CLI. Te ayuda a llegar de una idea a un cambio comprobado, y te explica mientras trabajan.

[Descargar](https://github.com/AlejoPalavecino/codex-engineering-harness/releases/latest) · [Qué es](#que-es) · [Instalación](#instalacion) · [La app](#app) · [Cómo trabaja](#como-trabaja) · [Componentes](#componentes) · [Documentación](#documentacion)

</div>

![Chuli App en Inicio: una tarea bloqueada que necesita atención, dos tableros en curso con su avance y las tareas que le tocan a la persona.](assets/screenshots/chuli-app-inicio.png)

<p align="center"><sub>Chuli App con un proyecto de ejemplo: qué necesita tu atención, qué está en curso y qué te toca.</sub></p>

<a name="que-es"></a>

## 00 · Qué es Chuli

Un agente de código escribe rápido. Lo difícil es que entienda qué querés, no se vaya de alcance, pruebe lo que hizo y deje algo que puedas retomar mañana. Chuli se ocupa de esa parte.

No es otro agente ni otro modelo: seguís usando el cliente y la cuenta que ya tenés. Chuli le suma una forma de trabajar.

![El Manager o la app instalan el mismo perfil. El perfil orienta a tu cliente, que trabaja en tu proyecto. La app también muestra lo que hay en el proyecto.](assets/diagrams/chuli-architecture.svg)

| Pieza | Qué hace |
| --- | --- |
| **Perfil** | Las instrucciones, seis especialistas y 25 skills que se instalan en tu cliente. Es lo que cambia cómo trabaja |
| **Manager** · `chuli` | Instala, actualiza, verifica y revierte el perfil desde la terminal. Configura modelos, integraciones y skills |
| **App** · `chuli-app` | Muestra documentos, tableros, PR y decisiones de tus proyectos, y abre sesiones de agente. También instala el perfil |

**¿Hacen falta el Manager y la app?** No, alcanza con uno. Si preferís la terminal, usá el Manager; si querés ver el trabajo en una ventana, la app. Si instalás los dos, administran el mismo perfil.

Las decisiones y el seguimiento quedan en tu repositorio, no en un servicio de Chuli.

<a name="instalacion"></a>

## 01 · Encendé el equipo

Necesitás un cliente compatible, **Python 3.11 o posterior** y **PowerShell** (`pwsh` en Linux y macOS). Después elegí un camino.

### Con la app

**1.** En Windows, descargá `install-chuli-app-windows.ps1` de la [última release](https://github.com/AlejoPalavecino/codex-engineering-harness/releases/latest) y ejecutalo desde la carpeta donde quedó. Sin `-Apply` sólo muestra qué va a hacer.

```powershell
powershell -ExecutionPolicy Bypass -File .\install-chuli-app-windows.ps1 -Apply
```

En Linux y macOS, descomprimí el archivo de tu sistema y abrí `chuli-app`.

**2.** Si ninguna herramienta tiene Chuli, la primera vez te guía: elegís herramientas y modelos, revisás el plan y confirmás.

La app no está firmada, así que Windows o macOS pueden mostrar una advertencia. Antes de abrirla, [compará la suma publicada](docs/APP.md#descargar-y-abrir); el instalador de Windows lo hace por vos.

### Con la terminal

**1.** Instalá el Manager. Con Go 1.26 o posterior:

```sh
go install github.com/AlejoPalavecino/codex-engineering-harness/v3/cmd/chuli@latest
```

Sin Go, descargá `install-chuli-windows.ps1` en Windows o el archivo de tu sistema desde la [última release](https://github.com/AlejoPalavecino/codex-engineering-harness/releases/latest).

**2.** Ejecutá `chuli`, elegí **Instalar**, marcá tus clientes y revisá el plan antes de confirmar.

![Menú del Manager en la terminal: instalar, actualizar, versiones, perfiles de AI, MCP y skills, junto al equipo de modelos activo.](assets/screenshots/chuli-manager-inicio.png)

También podés hacerlo por comandos. El primero muestra los cambios y el segundo los aplica con respaldo. Cambiá `claude` por `codex` o `agy`.

```sh
chuli --client claude install
chuli --client claude install --apply
```

### Empezá a trabajar

Abrí una sesión nueva de tu cliente en un proyecto y pedile algo concreto. [Dos ejemplos para probar](#probalo).

<details>
<summary><strong>Archivos para cada sistema</strong></summary>

| Tu equipo | Manager | App |
| --- | --- | --- |
| Windows x64 | `chuli_v<versión>_windows_amd64.zip` | `chuli-app_v<versión>_windows_amd64.zip` |
| Linux x64 | `chuli_v<versión>_linux_amd64.tar.gz` | `chuli-app_v<versión>_linux_amd64.tar.gz` |
| macOS ARM64 | `chuli_v<versión>_darwin_arm64.tar.gz` | `chuli-app_v<versión>_darwin_arm64.tar.gz` |

</details>

> **¿Venís de Chuli 2?** La ruta de Go pasó de `/v2` a `/v3`. Con la anterior, `@latest` se queda en 2.1.7. [Cómo actualizar](docs/releases/v3.0.0.md#actualizar-desde-2x)

> **¿Ya tenés un perfil personalizado?** Chuli conserva tus textos, permisos y skills, y te muestra qué va a cambiar. Reemplazar algo tuyo requiere una opción explícita. La [guía de instalación](docs/INSTALLATION.md) cubre personalizaciones, verificación y rollback.

<a name="app"></a>

## 02 · La app

### Seguí el trabajo

Cada tablero dice qué está hecho, qué falta, quién lo tiene y qué lo frena. Lo bloqueado aparece primero.

![Vista Tableros: tareas agrupadas por estado, con criterio de aceptación, responsable y motivo del bloqueo.](assets/screenshots/chuli-app-tableros.png)

### Abrí una sesión desde una tarea

La app abre Codex, Claude Code, AGY CLI o una shell en una terminal integrada, y muestra al lado los archivos que cambian. Las sesiones se abren desde la barra lateral, y podés ampliar la terminal o cambiar el tamaño de la letra.

![Vista Sesiones: una shell abierta para la tarea «Cancelar una reserva», con sus tres pruebas aprobadas, los dos archivos modificados al lado y las sesiones en la barra lateral.](assets/screenshots/chuli-app-sesiones.png)

Cada sesión usa su propia copia de trabajo de Git, así podés tener varias a la vez sin mezclar cambios. La app no desactiva las confirmaciones ni el sandbox del cliente.

![Cada sesión parte de tu rama en una copia propia, con su propia rama. Vos revisás el cambio y decidís si se integra.](assets/diagrams/chuli-sesiones.svg)

### Todas las vistas

| Vista | Qué te responde |
| --- | --- |
| **Inicio** | ¿Qué necesita mi atención, qué está en curso y qué me toca? |
| **Tableros** | ¿Qué está hecho, qué falta y con qué evidencia? |
| **Sesiones** | ¿Qué está haciendo cada agente y cuál espera una respuesta? |
| **GitHub** | ¿Qué PR e issues están abiertos? |
| **Entornos** | ¿Hasta dónde llegó cada PR: desarrollo, pruebas o producción? |
| **Documentos** | ¿Qué dice la documentación? Con índice, búsqueda y diagramas Mermaid |
| **Arquitectura** | ¿Qué se decidió, qué reemplazó a qué y cómo se ve? |
| **Trazabilidad** | ¿Qué requisito pidió este cambio y qué quedó sin conectar? |

Salvo **Sesiones**, las vistas de un proyecto son de sólo lectura. **Perfil de Chuli** cambia modelos, conecta servicios MCP y agrega skills, siempre con un plan que confirmás antes.

<details>
<summary><strong>Ver Arquitectura, Trazabilidad y Perfil</strong></summary>

**Arquitectura** muestra cada decisión con su motivo y la que reemplazó.

![Vista Arquitectura: la decisión de guardar las reservas en PostgreSQL, con la decisión anterior que reemplaza y su diagrama.](assets/screenshots/chuli-app-arquitectura.png)

**Trazabilidad** conecta cada historia con sus requisitos, sus tareas y su evidencia.

![Vista Trazabilidad: una épica con tres historias; la primera llega hasta una tarea terminada con evidencia vigente.](assets/screenshots/chuli-app-trazabilidad.png)

**Perfil de Chuli** asigna un modelo y un esfuerzo a cada rol.

![Vista Perfil de Chuli: pestaña de Claude Code con el modelo y el esfuerzo de los siete roles.](assets/screenshots/chuli-app-perfil.png)

</details>

[Requisitos, uso y límites de la app](docs/APP.md)

<a name="como-trabaja"></a>

## 03 · Del pedido al resultado

Hablás con un **orquestador**. Revisa el contexto, elige cuánto proceso necesita el pedido y explica en español argentino, primero en palabras cotidianas.

![Para entender, investiga y explica. Un cambio trivial lo hace y lo prueba. Para todo lo demás, consulta supuestos y dudas, documenta requisitos y diagramas, y con tu OK construye tarea por tarea. Las tres rutas terminan en un resultado que dice qué se probó y qué falta.](assets/diagrams/chuli-workflow.svg)

| Vos necesitás… | Chuli trabaja así |
| --- | --- |
| Entender código o evaluar una idea | Investiga y explica con referencias, sin tocar nada |
| Un cambio trivial: exacto, sin dudas y sin tocar negocio, datos ni permisos | Lo hace, lo comprueba y te cuenta qué eligió |
| Construir o cambiar una funcionalidad | Te muestra supuestos y dudas, actualiza requisitos y diagramas, y espera tu OK antes de programar |
| Diseñar una interfaz | Parte de la tarea de la persona, define estados y prueba la interacción |

Tres reglas sostienen el resto:

- **No da nada por cierto.** Lo que no está escrito ni dijiste vos es un supuesto o una pregunta, y te lo muestra antes de programar. La [guía de requisitos](docs/protocols/REQUIREMENTS.md) trae un ejemplo.
- **El riesgo no depende del tamaño.** Una línea que toca permisos puede necesitar una revisión independiente.
- **Vos autorizás lo que sale de tu máquina.** Publicar, integrar o desplegar siempre requiere tu permiso.

### Terminado significa comprobado

En un trabajo con tablero, una tarea no se cierra porque el agente diga que está lista. Se cierra con el comando que la probó, su resultado y una huella de los archivos.

![Criterio, cambio, comprobación y tarea terminada con evidencia. Si los archivos cambian, la evidencia vence y se vuelve a comprobar.](assets/diagrams/chuli-odd.svg)

<a name="probalo"></a>

### Probalo con un pedido real

> «Explicame cómo funciona este módulo y dónde se comprueban los permisos. Por ahora, solo investigá».

> «Quiero agregar reservas de equipos. Primero definamos qué puede hacer cada persona y cómo se cancela una reserva».

[Rutas de trabajo](docs/protocols/EWP.md) · [Unidades y evidencia](docs/protocols/ODD.md) · [Seguimiento en tableros](docs/protocols/TTP.md)

<a name="componentes"></a>

## 04 · Debajo del gabinete

### Especialistas

El orquestador trabaja en línea por defecto. Suma un especialista cuando hay un motivo concreto:

| Especialista | Entra cuando |
| --- | --- |
| Exploración · `chuli_explorer` | Hace falta un mapa del código para decidir |
| Implementación · `chuli_worker` | Hay unidades independientes que pueden avanzar en paralelo |
| Arquitectura · `solution_architect` | Queda abierta una decisión técnica costosa de revertir |
| Producto · `product_designer` | Hay un flujo nuevo o un rediseño sin experiencia acordada |
| Pruebas · `test_engineer` | La aceptación debe escribirse sin ver la implementación |
| Revisión · `quality_reviewer` | Se puede nombrar un riesgo: datos, permisos, contratos o concurrencia |

[Motivos, encargo y devolución](docs/protocols/MRP.md) · [Contratos de cada rol](docs/AGENTS.md)

### Modelos por cliente

La opción **Equilibrado** parte de estas asignaciones. Podés cambiar cada rol antes de aplicar.

| Rol | Codex | Claude Code | AGY CLI |
| --- | --- | --- | --- |
| Orquestación | GPT-6.3 Astra · medium | Opus · medium | Orchestrator (Neon) |
| Exploración | GPT-6.2 Sol · medium | Haiku · low | flash_lite |
| Implementación y diseño UX | GPT-6.2 Sol · medium | Sonnet · medium | pro |
| Arquitectura | GPT-6.3 Astra · high | Opus · high | pro |
| Pruebas | GPT-6.2 Sol · medium | Sonnet · medium | flash |
| Revisión | GPT-6.2 Sol · high | Opus · high | pro |

La disponibilidad depende de tu cliente y tu cuenta. [Configuración de modelos](docs/TUI.md)

### Skills

Un especialista define **de qué se ocupa** un agente; una skill, **cómo encarar** una tarea. Hay **25 skills**: cinco propias, 18 de Gentle AI v4.4.0, Diagram Design 2.6 y Frontend Design.

| Skill propia | Pregunta que ayuda a resolver |
| --- | --- |
| [`harness-discovery`](skills/harness-discovery/SKILL.md) | ¿Qué necesita la persona y qué falta decidir? |
| [`harness-architecture`](skills/harness-architecture/SKILL.md) | ¿Qué solución técnica encaja con el proyecto? |
| [`harness-ux-ui`](skills/harness-ux-ui/SKILL.md) | ¿Cómo completa su tarea una persona y cómo se recupera de errores? |
| [`harness-specification`](skills/harness-specification/SKILL.md) | ¿Qué significa terminado y cómo se divide el trabajo? |
| [`harness-tdd-qa`](skills/harness-tdd-qa/SKILL.md) | ¿Qué evidencia necesitamos para comprobar el cambio? |

[Catálogo y condiciones](docs/protocols/SKILLS.md) · [Procedencia y licencias](THIRD_PARTY_NOTICES.md)

### Memoria, integraciones y controles

| Opcional | Para qué |
| --- | --- |
| **Engram** | Recordar entre sesiones lo que costaría reconstruir. [Cuándo consultar y guardar](docs/protocols/MEMORY.md) |
| **Context7 · Exa · GitHub · Egolite** | Documentación de librerías, investigación, PR e inspección en navegador. [Asistente](docs/TUI.md#asistente-de-integraciones) |
| **Permisos, hooks y sandbox** | Controles reales por proyecto. Chuli explica cómo, no los cambia por vos. [Guía](docs/protocols/CONTROLS.md) |

Una instrucción orienta al agente; no es un permiso. Para impedir algo irreversible hace falta un control del cliente o del servidor.

<a name="documentacion"></a>

## 05 · El manual

| Quiero… | Abrí… |
| --- | --- |
| Instalar, actualizar o volver atrás | [Instalación](docs/INSTALLATION.md) |
| Operar el Manager y su CLI | [Manager](docs/TUI.md) |
| Usar o compilar la app | [Chuli App](docs/APP.md) |
| Ver qué cambió | [Release 3.1.0](docs/releases/v3.1.0.md) · [Changelog](CHANGELOG.md) |
| Entender las decisiones del producto | [Trayectoria y roadmap](docs/ROADMAP.md) |
| Revisar pruebas y límites de evidencia | [Verificación](docs/TESTING.md) · [Evaluación conductual](docs/EVALUATION.md) |
| Operar y evaluar una entrega | [Operación y evolución](docs/protocols/OPERATIONS.md) |
| Contribuir o informar un problema | [Contribuciones](CONTRIBUTING.md) · [Seguridad](SECURITY.md) |

---

<p align="center"><strong>Estética de otra época. Decisiones y evidencia en tu proyecto.</strong><br><a href="docs/BRAND.md">Identidad de Chuli</a> · <a href="LICENSE">Licencia</a></p>
