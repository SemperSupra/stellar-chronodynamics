#!/usr/bin/env python3
"""Independent B1 polynomial direct-power oracle; exact MIST model rows only."""
import json,sys,math,collections
from pathlib import Path
src=Path(sys.argv[1]).read_text()
o=json.loads(Path(sys.argv[2]).read_text())
header=next(l[1:].split() for l in src.splitlines() if l.startswith("#") and l[1:].strip().startswith("star_age"))
rows=[l.split() for l in src.splitlines() if l.strip() and not l.lstrip().startswith("#")]
assert len(rows)==1710
assert all(len(r)==77 for r in rows)
a,t,l,p=[header.index(k) for k in ("star_age","log_Teff","log_L","phase")]
counts=collections.Counter()
eligible=inside=unknown=0
first=last=None; maxinner=0;minouter=math.inf
cum=longest=run=0;prev=None;previnside=False
for r in rows:
    age=float(r[a]);temp=10**float(r[t]);lum=10**float(r[l]);phase=int(float(r[p]))
    counts[str(phase)]+=1
    assert prev is None or age>prev
    isinside=False
    if phase==0:
        if first is None:first=age
        last=age
        if not 2600<=temp<=7200:unknown+=1
        else:
            eligible+=1
            x=temp-5780
            fi=sum(c*x**n for n,c in enumerate([1.107,1.332e-4,1.58e-8,-8.308e-12,-1.931e-15]))
            fo=sum(c*x**n for n,c in enumerate([.356,6.171e-5,1.698e-9,-3.198e-12,-5.575e-16]))
            ai,ao=math.sqrt(lum/fi),math.sqrt(lum/fo)
            maxinner=max(maxinner,ai);minouter=min(minouter,ao)
            isinside=ai<=o["orbit_au"]<=ao
            inside+=isinside
    if previnside and isinside:
        dt=age-prev;cum+=dt;run+=dt;longest=max(longest,run)
    else:run=0
    previnside=isinside;prev=age
assert o["rows"]==len(rows)
assert o["phase_counts"]==dict(counts)
assert o["main_sequence_rows"]==counts["0"]
assert o["eligible_rows"]==eligible and o["unknown_main_sequence_rows"]==unknown and o["inside_rows"]==inside
for k,v in [("first_ms_year",first),("last_ms_year",last),("both_endpoints_inside_years",cum),("longest_both_endpoints_inside_years",longest)]:
    assert math.isclose(o[k],v,rel_tol=1e-11,abs_tol=1e-8),(k,o[k],v)
if eligible and unknown==0:
    for k,v in [("sample_intersection_inner_au",maxinner),("sample_intersection_outer_au",minouter)]:
        assert math.isclose(o[k],v,rel_tol=1e-11),(k,o[k],v)
    assert o["sample_intersection_status"] == ("NONEMPTY_SAMPLED_INTERSECTION" if maxinner<=minouter else "EMPTY_SAMPLED_INTERSECTION")
else:
    assert o["sample_intersection_status"]=="UNKNOWN" and o["sample_intersection_inner_au"] is None
print("PASS independent full-track source-row oracle",json.dumps(o,sort_keys=True))
