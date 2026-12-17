#!/usr/bin/env python3
"""Build wta_<ver>_<arch>.deb from wta.yml via dpkg-deb."""
import pathlib, re, sys, os, shutil, subprocess

root = pathlib.Path("wta.yml").read_text(encoding="utf-8")
get = lambda k: re.search(k + r":\s*(\S+)", root).group(1)
name, ver, arch = get("Package"), get("Version"), get("Architecture")

work = pathlib.Path.home() / "tmp" / "wta-pkg"
if work.exists():
    shutil.rmtree(work)
(work / "DEBIAN").mkdir(parents=True, exist_ok=True)

(work / "DEBIAN" / "control").write_text(
    f"Package: {name}\n"
    f"Version: {ver}\n"
    f"Architecture: {arch}\n"
    f"Maintainer: x2v0\n"
    f"Description: Swiss knife for APK (build/sign/inspect/diff/serve).\n"
    f"Homepage: https://github.com/x2v0/w2a\n"
    f"Installation-Prefix: /data/data/com.termux/files/usr\n",
    encoding="utf-8")
(work / "DEBIAN" / "postinst").write_text(
    "#!/data/data/com.termux/files/usr/bin/sh\nexit 0\n", encoding="utf-8")
os.chmod(work / "DEBIAN" / "postinst", 0o755)

bin_dir = work / "data" / "data" / "com.termux" / "files" / "usr" / "bin"
bin_dir.mkdir(parents=True, exist_ok=True)
src = pathlib.Path("bin/wta")
if not src.exists():
    print("bin/wta not found (run make build)", file=sys.stderr); sys.exit(1)
(bin_dir / "wta").write_bytes(src.read_bytes())
os.chmod(bin_dir / "wta", 0o755)

share = work / "data" / "data" / "com.termux" / "files" / "usr" / "share" / "wta"
share.mkdir(parents=True, exist_ok=True)
ext = pathlib.Path("EXTERNALS.md")
if ext.exists():
    (share / "EXTERNALS.md").write_bytes(ext.read_bytes())

out = pathlib.Path("bin") / f"{name}_{ver}_{arch}.deb"
out.parent.mkdir(parents=True, exist_ok=True)
r = subprocess.run(["dpkg-deb", "--build", str(work), str(out)], capture_output=True, text=True)
if r.returncode != 0:
    print(r.stdout); print(r.stderr, file=sys.stderr); sys.exit(1)
print(f"[OK] {out} ({out.stat().st_size} bytes)")
subprocess.run(["sha256sum", str(out)], stdout=open(str(out) + ".sha256", "w"), check=True)
