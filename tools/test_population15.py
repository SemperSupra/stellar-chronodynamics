"""Independent balance identities, daily policy checks, and paired controls."""
from pathlib import Path
import copy
import json
import sys
from population15 import simulate


folder = Path(sys.argv[1])
sites, cases, output = [json.loads((folder/(p+".json")).read_bytes())
                        for p in ("sites", "cases", "population")]
assert set(output) == set(sites) and len(output) == 34
counts = dict(flux_colony=0, flux_goods=0, shock_colony=0, shock_goods=0,
              route_colony=0, route_goods=0, migration_goods=0, workshop_colony=0)
checked = 0
for key, site in sites.items():
    pairs = output[key]
    assert len(pairs) == len(site["routes"]) == 2
    for field in ("colony", "goods"):
        counts["route_"+field] += pairs[0]["60"][-1][field] != pairs[1]["60"][-1][field]
    for route, runs in zip(site["routes"], pairs):
        assert len(runs) == 101 and set(runs) == set(cases)
        for n, days in runs.items():
            assert len(days) == 5
            energy, water, goods, stress = 28, 36, 0, 0
            population = cases[n]["opening"]["population"]
            colony, transit, refuge = population, 0, 0
            for i, row in enumerate(days):
                driver = route["scenarios"][n]["days"][i]
                assert row["day"] == 10+i
                assert row["solar"] == driver["solar"]
                assert row["load"] == driver["load"] - 2*(4-colony)
                assert row["demand"] == 6*colony
                assert row["opening"] == colony
                assert row["workers"] == colony//2
                assert row["arrived"] == transit
                refuge += transit
                assert row["refuge"] == refuge
                available = energy + row["solar"]
                assert row["unserved"] == max(0, row["load"] - available)
                net = available - row["load"] + row["unserved"]
                trip = net >= route["haul"] and water-row["demand"] <= 12
                assert row["haul"] == (route["haul"] if trip else 0)
                assert row["water"] == water + 24*trip - row["demand"] + row["shortage"]
                assert row["shortage"] == max(0, row["demand"] - water - 24*trip)
                assert 0 <= row["water"] <= 36
                stress = stress+1 if row["shortage"] or row["unserved"] else 0
                assert row["stress"] == stress
                assert row["produced"] in range(row["workers"]+1)
                assert row["produced"] == (0 if stress else min(row["workers"], (net-row["haul"])//3))
                assert row["goods"] == goods+row["produced"]
                assert net == row["energy"]+row["spill"]+row["haul"]+3*row["produced"]
                assert 0 <= row["energy"] <= 64
                assert row["spill"] == max(0, net-row["haul"]-3*row["produced"]-64)
                transit = int(colony > 1 and stress >= 2)
                assert row["departed"] == row["transit"] == transit
                colony -= transit
                assert row["colony"] == colony and colony+transit+refuge == population
                energy, water, goods = row["energy"], row["water"], row["goods"]
                checked += 1
        nominal = runs["60"][-1]
        control = simulate(cases["60"], 1.0, route)[-1]
        for field in ("colony", "goods"):
            counts["flux_"+field] += nominal[field] != control[field]
            counts["shock_"+field] += runs["0"][-1][field] != runs["100"][-1][field]
        locked = simulate(cases["100"],site["flux"],route,migration=False)[-1]
        assert locked["colony"] == 4 and locked["transit"] == locked["refuge"] == 0
        counts["migration_goods"] += locked["goods"] != runs["100"][-1]["goods"]
        idle = simulate(cases["60"],site["flux"],route,workshop=False)[-1]
        assert idle["goods"] == 0
        counts["workshop_colony"] += idle["colony"] != nominal["colony"]
assert checked == 34340 and all(counts[k] for k in ("flux_colony","flux_goods","shock_colony","shock_goods"))
fixture = copy.deepcopy(cases["60"])
fixture["opening"]["population"] = 2
route = sites["Niv-3"]["routes"][0]
small = simulate(fixture,1,route)
assert all(d["colony"] + d["transit"] + d["refuge"] == 2 for d in small)
assert small[0]["demand"] == 12 and small[0]["workers"] == 1
for bad in (0,-1,None,True,float("inf")):
    try:
        simulate(fixture,bad,route)
    except ValueError:
        continue
    raise AssertionError("invalid driver accepted")
print("PASS", checked, "route-days; final-state paired differences", counts)
