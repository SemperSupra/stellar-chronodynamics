"""Conditional synchrony and archaeological encounters. Years relative to present."""
import csv, hashlib, itertools, json, math, pathlib, subprocess, urllib.parse, urllib.request
from collections import Counter

out = pathlib.Path("evidence")
out.mkdir(exist_ok=True)
raw = out/"catalog.csv"
query = """select pl_name,hostname,ra,dec,sy_dist,st_age,st_ageerr1,st_ageerr2,
st_lum,pl_orbsmax,st_spectype,st_logg,st_mass from pscomppars
where sy_dist < 40 and st_age is not null and st_agelim=0 and st_lum is not null
and pl_orbsmax > 0 and st_logg >= 4 and st_mass between 0.1 and 1.2
and cb_flag=0 order by hostname,pl_name"""
if not raw.exists():
    url = "https://exoplanetarchive.ipac.caltech.edu/TAP/sync?" + urllib.parse.urlencode(dict(query=query,format="csv"))
    with urllib.request.urlopen(url,timeout=60) as response:
        raw.write_bytes(response.read())
rows = list(csv.DictReader(raw.open()))
assert rows and len(set(r["pl_name"] for r in rows)) == len(rows)
print("CATALOG", len(rows),hashlib.sha256(raw.read_bytes()).hexdigest())

# Declared fiction: flux bands, local conditions and technology prerequisites.
# Each branch requires both enabling capabilities before its spaceflight step.
types = {
 "hot": ((1.5,4), (380,12,"water","geothermal"),
         {"ceramics":3000,"pressure_control":6000,"heat_rejection":4000},.008),
 "temperate": ((.55,1.5),(295,1,"water","stellar"),
         {"metallurgy":2000,"electronics":3000,"closed_loop":2000},.02),
 "cold": ((.005,.08),(100,2,"methane","chemical"),
         {"cold_structures":7000,"thermal_isolation":10000,"cold_transport":6000},.004)}
fixture=json.loads(pathlib.Path("habitat/fixtures/habitat_eras.json").read_text())
fixture["profiles"].append(dict(id="hot",habitat_class="pressurized",temperature_k=dict(min=350,max=410),
 pressure_bar=dict(min=8,max=30),solvent="water",energy_sources=["geothermal"],confidence="hypothetical"))
fixture["environments"]=[dict(id=k,epoch_gyr=0,temperature_k=t,pressure_bar=p,
 available_solvent=s,energy_source=e,evidence="SYNTHETIC") for k,(_, (t,p,s,e),_,_) in types.items()]
(out/"hypotheses.json").write_text(json.dumps(fixture))
subprocess.run(["./screen","-input",out/"hypotheses.json","-out",out],check=True)
mapping={"hot":"hot","temperate":"surface-water","cold":"cryogenic-solvent"}
accepted={(r["profile"],r["environment"]) for r in json.loads((out/"findings.json").read_text())
          if r["decision"]=="COMPATIBLE_UNDER_ASSUMPTIONS"}
assert all((mapping[k],k) in accepted for k in types)

def position(r):
    a,d=map(math.radians,map(float,(r["ra"],r["dec"])))
    radius=float(r["sy_dist"])*3.26156
    return tuple(radius*x for x in (math.cos(a)*math.cos(d),math.sin(a)*math.cos(d),math.sin(d)))

def origins(age_key,drift,lag,life,shared):
    for r in rows:
        if age_key and not r[age_key]: continue
        age=float(r["st_age"])+float(r[age_key] if age_key else 0)
        if not 0<age<=13.8: continue
        flux=10**float(r["st_lum"])/float(r["pl_orbsmax"])**2
        for k,((low,high),_,tree,speed) in types.items():
            # Linear stress history from (1-drift)*present flux to present.
            if drift:
                start=max(0,(low/flux-1+drift)/drift)*age
                end=min(1,(high/flux-1+drift)/drift)*age
            elif low<=flux<high: start,end=0,age
            else: continue
            if end<=start: continue
            opened=round((start-age)*1e9)
            closed=round((end-age)*1e9)
            bio=opened+100000000
            intelligence=bio+lag
            radio=intelligence+1000
            x,y,z=tree.values()
            flight=intelligence+(5000 if shared else max(x,y)+z)
            stop=min(closed,radio+life)
            if radio>=stop: continue
            yield dict(host=r["hostname"],body=r["pl_name"],kind=k,xyz=position(r),
                       open=opened,close=closed,bio=bio,radio=radio,flight=flight,stop=stop,
                       speed=.02 if shared else speed,flux=flux,age=age)

