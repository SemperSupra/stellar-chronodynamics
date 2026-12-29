"""Extract only witnessed E5 events into pending operator review records."""
import hashlib,json,pathlib,sys
p=pathlib.Path(sys.argv[1]);raw=(p/"histories.json").read_bytes()
h=next(h for h in json.loads(raw) if h["id"]=="disrupted")
items=[]
for d in h["days"]:
 for i,e in enumerate(d["society"]["events"]):
  # Literal kind/count witness wording; no narrative causal inference.
  items.append({"id":f"{d['day']}-{i}","day":d["day"],"kind":e["kind"],"text":f"Fictional record: {e['kind']} (before {e['before']}, after {e['after']}).","witnesses":[{"source":"histories.json:sha256:"+hashlib.sha256(raw).hexdigest()+":disrupted","day":d["day"],"index":i}],"evidence_class":"SYNTHETIC"})
out={"review_mode":"CALLER_SUPPLIED_UNVERIFIED","candidates":items,"preferences":{"origin":"No operator preferences supplied; neutral review queue.","priority_kinds":[],"avoid_kinds":[]},"decisions":[]}
(p/"review-input.json").write_text(json.dumps(out,indent=2)+"\n")
print("Generated pending witnessed review input",len(items))
