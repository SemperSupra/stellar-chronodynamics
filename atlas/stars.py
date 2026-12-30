"""NASA composite snapshot. Reference axes are equatorial, origin at the Sun.

Assume catalog RA motion means mu_alpha*cos(dec), nominal epoch common to
all rows. No epoch correction, Galactic potential, uncertainty propagation or
binary acceleration. Use short scenario offsets only, not ancient ephemerides.
https://exoplanetarchive.ipac.caltech.edu/docs/API_PS_columns.html
"""
import csv
import hashlib
import io
import math
import urllib.parse
import urllib.request

C = 299792.458  # km/s
PC_LY = 3.261563777167433
MAS_RAD = math.pi / 648000000
BASE = ("hostname", "pl_name", "ra", "dec", "sy_dist", "sy_pmra", "sy_pmdec",
          "st_radv", "st_lum", "st_age", "pl_orbsmax")
FIELDS = BASE + ("st_mass","st_masslim","pl_orbper","pl_orbperlim","pl_orbeccen","pl_orbeccenlim")
QUERY = "select " + ",".join(FIELDS) + """ from pscomppars
where sy_dist < 40 and sy_dist > 0 and st_age > 0 and st_agelim=0
and st_lum is not null and st_radv is not null and sy_pmra is not null
and sy_pmdec is not null and pl_orbsmax > 0 and cb_flag=0
order by hostname,pl_name"""


def vector(ra, dec, pc, pmra, pmdec, rv):
    a,d = math.radians(ra), math.radians(dec)
    ca,sa,cd,sd = math.cos(a),math.sin(a),math.cos(d),math.sin(d)
    radius = pc * PC_LY
    radial = (ca*cd, sa*cd, sd)
    east = (-sa, ca, 0)
    north = (-ca*sd, -sa*sd, cd)
    pos = tuple(radius*r for r in radial)
    vel = tuple(r*rv/C + radius*MAS_RAD*(e*pmra+n*pmdec)
                for r,e,n in zip(radial,east,north))
    return pos + vel


def parse(raw):
    rows = csv.DictReader(io.StringIO(raw.decode("utf-8-sig")))
    if set(rows.fieldnames or []) != set(FIELDS):
        raise ValueError("Unexpected NASA PSCompPars schema")
    groups = {}
    for r in rows:
        if not all((r.get(k) or "").strip() for k in BASE):
            continue
        nums = [float(r[k]) for k in BASE[2:]]
        ra,dec,pc,pmra,pmdec,rv,loglum,age,orbit = nums
        if not (all(map(math.isfinite, nums)) and 0 <= ra < 360 and
                -90 <= dec <= 90 and 0 < pc < 40 and 0 < age <= 13.8
                and orbit > 0 and -10 < loglum < 10):
            continue
        x,y,z,vx,vy,vz = vector(ra,dec,pc,pmra,pmdec,rv)
        if math.hypot(vx,vy,vz) >= 1:
            raise ValueError("Unphysical stellar speed")
        def measured(name):
            if not r[name] or r[name+"lim"]!="0":
                return None
            value=float(r[name])
            return value if math.isfinite(value) else None
        groups.setdefault(r["hostname"], []).append(dict(
            id=r["hostname"], planet=r["pl_name"], orbit=orbit,mass=measured("st_mass"),period_days=measured("pl_orbper"),
            eccentricity=measured("pl_orbeccen"),
            x=x, y=y, z=z, vx=vx, vy=vy, vz=vz, lum=10**loglum, age=age))
    # Do not silently choose conflicting host records. Use the planet closest
    # to unit irradiance in log space as a deterministic scenario anchor only.
    stars = []
    for host, group in sorted(groups.items()):
        if len({tuple(s[k] for k in ("x","y","z","vx","vy","vz","lum","age"))
                for s in group}) != 1:
            print("EXCLUDE host disagreement", host)
            continue
        stars.append(min(group,key=lambda s:
                     (abs(math.log(s["lum"]/s["orbit"]**2)),s["planet"])))
    if not stars:
        raise ValueError("No complete stellar records")
    return stars


def load(out):
    out.mkdir(parents=True, exist_ok=True)
    file = out/"astrometry.csv"
    if file.exists():
        raw = file.read_bytes()
    else:
        url = "https://exoplanetarchive.ipac.caltech.edu/TAP/sync?" + urllib.parse.urlencode(
            dict(query=QUERY,format="csv"))
        with urllib.request.urlopen(url,timeout=60) as response:
            raw = response.read()
    stars = parse(raw)
    if not file.exists():
        file.write_bytes(raw)
    print("ASTROMETRY",len(stars),hashlib.sha256(raw).hexdigest())
    return stars


def selftest():
    x,y,z,u,v,w = vector(0,0,1,1000,-1000,30)
    assert (x,y,z) == (PC_LY,0,0)
    assert math.isclose(u*C,30) and math.isclose(v*C,4.74047046) and w == -v
    p = vector(113,64,5,50,-23,-10)
    assert math.isclose(math.hypot(*p[:3]),5*PC_LY)
    assert math.isclose(sum(a*b for a,b in zip(p,p[3:]))*C/(5*PC_LY),-10)
    sample = (",".join(FIELDS)+"\nA,b,0,0,5,1,1,0,0,4,0.2\n"
              "A,c,0,0,5,1,1,0,0,4,1\nB,d,0,0,3,,1,0,0,4,2\n")
    assert [s["planet"] for s in parse(sample.encode())] == ["c"]


if __name__ == "__main__":
    selftest()

