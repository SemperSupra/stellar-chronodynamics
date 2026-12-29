"""B5 engineering reference; no scientific CHZ admission."""
import argparse, hashlib, io, json, math, pathlib, re, sys, urllib.request, zipfile

URL = "https://zenodo.org/records/14918163/files/sample_tracks.zip?download=1"
MD5 = "677db2cc6410221aef87d7aa30995491"
CAP = 40_000_000
COEFF = ((1.107, 1.332e-4, 1.58e-8, -8.308e-12, -1.931e-15),
         (.356, 6.171e-5, 1.698e-9, -3.198e-12, -5.575e-16))

def radii(log_l, teff):
    if not math.isfinite(log_l) or not 2600 <= teff <= 7200:
        raise ValueError("outside admitted temperature/arithmetic domain")
    x = teff - 5780
    bounds = []
    for coefficients in COEFF:
        s = 0.0
        for c in reversed(coefficients):
            s = s*x + c
        bounds.append(math.sqrt(10**log_l/s))
    if not 0 < bounds[0] < bounds[1] < math.inf:
        raise ValueError("invalid radii")
    return bounds

def adapt(rows, zams, tams):
    """Explicit *zero-based inclusive* primary-EEP indices; never infer phase from age."""
    if type(zams) != int or type(tams) != int or not 0 <= zams < tams < len(rows):
        raise ValueError("unknown or invalid phase boundary")
    out = []
    for i, (age, log_l, teff) in enumerate(rows):
        if not math.isfinite(age) or age < 0 or (out and age <= out[-1]["age_years"]):
            raise ValueError("nonfinite/nonmonotonic age")
        if not math.isfinite(log_l) or not math.isfinite(teff) or teff <= 0:
            raise ValueError("invalid input")
        phase = "MS" if zams <= i <= tams else "out_of_scope"
        out.append({"age_years":age,"phase":phase,"radii_au":radii(log_l,teff)
              if phase=="MS" and 2600 <= teff <= 7200 else None})
    return out

def snapshot_source():
    """Fetch exact public archive without executing/extracting any member; input never persisted."""
    req=urllib.request.Request(URL, headers={"User-Agent":"WorldBuilding-B5-source-check/1.0"})
    with urllib.request.urlopen(req,timeout=60) as response:
        raw=response.read(CAP+1)
    if len(raw)>CAP or hashlib.md5(raw).hexdigest()!=MD5:
        raise ValueError("archive size/checksum mismatch")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist()
        if len(members)>5000 or sum(m.file_size for m in members)>500_000_000:
            raise ValueError("uncompressed archive cap")
        names=[m.filename for m in members if not m.is_dir()]
        lower=[n.lower() for n in names]
        h=[n for n in names if "hydrogen" in n.lower().split("/")]
        configs=[n for n in h if n.lower().endswith(".in")]
        phase_controls=[]
        for n in configs:
            if z.getinfo(n).file_size>100_000:
                raise ValueError("control file cap")
            data=z.read(n).decode("utf-8",errors="strict")
            matches={}
            for key in ("ZAMS_EEP","TAMS_EEP"):
                m=re.search(r"(?im)^\s*"+key+r"\s*=\s*(\d+)\b",data)
                if m: matches[key]=int(m[1])
            if matches: phase_controls.append({"member":n,"controls":matches})
        return {"source":"Agrawal 2025 METISSE v1 doi:10.5281/zenodo.14918163",
          "license":"CC BY 4.0", "archive_bytes":len(raw),"md5":MD5,
          "sha256":hashlib.sha256(raw).hexdigest(),"member_count":len(names),
          "hydrogen_members":len(h),"eep_members":sum(n.endswith(".eep") for n in lower),
          "explicit_phase_controls":phase_controls,"candidate_control_count":len(configs),
          "admission":"HOLD: index semantics, matching track, and evolutionary benchmark require review"}

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("--source",action="store_true")
    args=parser.parse_args()
    if args.source:
        print(json.dumps(snapshot_source(),sort_keys=True,indent=2))
    else:
        samples=[(0,-.3,5780),(1,0,5780),(2,.1,5000),(3,.2,6500),(4,.3,7500),(5,0,5780)]
        result=adapt(samples,1,4)
        print(json.dumps({"input":samples,"zams":1,"tams":4,"reference":result},sort_keys=True))
if __name__=="__main__":
    main()
