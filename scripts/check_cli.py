"""Exercise installed Client and Server against disposable libraries only."""
import json
import os
from pathlib import Path
import secrets
import subprocess as sp
import sys
import tempfile
import time
import socket

exe = ".exe" if os.name == "nt" else ""
cli, host = (Path(arg).resolve() for arg in sys.argv[1:3])
binary, server = cli / ("lightstack" + exe), host / ("server" + exe)
assert not (host / binary.name).exists() and not (cli / server.name).exists()
env = {k: v for k, v in os.environ.items() if not k.startswith("LIGHTSTACK_")}


def check(*args, code=0, password=""):
    result = sp.run([binary, "--json", *args], env=env, text=True,
                    input=password, capture_output=True, timeout=45)
    assert not password or password not in result.stdout + result.stderr
    body = json.loads(result.stdout)
    assert body["code"] == result.returncode == code, (args[-2:], body.get("error"), result.returncode)
    assert "ViewID" not in result.stdout
    return body.get("data")


with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    media = root / "Media"
    media.mkdir()
    (media / "Cloud.txt").write_text("Short story", encoding="utf8")
    local = ["--media", media, "--state", root / "local.db"]
    print(check("--version"))
    if os.name != "nt" and (cli / "cli-path.sh").exists():
        isolated = dict(env, HOME=tmp, PATH=str(root / ".local/bin") + ":/usr/bin:/bin")
        def path_mode(option):
            sp.run(["sh", cli / "cli-path.sh", option], env=isolated, check=True)
        path_mode("--no-path")
        path_mode("--path")
        sp.run(["sh", "-c", "lightstack --help"], env=isolated, cwd=root, check=True, stdout=sp.DEVNULL)
        path_mode("--remove")
        assert not (root / ".local/bin/lightstack").is_symlink()
    assert check(*local, "library", "search", "cloud")["items"]
    check(*local, "collections", "create", "Local")
    assert "Local" in str(check(*local, "collections", "list"))
    key = secrets.token_urlsafe()
    users = {}
    for name in ("editor", "reader"):
        path = root / (name + ".json")
        sp.run([server, "create-account", name, path], input=key, text=True, check=True, env=env)
        users.update(json.loads(path.read_text()))
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        addr = "127.0.0.1:%d" % sock.getsockname()[1]
    state = root / "service.db"
    extra = root / "Extra"
    extra.mkdir()
    p = sp.Popen([server, "-media", media, "-state", state, "-listen", addr,
                  "-base-path", "/library/", "-uploader", "editor", "-upload-to", "Books=.",
                  "-folder-manager", "editor", "-scan-tree", "Extra=" + str(extra)],
                 env=dict(env, LIGHTSTACK_ACCOUNTS=json.dumps(users)))
    try:
        for _ in range(150):
            if p.poll() is not None:
                raise RuntimeError("server exited")
            try:
                with socket.create_connection(("127.0.0.1", int(addr.split(":")[1])), .1):
                    break
            except OSError:
                time.sleep(.1)
        remote = ["--server", "http://" + addr + "/library/"]
        instance = check(*remote, "health")["instance"]
        check("--media", media, "--state", state, "library", "list", code=5)

        def call(*args, user="editor", code=0, secret=key):
            return check(*remote, "--instance", instance, "--account", user, "--yes",
                         "--password-stdin", *args, password=secret, code=code)

        call("auth", "check", secret="invalid", code=3)
        item = call("library", "search", "cloud")["items"][0]["ID"]
        rev = call("library", "info", item)["MetadataRevision"]
        edit = ("metadata", "set", item, rev, '{"Title":"Rain","Tags":"storm"}')
        call(*edit, user="reader", code=1)
        call(*edit)
        assert call("library", "search", "storm")["items"]
        call("collections", "create", "Fiction")
        folder = call("collections", "list")["collections"]["Folders"][0]["ID"]
        call("collections", "add", folder, item)
        assert not call("collections", "list", user="reader")["memberships"]
        call("bookmarks", "add", item, "0", "Opening")
        assert call("bookmarks", "list", item)["own"]
        call("progress", "set", item, "0")
        call("scan", "list")
        assert not call("bookmarks", "list", item, user="reader")["own"]
        mark = call("bookmarks", "list", item)["own"][0]
        call("bookmarks", "edit", item, mark["ID"], str(mark["Revision"]), "Start")
        call("family", "create")
        call("family", "invite", "reader")
        invitation = call("family", "show", user="reader")["Incoming"][0]["ID"]
        call("family", "accept", invitation, user="reader")
        assert call("bookmarks", "list", item, user="reader")["family"][0]["Author"] == "editor"
        assert call("--shelf", "editor", "collections", "list", user="reader")["memberships"]
        call("family", "leave", user="reader")
        call("family", "disband")
        assert not call("bookmarks", "list", item, user="reader")["family"]
        snapshot = call("collections", "list")
        call("collections", "remove", snapshot["memberships"][0]["ID"], snapshot["collections"]["Revision"])
        revision = call("collections", "list")["collections"]["Revision"]
        call("collections", "delete", folder, revision)
        assert not call("collections", "list")["collections"]["Folders"]
        assert (media / "Cloud.txt").read_text() == "Short story"
        assert call("library", "page", item, "0")["Text"]
        call("scan", "run")
        book = root / "Extra.txt"
        book.write_text("Second story", encoding="utf8")
        call("upload", "add", book, "Books", "Second story")
        assert call("library", "search", "Second")["items"]
        assert not call("sources", "list")
        print("PASS offline, profile lock, mounted HTTP, permissions, edits and upload")
    finally:
        p.terminate()
        p.wait(timeout=10)
