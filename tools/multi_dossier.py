"""Independent law-of-cosines verification and multi-system scenario index."""
import pathlib,json,math,sys,hashlib,csv
p=pathlib.Path(sys.argv[1])
load=lambda name:json.loads((p/name).read_text())
raw=(p/"positions.csv").read_bytes()
src=load("positions-source.json")
assert src["sha256"]==hashlib.sha256(raw).hexdigest()
rawrows={r["hostname"]:r for r in csv.DictReader(raw.decode().splitlines())}
inp=load("positions-input.json"); pos={x["host"]:x for x in inp["positions"]}
for host,r in rawrows.items():
 for a,b in [("ra_deg","ra"),("dec_deg","dec"),("distance_pc","sy_dist"),("distance_err_plus_pc","sy_disterr1"),("distance_err_minus_pc","sy_disterr2")]:
  assert pos[host][a]==(float(r[b]) if r[b] and r[b].lower()!="null" else None)
r=load("reach.json")
assert len(r["pairs"])==3
for pair in r["pairs"]:
 a,b=pos[pair["a"]],pos[pair["b"]]
 if any(x[k] is None for x in (a,b) for k in ("ra_deg","dec_deg","distance_pc")):
  assert pair["status"]=="UNKNOWN";continue
 ra,rb,da,db=map(math.radians,[a["ra_deg"],b["ra_deg"],a["dec_deg"],b["dec_deg"]])
 u,v=a["distance_pc"],b["distance_pc"]
 cosang=math.sin(da)*math.sin(db)+math.cos(da)*math.cos(db)*math.cos(ra-rb)
 dist=math.sqrt(max(0,u*u+v*v-2*u*v*cosang))
 assert math.isclose(pair["distance_pc"],dist,abs_tol=1e-9,rel_tol=1e-9)
 assert math.isclose(pair["scenario_years"],dist*3.261563777/inp["speed_fraction_c"],rel_tol=1e-9)
 print("PAIR",pair["a"],pair["b"],"ly",pair["distance_ly"],"scenario_years",pair["scenario_years"])
cat=load("catalog/catalog.json");assert cat["source"]["raw_sha256"]==hashlib.sha256((p/"catalog/raw.csv").read_bytes()).hexdigest()
hist=load("histories.json"); assert len(hist)==2 and all(x["evidence_class"]=="SYNTHETIC" for x in hist)
hab=load("habitat/findings.json"); assert len(hab)==6
assert len(cat["systems"])==3
dossiers=[{"host":s["host"],"planet":next((x for x in s["planets"] if x["name"]=="TRAPPIST-1 e"),s["planets"][0]),"positions":pos[s["host"]],"scenario_association":"same reusable fictional histories and habitat assumptions; no planet-specific biology or inferred environment","unknowns":{"actual_habitability":None,"surface_environment":None,"migration_viability":None}} for s in cat["systems"]]
out={"schema_version":"R008","catalog_source":cat["source"],"position_source":src,"dossiers":dossiers,"reachability":r,"fictional_histories":hist,"fictional_habitat_screens":hab}
(p/"multi-dossier.json").write_text(json.dumps(out,indent=2,sort_keys=True)+"\n")
print("PASS three observed-system dossier index, three pairwise independent geometric controls, shared synthetic scenario templates")
