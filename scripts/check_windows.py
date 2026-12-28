"""Exercise a real per-user installation. Run only on a disposable Windows account."""
from pathlib import Path
import argparse
from contextlib import contextmanager
import os
import shutil
import subprocess as sp
import tempfile
import time
import winreg


def setting(name):
    with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Environment") as key:
        try:
            return winreg.QueryValueEx(key, name)
        except FileNotFoundError:
            return None, None


def snapshot():
    return (setting("Path"), setting("LIGHTSTACK_MANAGED_CLI_DIRECTORY"),
            setting("LIGHTSTACK_CREATED_USER_PATH"))


@contextmanager
def workspace():
    # Keep the uninstaller available for diagnosis if cleanup fails.
    root = Path(tempfile.mkdtemp()).resolve()
    yield root
    shadow = root / "other"
    if shadow.exists():
        (shadow / "lightstack.cmd").unlink(missing_ok=True)
        shadow.rmdir()
    root.rmdir()


def test(setup, arch):
    app = "LightStack-" + arch + "_is1"
    key = r"Software\Microsoft\Windows\CurrentVersion\Uninstall" + "\\" + app
    try:
        with winreg.OpenKey(winreg.HKEY_CURRENT_USER, key):
            raise RuntimeError("Existing installation")
    except FileNotFoundError:
        pass
    before = snapshot()
    if any(item[1] is not None for item in before[1:]) or shutil.which("lightstack") or (
        Path(os.environ["APPDATA"]) / "Microsoft/Windows/Start Menu/Programs/LightStack.lnk"
    ).exists():
        raise RuntimeError("Requires a clean test user")
    flags = ["/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/SP-"]
    with workspace() as root:
        dest = root / "Client folder"
        client = dest / "client"

        def install(kind, *tasks, env=None):
            sp.run([setup, *flags, "/DIR=" + str(dest), "/TYPE=" + kind, *tasks],
                   env=env, check=True, timeout=120)

        def remove():
            try:
                with winreg.OpenKey(winreg.HKEY_CURRENT_USER, key) as registration:
                    name = winreg.QueryValueEx(registration, "UninstallString")[0].strip('"')
            except FileNotFoundError:
                name = None
            if name:
                uninstall = Path(name).resolve(strict=True)
                if uninstall.parent != dest or not uninstall.match("unins[0-9][0-9][0-9].exe"):
                    raise RuntimeError("Refusing to uninstall an unrelated package")
                sp.run([uninstall, *flags], check=True, timeout=120)
                for _ in range(100):
                    if not dest.exists():
                        break
                    time.sleep(.1)
            assert snapshot() == before
            assert not dest.exists(), "Uninstall left files in " + str(dest)

        try:
            install("client")
            assert not (dest / "server").exists()
            first = snapshot()
            assert first[1][0] == str(client), "CLI registration failed"
            assert first[0][0].split(";").count(str(client)) == 1
            if before[0][1] is not None:
                assert first[0][1] == before[0][1]
                assert first[2] == before[2]
            raw = before[0][0] or ""
            assert first[0][0] == (raw + ";" if raw else "") + str(client)
            fresh = dict(os.environ, PATH=os.environ["PATH"] + ";" + os.path.expandvars(first[0][0]))
            sp.run(["cmd.exe", "/d", "/c", "lightstack --help"], cwd=root, env=fresh,
                   check=True, timeout=30, stdout=sp.DEVNULL)
            install("client", "/TASKS=clipath")
            assert snapshot() == first
            install("client", "/TASKS=!clipath")
            assert snapshot() == before
            install("both", "/TASKS=clipath")
            assert (dest / "server/server.exe").is_file() and snapshot() == first
            remove()
            shadow = root / "other"
            shadow.mkdir()
            (shadow / "lightstack.cmd").write_text("@exit /b 42\n")
            install("client", "/TASKS=clipath", env=dict(os.environ, PATH=str(shadow) + ";" + os.environ["PATH"]))
            assert snapshot() == before
            assert (shadow / "lightstack.cmd").read_text() == "@exit /b 42\n"
            remove()
            install("server")
            assert not client.exists() and (dest / "server/server.exe").is_file()
        finally:
            remove()


if __name__ == "__main__":
    if not __debug__:
        raise RuntimeError("Checks require Python assertions")
    parser = argparse.ArgumentParser()
    parser.add_argument("setup", type=Path)
    parser.add_argument("arch", choices=["amd64", "arm64"])
    parser.add_argument("--disposable-user", required=True, action="store_true")
    args = parser.parse_args()
    test(args.setup.resolve(strict=True), args.arch)
    print("Windows user installation and PATH checks passed")
