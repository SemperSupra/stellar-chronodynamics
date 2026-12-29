"""Independent cumulative-food oracle over standalone fictional fixtures."""
import json, pathlib, sys
root = pathlib.Path(sys.argv[1])
expected_patterns = {"colony-rescue":"delivery-observed", "colony-late-rescue":"decline-recovery", "colony-isolated":"unresolved-decline"}
for key, pattern in expected_patterns.items():
    inp = json.loads(pathlib.Path(f"fixtures/{key}.json").read_text())
    out = json.loads((root/f"{key}.json").read_text())
    assert out["evidence_class"] == "SYNTHETIC"
    r = out["result"]
    used = unmet = produced = 0
    stock = inp["colony_food"]
    declining = False
    expected_events = []
    for day in range(inp["days"]):
        received = inp["shipment"] if day >= inp["arrival_day"] else 0
        produced = max(0, day-inp["greenhouse_day"]+1)*inp["greenhouse_output"] if inp["greenhouse_day"] >= 0 else 0
        available = inp["colony_food"] + received + produced - used
        consumed = min(available, inp["demand"])
        used += consumed
        missing=inp["demand"]-consumed
        unmet += missing
        stock = available-consumed
        if bool(missing)!=declining:
            expected_events.append((day, "DECLINE" if missing else "RECOVER"))
        declining = bool(missing)
    departed = inp["shipment"] if inp["depart_day"] < inp["days"] else 0
    received = inp["shipment"] if inp["arrival_day"] < inp["days"] else 0
    assert (r["final_colony_food"],r["final_supplier_food"],r["in_transit"],r["consumed"],r["unmet"],r["produced"],r["declined"]) == (stock,inp["supplier_food"]-departed,departed-received,used,unmet,produced,declining)
    assert [(e["day"],e["type"]) for e in r["events"] if e["type"] in ("DECLINE","RECOVER")] == expected_events
    assert {s["pattern"] for s in out["stories"]} == {pattern}
    for s in out["stories"]:
        assert all(0<=i<len(r["events"]) for i in s["evidence_indexes"])
    print(f"PASS {key} {stock=} {used=} {unmet=} {produced=} {declining=} {pattern=}")
