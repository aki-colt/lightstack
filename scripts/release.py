"""Build from a clean checkout. No network publication or service registration."""
import hashlib
import json
from pathlib import Path
import re
import shutil
import subprocess as sp
import sys
import tarfile
import zipfile

TARGETS = {f"{os}-{arch}" for os in ("linux", "windows", "darwin")
           for arch in ("amd64", "arm64")}
NUMBER = r"(?:0|[1-9][0-9]*)"
IDENT = rf"(?:{NUMBER}|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*)"
TAG = rf"v?{NUMBER}\.{NUMBER}\.{NUMBER}(?:-{IDENT}(?:\.{IDENT})*)?"


def version(tag):
    if len(tag) > 80 or not re.fullmatch(TAG, tag):
        raise ValueError("Expected X.Y.Z with optional v prefix and prerelease suffix")
    return tag


def digest(path):
    h = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1 << 20), b""):
            h.update(block)
    return h.hexdigest()


def prefix(tag, target):
    return f"lightstack-{version(tag)}-{target}"


def expected(tag, target):
    base = prefix(tag, target)
    suffix = ".zip" if target.startswith("windows") else ".tar.gz"
    files = {base + "-" + c + suffix for c in ("client", "server", "both")}
    if target.startswith("darwin"):
        files.add(base + ".pkg")
    if target.startswith("windows"):
        files.add(base + "-setup.exe")
    if target.startswith("linux"):
        files.update(base + "-" + c + ".deb" for c in ("client", "server"))
    return files


def verify(directory, tag):
    names = set()
    for target in TARGETS:
        files = expected(tag, target)
        sums = prefix(tag, target) + ".sha256"
        manifest = directory / sums
        if not manifest.is_file():
            raise ValueError("Missing " + sums)
        lines = sorted(digest(directory / name) + "  " + name for name in files)
        if sorted(manifest.read_text().splitlines()) != lines:
            raise ValueError("Invalid checksums")
        names.update(files | {sums})
    if names != {p.name for p in directory.iterdir()}:
        raise ValueError("Unexpected release files")


def check_tree(root, os, choice):
    exe = ".exe" if os == "windows" else ""
    for name in ("desktop", "lightstack", "server"):
        want = choice == "both" or (name == "server") == (choice == "server")
        if (root / (name + exe)).is_file() != want:
            raise ValueError("Component mismatch")
    for doc in root.rglob("*.md"):
        for ref in re.findall(r"\]\(([^)\s]+)\)", doc.read_text(encoding="utf8")):
            path = ref.split("#")[0]
            if path and "://" not in path and not (doc.parent / path).exists():
                raise ValueError("Broken packaged link in " + doc.name)
    for file in ("LICENSE", "NOTICE.md", "third_party/notices/THIRD-PARTY.txt"):
        if not (root / file).is_file():
            raise ValueError("Missing license")
    for file in ("web/app.wasm", "web/wasm_exec.js", "web/index.html", "web/THIRD-PARTY.txt"):
        if (root / file).is_file() != (choice != "client"):
            raise ValueError("Web asset mismatch")
    if choice != "client" and digest(root / "web/THIRD-PARTY.txt") != digest(root / "third_party/notices/THIRD-PARTY.txt"):
        raise ValueError("Notice mismatch")


def archive(root, dest, win):
    if win:
        with zipfile.ZipFile(dest, "x", zipfile.ZIP_DEFLATED) as z:
            for file in sorted(root.rglob("*")):
                if file.is_file():
                    z.write(file, file.relative_to(root.parent))
    else:
        def scrub(member):
            member.uid = member.gid = member.mtime = 0
            member.uname = member.gname = ""
            return member
        with tarfile.open(dest, "x:gz", compresslevel=4) as tar:
            tar.add(root, arcname=root.name, filter=scrub)


def build(target, tag):
    if target not in TARGETS:
        raise ValueError("Unknown target")
    os, arch = target.split("-")
    if sp.check_output(["go", "env", "GOOS", "GOARCH"], text=True).split() != [os, arch]:
        raise ValueError("Native runner required")
    base = prefix(tag, target)
    if sp.check_output(["git", "status", "--porcelain", "--untracked-files=all"]):
        raise ValueError("Build from a clean checkout")
    work = Path("out", base).resolve()
    work.mkdir(parents=True)
    dist = Path("out", "assets").resolve()
    dist.mkdir(exist_ok=True)
    roots = {}
    commit = sp.check_output(["git", "rev-parse", "HEAD"], text=True).strip()
    for choice in ("client", "server", "both"):
        sp.run(["go", "run", "./cmd/bundle", "-os", os, "-arch", arch,
                "-component", choice, "-version", tag, "-out", work], check=True)
        root = work / ("lightstack-" + target + ("" if choice == "both" else "-" + choice))
        roots[choice] = root
        check_tree(root, os, choice)
        (root / "build.json").write_text(json.dumps(dict(version=tag, commit=commit,
            component=choice, target=target, signed=False)) + "\n")
        win = os == "windows"
        if choice != "server":
            shutil.copy("scripts/cli-path." + ("ps1" if win else "sh"), root)
        archive(root, dist / (base + "-" + choice + (".zip" if win else ".tar.gz")), win)
    sp.run([sys.executable, "scripts/check_cli.py", roots["client"], roots["server"]], check=True)
    from installers import package
    package(work, roots, dist, base, os, arch, tag)
    sums = [digest(dist / f) + "  " + f for f in sorted(expected(tag, target))]
    (dist / (base + ".sha256")).write_bytes(("\n".join(sums) + "\n").encode())


if __name__ == "__main__":
    if sys.argv[1] == "verify":
        verify(Path(sys.argv[2]), version(sys.argv[3]))
    elif sys.argv[1] == "check":
        print(version(sys.argv[2]))
    elif sys.argv[1] == "build":
        build(sys.argv[2], version(sys.argv[3]))
    else:
        raise SystemExit("Use check, verify or build")
