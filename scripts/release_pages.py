#!/usr/bin/env python3
"""Update x2v0/wta-repo (gh-pages): Termux/Debian repo structure
(dists/termux/extras/binary-aarch64/Packages + Release) + root Packages/wta.list.
"""
import pathlib, re, sys, shutil, subprocess, hashlib, gzip, os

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

# 1. Копируем .deb в корень и в dists/.../binary-aarch64/
shutil.copy2(deb_src, work / deb_src.name)
bin_a64 = work / "dists" / "termux" / "extras" / "binary-aarch64"
bin_a64.mkdir(parents=True, exist_ok=True)
shutil.copy2(deb_src, bin_a64 / deb_src.name)
sha = hashlib.sha256((work / deb_src.name).read_bytes()).hexdigest()
(work / (deb_src.name + ".sha256")).write_text(sha + "  " + deb_src.name + "\n", encoding="utf-8")
shutil.copy2(work / (deb_src.name + ".sha256"), bin_a64 / (deb_src.name + ".sha256"))

# 2. Packages в dists/.../binary-aarch64/ (Termux: relative Filename)
size = (work / deb_src.name).stat().st_size
pkg_body = f"""Package: {name}
Version: {ver}
Architecture: {arch}
Filename: ./{deb_src.name}
Size: {size}
SHA256: {sha}
Maintainer: x2v0
Homepage: https://github.com/x2v0/w2a
Description: Swiss knife for APK (build/sign/inspect/diff/serve).
"""
(bin_a64 / "Packages").write_text(pkg_body, encoding="utf-8")
subprocess.run(["gzip", "-kf", str(bin_a64 / "Packages")], check=True)

# 3. Contents-aarch64 (опционально)
(work / "dists" / "termux" / "extras" / "Contents-aarch64").write_text(
    "usr/bin/wta
", encoding="utf-8")
subprocess.run(["gzip", "-kf", str(work / "dists" / "termux" / "extras" / "Contents-aarch64")], check=True)

# 4. Release (Termux: хэши для Packages/Packages.xz/Contents)
def h(p):
    b = p.read_bytes()
    return hashlib.md5(b).hexdigest(), hashlib.sha1(b).hexdigest(), hashlib.sha256(b).hexdigest(), hashlib.sha512(b).hexdigest()

files = {
    "extras/binary-aarch64/Packages": bin_a64 / "Packages",
    "extras/binary-aarch64/Packages.xz": bin_a64 / "Packages.xz",
    "extras/Contents-aarch64": work / "dists" / "termux" / "extras" / "Contents-aarch64",
    "extras/Contents-aarch64.xz": work / "dists" / "termux" / "extras" / "Contents-aarch64.xz",
}
rel = f"""Codename: termux
Version: 1
Architectures: aarch64
Description: termux repository
Suite: termux
Date: 2026-12-17 18:00:00 UTC
Components: extras
MD5Sum:
"""
for relpath, p in files.items():
    md5, sha1, sha256, sha512 = h(p)
    rel += f" {md5} {p.stat().st_size} {relpath}\n"
rel += "SHA1:\n"
for relpath, p in files.items():
    md5, sha1, sha256, sha512 = h(p)
    rel += f" {sha1} {p.stat().st_size} {relpath}\n"
rel += "SHA256:\n"
for relpath, p in files.items():
    md5, sha1, sha256, sha512 = h(p)
    rel += f" {sha256} {p.stat().st_size} {relpath}\n"
rel += "SHA512:\n"
for relpath, p in files.items():
    md5, sha1, sha256, sha512 = h(p)
    rel += f" {sha512} {p.stat().st_size} {relpath}\n"
(work / "dists" / "termux" / "Release").write_text(rel, encoding="utf-8")

# 5. root Packages/wta.list (совместимость)
(work / "Packages").write_text(pkg_body, encoding="utf-8")
subprocess.run(["gzip", "-kf", str(work / "Packages")], check=True)
(work / "wta.list").write_text(
    "deb [trusted=yes] https://x2v0.github.io/wta-repo/ termux extras\n", encoding="utf-8")

# 6. git add/commit/push
for cmd in (["git", "add", "-A"],
            ["git", "-c", "user.name=x2v0", "-c", "user.email=valeriy.onuchin@yandex.ru",
             "commit", "-m", f"wta {ver} ({arch}) — dists/termux/extras/binary-aarch64"],
            ["git", "push", "origin", "gh-pages"]):
    r = subprocess.run(cmd, cwd=str(work), capture_output=True, text=True)
    if r.returncode != 0:
        print(r.stdout); print(r.stderr, file=sys.stderr); sys.exit(1)
print(f"[OK] wta-repo gh-pages updated: {name} {ver} ({arch}) (dists/termux/extras/binary-aarch64)")
