"""Independent output identities and review provenance, no actual human approval."""
import json,pathlib,sys,hashlib
p=pathlib.Path(sys.argv[1]);read=lambda n:json.loads((p/n).read_text())
keys=["food","water","energy","oxygen","material"]
for name in ["delayed","blocked"]:
 r=read("economy-"+name+".json");assert r["evidence_class"]=="SYNTHETIC"
 prev=None
 for d in r["days"]:
  assert len(d["locations"])==4
  for k in keys:
   assert sum(x["closing"][k] for x in d["locations"])+d["cargo_in_flight"][k]==d["combined_closing"][k]
   if prev is not None:assert prev[k]+d["produced"][k]-d["used"][k]==d["combined_closing"][k]
   for l in d["locations"]:
    q=l["resources"];a=q["ledger"]
    assert a["opening"][k]+a["delivered"][k]+a["produced"][k]-a["inputs"][k]-a["consumed"][k]==a["stock"][k]
    assert a["consumed"][k]+a["unmet"][k]==a["demand"][k]
    assert q["closing"][k]-l["dispatched"][k]==l["closing"][k]
  prev=d["combined_closing"]
 print("PASS E6",name,"closing",prev)
s=read("review-synthetic.json")
assert s["review_mode"]=="SYNTHETIC_OPERATOR_FIXTURE" and (len(s["accepted"]),len(s["rejected"]),len(s["pending"]),len(s["revisions"]))==(1,1,2,3)
r=read("review-queue.json");i=read("review-input.json")
assert len(r["pending"])==len(i["candidates"]) and not r["accepted"] and not r["rejected"] and not r["revisions"]
raw=(p/"histories.json").read_bytes();h=next(x for x in json.loads(raw) if x["id"]=="disrupted")
days={x["day"]:x for x in h["days"]}
for q in r["pending"]:
 c=q["candidate"]
 for w in c["witnesses"]:
  assert hashlib.sha256(raw).hexdigest() in w["source"]
  assert days[w["day"]]["society"]["events"][w["index"]]["kind"]==c["kind"]
print("PASS F3 synthetic 3 decisions; actual model review queue",len(r["pending"]),"unreviewed candidates")
