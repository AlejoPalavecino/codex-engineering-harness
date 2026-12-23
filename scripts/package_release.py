"""Package the profile, native Manager, Chuli App, or standalone Windows installers."""

import argparse
from io import BytesIO
import subprocess
import tarfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
# Release asset of each standalone Windows installer and its reviewed source.
INSTALLERS = {
    "install-chuli-windows.ps1": "scripts/install-manager.ps1",
    "install-chuli-app-windows.ps1": "scripts/install-app.ps1",
}
PROFILE_DIRS = ("agents/", "config/", "docs/protocols/", "skills/", "licenses/", "LICENSES/", "third_party/")
PROFILE_FILES = {
    "VERSION", "LICENSE", "THIRD_PARTY_NOTICES.md", "templates/feature-tasks.md",
    "docs/protocols/TTP.md", "scripts/install.ps1", "scripts/verify.ps1",
    "scripts/rollback.ps1", "scripts/profile.ps1", "scripts/profile_resources.py", "scripts/toml_config.py",
    "scripts/client_targets.py", "scripts/taskboard.py", "scripts/legacy-managed-hashes.json",
    "scripts/workflow_friction.py", "docs/evaluations/workflow-friction.md",
    "tests/fixtures/workflow-friction/baseline.json", "tests/fixtures/workflow-friction/candidate.json",
}


def select_profile_files(tracked):
    files = sorted(
        p for p in tracked
        if p and not p.endswith(".go") and (p in PROFILE_FILES or p.startswith(PROFILE_DIRS))
    )
    missing = PROFILE_FILES - set(files)
    if missing:
        raise ValueError(f"Missing release resources: {sorted(missing)}")
    return files


def profile_files():
    tracked = subprocess.check_output(["git", "ls-files", "-z"], cwd=ROOT).decode().split("\0")
    return select_profile_files(tracked)


def package_profile(output, version):
    files = profile_files()
    with zipfile.ZipFile(output / f"chuli-profile-v{version}.zip", "w", zipfile.ZIP_DEFLATED) as package:
        for name in files:
            source = ROOT / name
            if source.is_symlink() or not source.is_file():
                raise ValueError(f"Invalid release resource: {name}")
            info = zipfile.ZipInfo(name, date_time=(2020, 1, 1, 0, 0, 0))
            info.create_system = 3
            info.external_attr = 0o100644 << 16
            package.writestr(info, source.read_bytes(), compress_type=zipfile.ZIP_DEFLATED)


def package_binaries(base, goos, members):
    """Write (name, content, executable) members in the archive format of each system."""
    if goos == "windows":
        with zipfile.ZipFile(f"{base}.zip", "w", zipfile.ZIP_DEFLATED) as package:
            for name, content, _ in members:
                package.writestr(name, content)
        return
    with tarfile.open(f"{base}.tar.gz", "w:gz") as package:
        for name, content, executable in members:
            info = tarfile.TarInfo(name)
            info.size = len(content)
            info.mode = 0o755 if executable else 0o644
            package.addfile(info, BytesIO(content))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("kind", choices=("profile", "manager", "app", "installer"))
    parser.add_argument("output", type=Path)
    parser.add_argument("--binary", type=Path)
    parser.add_argument("--goos", choices=("windows", "linux", "darwin"))
    parser.add_argument("--goarch", choices=("amd64", "arm64"))
    args = parser.parse_args()
    version = (ROOT / "VERSION").read_text().strip()
    args.output.mkdir(parents=True, exist_ok=True)
    if args.kind == "installer":
        for asset, name in INSTALLERS.items():
            source = ROOT / name
            if source.is_symlink() or not source.is_file():
                raise ValueError(f"Invalid installer source: {name}")
            (args.output / asset).write_bytes(source.read_bytes())
        return
    if args.kind == "profile":
        package_profile(args.output, version)
        return
    if not (args.binary and args.goos and args.goarch):
        parser.error("manager and app require --binary, --goos and --goarch")
    product = "chuli-app" if args.kind == "app" else "chuli"
    members = [(product + (".exe" if args.goos == "windows" else ""), args.binary.read_bytes(), True)]
    if args.kind == "app":
        from app_notices import build_notices
        members += [("LICENSE", (ROOT / "LICENSE").read_bytes(), False),
                    ("THIRD_PARTY_LICENSES.txt", build_notices().encode("utf-8"), False)]
    package_binaries(args.output / f"{product}_v{version}_{args.goos}_{args.goarch}", args.goos, members)


if __name__ == "__main__":
    main()
