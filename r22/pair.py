"""Paired synthetic closing-window experiment. Run via r22-pair.yml."""
import hashlib
import json
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, "world/rdte/world-systems/r22")
import overlay

out = Path("evidence")
geo = out / "geometry/geometry.json"
props = out / "properties/manifest.json"
hosts = sorted(p["host"] for p in json.loads(props.read_text())["planets"])
assert len(set(hosts)) == len(hosts) == 8
# Synthetic linear ramp from 1 to 2 normalized flux at the closing epoch.
# Host rank is arbitrary. No fit to catalog measurements.
years = dict(zip(hosts, range(2490, 2596, 15)))
fixture = dict(schema_version="0.1", synthetic=True, epoch_start_gyr=0,
               epoch_end_gyr=200e-9, step_gyr=1e-9, systems=[])
for host, year in years.items():
    fixture["systems"].append(dict(id=host, luminosity_track=[
        dict(epoch_gyr=0, luminosity_solar=1),
        dict(epoch_gyr=200e-9, luminosity_solar=1+200/(year-2460))],
        planets=[dict(id="proxy", semi_major_axis_au=1, flux_min=.5, flux_max=2)]))
source = out / "tracks.json"
source.write_text(json.dumps(fixture, sort_keys=True))
subprocess.run(["./stellar", "-input", source, "-out", out/"stellar"], check=True)
result = json.loads((out/"stellar/result.json").read_text())
assert result["input_sha256"] == hashlib.sha256(source.read_bytes()).hexdigest()
windows = result["windows"]
assert len(windows) == 8 and all(w["start_gyr"] == 0 for w in windows)
until = {w["system_id"]: 2460+w["end_gyr"]*1e9 for w in windows}
assert until == years, (until, years)

# A 10 ly trip at 10c plus 15 years matures at 2476.
case = dict(geometry=dict(schema="synthetic.stellar-route.v1", origin="O",
            objects=[dict(id=name, ra_deg=0, dec_deg=0, distance_ly=d)
                     for name,d in [("O",0),("T",10)]]),
            branching=True, max_leg_ly=35, speed_c=10, maturation_years=15,
            launch_interval_years=5, start_year=2460, end_year=2580)
for limit, expected in [(2461,0),(2476,0),(2477,1)]:
    case["until"] = {"T":limit}
    actual = json.loads(subprocess.check_output(["./temporal","/dev/stdin"],
                        input=json.dumps(case).encode()))
    assert actual == overlay.r18.compute(case) and actual["settled"] == expected

base = json.loads((out/"baseline.json").read_text())
control = overlay.run(geo, props, "./temporal", out/"control.json", dict.fromkeys(hosts, 3000))
assert control == base
# Rotate the eight Stellar outputs, preserving their joint distribution.
# This balances host/date assignments but does not sample all permutations.
summary = []
frequencies = [0] * base["cells"]
for shift in range(len(hosts)):
    dates = {host: until[hosts[(i+shift) % len(hosts)]] for i,host in enumerate(hosts)}
    name = "trial" if not shift else f"rotation-{shift}"
    ledger = []
    trial = overlay.run(geo, props, "./temporal", out/f"{name}.json", dates, ledger)
    assert base["cells"] == trial["cells"] == len(ledger) == 1584
    changed = exposed = 0
    for i,(a,b,events) in enumerate(zip(base["rows"],trial["rows"],ledger,strict=True)):
        for key in ("environment_index","policy","max_leg_ly","speed_c","branching",
                    "maturation_policy","global_maturation_years","eligible_hosts"):
            assert a[key] == b[key]
        diff = a["events_sha256"] != b["events_sha256"]
        changed += diff
        frequencies[i] += diff
        assert len(events) == b["settled"]
        for e in events:
            assert e["depart"] < dates.get(e["from"],3000)
            assert e["depart"] <= e["arrive"] <= e["mature"] < dates[e["to"]]
            exposed += dates[e["to"]] <= 2580
    assert changed > 0
    totals = [sum(x[k] for x in trial["counts"].values()) for k in ("settled","matured")]
    summary.append(dict(shift=shift, closures=dates, changed=changed, settled=totals[0],
                        matured=totals[1], closed_by_census=exposed, sha=trial["complete_row_sha256"]))
    (out/f"{name}-events.json").write_text(json.dumps(ledger,sort_keys=True))
    print("ROTATION",shift,changed,*totals,exposed,trial["complete_row_sha256"])
for host in hosts:
    assert sorted(x["closures"][host] for x in summary) == sorted(years.values())
hist = [frequencies.count(i) for i in range(9)]
assert sum(hist)==1584
print("FREQUENCIES",hist,"BASE",base["complete_row_sha256"])
(out/"balanced.json").write_text(json.dumps(dict(rotations=summary,
    change_histogram=hist, baseline=base["counts"]),indent=2,sort_keys=True))
