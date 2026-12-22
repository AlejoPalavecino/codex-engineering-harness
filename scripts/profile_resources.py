"""Inventory and preflight of files managed inside one Codex profile (Python 3.11+)."""
from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import sys

ROOT = Path(__file__).resolve().parents[1]
BEGIN = b"<!-- chuli:orchestrator -->"
END = b"<!-- /chuli:orchestrator -->"
GENTLE_ROUTING = {b"orchestrator", b"sdd-orchestrator", b"agent-routing"}
GENTLE_HINT = re.compile(rb"<!--\s*/?\s*gentle-ai\s*:\s*(?:sdd-orchestrator|orchestrator|agent-routing)\b", re.I)
GENTLE_MEMORY = b"engram-protocol"
MEMORY_HINT = re.compile(rb"<!--\s*/?\s*gentle-ai\s*:\s*engram-protocol\b", re.I)
GENTLE_LINE = re.compile(rb"<!-- (/?)gentle-ai:([a-z0-9-]+) -->")
FENCE = re.compile(rb"^ {0,3}(`{3,}|~{3,})(.*)$")
BOM = b"\xef\xbb\xbf"
LEGACY_AGENTS = {f"agents/{name}.toml" for name in
                 ("architect", "explorer", "reviewer", "slice_worker", "test_runner")}
BACKUP_ID = re.compile(r"\d{8}-\d{6}-[0-9a-f]{8}\Z")
RESERVED = re.compile(r"(?:CON|PRN|AUX|NUL|COM[1-9¹²³]|LPT[1-9¹²³])(?:\.|$)", re.I)


