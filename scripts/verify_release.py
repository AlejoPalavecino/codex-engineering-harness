"""Prepare checksums or reverify a complete candidate before manual publication."""

import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
import tarfile
from tempfile import NamedTemporaryFile
import zipfile

from package_release import INSTALLERS, profile_files

ROOT = Path(__file__).resolve().parents[1]
CHECKSUMS = "SHA256SUMS.txt"
# Must stay aligned with internal/manager/archive.go extraction limits.
MAX_PROFILE_ARCHIVE_BYTES = 16 << 20
MAX_PROFILE_EXPANDED_BYTES = 32 << 20
MAX_PROFILE_ENTRY_BYTES = 4 << 20
MAX_PROFILE_ENTRIES = 2048
# Chuli App is distributed apart from the profile (REQ-011 of chuli-app-v3.0).
CHULI_APP_PATHS = ("app/", "internal/app/")
APP_NOTICES = ("LICENSE", "THIRD_PARTY_LICENSES.txt")


def verify_profile_budget(
    path,
    infos,
    *,
    max_archive=MAX_PROFILE_ARCHIVE_BYTES,
    max_expanded=MAX_PROFILE_EXPANDED_BYTES,
    max_entry=MAX_PROFILE_ENTRY_BYTES,
    max_entries=MAX_PROFILE_ENTRIES,
):
    archive_bytes = path.stat().st_size
    if archive_bytes > max_archive:
        raise ValueError(
            f"Profile compressed size {archive_bytes} exceeds limit {max_archive}"
        )
    entries = len(infos)
    if entries > max_entries:
        raise ValueError(
            f"Profile entry count {entries} exceeds limit {max_entries}"
        )
    expanded_bytes = 0
    for info in infos:
        if info.file_size > max_entry:
            raise ValueError(
                f"Profile entry {info.filename} exceeds size limit {max_entry}"
            )
        expanded_bytes += info.file_size
    if expanded_bytes > max_expanded:
        raise ValueError(
            f"Profile expanded size {expanded_bytes} exceeds limit {max_expanded}"
        )
    return {
        "archive_bytes": archive_bytes,
        "expanded_bytes": expanded_bytes,
        "entries": entries,
    }


def verify_metadata(version):
    actual = (ROOT / "VERSION").read_text(encoding="utf-8").strip()
    if not re.fullmatch(r"\d+\.\d+\.\d+", version, flags=re.ASCII) or version != actual:
        raise ValueError("Requested version must match the repository VERSION")
    changelog = (ROOT / "CHANGELOG.md").read_text(encoding="utf-8").splitlines()
    prefix = f"## [{version}]"
    if not any(line == prefix or line.startswith(prefix + " ") for line in changelog):
        raise ValueError(f"CHANGELOG.md needs an entry for {version}")
    notes = ROOT / "docs" / "releases" / f"v{version}.md"
    if not notes.is_file() or not notes.read_text(encoding="utf-8").strip():
        raise ValueError(f"Missing delivery notes: {notes.name}")


def verify_zip(path, version=None, members=("chuli.exe",)):
    with zipfile.ZipFile(path) as archive:
        damaged = archive.testzip()
        if damaged:
            raise ValueError(f"Invalid ZIP member: {damaged}")
        if version is None:
            if archive.namelist() != list(members) or not all(info.file_size for info in archive.infolist()):
                raise ValueError(f"Expected exactly these non-empty files: {', '.join(members)}")
        else:
            infos = archive.infolist()
            app_files = [info.filename for info in infos if info.filename.startswith(CHULI_APP_PATHS)]
            if app_files:
                raise ValueError(f"Profile must not contain Chuli App files: {app_files[:3]}")
            verify_profile_budget(path, infos)
            if sorted(info.filename for info in infos) != profile_files():
                raise ValueError("Incorrect profile contents for this checkout")
            if archive.read("VERSION").decode().strip() != version:
                raise ValueError("Incorrect profile VERSION")


def verify_tar(path, expected=("chuli",)):
    with tarfile.open(path, "r:gz") as archive:
        members = archive.getmembers()
        if [member.name for member in members] != list(expected) or not all(m.isfile() and m.size for m in members):
            raise ValueError(f"Expected exactly these non-empty files: {', '.join(expected)}")
        if not members[0].mode & 0o100:
            raise ValueError(f"{expected[0]} is missing owner execute permission")
        while archive.fileobj.read(1024 * 1024):
            pass  # Read through the gzip trailer to verify its checksum.


