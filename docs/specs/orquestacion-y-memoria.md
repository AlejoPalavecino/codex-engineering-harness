# Orquestación por complejidad y memoria útil

## Decisión aprobada

El 2026-12-22 el usuario pidió mejorar la orquestación conservando ODD y TDD, sin un SDD obligatorio, y perfeccionar el uso de Engram en Codex, Claude Code y AGY CLI. Eligió:

1. La complejidad elige la ruta y un motivo concreto habilita cada especialista.
2. El bloque de memoria de Gentle AI se conserva por defecto y se informa. Una opción explícita lo reemplaza, con respaldo y rollback.
3. Los controles exclusivos de un cliente se distribuyen como guía. El instalador no cambia permisos ni hooks.
4. La entrega llega hasta los PR, sin merge ni release.

## Fuentes y qué se tomó

| Fuente | Se incorpora | Queda afuera |
| --- | --- | --- |
| [Rethinking Claude Code best practices](https://claude.dev/blog/rethinking-claude-code-best-practices/), 2026-12-16 | Instrucciones breves con su motivo, aceptación escrita antes del código, revisor distinto del autor, controles reales para lo irreversible | Sesiones en la nube y funciones beta. El artículo no trata memoria persistente |
| [Gentle AI](https://github.com/Gentleman-Programming/gentle-ai/tree/1f40e2392d532349cc6077df6b090aab8a60e036), commit `1f40e23` | Motivos para delegar, formato de devolución, límite de correcciones y método de verificación | Su CLI, los recibos RDD, el registro `.atl` y la resincronización de las 18 skills, que pisaría las adaptaciones de Chuli |
| Engram 3.7.2, instrucciones de su servidor MCP | Guardar conclusiones durables y agrupadas; resumen sólo en un cierre significativo | Guardar cada evento y resumir en cada «listo» |

Gentle AI tampoco usa un SDD obligatorio en esa revisión. Su regla de no delegar «nunca por complejidad» se adaptó a la decisión 1.

## Aceptación

| ID | Resultado observable | Comprobación |
| --- | --- | --- |
| OM-01 | Los tres clientes reciben los mismos motivos de delegación y ven el modelo configurado de cada especialista. | Automática |
| OM-02 | Si la tabla de roles pierde un especialista, el render falla en lugar de instalar un perfil incompleto. | Automática |
| OM-03 | Un R1 claro se resuelve en línea aunque toque varios archivos. | O-01 |
| OM-04 | Un riesgo con nombre recibe revisión independiente aunque el cambio sea de una línea. | O-02 |
| OM-05 | Una decisión técnica abierta se consulta antes de implementar. | O-03 |
| OM-06 | La guía de memoria se instala en los tres clientes y define cuándo consultar, guardar y resumir. | Automática y O-04 a O-06 |
| OM-07 | Sin la opción explícita, el bloque ajeno de memoria conserva sus bytes y la vista previa informa la duplicación. | Automática |
| OM-08 | Con la opción, se retira sólo ese bloque y el rollback restaura el archivo original. | Automática |
| OM-09 | El instalador no modifica permisos, hooks ni archivos fuera del perfil para aplicar esta entrega. | Automática e inspección |

Los escenarios O-01 a O-06 están en la [evaluación](../evaluations/orquestacion-y-memoria.md).

## Diseño

- `config/AGENTS.md` conserva las reglas que se necesitan siempre. El detalle vive en `docs/protocols/`, que se instala igual en los tres clientes y se lee a pedido.
- El modelo de cada rol se inserta leyendo la tabla del orquestador. Antes dependía de un texto idéntico y una edición lo borraba en silencio.
- El orquestador es el único que consulta y escribe memoria. Varios escritores duplicarían recuerdos. En los especialistas que escriben es una instrucción, no un permiso: el cliente puede exponerles las herramientas de Engram.

## Límites, riesgos y reversión

- En AGY CLI, Gentle AI guarda su bloque en `~/.gemini/GEMINI.md`, que también usa Gemini CLI y está fuera del perfil administrado. Chuli lo informa y no lo edita.
- Las reglas escritas orientan al modelo; no son permisos. Su efecto necesita sesiones observadas.
- El riesgo principal es delegar de menos en trabajo delicado. Por eso el riesgo C tiene su propio motivo, independiente del tamaño.
- Para revertir el código se revierten los commits. Un perfil instalado vuelve atrás con `chuli rollback`.
