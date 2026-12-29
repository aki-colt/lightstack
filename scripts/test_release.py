"""Portable registration and release gate tests. Never modify the host user's PATH."""
from pathlib import Path
import os
import shutil
import subprocess as sp
import tempfile
import unittest

from release import version, verify


class Release(unittest.TestCase):
    def test_debian_native_window_dependencies(self):
        from installers import deb_control
        for arch in ("amd64", "arm64"):
            with self.subTest(arch=arch):
                client = deb_control("client", arch, "1.0.0")
                deps = next(line for line in client.splitlines() if line.startswith("Depends: "))
                self.assertIn("libgtk-4-1 (>= 4.14)", deps.removeprefix("Depends: ").split(", "))
                self.assertNotIn("webkit", client.lower())
                server = deb_control("server", arch, "1.0.0")
                self.assertNotRegex(server.lower(), "gtk|webkit|gstreamer|libgst")

    def test_debian_video_dependencies(self):
        from installers import deb_control
        client = deb_control("client", "amd64", "1.0.0")
        deps = next(line for line in client.splitlines() if line.startswith("Depends: "))
        for plugin in ("gstreamer1.0-plugins-base", "gstreamer1.0-plugins-good", "gstreamer1.0-libav"):
            self.assertIn(plugin, deps)
        self.assertNotIn("gstreamer", deb_control("server", "arm64", "1.0.0"))

    def test_version(self):
        for tag in ("0.0.1", "1.2.3-beta.1", "v1.0.0", "v1.2.3-beta.1", "v0.1.0-rc"):
            self.assertEqual(version(tag), tag)
        for tag in ("", "dev", "0.0", "00.0.1", "0.0.1-01", "0.0.1+build", "vv1.0.0",
                    "v1.2", "v01.1.0", "v1.2.0-01", "v1.2.3-..", "v2.3.4\n", "v1.0.0;cmd"):
            with self.assertRaises(ValueError):
                version(tag)

    def test_native_package_versions(self):
        from installers import package_version
        for tag in ("0.0.1", "v0.0.1"):
            self.assertEqual(package_version(tag, "linux"), "0.0.1")
            self.assertEqual(package_version(tag, "darwin"), "0.0.1")
            self.assertEqual(package_version(tag + "-rc.1", "linux"), "0.0.1~rc.1")
            self.assertEqual(package_version(tag + "-rc.1", "darwin"), "0.0.1")

    def test_missing_assets(self):
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaises(ValueError):
                verify(Path(tmp), "v1.0.0")

    @unittest.skipIf(os.name == "nt", "Unix registration only")
    def test_user_link(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            link = root / ".local/bin/lightstack"
            env = dict(os.environ, HOME=tmp, PATH=str(link.parent) + ":/usr/bin:/bin")
            src = root / "Client folder"
            src.mkdir()
            shutil.copy("scripts/cli-path.sh", src)
            (src / "lightstack").write_text('#!/bin/sh\necho "$1"\n')
            (src / "lightstack").chmod(0o755)

            def register(*args, code=0):
                self.assertEqual(sp.run(["sh", src / "cli-path.sh", *args],
                                        env=env, cwd=root, capture_output=True).returncode, code)
            register("--no-path")
            self.assertFalse(link.exists())
            register()
            register()
            self.assertEqual(sp.check_output(["sh", "-c", "lightstack ok"], env=env, cwd=root).strip(), b"ok")
            register("--remove")
            self.assertFalse(link.exists())
            link.write_text("other")
            register(code=1)
            register("--remove")
            self.assertEqual(link.read_text(), "other")


if __name__ == "__main__":
    unittest.main()
