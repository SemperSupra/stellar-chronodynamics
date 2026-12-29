"""Separate arithmetic reference for the synthetic founding/recipe CLI receipts."""
import json, pathlib, sys
keys = ["food","water","material","energy","labor"]
for path in sorted(pathlib.Path("fixtures").glob("settlement-*.json")):
    s = json.loads(path.read_text())
    out = json.loads((pathlib.Path(sys.argv[1])/(path.stem+".json")).read_text())
    assert out["evidence_class"] == "SYNTHETIC"
    r = out["result"]
    def stock(x): return [x.get(k,0) for k in keys]
    source, manifest = stock(s["source"]), stock(s["manifest"])
    ci, co = stock(s["commission"]["input"]),stock(s["commission"]["output"])
    pi, po = stock(s["production"]["input"]),stock(s["production"]["output"])
    remaining = [a-b for a,b in zip(source,manifest)]
    colony = manifest[:]
    consumed = [0]*5
    produced = [0]*5
    n = 0
    stage = "OUTPOST"
    if all(a>=b for a,b in zip(colony,ci)):
        colony = [a-b+c for a,b,c in zip(colony,ci,co)]
        consumed = ci[:]
        produced = co[:]
        stage = "COMMISSIONED"
        n = min([s["requested"]]+[a//b for a,b in zip(colony,pi) if b])
        colony = [a-n*b+n*c for a,b,c in zip(colony,pi,po)]
        consumed = [a+n*b for a,b in zip(consumed,pi)]
        produced = [a+n*b for a,b in zip(produced,po)]
    assert r["stage"]==stage and r["completed"]==n, (path, r, stage,n)
    for k, expected in [("source",remaining),("colony",colony),("consumed",consumed),("produced",produced)]:
        assert stock(r[k]) == expected, (path,k,stock(r[k]),expected)
    assert r["source_people"]+r["colony_people"]==s["source_people"]
    assert r["colony_people"]==s["settlers"]
    print(f"PASS {path.stem} stage={stage} completed={n} colony_food={colony[0]} source_people={r['source_people']} colony_people={r['colony_people']}")
