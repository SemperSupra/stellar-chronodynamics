#!/usr/bin/env python3
"""Independent source-row direct-polynomial + midpoint partition oracle."""
import json, math, sys
from pathlib import Path
src,res=sys.argv[1:3]
out=json.loads(Path(res).read_text())
assert out["evidence_class"]=="UNVERIFIED_MODEL_LINEAR_RADIUS_INTERPOLATION"
orbit=out["orbit_au"]; maxgap=out["max_gap_log_years"]
rows=[]
for line in Path(src).read_text().splitlines():
    p=line.split()
    if not p: continue
    if line.lstrip().startswith("#"):
        header=line.lstrip()[1:].split()
        if header and header[0]=="star_age": idx={key:header.index(key) for key in ("star_age","log_Teff","log_L","phase")}
        continue
    age,t,l,phase=(float(p[idx[k]]) for k in ("star_age","log_Teff","log_L","phase"))
    T=10**t
    if phase!=0 or not 2600<=T<=7200:
        radii=None
    else:
        d=T-5780
        fi=1.107+1.332e-4*d+1.58e-8*d**2-8.308e-12*d**3-1.931e-15*d**4
        fo=.356+6.171e-5*d+1.698e-9*d**2-3.198e-12*d**3-5.575e-16*d**4
        radii=((10**l/fi)**.5,(10**l/fo)**.5)
    rows.append((age,phase,radii))
def close(a,b):
    assert math.isclose(a,b,abs_tol=1e-4,rel_tol=1e-10),(a,b)
counts={"eligible":0,"unknown_ms":0,"excluded_phase":0}; years={k:0. for k in counts}
duration=longest=run=baseline=0.; windows=[]; previous_touch=False
for i,(a,b) in enumerate(zip(rows,rows[1:])):
    t0,p0,r0=a;t1,p1,r1=b;dt=t1-t0
    k="excluded_phase" if p0!=0 or p1!=0 else "unknown_ms" if r0 is None or r1 is None or math.log10(t1/t0)>maxgap else "eligible"
    counts[k]+=1;years[k]+=dt
    if k!="eligible":run=0.;previous_touch=False;continue
    def inside(u):
        inner=r0[0]+u*(r1[0]-r0[0]); outer=r0[1]+u*(r1[1]-r0[1])
        return inner<=orbit<=outer
    if inside(0) and inside(1): baseline+=dt
    # Cut the interval at roots of either affine radius. Classify open
    # components by midpoint, separately include any isolated boundary point.
    cuts=[0.,1.]
    for j in (0,1):
        a,b=r0[j],r1[j]
        if a!=b:
            u=(orbit-a)/(b-a)
            if 0<u<1: cuts.append(u)
    cuts=sorted(set(cuts)); parts=[(a,b) for a,b in zip(cuts,cuts[1:]) if inside((a+b)/2)]
    parts += [(u,u) for u in cuts if inside(u)]
    if not parts:run=0.;previous_touch=False;continue
    lo=min(x[0] for x in parts);hi=max(x[1] for x in parts);d=dt*(hi-lo)
    duration+=d
    if not previous_touch or lo!=0:run=0.
    run+=d;longest=max(longest,run);previous_touch=hi==1
    windows.append((i,i+1,t0+lo*dt,t0+hi*dt))
assert out["rows"]==len(rows)
for k in counts:
    assert counts[k]==out[k+"_intervals"]
    close(years[k],out[k+"_years"])
close(duration,out["interpolated_dwell_years"]);close(longest,out["longest_interpolated_dwell_years"])
assert len(windows)==len(out["windows"])
for (i,j,a,b),w in zip(windows,out["windows"]):
    assert (i,j)==(w["left_row"],w["right_row"])
    close(a,w["enter_year"]);close(b,w["exit_year"])
assert duration+1e-4>=baseline
print("PASS independent continuous interpolant oracle",json.dumps({"rows":len(rows),"counts":counts,"years":years,"windows":len(windows),"dwell_years":duration,"longest_dwell_years":longest,"same_eligible_endpoint_baseline_years":baseline,"partial_crossing_addition_years":duration-baseline},sort_keys=True))
