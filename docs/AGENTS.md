# Roles y contratos del perfil Codex

El agente principal lee el bloque de Chuli en el `AGENTS.md` del perfil. Puede trabajar en línea y delegar en seis roles declarados en TOML. Codex determina qué roles y modelos están efectivamente disponibles en la sesión.

| Rol | Modelo declarado | Esfuerzo | Resultado |
| --- | --- | --- | --- |
| Orquestador | gpt-6.3-astra (recomendado) | medium | Enrutamiento EWP, autoridad, continuidad y cierre |
| [chuli_explorer](../agents/chuli_explorer.toml) | gpt-6.2-sol | medium | Mapa de código y contratos con referencias; solicita sandbox de lectura |
| [chuli_worker](../agents/chuli_worker.toml) | gpt-6.2-sol | medium | Unidad autorizada con regresiones, verificación y reversión acotada |
| [solution_architect](../agents/solution_architect.toml) | gpt-6.3-astra | high | Alternativas, restricciones y decisiones pendientes |
| [product_designer](../agents/product_designer.toml) | gpt-6.2-sol | medium | Flujos, estados, identidad y accesibilidad |
| [test_engineer](../agents/test_engineer.toml) | gpt-6.2-sol | medium | Pruebas vinculadas con aceptación y riesgo |
| [quality_reviewer](../agents/quality_reviewer.toml) | gpt-6.2-sol | high | Revisión de un candidato fijo con evidencia independiente |

## Contrato de una delegación

La complejidad elige la ruta y un motivo concreto habilita cada especialista. [MRP](protocols/MRP.md) contiene esos motivos, el formato del encargo y el de la devolución. `quality_reviewer` aplica el método de [verificación independiente](protocols/VERIFICATION.md). El orquestador conserva la conversación de producto, escribe el tablero y es quien consulta a la persona antes de desarrollar, según [Requisitos](protocols/REQUIREMENTS.md). Los seis especialistas devuelven sus «Dudas y supuestos» y no los resuelven. Si el cliente carece de delegación, puede hacer trabajo autorizado en línea y dejar pendiente lo que requiera independencia.

No cambies los nombres de los dos roles `chuli_*` por `explorer` o `worker` nativos. Esos alias pueden corresponder a otros modelos o no existir. Los archivos de rol expresan los valores pedidos. Para afirmar que el cliente los honró hay que observar una sesión.

## Adaptación multi-cliente y presets (v2.0)

El catálogo [`config/models.json`](../config/models.json) y `scripts/client_targets.py` proyectan estos mismos siete roles hacia tres clientes:

- **OpenAI Codex (`codex`):** genera `agents/*.toml` y actualiza `model` / `model_reasoning_effort` en `config.toml` (presets `codex-balanced`, `codex-astra-max`, `codex-fast`).
- **Claude Code (`claude`):** genera `.claude/agents/*.md` con frontmatter YAML (`model`, `effort`, `tools`, `disallowedTools`) y actualiza `.claude/settings.json` (presets `claude-balanced`, `claude-fable-max`, `claude-fast`).
- **Google Antigravity CLI (`agy`):** empaqueta `.gemini/config/plugins/chuli/` (`plugin.json`, `rules/AGENTS.md`, `agents/*.md` con `subagent: true`, `mainAgent: false`, `model` mapeado al tier AGY `pro`/`flash`/`flash_lite`/`inherit` y `tools` nativas) y sincroniza `.gemini/antigravity-cli/settings.json` (o `settings.json` en perfiles aislados) con el formato `"Orchestrator (Neon)"` / `"Gemini Neon (High)"` (presets `agy-balanced`, `agy-neon`, `agy-carbon-max`, `agy-hydrogen-fast`).

También podés personalizar modelo y esfuerzo rol por rol o guardar perfiles propios desde la pantalla `Perfiles de AI` (`M`) de la TUI o mediante `--preset` y `--role <rol>=<modelo>[:<esfuerzo>]`.

## Procedimientos

El [catálogo de skills](protocols/SKILLS.md) identifica las cinco nativas y las 20 importadas, su runtime y requisitos. El [protocolo ODD](protocols/ODD.md) describe cómo combinar las decisiones del orquestador, TDD y la revisión según riesgo.