def encounter(a,b,retention):
    # A initiates, B replies immediately. Require both active at initiation.
    dist=math.dist(a["xyz"],b["xyz"])
    sent=max(a["radio"],b["radio"])
    if sent+dist<b["stop"] and sent+2*dist<a["stop"]:
        yield "reply",sent+2*dist
    # Survey B only after its last beacon can have reached A.
    launch=max(a["flight"],b["stop"]+dist)
    arrived=launch+dist/a["speed"]
    if arrived<min(a["stop"],b["stop"]+retention):
        yield "relic",arrived

def test():
    a=dict(xyz=(0,0,0),radio=0,flight=5,stop=20,speed=.1)
    b=dict(a,xyz=(10,0,0))
    assert not list(encounter(a,b,1000))
    a["stop"]=21
    assert list(encounter(a,b,1000))==[("reply",20)]
    a.update(stop=200,radio=40,flight=50)
    assert list(encounter(a,b,131))==[("relic",150)]
    assert not list(encounter(a,b,130))
test()
report=[]
for key,drift,lag,life,shared in itertools.product(["","st_ageerr2","st_ageerr1"],[0,.3],
        [500000000,2500000000,4000000000],[10000,1000000,100000000],[False,True]):
    civs=list(origins(key,drift,lag,life,shared))
    counts=Counter()
    examples={}
    for a,b in itertools.permutations(civs,2):
        if a["host"]==b["host"]: continue
        for event,epoch in encounter(a,b,1000000000):
            code=event+"."+a["kind"]+"."+b["kind"]
            counts[code]+=1
            if code not in examples or epoch>examples[code]["epoch"]:
                examples[code]=dict(sender=a,target=b,epoch=epoch,distance=math.dist(a["xyz"],b["xyz"]))
            if event=="relic" and epoch-b["stop"]<1000000: counts["short_relic"]+=1
    result=dict(age=key or "nominal",drift=drift,lag=lag,life=life,shared=shared,
                origins=Counter(c["kind"] for c in civs),counts=counts,examples=examples)
    report.append(result)
    if not key and drift and lag==2500000000 and not shared:
        print("CASE",life,dict(result["origins"]),dict(counts))
        for mode in ("reply","relic"):
            opts=[(k,v) for k,v in examples.items() if k.startswith(mode) and k.split(".")[1]!=k.split(".")[2]]
            if opts:
                k,v=max(opts,key=lambda pair:pair[1]["epoch"])
                print("WITNESS",life,k,v["sender"]["body"],v["target"]["body"],v["epoch"],v["distance"],v["target"]["stop"])
assert len(report)==108
for mode in ("reply","relic"):
    print("CELLS",mode,sum(any(k.startswith(mode) for k in r["counts"]) for r in report))
(out/"synchrony.json").write_text(json.dumps(report,sort_keys=True))

# Break ties in the assumed development clock, holding the catalog fixed.
# Require strict succession for archaeology. Count unordered radio pairs.
def timing(seed,life):
    sites=[]
    for c in origins("",.3,2500000000,life,False):
        delta=0 if seed==0 else int(hashlib.sha256(
            f"{seed}/{c['body']}/{c['kind']}".encode()).hexdigest()[:12],16)%100000001
        c["flight"]+=delta
        c["radio"]+=delta
        c["stop"]=min(c["close"], c["radio"]+life)
        if c["radio"]<c["stop"]: sites.append(c)
    pairs=set()
    ties=set()
    relics=short=0
    witnesses={}
    for i,j in itertools.permutations(range(len(sites)),2):
        a,b=sites[i],sites[j]
        if a["host"]==b["host"]: continue
        for mode,epoch in encounter(a,b,1000000000):
            if mode=="reply":
                pair=tuple(sorted((i,j)))
                pairs.add(pair)
                if a["radio"]==b["radio"]: ties.add(pair)
            elif b["stop"]<=a["radio"]:
                relics+=1
                short+=epoch-b["stop"]<1000000
            else: continue
            if a["kind"]!=b["kind"] and mode not in witnesses:
                witnesses[mode]=[a,b,epoch]
    return [len(sites),len(pairs),len(ties),relics,short,witnesses]

controls={}
for life in (10000,1000000,100000000):
    data=[timing(seed,life) for seed in range(33)]
    controls[life]=data
    print("TIMING",life,"fixed",data[0][:5],"32 ranges",
          [(min(v),sum(v),max(v),sum(x>0 for x in v)) for v in zip(*(x[:5] for x in data[1:]))])
    for mode in ("reply","relic"):
        for seed,row in enumerate(data[1:],1):
            if mode in row[5]:
                a,b,epoch=row[5][mode]
                print("EXAMPLE",life,mode,seed,a["body"],a["kind"],b["body"],b["kind"],
                      a["radio"],b["radio"],b["stop"],round(epoch),round(math.dist(a["xyz"],b["xyz"]),2))
                break
(out/"timing.json").write_text(json.dumps(controls,sort_keys=True))
