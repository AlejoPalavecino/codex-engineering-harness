"""Collect the license texts of everything compiled into a Chuli App binary."""

import json
from pathlib import Path
import re
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
LICENSE_NAME = re.compile(r"^(licen[cs]e|copying|notice)([.\-_].*)?$", re.I)


def license_texts(folder):
    return [path.read_text(encoding="utf-8", errors="replace").strip()
            for path in sorted(folder.iterdir()) if path.is_file() and LICENSE_NAME.match(path.name)]


def npm_packages(frontend):
    """Production packages of the lockfile; development tools never reach the binary."""
    lock = json.loads((frontend / "package-lock.json").read_text(encoding="utf-8"))
    for location, entry in lock["packages"].items():
        if not location or entry.get("dev"):
            continue
        folder = frontend / location
        if not folder.is_dir():
            if entry.get("optional") or entry.get("peer"):
                continue
            raise ValueError(f"Run npm ci first; missing {location}")
        yield f"{location.rpartition('node_modules/')[2]} {entry['version']}", entry.get("license", ""), folder


def nested_licenses(module, package):
    """Folders below the module root that carry their own license for a linked package."""
    return [folder for folder in (package, *package.parents)
            if folder.is_relative_to(module) and folder != module and license_texts(folder)]


def go_modules(app, tags):
    """Modules linked for the current platform, plus the Go standard library."""
    template = "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}\t{{$.Dir}}{{end}}{{end}}"
    command = ["go", "list", "-deps", f"-tags={tags}", "-f", template, "."]
    rows = set(subprocess.check_output(command, cwd=app, text=True, encoding="utf-8").splitlines())
    seen = set()
    for row in sorted(filter(None, rows)):
        name, version, module, package = row.split("\t")
        module = Path(module)
        if module.resolve() == ROOT:
            continue
        if module not in seen:
            seen.add(module)
            yield f"{name} {version}", "", module
        for folder in nested_licenses(module, Path(package)):
            if folder not in seen:
                seen.add(folder)
                yield f"{name}/{folder.relative_to(module).as_posix()} {version}", "", folder
    goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip()
    version = subprocess.check_output(["go", "env", "GOVERSION"], text=True).strip()
    yield f"Go standard library {version}", "", Path(goroot)


def build_notices(app=ROOT / "app", tags="production"):
    sections = []
    for name, declared, folder in [*npm_packages(app / "frontend"), *go_modules(app, tags)]:
        texts = license_texts(folder)
        if not texts and not declared:
            raise ValueError(f"No license found for {name}")
        body = "\n\n".join(texts) or f"License declared by the package: {declared}"
        sections.append(f"{'=' * 78}\n{name}\n{'=' * 78}\n{body}\n")
    return ("Third-party software included in Chuli App\n\n" + "\n".join(sections)).replace("\r\n", "\n")


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    print(build_notices())
