"""Independent cumulative witness for integrated synthetic founding/resupply."""
import json, pathlib, sys
keys = ("food","water","material","energy","labor")
def stock(s):
    return [s.get(k, 0) for k in keys]
for fixture in sorted(pathlib.Path("fixtures").glob("integrated-*.json")):
    s=json.loads(fixture.read_text())
    out=json.loads((pathlib.Path(sys.argv[1])/(fixture.stem+".json")).read_text())
    assert out["evidence_class"]=="SYNTHETIC"
    r=out["result"]
    f=s["founding"]
    horizon,depart,arrive=s["days"],s["depart_day"],s["arrival_day"]
    initial,manifest=stock(f["source"]),stock(f["manifest"])
    src=initial[:]; colony=[0]*5; transit=[0]*5; used=[0]*5; made=[0]*5
    psrc=f["source_people"]; pc=pt=unmet=0
    declined=False
    transitions=[]
    if depart < horizon:
        src=[a-b for a,b in zip(src,manifest)]
        transit=manifest[:]
        psrc-=f["settlers"]; pt=f["settlers"]
        transitions.append((depart,"DEPART"))
    stage="IN_TRANSIT" if depart<horizon else "WAITING"
    if arrive<horizon:
        colony=transit[:]; transit=[0]*5
        pc=pt; pt=0
        transitions.append((arrive,"ARRIVE")); stage="OUTPOST"
        ci,co=stock(f["commission"]["input"]),stock(f["commission"]["output"])
        pi,po=stock(f["production"]["input"]),stock(f["production"]["output"])
        if all(a>=b for a,b in zip(colony,ci)):
            stage="COMMISSIONED"
            colony=[a-b+c for a,b,c in zip(colony,ci,co)]
            n=min([f["requested"]]+[a//b for a,b in zip(colony,pi) if b])
            used=[a+n*b for a,b in zip(ci,pi)]
            made=[a+n*b for a,b in zip(co,po)]
            colony=[a-n*b+n*c for a,b,c in zip(colony,pi,po)]
        available_initial=colony[0]
        used_food=0
        for day in range(arrive,horizon):
            t=day-arrive
            shipment=s["resupply"]
            if shipment and t==s["resupply_depart"]:
                src[0]-=shipment; transit[0]+=shipment
            received=shipment if t>=s["resupply_arrival"] else 0
            if shipment and t==s["resupply_arrival"]: transit[0]-=shipment
            available=available_initial+received-used_food
            take=min(available,s["daily_demand"])
            used_food+=take
            colony[0]=available-take
            miss=s["daily_demand"]-take
            unmet+=miss
            if bool(miss)!=declined: transitions.append((day,"DECLINE" if miss else "RECOVER"))
            declined=bool(miss)
        used[0]+=used_food
    assert (r["stage"],r["source_people"],r["colony_people"],r["transit_people"],r["unmet"],r["declined"]) == (stage,psrc,pc,pt,unmet,declined), (fixture,r)
    for k, expected in [("source",src),("colony",colony),("transit",transit),("consumed",used),("produced",made)]:
        assert stock(r[k])==expected,(fixture,k,stock(r[k]),expected)
    assert [(e["day"],e["type"]) for e in r["events"] if e["type"] in ("DEPART","ARRIVE","DECLINE","RECOVER")]==transitions
    for st in r["stories"]:
        assert all(0<=idx<len(r["events"]) for idx in st["evidence_indexes"])
    assert all(x+y+z+w==i+m for x,y,z,w,i,m in zip(src,colony,transit,used,initial,made))
    assert psrc+pc+pt==f["source_people"]
    print(f"PASS {fixture.stem} stage={stage} people={psrc}/{pt}/{pc} food={src[0]}/{transit[0]}/{colony[0]} unmet={unmet} declined={declined} transitions={transitions}")
