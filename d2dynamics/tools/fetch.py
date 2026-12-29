"""Fetch a bounded read-only NASA PSCompPars query; preserve response bytes."""
import hashlib
import json
import math
import pathlib
import sys
import urllib.parse
import urllib.request

HOSTS = ("GJ 1002", "LHS 1140", "TRAPPIST-1")
FIELDS = ("hostname", "ra", "dec", "sy_dist", "sy_disterr1", "sy_disterr2",
          "sy_pmra", "sy_pmraerr1", "sy_pmraerr2", "sy_pmdec", "sy_pmdecerr1",
          "sy_pmdecerr2", "st_radv", "st_radverr1", "st_radverr2", "st_radvlim")
URL = "https://exoplanetarchive.ipac.caltech.edu/TAP/sync"
QUERY = "select distinct " + ",".join(FIELDS) + " from pscomppars where hostname in (" + ",".join(repr(x) for x in HOSTS) + ") order by hostname"
def number(value):
    return value if type(value) in (float,int) and math.isfinite(value) else None

def error(row,prefix):
    a,b = number(row.get(prefix+"err1")),number(row.get(prefix+"err2"))
    if a is None or b is None or a<0 or b>0:
        return None
    return max(a,-b)

def position(host, rows):
    unique = {json.dumps(row,sort_keys=True) for row in rows if row["hostname"] == host}
    if len(unique)!=1:
        return dict(name=host,source_status="MISSING" if not unique else "CONFLICTING")
    row=json.loads(next(iter(unique)))
    return dict(name=host, source_status="UNIQUE", ra_deg=number(row.get("ra")),
                dec_deg=number(row.get("dec")),distance_pc=number(row.get("sy_dist")),
                distance_error_pc=error(row,"sy_dist"),pmra_mas_year=number(row.get("sy_pmra")),
                pmdec_mas_year=number(row.get("sy_pmdec")),pmra_error_mas_year=error(row,"sy_pmra"),
                pmdec_error_mas_year=error(row,"sy_pmdec"),rv_km_s=number(row.get("st_radv")),
                rv_error_km_s=error(row,"st_radv"),rv_limit=number(row.get("st_radvlim")))

def main(out):
    out.mkdir(parents=True,exist_ok=True)
    url = URL + "?" + urllib.parse.urlencode(dict(query=QUERY,format="json"))
    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self,*args,**kwargs): return None
    with urllib.request.build_opener(NoRedirect()).open(url,timeout=45) as res:
        raw=res.read(65537)
        if len(raw)>65536: raise ValueError("response cap exceeded")
    rows=json.loads(raw)
    if not isinstance(rows,list) or len(rows)>128 or any(not isinstance(r,dict) or set(r)!=set(FIELDS) or r.get("hostname") not in HOSTS for r in rows):
        raise ValueError("unexpected source response")
    sha=hashlib.sha256(raw).hexdigest()
    inp=dict(source_sha256=sha,positions=[position(h,rows) for h in HOSTS],offsets_years=[-1000,-100,0,100,1000])
    out.joinpath("source.json").write_bytes(raw)
    out.joinpath("source-query.txt").write_text(url+"\n")
    out.joinpath("input.json").write_text(json.dumps(inp,sort_keys=True,indent=2)+"\n")
if __name__=="__main__":
    main(pathlib.Path(sys.argv[1]))
