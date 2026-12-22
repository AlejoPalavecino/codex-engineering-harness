"""Profile inventory, ownership boundaries and instruction merge contracts."""
import json
import os
import posixpath
from pathlib import Path
import re
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "scripts"))
import profile_resources as profile


class ProfileTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory(prefix="chuli-profile-test-")
        self.addCleanup(temp.cleanup)
        self.home = Path(temp.name).resolve() / "home"
        self.home.mkdir()
        self.output = self.home.parent / "candidate"

    def test_inventory_covers_every_distributed_file(self):
        resources = profile.preflight(self.home, "install")
        for directory in ("agents", "skills", "docs/protocols"):
            expected = {p.relative_to(profile.ROOT).as_posix() for p in (profile.ROOT / directory).rglob("*") if p.is_file()}
            self.assertEqual(expected, {s for s in resources.values() if s.startswith(directory + "/")})
        self.assertIn("harness/THIRD_PARTY_NOTICES.md", resources)

    def test_update_keeps_explicit_codex_table_when_roles_match_default_preset(self):
        import client_targets

        preset, roles = client_targets.resolve_role_models("codex")
        profile.prepare_instructions(self.home, self.output, False)
        block = self.output.read_bytes()
        for role, spec in roles.items():
            label = f"{spec['model']} ({spec['effort']})"
            expected = (f"Modelo configurado para `orchestrator`: **{label}**" if role == "orchestrator"
                        else f"| `{role}` | `{label}` |")
            self.assertIn(expected.encode(), block)
        previous = b"My local instructions\r\n" + block
        (self.home / "AGENTS.md").write_bytes(previous)
        manifest = self.home / "harness-install/state.json"
        manifest.parent.mkdir()
        manifest.write_text(json.dumps({"orchestrator_baseline_sha256": profile.digest(block)}))
        profile.prepare_instructions(self.home, self.output, False, preset=preset,
                                     role_models_json=json.dumps(roles))
        self.assertEqual(self.output.read_bytes(), previous)

    def test_operation_guide_is_discoverable_with_installed_links(self):
        guide = "harness/docs/protocols/OPERATIONS.md"
        for client in ("codex", "claude", "agy"):
            with self.subTest(client=client):
                resources = profile.preflight(self.home, "install", False, client)
                self.assertEqual(resources.get(guide), "docs/protocols/OPERATIONS.md")
                self.assertEqual(resources.get("harness/docs/protocols/MEMORY.md"), "docs/protocols/MEMORY.md")
                self.assertEqual(resources.get("harness/docs/protocols/CONTROLS.md"), "docs/protocols/CONTROLS.md")
                profile.prepare_instructions(self.home, self.output, False, client=client)
                self.assertIn(guide, self.output.read_text(encoding="utf-8"))
                document = (profile.ROOT / resources[guide]).read_text(encoding="utf-8")
                links = re.findall(r"\[[^\]]+\]\(([^)]+\.md)(?:#[^)]+)?\)", document)
                targets = {posixpath.normpath(posixpath.join(posixpath.dirname(guide), link)) for link in links}
                self.assertIn("harness/docs/evaluations/workflow-friction.md", targets)
                self.assertLessEqual(targets, resources.keys())

    def test_active_gentle_routing_and_override_report_source_before_writes(self):
        instructions = self.home / "AGENTS.md"
        for marker in ("sdd-orchestrator", "agent-routing", "orchestrator"):
            instructions.write_text(f"<!-- gentle-ai:{marker} -->\nbody\n<!-- /gentle-ai:{marker} -->")
            with self.subTest(marker=marker), self.assertRaisesRegex(ValueError, r"Gentle AI instructions .*AGENTS.md"):
                profile.preflight(self.home, "install")
        instructions.write_text("<!-- gentle-ai:engram-protocol -->\nmemory\n<!-- /gentle-ai:engram-protocol -->")
        self.assertIn("AGENTS.md", profile.preflight(self.home, "install"))
        (self.home / "AGENTS.override.md").write_text("my own global instructions")
        with self.assertRaisesRegex(ValueError, "AGENTS.override.md"):
            profile.preflight(self.home, "install")

    def test_only_complete_upstream_gentle_ownership_is_adopted(self):
        def pair(section, body):
            return f"<!-- gentle-ai:{section} -->\r\n{body}\r\n<!-- /gentle-ai:{section} -->\r\n".encode()
        orchestrator = pair("orchestrator", "previous orchestration")
        authorization = pair("remote-authorization", "nested upstream contract").decode().rstrip()
        routing = pair("agent-routing", "dispatch\r\n" + authorization)
        persona = pair("persona", "speak naturally")
        memory = pair("engram-protocol", "MCP settings")
        before = b"My rules\r\n" + persona
        middle = "Vale, café\r\n".encode()
        after = memory + b"# my ending"
        original = profile.BOM + before + orchestrator + middle + routing + after
        (self.home / "AGENTS.md").write_bytes(original)
        with self.assertRaisesRegex(ValueError, "CHULI_GENTLE_CONFLICT"):
            profile.preflight(self.home, "install")
        profile.preflight(self.home, "install", True)
        report = profile.prepare_instructions(self.home, self.output, False, True)
        self.assertEqual(report["adopted_gentle"], ["orchestrator", "agent-routing"])
        output = self.output.read_bytes()
        self.assertEqual(output[:output.index(profile.BEGIN)], profile.BOM + before + middle + after + b"\n")
        self.assertEqual((self.home / "AGENTS.md").read_bytes(), original)

    def test_foreign_memory_rules_stay_and_are_reported_unless_adopted(self):
        def pair(section, body):
            return f"<!-- gentle-ai:{section} -->\r\n{body}\r\n<!-- /gentle-ai:{section} -->\r\n".encode()
        before = profile.BOM + b"My rules\r\n" + pair("persona", "speak naturally")
        after = "Vale, café\r\n".encode()
        memory = pair("engram-protocol", "save everything")
        original = before + memory + after
        for client in ("codex", "claude"):
            path = self.home / profile.instruction_rel(client)
            path.write_bytes(original)
            with self.subTest(client=client, adopt=False):
                report = profile.prepare_instructions(self.home, self.output, False, client=client)
                self.assertTrue(self.output.read_bytes().startswith(original))
                self.assertEqual(report["adopted_gentle"], [])
                self.assertEqual(report["foreign_memory"], [str(path)])
            with self.subTest(client=client, adopt=True):
                report = profile.prepare_instructions(self.home, self.output, False, client=client, adopt_memory=True)
                self.assertTrue(self.output.read_bytes().startswith(before + after + profile.BEGIN))
                self.assertEqual(report["adopted_gentle"], ["engram-protocol"])
                self.assertEqual(report["foreign_memory"], [])
            self.assertEqual(path.read_bytes(), original)

    def test_memory_adoption_does_not_authorize_routing_adoption(self):
        op, cl = b"<!-- gentle-ai:orchestrator -->\n", b"<!-- /gentle-ai:orchestrator -->\n"
        mem = b"<!-- gentle-ai:engram-protocol -->\nm\n<!-- /gentle-ai:engram-protocol -->\n"
        (self.home / "AGENTS.md").write_bytes(op + b"r\n" + cl + mem)
        with self.assertRaisesRegex(ValueError, "CHULI_GENTLE_CONFLICT"):
            profile.prepare_instructions(self.home, self.output, False, adopt_memory=True)
        report = profile.prepare_instructions(self.home, self.output, False, True, adopt_memory=True)
        self.assertEqual(report["adopted_gentle"], ["orchestrator", "engram-protocol"])
        self.assertTrue(self.output.read_bytes().startswith(profile.BEGIN))

    def test_documented_memory_example_is_neither_reported_nor_removed(self):
        example = b"<!-- gentle-ai:engram-protocol -->\nx\n<!-- /gentle-ai:engram-protocol -->\n"
        # An indented fence line does not close the block, so the example is still documentation.
        for data in (b"```md\n" + example + b"```\n", b"```md\n    ```\n" + example + b"```\n"):
            with self.subTest(data=data), tempfile.TemporaryDirectory() as temp:
                path, output = Path(temp) / "AGENTS.md", Path(temp) / "out"
                path.write_bytes(data)
                report = profile.prepare_instructions(Path(temp), output, False)
                self.assertEqual(report["foreign_memory"], [])
                with self.assertRaisesRegex(ValueError, "CHULI_GENTLE_AMBIGUOUS"):
                    profile.prepare_instructions(Path(temp), output, False, adopt_memory=True)
                self.assertEqual(path.read_bytes(), data)

    def test_ambiguous_memory_block_is_never_removed(self):
        op, cl = b"<!-- gentle-ai:engram-protocol -->\n", b"<!-- /gentle-ai:engram-protocol -->\n"
        for data in (op, cl, op + b"a\n" + op + b"b\n" + cl + cl, op + cl + op + cl,
                     b"inline " + op + cl, b"```html\n" + op + cl + b"```\n",
                     op + profile.BEGIN + b"\nx\n" + profile.END + b"\n" + cl):
            path = self.home / "AGENTS.md"
            path.write_bytes(data)
            with self.subTest(data=data), self.assertRaisesRegex(ValueError, "CHULI_GENTLE_AMBIGUOUS"):
                profile.prepare_instructions(self.home, self.output, False, adopt_memory=True)
            self.assertEqual(path.read_bytes(), data)

    def test_agy_reports_the_shared_gemini_file_without_adopting_it(self):
        home = self.home / ".gemini/config"
        home.mkdir(parents=True)
        shared = home.parent / "GEMINI.md"
        content = b"<!-- gentle-ai:engram-protocol -->\nm\n<!-- /gentle-ai:engram-protocol -->\n"
        shared.write_bytes(content)
        for adopt in (False, True):
            with self.subTest(adopt=adopt):
                report = profile.prepare_instructions(home, self.output, False, client="agy", adopt_memory=adopt)
                self.assertEqual(report["foreign_memory"], [str(shared)])
                self.assertEqual(report["adopted_gentle"], [])
                self.assertEqual(shared.read_bytes(), content)

    def test_refuses_unpaired_nested_and_ambiguous_gentle_markers(self):
        op = b"<!-- gentle-ai:orchestrator -->\n"
        cl = b"<!-- /gentle-ai:orchestrator -->\n"
        foreign = b"<!-- gentle-ai:persona -->\n"
        foreign_end = b"<!-- /gentle-ai:persona -->\n"
        cases = (op, cl, cl + op, op + op + cl + cl, op + cl + op + cl,
                 op + foreign + b"please preserve\n" + foreign_end + cl,
                 foreign + op + cl + foreign_end, b"inline " + op + cl,
                 op + b"clipped <!-- gentle-ai:agent-routing\n" + cl,
                 profile.BEGIN + b"\n" + op + cl + profile.END + b"\n",
                 b"```html\n" + op + cl + b"```\n")
        for data in cases:
            with self.subTest(data=data), self.assertRaisesRegex(ValueError, "CHULI_GENTLE_AMBIGUOUS"):
                profile.gentle_sections(data, self.home / "AGENTS.md", True)

    def test_incomplete_or_duplicate_blocks_are_rejected(self):
        for data in (profile.END, profile.BEGIN, profile.END + b"\n" + profile.BEGIN,
                     profile.BEGIN + b"\n" + profile.BEGIN + b"\n" + profile.END):
            with self.subTest(data=data), self.assertRaises(ValueError):
                profile.block_span(data)

    def test_preserves_surrounding_bytes_and_customized_block_across_updates(self):
        path = self.home / "AGENTS.md"
        personal = profile.BOM + "Prepará el mate\r\n".encode()
        path.write_bytes(personal)
        report = profile.prepare_instructions(self.home, self.output, False)
        self.assertTrue(self.output.read_bytes().startswith(personal))
        installed = self.output.read_bytes().replace(profile.BEGIN + b"\n", profile.BEGIN + b"\nmy customized rules\n")
        path.write_bytes(installed + b"added personal note\n")
        state = self.home / "harness-install/state.json"
        state.parent.mkdir()
        for _ in range(2):
            state.write_text(json.dumps({"orchestrator_sha256": report["orchestrator_sha256"],
                                         "orchestrator_baseline_sha256": report["baseline_sha256"]}))
            report = profile.prepare_instructions(self.home, self.output, False)
            self.assertTrue(report["preserved"])
            self.assertEqual(self.output.read_bytes(), path.read_bytes())
        profile.prepare_instructions(self.home, self.output, True)
        self.assertNotIn(b"my customized rules", self.output.read_bytes())
        self.assertTrue(self.output.read_bytes().endswith(b"added personal note\n"))
        self.assertTrue(self.output.read_bytes().startswith(personal))

    def test_rejects_out_of_scope_manifest_targets_and_backups(self):
        manifest = self.home / "harness-install/state.json"
        manifest.parent.mkdir()
        for target in ("../auth.json", "auth.json", "skills/../auth.json", r"agents\..\auth.json",
                       "config.toml:stream", "/abs", "harness-install/state.json"):
            manifest.write_text(json.dumps({"version":"1.0.0", "files":[{"path":target, "existed":False}]}))
            with self.subTest(target=target), self.assertRaisesRegex(ValueError, "rollback target"):
                profile.preflight(self.home, "rollback")
        manifest.write_text(json.dumps({"version":"1.0.0","files":[],"backup_dir":str(self.home.parent)}))
        with self.assertRaisesRegex(ValueError, "backup belonging"):
            profile.preflight(self.home, "rollback")

    def test_rejects_linked_parent_leaf_and_absent_link_target(self):
        external = self.home.parent / "external"
        external.mkdir()
        link = self.home / "skills"
        try:
            link.symlink_to(external, target_is_directory=True)
        except OSError as exc:
            self.skipTest(f"Symlinks unavailable: {exc}")
        with self.assertRaisesRegex(ValueError, "link|reparse"):
            profile.preflight(self.home, "install")
        link.unlink()
        (self.home / "AGENTS.md").symlink_to(external / "missing")
        with self.assertRaisesRegex(ValueError, "link|reparse"):
            profile.preflight(self.home, "install")
        self.assertEqual(list(external.iterdir()), [])

    def test_rejects_hardlinked_config(self):
        external = self.home.parent / "private-config"
        external.write_bytes(b"private")
        os.link(external, self.home / "config.toml")
        with self.assertRaisesRegex(ValueError, "one link"):
            profile.preflight(self.home, "install")

    def test_disabled_skills_excluded_from_active_inventory_but_allowed_for_rollback(self):
        disabled_file = self.home.parent / "disabled.json"
        disabled_file.write_text(json.dumps(["gentle-ai-bench", "hermes-ephemeral-delegation"]), encoding="utf-8")
        full = profile.inventory(profile.ROOT, "codex")
        filtered = profile.inventory(profile.ROOT, "codex", disabled_skills={"gentle-ai-bench"})
        self.assertIn("skills/gentle-ai-bench/SKILL.md", full)
        self.assertNotIn("skills/gentle-ai-bench/SKILL.md", filtered)
        self.assertIn("skills/_shared/README.md", filtered)
        backup_dir = self.home / "backups/harness/20261116-120000-abcdef12"
        backup_dir.mkdir(parents=True)
        manifest = self.home / "harness-install/state.json"
        manifest.parent.mkdir(parents=True)
        manifest.write_text(json.dumps({
            "version": "2.0.0",
            "backup_dir": str(backup_dir),
            "files": [{"path": "skills/gentle-ai-bench/SKILL.md", "existed": False}],
        }), encoding="utf-8")
        profile.preflight(self.home, "rollback", False, "codex", disabled_skills={"gentle-ai-bench"})
