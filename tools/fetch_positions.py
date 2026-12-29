"""Fixed public NASA TAP query; no credentials or arbitrary input URLs."""
import csv,hashlib,io,json,pathlib,sys,urllib.parse,urllib.request,datetime
base="https://exoplanetarchive.ipac.caltech.edu/TAP/sync"
hosts=("TRAPPIST-1","LHS 1140","GJ 1002")
query="select distinct hostname,ra,dec,sy_dist,sy_disterr1,sy_disterr2 from pscomppars where hostname in ('TRAPPIST-1','LHS 1140','GJ 1002') order by hostname"
url=base+"?"+urllib.parse.urlencode({"query":query,"format":"csv"})
with urllib.request.urlopen(url,timeout=30) as f:
 assert urllib.parse.urlparse(f.url).scheme=="https" and urllib.parse.urlparse(f.url).hostname=="exoplanetarchive.ipac.caltech.edu"
 raw=f.read(65537)
assert 0<len(raw)<=65536
rows=list(csv.DictReader(io.StringIO(raw.decode())))
assert len(rows)==3 and set(r["hostname"] for r in rows)==set(hosts)
fields={"ra_deg":"ra","dec_deg":"dec","distance_pc":"sy_dist","distance_err_plus_pc":"sy_disterr1","distance_err_minus_pc":"sy_disterr2"}
def val(s):return float(s) if s and s.lower()!="null" else None
p=pathlib.Path(sys.argv[1]);p.mkdir(parents=True,exist_ok=True)
(p/"positions.csv").write_bytes(raw)
(p/"positions-input.json").write_text(json.dumps({"positions":[{"host":r["hostname"],**{k:val(r[v]) for k,v in fields.items()}} for r in rows],"speed_fraction_c":0.1},indent=2)+"\n")
(p/"positions-source.json").write_text(json.dumps({"evidence_class":"NASA_ARCHIVE_COMPOSITE_PARAMETERS","query":query,"url":url,"retrieved_utc":datetime.datetime.now(datetime.timezone.utc).isoformat(),"sha256":hashlib.sha256(raw).hexdigest()},indent=2)+"\n")
print("PASS NASA positions",len(rows),"sha256",hashlib.sha256(raw).hexdigest())