def digest(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def safe_path(path: Path, *, directory: bool = False) -> None:
    """Check broken links, Windows junctions, and hard-linked files before any write."""
    for component in (*reversed(path.parents), path):
        try:
            info = component.lstat()
        except FileNotFoundError:
            return
        # On macOS these system-owned aliases are used by the default temporary directory.
        if sys.platform == "darwin" and component in (Path("/tmp"), Path("/var")) and component.resolve() == Path("/private", component.name):
            continue
        if stat.S_ISLNK(info.st_mode) or getattr(info, "st_file_attributes", 0) & stat.FILE_ATTRIBUTE_REPARSE_POINT:
            raise ValueError(f"Symbolic link or reparse point rejected: {component}")
        if component != path or directory:
            if not stat.S_ISDIR(info.st_mode):
                raise ValueError(f"Expected a directory: {component}")
        elif not stat.S_ISREG(info.st_mode) or info.st_nlink != 1:
            raise ValueError(f"Expected a regular file with one link: {component}")


def valid_relative(name: str) -> bool:
    return isinstance(name, str) and all(
        part and part not in {".", ".."} and not part.endswith((" ", ".")) and
        not RESERVED.match(part) and not re.search(r'[\\:*?"<>|\x00-\x1f]', part)
        for part in name.split("/")
    )


def instruction_rel(client: str = "codex") -> str:
    if client == "claude":
        return "CLAUDE.md"
    if client == "agy":
        return "plugins/chuli/rules/AGENTS.md"
    return "AGENTS.md"


def config_rel(client: str = "codex") -> str:
    if client in ("claude", "agy"):
        return "settings.json"
    return "config.toml"


def normalize_disabled_skills(items: object) -> set[str]:
    if items is None:
        return set()
    if not isinstance(items, list):
        raise ValueError("disabled_skills must be a list of skill folder names")
    disabled: set[str] = set()
    for entry in items:
        if not isinstance(entry, str) or "/" in entry or "\\" in entry or entry == "_shared" or not valid_relative(entry):
            raise ValueError(f"Unsafe or invalid disabled skill name: {entry!r}")
        disabled.add(entry)
    return disabled


def load_disabled_skills(file_path: Path | None) -> set[str]:
    if file_path is None:
        return set()
    raw = file_path.read_text(encoding="utf-8-sig").strip()
    if not raw:
        return set()
    return normalize_disabled_skills(json.loads(raw))


def inventory(root: Path, client: str = "codex", disabled_skills: set[str] | None = None) -> dict[str, str]:
    disabled = disabled_skills or set()
    instr = instruction_rel(client)
    result = {instr: "config/AGENTS.md", "harness/bin/taskboard.py": "scripts/taskboard.py",
              "harness/bin/workflow_friction.py": "scripts/workflow_friction.py",
              "harness/docs/evaluations/workflow-friction.md": "docs/evaluations/workflow-friction.md",
              "harness/templates/feature-tasks.md": "templates/feature-tasks.md",
              "harness/THIRD_PARTY_NOTICES.md": "THIRD_PARTY_NOTICES.md"}
    for sample in ("baseline.json", "candidate.json"):
        result["harness/evaluations/workflow-friction/" + sample] = "tests/fixtures/workflow-friction/" + sample
    if client == "agy":
        result["plugins/chuli/plugin.json"] = "VERSION"
    skills_target = "plugins/chuli/skills" if client == "agy" else "skills"
    agents_target = "plugins/chuli/agents" if client == "agy" else "agents"
    for folder, target in (("skills", skills_target), ("agents", agents_target),
                           ("docs/protocols", "harness/docs/protocols")):
        base = root / folder
        safe_path(base, directory=True)
        if not base.is_dir():
            raise ValueError(f"Missing source directory: {folder}")
        # os.walk ignores unreadable directories by default. Incomplete packages must fail.
        def fail(error: OSError) -> None:
            raise error
        for parent, dirs, files in os.walk(base, onerror=fail):
            for name in dirs:
                safe_path(Path(parent, name), directory=True)
            if folder == "agents":
                dirs.clear()
            for name in sorted(files):
                path = Path(parent, name)
                if folder == "agents" and path.suffix != ".toml":
                    continue
                relative = path.relative_to(base).as_posix()
                if folder == "skills":
                    skill_name = relative.split("/", 1)[0]
                    if skill_name in disabled and skill_name != "_shared":
                        continue
                if not valid_relative(relative):
                    raise ValueError(f"Unsafe source name: {relative}")
                if folder == "agents" and client in ("claude", "agy"):
                    relative = path.stem + ".md"
                result[f"{target}/{relative}"] = path.relative_to(root).as_posix()
    if client == "agy" and "diagram-design" not in disabled:
        base = f"{skills_target}/diagram-design/"
        # Keep the pinned upstream guide beside its relative links and assets.
        result[base + "GUIDE.md"] = result[base + "SKILL.md"]
        result[base + "SKILL.md"] = "config/agy/diagram-design.md"
    if len({name.casefold() for name in result}) != len(result):
        raise ValueError("Case-insensitive collision in package paths")
    for source in result.values():
        safe_path(root / source)
        if not (root / source).is_file():
            raise ValueError(f"Missing source: {source}")
    return dict(sorted(result.items()))


def preflight(home: Path, action: str, adopt_gentle: bool = False, client: str = "codex",
              disabled_skills: set[str] | None = None) -> dict[str, str]:
    if not home.is_absolute() or ".." in home.parts or home == home.parent:
        raise ValueError("Expected an absolute profile directory below the filesystem root")
    if home == ROOT or home.is_relative_to(ROOT) or ROOT.is_relative_to(home):
        raise ValueError("Profile and source checkout must be separate directories")
    full_resources = inventory(ROOT, client)
    resources = inventory(ROOT, client, disabled_skills) if disabled_skills else full_resources
    allowed = set(full_resources) | LEGACY_AGENTS | {config_rel(client)}
    safe_path(home, directory=True)
    for name in (*allowed, "harness-install/state.json", "AGENTS.override.md"):
        safe_path(home / name)
    safe_path(home / "backups/harness", directory=True)
    instr_rel = instruction_rel(client)
    if action in {"install", "verify"}:
        if client == "codex":
            override = home / "AGENTS.override.md"
            if override.exists() and override.read_bytes().strip():
                raise ValueError(f"Instruction source {override} overrides AGENTS.md. Choose a separate Chuli profile or move this override.")
        instructions = home / instr_rel
        if instructions.is_file():
            content = instructions.read_bytes()
            gentle_sections(content.removeprefix(BOM), instructions, adopt_gentle and action == "install")
            if action == "verify" and not block_span(content.removeprefix(BOM)):
                raise ValueError(f"No Chuli orchestrator block in {instructions}. Run the v1 installer to migrate.")
    state_path = home / "harness-install/state.json"
    if state_path.exists():
        state = json.loads(state_path.read_bytes())
        validate_state_paths(home, state, allowed, action == "rollback")
        if action == "verify":
            data = (home / instr_rel).read_bytes().removeprefix(BOM)
            span = block_span(data)
            if not span or digest(data[span[0]:span[1]]) != state.get("orchestrator_sha256"):
                raise ValueError(f"Chuli orchestrator block differs from the installed profile. Inspect {instr_rel} and run the installer after review.")
        if action == "rollback" and state.get("previous_state_existed"):
            previous_path = Path(state["backup_dir"]) / "_previous_state.json"
            previous_bytes = previous_path.read_bytes()
            if state.get("previous_state_sha256") and digest(previous_bytes) != state["previous_state_sha256"].lower():
                raise ValueError("Previous manifest checksum mismatch")
            previous = json.loads(previous_bytes)
            validate_state_paths(home, previous, allowed, False)
    return resources


def validate_state_paths(home: Path, state: dict, allowed: set[str], rollback: bool) -> None:
    if not isinstance(state, dict) or not isinstance(state.get("files"), list):
        raise ValueError("Invalid installation manifest")
    if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", str(state.get("version", ""))):
        raise ValueError("Invalid installation version")
    if any(state.get(key, 1) not in (1, 2) for key in ("schema_version", "rollback_schema_version")):
        raise ValueError("Unsupported installation or rollback manifest schema")
    seen = set()
    for field in ("managed_files", "preserved_files"):
        managed = state.get(field, {})
        if not isinstance(managed, dict) or any(key not in allowed or not isinstance(value, str)
                or not re.fullmatch(r"[0-9a-fA-F]{64}", value) for key, value in managed.items()):
            raise ValueError(f"Invalid resource or digest in {field}")
    for item in state["files"]:
        key = item.get("path") if isinstance(item, dict) else None
        if key not in allowed or key in seen:
            raise ValueError(f"Unknown or duplicate rollback target: {key!r}")
        if not isinstance(item.get("existed"), bool):
            raise ValueError(f"Invalid previous-existence flag: {key}")
        for field in ("installed_sha256", "backup_sha256"):
            value = item.get(field)
            if value is not None and not (isinstance(value, str) and re.fullmatch(r"[a-fA-F0-9]{64}", value)):
                raise ValueError(f"Invalid {field}: {key}")
        seen.add(key)
    raw = state.get("backup_dir")
    if raw is not None or rollback:
        if not isinstance(raw, str) or not raw:
            raise ValueError("Missing backup directory")
        backup = Path(raw)
        if backup.parent != home / "backups/harness" or not BACKUP_ID.fullmatch(backup.name):
            raise ValueError("Expected a backup belonging to the selected profile")
        safe_path(backup, directory=True)
        if rollback:
            safe_path(backup / "_previous_state.json")
            for name in seen:
                safe_path(backup / name)


def block_span(data: bytes) -> tuple[int, int] | None:
    if BEGIN not in data and END not in data:
        return None
    if data.count(BEGIN) != 1 or data.count(END) != 1:
        raise ValueError("Incomplete or duplicate Chuli orchestrator markers in AGENTS.md")
    match = re.search(rb"(?ms)^" + re.escape(BEGIN) + rb"\r?\n.*?^" + re.escape(END) + rb"(?:\r?\n|\Z)", data)
    if not match:
        raise ValueError("Invalid Chuli orchestrator block in AGENTS.md")
    return match.span()


def gentle_sections(data: bytes, path: Path, adopt: bool) -> list[tuple[int, int, bytes]]:
    """Find complete upstream sections in their original byte positions; reject ambiguity."""
    if not GENTLE_HINT.search(data):
        return []

    def ambiguous() -> None:
        raise ValueError(f"CHULI_GENTLE_AMBIGUOUS: incomplete, nested or ambiguous Gentle AI markers in {path}. Review the delimiters before installing.")

    spans = []
    stack = []
    fence = b""
    offset = 0
    for raw in data.splitlines(keepends=True):
        line = raw.rstrip(b"\r\n")
        marker = GENTLE_LINE.fullmatch(line)
        if fence:
            if GENTLE_HINT.search(line):
                ambiguous()  # A marker example in a code fence is not an ownership boundary.
            if line.strip().startswith(fence) and not line.strip().strip(fence[:1]):
                fence = b""
        elif match := FENCE.match(line):
            fence = match[1]
        elif marker:
            closing, section = marker.groups()
            if not closing:
                # Gentle AI deliberately nests its authorization contract inside agent-routing.
                if stack and (section in GENTLE_ROUTING or stack[0][0] in GENTLE_ROUTING):
                    if not (len(stack) == 1 and stack[0][0] == b"agent-routing" and section == b"remote-authorization"):
                        ambiguous()
                stack.append((section, offset))
            else:
                if not stack or stack[-1][0] != section:
                    ambiguous()
                _, start = stack.pop()
                if section in GENTLE_ROUTING:
                    spans.append((start, offset + len(raw), section))
        elif re.search(rb"<!--\s*/?\s*gentle-ai\s*:", line, re.I):
            ambiguous()
        offset += len(raw)
    if (stack or not spans or len(GENTLE_HINT.findall(data)) != 2 * len(spans)
            or len(spans) != len({section for _, _, section in spans})):
        ambiguous()
    chuli = block_span(data)
    if chuli and any(start < chuli[1] and chuli[0] < end for start, end, _ in spans):
        ambiguous()
    if not adopt:
        names = ", ".join(section.decode() for _, _, section in spans)
        raise ValueError(f"CHULI_GENTLE_CONFLICT: Active Gentle AI instructions ({names}) in {path}. Preview with -AdoptGentleRouting or choose a separate Chuli profile.")
    return spans


def outside_fences(data: bytes) -> list[tuple[int, bytes]]:
    """Return (offset, raw line) for the text a Markdown reader does not treat as an example."""
    lines, fence, offset = [], b"", 0
    for raw in data.splitlines(keepends=True):
        match = FENCE.match(raw.rstrip(b"\r\n"))
        if fence:
            if match and match[1].startswith(fence) and not match[2].strip():
                fence = b""
        elif match:
            fence = match[1]
        else:
            lines.append((offset, raw))
        offset += len(raw)
    return lines


def has_memory_rules(data: bytes) -> bool:
    return any(MEMORY_HINT.search(raw) for _, raw in outside_fences(data))


def memory_sections(data: bytes, path: Path) -> list[tuple[int, int, bytes]]:
    """Find the single upstream memory block, or refuse when its limits are not certain."""
    if not MEMORY_HINT.search(data):
        return []
    opened, closed = [], []
    for offset, raw in outside_fences(data):
        marker = GENTLE_LINE.fullmatch(raw.rstrip(b"\r\n"))
        if marker and marker[2] == GENTLE_MEMORY:
            if marker[1]:
                closed.append(offset + len(raw))
            else:
                opened.append(offset)
    if len(opened) == len(closed) == 1 and opened[0] < closed[0] and len(MEMORY_HINT.findall(data)) == 2:
        body = data[opened[0]:closed[0]]
        if BEGIN not in body and END not in body and len(re.findall(rb"<!--\s*/?\s*gentle-ai\s*:", body, re.I)) == 2:
            return [(opened[0], closed[0], GENTLE_MEMORY)]
    raise ValueError(f"CHULI_GENTLE_AMBIGUOUS: incomplete, nested or ambiguous Gentle AI memory markers in {path}. Review the delimiters before replacing it.")


def shared_gemini_memory(home: Path, client: str) -> list[str]:
    """Report the block AGY also reads from a file shared with Gemini CLI. Chuli never edits it."""
    if client != "agy" or home.name != "config" or home.parent.name != ".gemini":
        return []
    shared = home.parent / "GEMINI.md"
    try:
        return [str(shared)] if has_memory_rules(shared.read_bytes()) else []
    except OSError:
        return []


def prepare_instructions(home: Path, output: Path, replace: bool, adopt_gentle: bool = False,
                         client: str = "codex", preset: str = "", role_models_json: str = "",
                         adopt_memory: bool = False) -> dict:
    instr_rel = instruction_rel(client)
    path = home / instr_rel
    raw = path.read_bytes() if path.is_file() else b""
    raw.decode("utf-8-sig")  # Preserve all surrounding bytes, including the BOM and CRLF.
    prefix = BOM if raw.startswith(BOM) else b""
    data = raw[len(prefix):]
    sections = gentle_sections(data, path, adopt_gentle)
    if adopt_memory:
        sections = sorted(sections + memory_sections(data, path))
    foreign_memory = [str(path)] if has_memory_rules(data) and not adopt_memory else []
    foreign_memory += shared_gemini_memory(home, client)
    for start, end, _ in reversed(sections):
        data = data[:start] + data[end:]
    import client_targets
    overrides = json.loads(role_models_json) if role_models_json else None
    _, resolved = client_targets.resolve_role_models(client, preset, overrides)
    source = client_targets.render_orchestrator_body(client, resolved)
    if BEGIN in source or END in source:
        raise ValueError("config/AGENTS.md must contain only the managed body")
    block = BEGIN + b"\n" + source + b"\n" + END + b"\n"
    span = block_span(data)
    state_path = home / "harness-install/state.json"
    state = json.loads(state_path.read_bytes()) if state_path.exists() else {}
    prior_hash = state.get("orchestrator_baseline_sha256", state.get("orchestrator_sha256", ""))
    canonical_hash = digest(block)
    preserved = False
    if span:
        start, end = span
        existing = data[start:end]
        if existing != block and digest(existing) != prior_hash and not replace:
            block = existing
            preserved = True
        merged = data[:start] + block + data[end:]
    else:
        # The v0.2 releases owned the entire file. Recognize official LF and CRLF copies.
        baselines = json.loads((ROOT / "scripts/legacy-managed-hashes.json").read_bytes())
        known = {entry.get("AGENTS.md", "").lower() for entry in baselines.values()}
        if digest(data.replace(b"\r\n", b"\n")) in known:
            merged = block
        else:
            if data.startswith("# Codex Engineering Harness — instrucciones globales".encode()):
                # Gentle appends its own separator and may leave personal sections after
                # the old document. Identify precisely the officially shipped prefix.
                hasher = hashlib.sha256()
                size = 0
                for line in data.splitlines(keepends=True):
                    hasher.update(line.replace(b"\r\n", b"\n"))
                    size += len(line)
                    if sections and hasher.hexdigest() in known:
                        data = data[size:]
                        break
                else:
                    raise ValueError(f"Customized legacy orchestrator in {path}. Move your personal text outside the old instructions or choose a separate Chuli profile.")
            separator = b"" if not data or data.endswith(b"\n") else b"\n"
            merged = data + separator + block
    output.write_bytes(prefix + merged)
    return {"orchestrator_sha256": digest(block), "baseline_sha256": canonical_hash,
            "preserved": preserved, "adopted_gentle": [section.decode() for _, _, section in sections],
            "foreign_memory": foreign_memory}


def undo_instructions(home: Path, output: Path, client: str = "codex") -> None:
    """Restore only the managed block when the user edited neighboring instructions."""
    instr_rel = instruction_rel(client)
    state = json.loads((home / "harness-install/state.json").read_bytes())
    current = (home / instr_rel).read_bytes()
    bom = BOM if current.startswith(BOM) else b""
    data = current[len(bom):]
    original = Path(state["backup_dir"]) / instr_rel
    if state.get("adopted_gentle"):
        # The install appends Chuli after any surviving personal sections. Content added
        # after that exact installed prefix can be kept independently of the old layout.
        record = next(r for r in state["files"] if r["path"] == instr_rel)
        try:
            span = block_span(data)
        except ValueError:
            span = None
        if span and digest(bom + data[:span[1]]) == record["installed_sha256"].lower():
            prior = original.read_bytes()
            trailing = data[span[1]:]
            separator = b"\n" if prior and trailing and not prior.endswith(b"\n") else b""
            output.write_bytes(prior + separator + trailing)
            return
        raise ValueError(f"CHULI_GENTLE_ROLLBACK_CONFLICT: {instr_rel} changed since adoption. Restore the installed layout or compare your edits with the original backup at {original}. Rollback stopped.")
    span = block_span(data)
    if not span or digest(data[span[0]:span[1]]) != state.get("orchestrator_sha256"):
        raise ValueError("Managed orchestrator edited after installation; rollback stopped")
    existed = next(record["existed"] for record in state["files"] if record["path"] == instr_rel)
    previous = original.read_bytes().removeprefix(BOM) if existed else b""
    old_span = block_span(previous)
    if old_span:
        previous_block = previous[old_span[0]:old_span[1]]
    elif previous.startswith("# Codex Engineering Harness — instrucciones globales".encode()):
        previous_block = previous
    else:
        previous_block = b""
    before, after = data[:span[0]], data[span[1]:]
    if not old_span and previous and not previous.endswith(b"\n") and before == previous + b"\n" and not after:
        before = previous
    output.write_bytes(bom + before + previous_block + after)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("install", "verify", "rollback", "instructions", "undo-instructions"))
    parser.add_argument("--home", type=Path, required=True)
    parser.add_argument("--output", type=Path)
    parser.add_argument("--replace", action="store_true")
    parser.add_argument("--adopt-gentle-routing", action="store_true")
    parser.add_argument("--adopt-gentle-memory", action="store_true")
    parser.add_argument("--client", choices=("codex", "claude", "agy"), default="codex")
    parser.add_argument("--preset", default="")
    parser.add_argument("--role-models-json", default="")
    parser.add_argument("--role-models-file", type=Path)
    parser.add_argument("--disabled-skills-file", type=Path)
    args = parser.parse_args()
    if args.action == "instructions":
        role_models_raw = args.role_models_json
        if args.role_models_file is not None:
            role_models_raw = args.role_models_file.read_text(encoding="utf-8-sig")
        result = prepare_instructions(
            args.home, args.output, args.replace, args.adopt_gentle_routing,
            args.client, args.preset, role_models_raw, args.adopt_gentle_memory,
        )
    elif args.action == "undo-instructions":
        undo_instructions(args.home, args.output, args.client)
        return
    else:
        disabled = load_disabled_skills(args.disabled_skills_file)
        result = preflight(args.home, args.action, args.adopt_gentle_routing, args.client, disabled_skills=disabled)
    print(json.dumps(result, ensure_ascii=True))


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, TypeError, KeyError) as exc:
        print(f"Profile preflight failed: {exc}", file=sys.stderr)
        sys.exit(2)