def digest(path):
    with path.open("rb") as asset:
        return hashlib.file_digest(asset, "sha256").hexdigest()


def verify_published(directory, metadata):
    expected = {path.name: "sha256:" + digest(path) for path in directory.iterdir()}
    assets = metadata.get("assets") if isinstance(metadata, dict) else None
    if (not isinstance(assets, list) or len(assets) != len(expected)
            or metadata.get("draft") is not False or metadata.get("prerelease") is not False
            or not all(isinstance(asset, dict) and isinstance(asset.get("name"), str) for asset in assets)
            or {asset["name"]: asset.get("digest") for asset in assets} != expected):
        raise ValueError("Existing release needs human review: status or asset digests do not match")


def candidate_manifest(version, directory, check):
    verify_metadata(version)
    files = (
        f"chuli-profile-v{version}.zip", f"chuli_v{version}_windows_amd64.zip",
        f"chuli_v{version}_linux_amd64.tar.gz", f"chuli_v{version}_darwin_arm64.tar.gz",
        "install-chuli-windows.ps1", f"chuli-app_v{version}_windows_amd64.zip",
        f"chuli-app_v{version}_linux_amd64.tar.gz", f"chuli-app_v{version}_darwin_arm64.tar.gz",
        "install-chuli-app-windows.ps1",
    )
    expected = {*files, CHECKSUMS} if check else set(files)
    actual = {path.name for path in directory.iterdir()}
    missing, extra = expected - actual, actual - expected
    if not check:
        extra.discard(CHECKSUMS)  # A repeated preparation may replace an earlier manifest.
    if missing or extra:
        raise ValueError(f"Invalid asset set (missing: {sorted(missing)}, unexpected: {sorted(extra)})")
    for name in expected:
        path = directory / name
        if path.is_symlink() or not path.is_file() or not path.stat().st_size:
            raise ValueError(f"Invalid release asset: {name}")

    profile, windows, linux, macos, _, app_windows, app_linux, app_macos, _ = (directory / name for name in files)
    for path, validate in ((profile, lambda path: verify_zip(path, version)),
                           (windows, verify_zip), (linux, verify_tar), (macos, verify_tar),
                           (app_windows, lambda path: verify_zip(path, members=("chuli-app.exe", *APP_NOTICES))),
                           (app_linux, lambda path: verify_tar(path, ("chuli-app", *APP_NOTICES))),
                           (app_macos, lambda path: verify_tar(path, ("chuli-app", *APP_NOTICES)))):
        try:
            validate(path)
        except (OSError, ValueError, EOFError, zipfile.BadZipFile, tarfile.TarError) as exc:
            raise ValueError(f"{path.name}: {exc}") from exc
    for asset, source in INSTALLERS.items():
        if (directory / asset).read_bytes() != (ROOT / source).read_bytes():
            raise ValueError(f"Packaged installer differs from the reviewed source: {asset}")
    return "".join(f"{digest(directory / name)}  {name}\n" for name in files).encode("ascii")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("version")
    parser.add_argument("directory", type=Path)
    parser.add_argument("--check", action="store_true", help="Compare with the prepared checksum manifest")
    parser.add_argument("--published", action="store_true", help="Also verify existing release metadata from stdin")
    args = parser.parse_args()
    if args.published and not args.check:
        parser.error("--published requires --check")
    try:
        manifest = candidate_manifest(args.version, args.directory, args.check)
        destination = args.directory / CHECKSUMS
        if args.check:
            if destination.read_bytes() != manifest:
                raise ValueError("Prepared SHA256SUMS.txt does not match the assets")
            if args.published:
                verify_published(args.directory, json.load(sys.stdin))
        else:
            with NamedTemporaryFile(dir=args.directory, delete=False) as temporary:
                staging = Path(temporary.name)
            try:
                staging.write_bytes(manifest)
                staging.replace(destination)
            finally:
                staging.unlink(missing_ok=True)
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        parser.exit(1, f"Release candidate rejected: {exc}\n")
    print(f"Release candidate verified for v{args.version}")


if __name__ == "__main__":
    main()
