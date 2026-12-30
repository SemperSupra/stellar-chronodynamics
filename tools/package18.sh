set -eu
out=$1
d=$(mktemp -d)
mkdir -p "$d"/{tools,workbench,notices}
cp notices/* actors14/LICENSE.sdk "$d/notices/"
cp R018.md check_stdio.py "$d/"
cp tools/*1[678].cjs "$d/tools/"
cp workbench/{resources16,migration16,season16,relief17,relief18,welfare18}.js "$d/workbench/"
cp "$out"/{WorldBuilding-R018.html,atlas.json,sites.json,cases.json,integrated-timely.json,workbench-journal,worldbuilding-mcp,actors14.sum,population.json,model.txt} "$d/"
chmod +x "$d"/{worldbuilding-mcp,workbench-journal}
(cd "$d" && find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS)
tar --sort=name --mtime=@0 --owner=0 --group=0 -czf "$out/WorldBuilding-R018-linux-amd64.tar.gz" -C "$d" .
sha256sum "$out/WorldBuilding-R018-linux-amd64.tar.gz"
