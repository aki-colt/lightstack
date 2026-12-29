"""Native packaging adapters. Run only on the matching build host."""
from pathlib import Path
import shutil
import subprocess as sp


def deb_control(item, arch, version):
    runtime = ""
    if item == "client":
        # Match MyGo's native window minimum (cmd/mygo/deb.go).
        runtime = ("Depends: libgtk-4-1 (>= 4.14), gstreamer1.0-plugins-base, "
                   "gstreamer1.0-plugins-good, gstreamer1.0-libav\n"
                   "Recommends: gstreamer1.0-tools\n")
    return (f"Package: lightstack-{item}\nVersion: {version}\nArchitecture: {arch}\n"
            "Maintainer: LightStack <noreply@github.com>\n"
            f"{runtime}Description: LightStack personal media library {item}\n")


def package_version(tag, platform):
    version = tag.removeprefix("v")
    if platform == "linux":
        return version.replace("-", "~", 1)
    return version.split("-", 1)[0]


def deb(work, roots, dist, base, arch, tag):
    for item in ("client", "server"):
        root = work / ("deb-" + item)
        dest = root / "usr/lib/lightstack" / item
        shutil.copytree(roots[item], dest)
        (root / "DEBIAN").mkdir()
        version = package_version(tag, "linux")
        (root / "DEBIAN/control").write_text(deb_control(item, arch, version))
        bin_dir = root / "usr/bin"
        bin_dir.mkdir()
        for link, target in ([("lightstack", "lightstack"), ("lightstack-desktop", "desktop")]
                             if item == "client" else [("lightstack-server", "server")]):
            (bin_dir / link).symlink_to(f"../lib/lightstack/{item}/{target}")
        out = dist / (base + "-" + item + ".deb")
        sp.run(["dpkg-deb", "--root-owner-group", "--build", root, out], check=True)
        sp.run(["dpkg-deb", "--info", out], check=True)


def mac(work, roots, dist, base, tag):
    # Install under the user's home without privileged scripts or service changes.
    names = ("client", "server")
    components = []
    for item in names:
        ident = "org.lightstack." + item
        filename = item + ".pkg"
        sp.run(["pkgbuild", "--root", roots[item], "--identifier", ident,
                "--version", package_version(tag, "darwin"),
                "--install-location", "/Applications/LightStack/" + item,
                work / filename], check=True)
        title = "Client and CLI" if item == "client" else "Headless server"
        components.append(f'<choice id="{item}" title="{title}" start_selected="true">'
                          f'<pkg-ref id="{ident}"/></choice>'
                          f'<pkg-ref id="{ident}">{filename}</pkg-ref>')
    lines = "".join(f'<line choice="{s}"/>' for s in names)
    xml = work / "distribution.xml"
    xml.write_text('<installer-gui-script minSpecVersion="2"><title>LightStack</title>'
                   '<domains enable_anywhere="false" enable_currentUserHome="true" enable_localSystem="false"/>'
                   '<options customize="always" require-scripts="false"/>'
                   f'<choices-outline>{lines}</choices-outline>' + "".join(components)
                   + '</installer-gui-script>')
    path = dist / (base + ".pkg")
    sp.run(["productbuild", "--distribution", xml, "--package-path", work, path], check=True)
    sp.run(["pkgutil", "--expand", path, work / "inspection"], check=True)


def package(work, roots, dist, base, os, arch, tag):
    if os == "linux":
        deb(work, roots, dist, base, arch, tag)
    elif os == "darwin":
        mac(work, roots, dist, base, tag)
    else:
        sp.run(["ISCC.exe", "/DClient=" + str(roots["client"]), "/DServer=" + str(roots["server"]),
                "/DVersion=" + tag, "/DArch=" + arch, "/O" + str(dist),
                "/F" + base + "-setup", "scripts/windows.iss"], check=True)
