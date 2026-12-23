<div align="center">

<img src="assets/brand/chuli-logo.png" width="740" alt="Chuli: una PC retro con monitor de fósforo verde y el nombre del proyecto en letras pixeladas">

# Chuli

**Un método de ingeniería para trabajar con agentes de código, y una app para seguir lo que hacen.**

Funciona sobre Codex, Claude Code y AGY CLI. Te ayuda a llegar de una idea a un cambio comprobado, y te explica mientras trabajan.

[Descargar](https://github.com/AlejoPalavecino/codex-engineering-harness/releases/latest) · [Qué es](#que-es) · [Instalación](#instalacion) · [La app](#app) · [Cómo trabaja](#como-trabaja) · [Componentes](#componentes) · [Documentación](#documentacion)

</div>

---

<a name="que-es"></a>

## 00 · Qué es Chuli

Un agente de código escribe rápido. Lo difícil es que entienda qué querés, no se vaya de alcance, pruebe lo que hizo y deje algo que puedas retomar mañana. Chuli se ocupa de esa parte.

No es otro agente ni otro modelo: seguís usando el cliente y la cuenta que ya tenés. Chuli le suma una forma de trabajar.

| Pieza | Qué hace | Cuándo la usás |
| --- | --- | --- |
| **Perfil** | Instrucciones, seis especialistas y 25 skills que se instalan en tu cliente | Siempre: cada sesión nueva trabaja con estas reglas |
| **Manager** · `chuli` | Instala, actualiza, verifica y revierte el perfil. Configura modelos, integraciones y skills | Al instalar o cambiar algo |
| **App** · `chuli-app` | Muestra documentos, tableros, PR y decisiones de tus proyectos, y abre sesiones de agente | Para seguir el trabajo; es opcional |

![El Manager instala el perfil del cliente elegido; Codex, Claude Code o AGY CLI lo usan para trabajar sobre tu proyecto y conservar evidencia en Git.](assets/diagrams/chuli-architecture.svg)

El diagrama muestra el camino del perfil. La app lee esos mismos proyectos y puede administrar el perfil con los mismos pasos que el Manager. Las decisiones y el seguimiento quedan en tu repositorio, no en un servicio de Chuli.

<a name="instalacion"></a>

## 01 · Encendé el equipo

Necesitás un cliente compatible, **Python 3.11 o posterior** y **PowerShell** (`pwsh` en Linux y macOS).

**1. Instalá el Manager.** Con Go 1.26 o posterior:

```sh
go install github.com/AlejoPalavecino/codex-engineering-harness/v3/cmd/chuli@latest
```

Sin Go, descargá `install-chuli-windows.ps1` en Windows o el archivo de tu sistema desde la [última release](https://github.com/AlejoPalavecino/codex-engineering-harness/releases/latest).

**2. Instalá el perfil.** Ejecutá `chuli`, elegí **Instalar**, marcá tus clientes y revisá el plan antes de confirmar. También podés hacerlo por comandos:

```sh
chuli --client claude install
chuli --client claude install --apply
```

El primero muestra los cambios y el segundo los aplica con respaldo. Cambiá `claude` por `codex` o `agy`.

**3. Abrí una sesión nueva** de tu cliente en un proyecto y pedile algo concreto.

| Tu equipo | Manager | App |
| --- | --- | --- |
| Windows x64 | `chuli_v<versión>_windows_amd64.zip` | `chuli-app_v<versión>_windows_amd64.zip` |
| Linux x64 | `chuli_v<versión>_linux_amd64.tar.gz` | `chuli-app_v<versión>_linux_amd64.tar.gz` |
| macOS ARM64 | `chuli_v<versión>_darwin_arm64.tar.gz` | `chuli-app_v<versión>_darwin_arm64.tar.gz` |

> **¿Venís de Chuli 2?** La ruta de Go pasó de `/v2` a `/v3`. Con la anterior, `@latest` se queda en 2.1.7. [Cómo actualizar](docs/releases/v3.0.0.md#actualizar-desde-2x)

> **¿Ya tenés un perfil personalizado?** Chuli conserva tus textos, permisos y skills, y te muestra qué va a cambiar. Reemplazar algo tuyo requiere una opción explícita. La [guía de instalación](docs/INSTALLATION.md) cubre personalizaciones, verificación y rollback.

<a name="app"></a>

## 02 · La app

![Chuli App en la vista Tableros: tareas agrupadas por estado, con lo bloqueado primero, y la opción de trabajar cada una en una sesión.](assets/screenshots/chuli-app-tableros.png)

| Vista | Qué te responde |
| --- | --- |
| **Inicio** | ¿Qué necesita mi atención, qué está en curso y qué me toca? |
| **Documentos** | ¿Qué dice la documentación? Con índice, búsqueda y diagramas Mermaid |
| **Tableros** | ¿Qué está hecho, qué falta y con qué evidencia? |
| **GitHub** | ¿Qué PR e issues están abiertos? |
| **Trazabilidad** | ¿Qué requisito pidió este cambio y qué quedó sin conectar? |
| **Arquitectura** | ¿Qué se decidió, qué reemplazó a qué y cómo se ve? |
| **Entornos** | ¿Hasta dónde llegó cada PR: desarrollo, pruebas o producción? |
| **Sesiones** | ¿Qué está haciendo cada agente y cuál espera una respuesta? |

Las siete primeras son de sólo lectura. **Sesiones** abre Codex, Claude Code, AGY CLI o una shell en una terminal integrada, cada una con su propia copia de trabajo de Git para no pisar tu rama; también se puede empezar desde una tarea del tablero. No desactiva las confirmaciones ni el sandbox del cliente.

**Perfil de Chuli** cambia los modelos de cada rol, conecta servicios MCP y agrega skills, siempre con un plan que confirmás antes.

En Windows, `install-chuli-app-windows.ps1` la instala y la actualiza. En otros sistemas, descomprimí el archivo y abrí `chuli-app`. La app no está firmada, así que Windows o macOS pueden mostrar una advertencia. [Requisitos, límites y compilación](docs/APP.md)

<a name="como-trabaja"></a>

## 03 · Del pedido al resultado

Hablás con un **orquestador**. Revisa el contexto, elige cuánto proceso necesita el pedido y explica en español argentino, primero en palabras cotidianas.

![Una consulta se investiga; un cambio entendido y autorizado se implementa y prueba; una funcionalidad necesita acuerdos antes de construir. Todas las rutas entregan evidencia y límites.](assets/diagrams/chuli-workflow.svg)

| Vos necesitás… | Chuli trabaja así |
| --- | --- |
| Entender código o evaluar una idea | Investiga y explica con referencias, sin tocar nada |
| Corregir algo puntual | Hace el cambio autorizado y lo comprueba, sin documentos de más |
| Construir una funcionalidad | Aclara lo que falta decidir, propone el diseño y sigue el trabajo en un tablero |
| Diseñar una interfaz | Parte de la tarea de la persona, define estados y prueba la interacción |

Tres reglas sostienen el resto:

- **Pregunta sólo lo que cambia el resultado.** Los detalles técnicos reversibles los resuelve dentro de lo autorizado.
- **El riesgo no depende del tamaño.** Una línea que toca permisos puede necesitar una revisión independiente.
- **Terminado significa comprobado.** El cierre dice qué cambió, cómo se probó y qué quedó sin verificar. Publicar, integrar o desplegar siempre requiere tu autorización.

### Probalo con un pedido real

> «Explicame cómo funciona este módulo y dónde se comprueban los permisos. Por ahora, solo investigá».

> «Quiero agregar reservas de equipos. Primero definamos qué puede hacer cada persona y cómo se cancela una reserva».

[Rutas de trabajo](docs/protocols/EWP.md) · [Unidades y evidencia](docs/protocols/ODD.md) · [Seguimiento en tableros](docs/protocols/TTP.md) · [Fuente del diagrama](assets/diagrams/chuli-workflow.html)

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
| Orquestación | GPT-6.2 Astra · medium | Opus · medium | Orchestrator (Neon) |
| Exploración | GPT-6.2 Sol · medium | Haiku · low | flash_lite |
| Implementación y diseño UX | GPT-6.2 Sol · medium | Sonnet · medium | pro |
| Arquitectura | GPT-6.2 Astra · high | Opus · high | pro |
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
