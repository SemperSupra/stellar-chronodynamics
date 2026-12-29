"""Independent direct-polynomial oracle + published static check (not evolution)."""
import json, math, sys
d=json.load(open(sys.argv[1]))
for i, (age, log_l, temp) in enumerate(d["input"]):
    item=d["reference"][i]
    assert item["age_years"]==age
    eligible=d["zams"]<=i<=d["tams"]
    assert item["phase"]==("MS" if eligible else "out_of_scope")
    if eligible and 2600<=temp<=7200:
        t=temp-5780
        s1=1.107+1.332e-4*t+1.58e-8*t**2-8.308e-12*t**3-1.931e-15*t**4
        s2=.356+6.171e-5*t+1.698e-9*t**2-3.198e-12*t**3-5.575e-16*t**4
        for radius,flux in zip(item["radii_au"],(s1,s2)):
            assert abs(radius**2*flux/10**log_l-1)<1e-12
    else:
        assert item["radii_au"] is None
solar=d["reference"][1]["radii_au"]
# STEHM (2026) paper quotes .95, 1.676 AU for same conservative limits
assert abs(solar[0]-.95)<.005 and abs(solar[1]-1.676)<.001
print(json.dumps({"oracle":"PASS", "synthetic_rows":len(d["reference"]), "solar_radii_au":solar,
    "static_published_comparison":"PASS (same flux prescription; not independent physics or evolution)",
    "scientific_CHZ":"HOLD"}))
