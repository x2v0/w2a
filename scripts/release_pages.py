#!/usr/bin/env python3
"""Update x2v0/wta-repo (gh-pages): Packages, Packages.gz, wta.list, .deb, .sha256."""
import pathlib, re, sys, shutil, subprocess, hashlib

ver_arg = sys.argv[1] if len(sys.argv) > 1 else "dev"
root = pathlib.Path("wta.yml").read_text(encoding="utf-8")
get = lambda k: re.search(k + r":\s*(\S+)", root).group(1)
name, ver, arch = get("Package"), get("Version"), get("Architecture")
deb_src = pathlib.Path("bin") / f"{name}_{ver}_{arch}.deb"
if not deb_src.exists():
    print(f"{deb_src} not found (run make pkg)", file=sys.stderr); sys.exit(1)

work = pathlib.Path.home() / "tmp" / "wta-repo"
if work.exists():
    shutil.rmtree(work)
r = subprocess.run(["git", "clone", "--branch", "gh-pages", "--depth", "1",
                    "https://github.com/x2v0/wta-repo.git", str(work)],
                   capture_output=True, text=True)
if r.returncode != 0:
    print(r.stdout); print(r.stderr, file=sys.stderr); sys.exit(1)

shutil.copy2(deb_src, work / deb_src.name)
sha = hashlib.sha256((work / deb_src.name).read_bytes()).hexdigest()
(work / (deb_src.name + ".sha256")).write_text(sha + "  " + deb_src.name + "\n", encoding="utf-8")

(work / "wta.list").write_text(
    "deb [trusted=yes] https://x2v0.github.io/wta-repo/ termux extras\n", encoding="utf-8")

size = (work / deb_src.name).stat().st_size
contents = f"""Package: {name}
Version: {ver}
Architecture: {arch}
Filename: ./{deb_src.name}
Size: {size}
SHA256: {sha}
Maintainer: x2v0
Homepage: https://github.com/x2v0/w2a
Description: Swiss knife for APK (build/sign/inspect/diff/serve).
"""
(work / "Packages").write_text(contents, encoding="utf-8")
subprocess.run(["gzip", "-kf", str(work / "Packages")], check=True)

for cmd in (["git", "add", "-A"],
            ["git", "-c", "user.name=x2v0", "-c", "user.email=valeriy.onuchin@yandex.ru",
             "commit", "-m", f"wta {ver} ({arch})"],
            ["git", "push", "origin", "gh-pages"]):
    r = subprocess.run(cmd, cwd=str(work), capture_output=True, text=True)
    if r.returncode != 0:
        print(r.stdout); print(r.stderr, file=sys.stderr); sys.exit(1)
print(f"[OK] wta-repo gh-pages updated: {name} {ver} ({arch})")
