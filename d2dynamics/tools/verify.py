"""Independent arithmetic and raw source replay; fail loudly."""
import hashlib
import itertools
import json
import math
import pathlib
import sys

def require(cond,issue):
    if not cond: raise AssertionError(issue)

def near(a,b):
    if a is None or b is None: return a is b
    return math.isclose(a,b,abs_tol=1e-10,rel_tol=1e-10)

def calc(p,t):
    v=lambda key:p.get(key)
    valid = lambda key: isinstance(v(key),(int,float)) and math.isfinite(v(key))
    if v("source_status")!="UNIQUE" or not all(valid(k) for k in ("ra_deg","dec_deg","distance_pc")):
        return (None,None)
    a,b,r=math.radians(v("ra_deg")),math.radians(v("dec_deg")),v("distance_pc")
    if not (0<=v("ra_deg")<360 and abs(v("dec_deg"))<=90 and r>0): return None,None
    dr,da,db=0,0,0
    mas=math.radians(1/3600000)
    # Independent using astronomical unit conversion and angular basis expansion.
    k=31557600/(648000/math.pi*149597870.7)
    if t:
        if not all(valid(key) for key in ("pmra_mas_year","pmdec_mas_year","rv_km_s","rv_limit")) or v("rv_limit")!=0: return None,None
        dr=t*v("rv_km_s")*k; da=t*r*v("pmra_mas_year")*mas; db=t*r*v("pmdec_mas_year")*mas
    xy=(r+dr)*math.cos(b)-db*math.sin(b)
    pos=(xy*math.cos(a)-da*math.sin(a),xy*math.sin(a)+da*math.cos(a),(r+dr)*math.sin(b)+db*math.cos(b))
    e=v("distance_error_pc")
    if not valid("distance_error_pc") or not 0<=e<r: return pos,None
    if not t:return pos,e
    errs=("rv_error_km_s","pmra_error_mas_year","pmdec_error_mas_year")
    if not all(valid(key) and v(key)>=0 for key in errs):return pos,None
    vt=abs(t)
    err=math.sqrt((e+vt*v(errs[0])*k)**2+(vt*mas*(e*abs(v("pmra_mas_year"))+(r+e)*v(errs[1])))**2+(vt*mas*(e*abs(v("pmdec_mas_year"))+(r+e)*v(errs[2])))**2)
    return pos,err

def main(folder):
    inp=json.loads((folder/"input.json").read_text())
    out=json.loads((folder/"result.json").read_text())
    raw=(folder/"source.json").read_bytes()
    require(hashlib.sha256(raw).hexdigest()==inp["source_sha256"]==out["source_sha256"],"source hash")
    rows=json.loads(raw)
    for p in inp["positions"]:
        matches={json.dumps(r,sort_keys=True) for r in rows if r["hostname"]==p["name"]}
        require(p["source_status"]==("UNIQUE" if len(matches)==1 else "CONFLICTING" if matches else "MISSING"),"source status")
        if len(matches)!=1: continue
        row=json.loads(next(iter(matches)))
        for src,dst in [("ra","ra_deg"),("dec","dec_deg"),("sy_dist","distance_pc"),("sy_pmra","pmra_mas_year"),("sy_pmdec","pmdec_mas_year"),("st_radv","rv_km_s"),("st_radvlim","rv_limit")]:
            require(p[dst]==row[src],("source mapping",src,dst))
        for src,dst in [("sy_dist","distance_error_pc"),("sy_pmra","pmra_error_mas_year"),("sy_pmdec","pmdec_error_mas_year"),("st_radv","rv_error_km_s")]:
            a,b=row[src+"err1"],row[src+"err2"]
            expected=max(a,-b) if a is not None and b is not None and a>=0 and b<=0 else None
            require(p[dst]==expected,("source uncertainty",src,dst))
    refs={(r["name"],r["offset_years"]):r for r in out["references"]}
    pairs={(r["a"],r["b"],r["offset_years"]):r for r in out["pairs"]}
    require(len(refs)==len(out["references"])==len(inp["positions"])*len(inp["offsets_years"]),"reference cardinality")
    require(len(pairs)==len(out["pairs"])==len(list(itertools.combinations(inp["positions"],2)))*len(inp["offsets_years"]),"pair cardinality")
    dynamic=0
    for t in inp["offsets_years"]:
        calculated={p["name"]:calc(p,t) for p in inp["positions"]}
        for name,(pos,e) in calculated.items():
            r=refs[name,t]
            status="UNKNOWN" if pos is None else "CONDITIONAL_LINEAR_REFERENCE" if t else "CONDITIONAL_POSITION_REFERENCE"
            require(r["status"]==status,("ref status",name,t))
            require((r["position_pc"] is None)==(pos is None),("ref availability",name,t))
            if pos is not None:
                require(all(near(x,y) for x,y in zip(pos,r["position_pc"])),("position",name,t))
                if t: dynamic+=1
            require(near(e,r["conditional_error_pc"]),("envelope",name,t))
        for a,b in itertools.combinations(inp["positions"],2):
            pa,ea=calculated[a["name"]];pb,eb=calculated[b["name"]]
            r=pairs[a["name"],b["name"],t]
            d=math.dist(pa,pb) if pa is not None and pb is not None else None
            require(near(d,r["distance_pc"]),("distance",a["name"],b["name"],t))
            status="UNKNOWN" if d is None else "CONDITIONAL_LINEAR_REFERENCE" if t else "CONDITIONAL_POSITION_REFERENCE"
            require(r["status"]==status,"pair status")
            e=ea+eb if d is not None and ea is not None and eb is not None else None
            require(near(max(0,d-e) if e is not None else None,r["conditional_lower_pc"]),"lower")
            require(near(d+e if e is not None else None,r["conditional_upper_pc"]),"upper")
    print(f"PASS D2 independent reference oracle: {len(refs)} references; {len(pairs)} pairs; {dynamic} nonzero-offset populated; source SHA {inp['source_sha256']}")
    require(dynamic>0,"no nonzero-offset populated; demonstration not achieved")
if __name__=="__main__":
    main(pathlib.Path(sys.argv[1]))
