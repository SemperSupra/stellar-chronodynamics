#!/usr/bin/env bash
set -euo pipefail
out=$(realpath "$1")
d=$(mktemp -d)
trap 'rm -rf "$d"' EXIT
mkdir -p "$d"/{tools,workbench,notices}

# Derive notices from actual linked modules, not a local untracked directory.
# The actor job has downloaded and verified these against actors14/go.sum.
GOTOOLCHAIN=local GOWORK=off GOPROXY=off python3 - "$out/worldbuilding-mcp" "$d/notices" <<'PY'
import json
from pathlib import Path
import shutil
import subprocess
import sys

binary, dest = map(Path, sys.argv[1:])
actor = Path("actors14").resolve()
sums = set((actor / "go.sum").read_text().splitlines())
def go(*args):
    return subprocess.check_output(["go", *args], cwd=actor, text=True)
def require(condition, message):
    if not condition:
        raise SystemExit(message)
build = go("version", "-m", str(binary))
linked = []
for line in build.splitlines():
    fields = line.strip().split()
    if not fields:
        continue
    require(fields[0] != "=>", "Refuse replacement module in linked build")
    if fields[0] == "dep":
        require(len(fields) == 4, "Missing linked module checksum")
        linked.append(tuple(fields[1:]))
require(any(p == "github.com/modelcontextprotocol/go-sdk" for p, _, _ in linked),
        "Expected linked MCP SDK missing")
index = []
for module, version, checksum in sorted(linked):
    require(f"{module} {version} {checksum}" in sums, f"Unpinned linked module: {module}")
    meta = json.loads(go("list", "-mod=readonly", "-m", "-json", module))
    require(meta.get("Path") == module and meta.get("Version") == version
            and not meta.get("Replace") and meta.get("Dir"), f"Unresolved module: {module}")
    path = Path(module)
    require(not path.is_absolute() and ".." not in path.parts, "Invalid module path")
    target = dest / "modules" / path
    target.mkdir(parents=True, exist_ok=True)
    names = []
    for source in sorted(Path(meta["Dir"]).iterdir()):
        upper = source.name.upper()
        if source.is_file() and not upper.endswith(".GO") and upper.startswith(("LICENSE", "LICENCE", "COPYING", "NOTICE", "PATENTS", "COPYRIGHT")):
            shutil.copyfile(source, target / source.name)
            names.append(source.name)
    require(any(n.upper().startswith(("LICENSE", "LICENCE", "COPYING")) for n in names),
            f"No license material in verified module: {module}")
    index.append({"path": module, "version": version, "sum": checksum, "files": names})
goroot = Path(go("env", "GOROOT").strip())
require((goroot / "LICENSE").is_file(), "Missing Go runtime license")
runtime = dest / "go-runtime"
runtime.mkdir()
for name in ("LICENSE", "PATENTS"):
    if (goroot / name).is_file():
        shutil.copyfile(goroot / name, runtime / name)
(dest / "linked-modules.json").write_text(json.dumps(index, indent=2, sort_keys=True) + "\n")
print(f"PASS retained licenses for {len(index)} pinned linked modules and Go runtime")
PY

cp R018.md R019.md check_stdio.py "$d/"
cp tools/install15.py tools/*1[678].cjs tools/pins19.cjs tools/parity19.py tools/lore19.py tools/test_lore19.py tools/reader19.py "$d/tools/"
cp workbench/{resources16,migration16,season16,relief17,relief18,welfare18}.js "$d/workbench/"
cp "$out"/{WorldBuilding-R018.html,atlas.json,sites.json,cases.json,integrated-timely.json,workbench-journal,worldbuilding-mcp,actors14.sum,population.json,model.txt} "$d/"
cp "$out"/{WorldBuilding-R019-Lore.html,lore19.json} "$d/"
chmod +x "$d"/{worldbuilding-mcp,workbench-journal}
(cd "$d" && find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS)
tar --sort=name --mtime=@0 --owner=0 --group=0 -czf "$out/WorldBuilding-R019-linux-amd64.tar.gz" -C "$d" .
sha256sum "$out/WorldBuilding-R019-linux-amd64.tar.gz"
