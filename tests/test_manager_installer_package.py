"""The standalone Windows installers are shipped from reviewed source bytes."""
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]


class ManagerInstallerPackage(unittest.TestCase):
    def test_installer_assets_are_exact_source_and_only_expected_files(self):
        with tempfile.TemporaryDirectory(prefix="chuli-installer-package-") as folder:
            result = subprocess.run(
                [sys.executable, "-X", "utf8", "-B", str(ROOT / "scripts/package_release.py"), "installer", folder],
                capture_output=True, text=True,
            )
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
            target = Path(folder)
            expected = {"install-chuli-windows.ps1": "install-manager.ps1", "install-chuli-app-windows.ps1": "install-app.ps1"}
            self.assertEqual({p.name for p in target.iterdir()}, set(expected))
            for asset, source in expected.items():
                self.assertEqual((target / asset).read_bytes(), (ROOT / "scripts" / source).read_bytes())
