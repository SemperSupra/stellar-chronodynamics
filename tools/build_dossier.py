"""Reproducible F2 dossier from independently produced catalog/habitat/history witnesses."""
import csv, hashlib, json, pathlib, sys
d=pathlib.Path(sys.argv[1])
raw=(d/"catalog/raw.csv").read_bytes()
catalog=json.loads((d/"catalog/catalog.json").read_text())
assert catalog["evidence_grade"]=="NASA_ARCHIVE_COMPOSITE_PARAMETERS"
assert catalog["source"]["raw_sha256"]==hashlib.sha256(raw).hexdigest()
row=next(r for r in csv.DictReader(raw.decode().splitlines()) if r["pl_name"]=="TRAPPIST-1 e" and r["hostname"]=="TRAPPIST-1")
system=next(s for s in catalog["systems"] if s["host"]=="TRAPPIST-1")
planet=next(p for p in system["planets"] if p["name"]=="TRAPPIST-1 e")
for out,col in [("semi_major_axis_au","pl_orbsmax"),("radius_earth","pl_rade"),("insolation_earth","pl_insol")]:
 for k,c in [("value",col),("err_plus",col+"err1"),("err_minus",col+"err2")]:
  v=row[c].strip(); assert planet[out][k] == (float(v) if v and v.lower()!="null" else None)
habitat=json.loads((d/"habitat/findings.json").read_text())
assert len(habitat)==6
assert sum(x["decision"]=="COMPATIBLE_UNDER_ASSUMPTIONS" for x in habitat)==2
assert sum(x["decision"]=="INDETERMINATE" for x in habitat)==2
assert all(x["evidence_grade"]=="SPECULATIVE_CONSTRAINT_SCREEN" for x in habitat)
histories=json.loads((d/"histories.json").read_text())
assert len(histories)==2 and {h["id"] for h in histories}=={"steady","disrupted"}
keys=["food","water","energy","oxygen","material"]
expected={"steady":[(4,0,0,0)]*5,"disrupted":[(4,0,0,0),(2,0,2,0),(2,0,2,0),(2,2,0,0),(2,2,0,1)]}
for h in histories:
 assert h["evidence_class"]=="SYNTHETIC"
 assert len(h["days"])==5
 opening=h["opening"]; prev=opening["stock"]
 assert opening["first_day"]==10 and opening["population"]==4
 assert opening["stock"]=={"food":5,"water":6,"energy":13,"oxygen":20,"material":7}
 prevpop=4
 for i,day in enumerate(h["days"]):
  st=day["society"]["state"]; r=day["resources"]; l=r["ledger"]
  assert day["day"]==st["day"]==10+i
  assert tuple(st[k] for k in ("colony","refuge","transit","fragment"))==expected[h["id"]][i]
  assert sum(st[k] for k in ("colony","refuge","transit","fragment"))==4+st["cumulative_births"]-st["cumulative_deaths"]
  for k in ("food","water","energy","oxygen"): assert l["demand"][k]==prevpop
  for k in keys:
   assert l["opening"][k]==prev[k]
   assert l["opening"][k]+l["delivered"][k]+l["produced"][k]-l["inputs"][k]-l["consumed"][k]==l["stock"][k]
   assert l["demand"][k]==l["consumed"][k]+l["unmet"][k]
   assert r["closing"][k]==l["stock"][k]-r["repair_spent"][k]-r["travel_spent"][k]
  prev=r["closing"];prevpop=st["colony"]
# No inference of actual atmosphere or specific stellar evolutionary phase.
out={"schema_version":"F2-0.1","system":system,"selected_planet":planet,"source":catalog["source"],"astronomy_evidence":catalog["evidence_grade"],"unknowns":{"surface_temperature":None,"atmospheric_pressure":None,"solvent":None,"biological_presence":None,"stellar_phase":None,"actual_hz_history":None},"hypothetical_habitats":habitat,"fictional_histories":histories,"limitation":"Public catalog is composite literature evidence, not all direct measurements. Habitat profiles and histories are independent fictional scenarios associated with the selected planet, not predictions or evidence of colonization. No HZ history assigned."}
(d/"dossier.json").write_text(json.dumps(out,indent=2,sort_keys=True)+"\n")
lines=["# TRAPPIST-1 e — experimental worldbuilding dossier","","## Catalog evidence"]
for k,label in [("semi_major_axis_au","Orbit"),("radius_earth","Radius"),("insolation_earth","Insolation")]:
 m=planet[k]; lines.append(f"- {label}: {m['value']} {m['unit']} (reported errors +{m['err_plus']} / {m['err_minus']})")
lines.extend(["",f"Source: NASA Exoplanet Archive pscomppars; retrieved {catalog['source']['retrieved_utc']}; SHA-256 {catalog['source']['raw_sha256']}.","","## Unknown real conditions","Atmosphere, surface temperature, solvent, biology, evolutionary phase and HZ history remain unknown in this dossier.","","## Hypothetical habitat screens"])
for h in habitat: lines.append(f"- {h['profile']} in {h['environment']}: {h['decision']}")
lines.extend(["","## Fictional civilization alternatives"])
for h in histories:
 lines.append(f"### {h['id']}")
 for day in h["days"]:
  q=day["society"]; st=q["state"]; lines.append(f"- Day {day['day']}: {q['stage']}; colony {st['colony']}, refuge {st['refuge']}, transit {st['transit']}, fragment {st['fragment']}, damage {st['damage']}.")
 lines.append("")
lines.extend(["These are explicitly authored assumptions and deterministic simulation records, not predictions or claims of actual life."])
(d/"dossier.md").write_text("\n".join(lines)+"\n")
print("PASS F2 actual catalog raw hash and selected three measurements/errors; six hypothesis screens; two five-day synthetic histories")
for h in histories:
 print(h["id"],[(x["day"],x["society"]["state"]["colony"],x["society"]["state"]["refuge"],x["society"]["state"]["transit"],x["society"]["state"]["fragment"],x["society"]["stage"]) for x in h["days"]])
print("SELECTED",planet)
