"""Every client asks, documents and waits for approval before building."""
from pathlib import Path
import re
import sys
import unittest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "scripts"))
import client_targets as ct
import profile_resources as pr

CLIENTS = ("codex", "claude", "agy")
START = "### Consultá antes de desarrollar"
GUIDE = "harness/docs/protocols/REQUIREMENTS.md"


def read(relative: str) -> str:
    return (ROOT / relative).read_text(encoding="utf-8")


def rule(text: str) -> str:
    """The section that carries the rule, without client-specific roots."""
    body = text.split(START, 1)[1].split("\n## ", 1)[0]
    return re.sub(r"CODEX_HOME|CLAUDE_CONFIG_DIR|AGY_HOME", "<HOME>", body)


class ConsultBeforeBuild(unittest.TestCase):
    def test_the_three_clients_receive_the_same_rule(self):
        rendered = {}
        for client in CLIENTS:
            _, roles = ct.resolve_role_models(client)
            text = ct.render_orchestrator_body(client, roles).decode("utf-8")
            self.assertIn(START, text, client)
            rendered[client] = rule(text)
        self.assertEqual(len(set(rendered.values())), 1)

    def test_the_rule_orders_reading_asking_documenting_and_approval(self):
        body = rule(read("config/AGENTS.md"))
        steps = [body.index(step) for step in (
            "1. Leé", "2. Presentá un resumen", "3. Con las respuestas, actualizá requisitos y diagramas",
            "4. Esperá el OK")]
        self.assertEqual(steps, sorted(steps))
        for required in ("No des nada por cierto", "todas las ambigüedades", "Solo un cambio trivial va directo",
                         "No cierres una tarea con requisitos o diagramas desactualizados", "el silencio no", GUIDE):
            self.assertIn(required, body)

    def test_every_client_installs_the_requirements_guide(self):
        for client in CLIENTS:
            with self.subTest(client=client):
                self.assertEqual(pr.inventory(ROOT, client).get(GUIDE), "docs/protocols/REQUIREMENTS.md")

    def test_every_specialist_returns_doubts_and_assumptions(self):
        renderers = {"codex": ct.render_codex_agent, "claude": ct.render_claude_agent, "agy": ct.render_agy_agent}
        agents = ct.load_source_agents()
        self.assertEqual(len(agents), 6)
        for client, render in renderers.items():
            _, roles = ct.resolve_role_models(client)
            for name, agent in agents.items():
                with self.subTest(client=client, role=name):
                    text = render(agent, roles[name]["model"], roles[name]["effort"]).decode("utf-8")
                    self.assertIn("No des nada por cierto", text)
                    self.assertIn("«Dudas y supuestos»", text)

    def test_no_installed_guide_keeps_the_replaced_rules(self):
        replaced = {
            "config/AGENTS.md": ("Resolvé detalles técnicos reversibles", "Resolvé en línea los detalles reversibles",
                                 "En R2 con ejecución autorizada usá un único registro"),
            "docs/protocols/TTP.md": ("criterios y autorización de ejecución, crear o actualizar",),
            "skills/harness-specification/SKILL.md": ("y autorizar implementación, dividí la especificación",),
            "docs/protocols/EWP.md": ("| Resolver siguiendo convenciones del proyecto. |", "No imponer documentos en R1."),
            "docs/protocols/MRP.md": ("Una especificación completa no es requisito para empezar",),
            "skills/harness-discovery/SKILL.md": ("resolver detalles reversibles dentro del alcance",),
        }
        for relative, phrases in replaced.items():
            for phrase in phrases:
                with self.subTest(file=relative, phrase=phrase):
                    self.assertNotIn(phrase, read(relative))


if __name__ == "__main__":
    unittest.main()
