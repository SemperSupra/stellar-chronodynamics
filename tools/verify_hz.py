"""Independent Decimal direct-power evaluation of published reference coefficients."""
import decimal as d, json, pathlib, sys
d.getcontext().prec=40
D=d.Decimal
coeffs=[list(map(D,["1.107","1.332e-4","1.58e-8","-8.308e-12","-1.931e-15"])),list(map(D,[".356","6.171e-5","1.698e-9","-3.198e-12","-5.575e-16"]))]
inputs=json.loads(pathlib.Path("fixtures/hz-reference.json").read_text())
output=json.loads(pathlib.Path(sys.argv[1]).read_text())
assert output["evidence_class"]=="INFERRED_REFERENCE_FROM_SYNTHETIC_INPUT"
assert len(inputs)==len(output["results"])
for i,r in zip(inputs,output["results"]):
    assert i["id"]==r["id"]
    temp=i.get("temperature_k"); lum=i.get("luminosity_solar"); orbit=i.get("orbit_au")
    supported=i.get("single_main_sequence") and temp is not None and lum is not None and 2600<=temp<=7200
    if not supported:
        assert r["status"]=="UNKNOWN" and all(r.get(k) is None for k in ("inner_flux","outer_flux","inner_au","outer_au")),r
    else:
        delta=D(str(temp))-D(5780)
        fi,fo=[co[0]+sum(c*delta**j for j,c in enumerate(co) if j>0) for co in coeffs]
        ai,ao=[(D(str(lum))/f).sqrt() for f in (fi,fo)]
        for k,value in zip(("inner_flux","outer_flux","inner_au","outer_au"),(fi,fo,ai,ao)):
            assert abs(D(str(r[k]))-value)<=D("1e-10")*max(abs(value),D(1)),(i,k,r[k],value)
        expected="UNKNOWN" if orbit is None else ("INSIDE_INNER_EDGE" if D(str(orbit))<ai else ("OUTSIDE_OUTER_EDGE" if D(str(orbit))>ao else "WITHIN_REFERENCE"))
        assert r["status"]==expected,(i,r,expected)
    print("PASS",i["id"],r["status"],r.get("inner_au"),r.get("outer_au"))
