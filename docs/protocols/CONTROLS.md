# Controles por proyecto

Una regla en `AGENTS.md` o `CLAUDE.md` orienta al agente, que puede olvidarla. Un permiso, un hook o una regla de rama actúa aunque el agente se equivoque. Esta guía ayuda a elegir cuál agregar en un proyecto y qué no cubre.

**Chuli no activa nada de esto.** Cambiar permisos o hooks requiere el pedido de la persona para ese proyecto. Datos de los clientes consultados en su documentación oficial el 2026-12-22; no se ejecutaron en cada versión. Comprobalos en la tuya antes de confiar en ellos.

## Elegir el control

Empezá por el daño que querés evitar, no por la herramienta.

| Riesgo | Control más firme | Complemento local |
| --- | --- | --- |
| Integrar código sin revisar o con pruebas rotas | Regla de rama con checks y revisión obligatorios | Comando único de comprobación |
| Publicar o desplegar por accidente | Credenciales y aprobación fuera del equipo del agente | Regla que deniega el comando |
| Leer secretos | No tenerlos en la carpeta de trabajo | Denegar lectura y usar sandbox |
| Que el implementador ajuste las pruebas de aceptación | Revisión obligatoria de esa carpeta, por ejemplo con CODEOWNERS | Denegar su edición |
| Dar por terminado algo sin comprobar | Check requerido en CI | Hook al terminar el turno |

Si el repositorio es personal y el daño se revierte con Git, puede alcanzar con el comando de comprobación.

## Un comando para comprobar todo

Reuní formato, análisis y pruebas en un único comando del proyecto que termine con código distinto de cero ante un fallo. Usalo igual en local, en CI y en el hook. Así «está probado» significa siempre lo mismo.

## Qué ofrece cada cliente

| | Codex | Claude Code | AGY CLI |
| --- | --- | --- | --- |
| Reglas por proyecto | `.codex/rules/*.rules`, experimental | `permissions` en `.claude/settings.json` | Alcance Project desde `/permissions` |
| Hooks por proyecto | `.codex/hooks.json` | `hooks` en `.claude/settings.json` | `.agents/hooks.json` |
| Condición | Proyecto confiable; cada hook se aprueba y se vuelve a aprobar si cambia | `deny` rige sin aceptar la confianza; `allow` la necesita | Revisá con `/permissions` qué quedó activo |
| Hacer continuar al terminar | Código 2, o código 0 con `{"decision":"block","reason":"…"}` | Código 2 | Código 0 con `{"decision":"continue"}` |
| Sandbox en Windows nativo | Sí, con variantes de distinta fuerza | No para Bash; requiere WSL2 | Windows 11 24H2 actualizado; apagado salvo en modo `auto` |

Fuentes: Codex [reglas](https://learn.chatgpt.com/docs/agent-configuration/rules), [hooks](https://learn.chatgpt.com/docs/hooks) y [Windows](https://learn.chatgpt.com/docs/windows/windows-sandbox); Claude Code [permisos](https://code.claude.com/docs/en/permissions), [hooks](https://code.claude.com/docs/en/hooks) y [sandbox](https://code.claude.com/docs/en/sandboxing); AGY [permisos](https://antigravity.google/docs/permissions/?tab=cli), [hooks](https://antigravity.google/docs/hooks/) y [sandbox](https://antigravity.google/docs/sandbox/?tab=cli).

**No copies un hook de un cliente a otro.** El código 2 hace continuar a Codex y Claude Code. En AGY, un código distinto de cero, un timeout o un JSON inválido dejan pasar la acción.

## Ejemplo: proteger la aceptación en Claude Code

Este fragmento va en el `.claude/settings.json` del proyecto. Sirve después de que otra persona o sesión haya escrito y aprobado las pruebas:

```json
{
  "permissions": {
    "deny": [
      "Edit(/tests/acceptance/**)",
      "Bash(git push --force *)"
    ]
  }
}
```

Combinalo con lo que ya tenga el archivo. Evitá permisos amplios como `Bash(git push *)`: también autorizan destinos y opciones que no pensaste.

## Hook al terminar

Hacé que ejecute el comando de comprobación y devuelva la causa del fallo en pocas líneas. Antes de activarlo:

- Poné un límite de intentos propio. Un fallo que el agente no puede arreglar no debe dejarlo dando vueltas. Codex y Claude Code informan `stop_hook_active`; AGY, `continuationActive`.
- Usá una comprobación rápida. Una suite larga en cada turno termina desactivada.
- En Windows, comprobá qué consola lo ejecuta. AGY usa `cmd.exe`, así que un `.sh` no corre. Codex admite `commandWindows`.
- Revisá el script como cualquier código: corre con los permisos de tu usuario.

## Límites

- Una regla de comando compara texto. Un script, un alias u otra forma de escribirlo puede esquivarla.
- En Claude Code, denegar `Read` o `Edit` no cubre un programa de Python o Node que abra el archivo, ni una búsqueda recursiva sobre la carpeta.
- En AGY sobre PowerShell o cmd, `command(...)` compara la línea completa. Para subcomandos hace falta `regex:`.
- El sandbox local no limita lo que haga un servidor MCP con credenciales propias.

Por eso lo irreversible se protege también del lado del servidor.

## Comprobar y revertir

1. Guardá una copia del archivo de configuración o hacé el cambio en un commit propio.
2. Probá el caso prohibido con algo inofensivo y confirmá que se rechaza. En Codex, `codex execpolicy check` evalúa una regla sin ejecutar el comando.
3. Probá que una tarea normal sigue funcionando.
4. Para un hook, provocá un fallo y confirmá que el agente continúa y que el límite de intentos corta.
5. Registrá en el PR qué se probó, en qué cliente y versión. Para volver atrás, revertí ese commit.

Un control que nadie probó con un caso prohibido no cuenta como aislamiento en [ASEP](ASEP.md).
