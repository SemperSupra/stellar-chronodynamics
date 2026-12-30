"""R34 neighborhood census and a separately scoped solar evolution control."""
import csv
import hashlib
import io
import math
from pathlib import Path

DIGEST = "a31788c6f2f4598df86d813b586fae81bae14e4b43d3cbd9385350e494a64238"
SOURCE = "SemperSupra/oxce-world-systems/rdte/world-systems/r34/fixtures/exoplanet-archive-snapshot-20261224.csv"
PC_LY = 3.261563777167433


def solar(age):
    """Gough approximation as given by Feulner (2012), eq. 1. No extrapolation."""
    if not math.isfinite(age) or not 0 <= age <= 4.57:
        return None
    return 1/(1+.4*(1-age/4.57))


def control():
    samples=[]
    for i in range(21):
        age=4.57*(i/20)
        lum=solar(age)
        samples.append(dict(age_gyr=age,luminosity_solar=lum,
                            unit_flux_radius_au=math.sqrt(lum)))
    return dict(model="Gough 1981 via Feulner 2012 equation 1",
                source="https://arxiv.org/pdf/1204.4449#page=2",
                phase="SOLAR_MAIN_SEQUENCE_ZAMS_TO_PRESENT",
                scope="Approximate solar luminosity only. Unit flux radius is not a habitable zone.",
                samples=samples)


def archived(raw):
    if hashlib.sha256(raw).hexdigest()!=DIGEST:
        raise ValueError("R34 snapshot digest mismatch")
    rows={}
    for row in csv.DictReader(io.StringIO(raw.decode("utf8"))):
        host=row["hostname"]
        ra,dec,d=[float(row[k]) for k in ("ra","dec","sy_dist")]
        if not host or not (0<=ra<360 and -90<=dec<=90 and 0<d<40):
            raise ValueError("bad R34 coordinates")
        a,b=math.radians(ra), math.radians(dec)
        xyz=[d*PC_LY*v for v in (math.cos(b)*math.cos(a),math.cos(b)*math.sin(a),math.sin(b))]
        rec=rows.setdefault(host,dict(id=host,xyz_ly=xyz,spectral_type=row["st_spectype"] or None,
                                      planets=[],coverage="PRESENT_ONLY",phase="UNKNOWN"))
        if rec["xyz_ly"]!=xyz or row["pl_name"] in rec["planets"]:
            raise ValueError("inconsistent R34 host or duplicate planet")
        rec["planets"].append(row["pl_name"])
    return rows


def run(data):
    path=Path(__file__).with_name("near.csv")
    if not path.exists():
        path=Path("near.csv")
    hosts=archived(path.read_bytes())
    original=len(hosts)
    stars=data["stars"]
    if len(set(s["id"] for s in stars))!=len(stars):
        raise ValueError("duplicate atlas host")
    for s in stars:
        key=s["id"]
        rec=hosts.setdefault(key,dict(id=key,spectral_type=None,planets=[],phase="UNKNOWN"))
        xyz=[s[k] for k in "xyz"]
        if not all(map(math.isfinite,xyz)):
            raise ValueError("bad atlas position")
        if "xyz_ly" in rec:
            rec["snapshot_offset_ly"]=math.dist(xyz,rec["xyz_ly"])
        rec.update(xyz_ly=xyz,coverage="ATLAS")
        if s.get("planet") and s["planet"] not in rec["planets"]:
            rec["planets"].append(s["planet"])
    for key,h in hosts.items():
        d,n=min((math.dist(h["xyz_ly"],v["xyz_ly"]),k) for k,v in hosts.items() if k!=key)
        h.update(nearest_id=n,nearest_ly=d,static_reply_floor_years=2*d)
    return dict(summary=dict(total_hosts=len(hosts),atlas_hosts=len(stars),
                             added_hosts=len(hosts)-len(stars),r34_hosts=original,
                             distinct_planet_labels=sum(len(x["planets"]) for x in hosts.values())),
                hosts=[hosts[k] for k in sorted(hosts)],source=SOURCE,sha256=DIGEST,
                limits=["Exact host labels only. Atlas positions take precedence on shared labels.",
                        "Static nearest neighbor in this subset, no inferred orbits, motion or civilizations for additions.",
                        "Solar calibration does not establish a stellar phase or an evolutionary match for catalog hosts."],
                solar_reference=control())
