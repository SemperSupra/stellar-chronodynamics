"""A fictional branch using the Go founding population and repaired damage.

Recompute a single ledger from the R014 utility drivers. Never stack the
scripted R012 transfers or fixed-demand R014 debits onto the same people.
Transit and refuge are externally supplied. Labor is reassigned each morning.
Goods are abstract workshop units. All costs and movement rules are invented.
"""
import json
import math
from pathlib import Path
import sys


def simulate(case, flux, route, *, migration=True, workshop=True):
    opening = case["opening"]
    colony = opening["population"]
    if type(colony) is not int or not 1 <= colony <= 4 or opening["first_day"] != 10:
        raise ValueError("outside one-to-four-person fixture")
    if type(flux) not in (int, float) or not math.isfinite(flux) or flux <= 0:
        raise ValueError("invalid flux")
    cost = route["haul"]
    if type(cost) is not int or cost <= 0:
        raise ValueError("invalid haul")
    if len(case["days"]) != 5:
        raise ValueError("expected five daily states")
    capacity = min(48, 24 * flux)
    fixed = 8 + math.ceil(6 * abs(math.log2(flux)))
    transit = refuge = goods = stress = 0
    energy, water = 28, 36
    results = []
    for day, inputs in enumerate(case["days"], 10):
        damage = inputs["society"]["state"]["damage"]
        if inputs["day"] != day or type(damage) is not int or not 0 <= damage <= 100:
            raise ValueError("invalid daily driver")
        arrived = transit
        refuge += arrived
        people = colony
        workers = people // 2
        solar = round(capacity * (1 - damage / 100))
        load = fixed + 2 * people
        available = energy + solar
        unserved = max(0, load - available)
        available = max(0, available - load)
        demand = 6 * people
        # A full trip only if required to replenish the initial buffer.
        haul = cost if available >= cost and water + 24 - demand <= 36 else 0
        available -= haul
        water += 24 if haul else 0
        shortage = max(0, demand - water)
        water = max(0, water - demand)
        stress = stress + 1 if unserved or shortage else 0
        produced = min(workers, available // 3) if workshop and not stress else 0
        available -= 3 * produced
        goods += produced
        spill = max(0, available - 64)
        energy = available - spill
        departed = int(migration and stress >= 2 and people > 1)
        transit = departed
        colony -= departed
        results.append(dict(day=day, opening=people, colony=colony, transit=transit,
                            refuge=refuge, workers=workers, departed=departed,
                            arrived=arrived, solar=solar, load=load, unserved=unserved,
                            haul=haul, energy=energy, spill=spill, demand=demand,
                            shortage=shortage, water=water, produced=produced,
                            goods=goods, stress=stress))
    return results


def generate(sites, cases):
    if set(cases) != set(map(str, range(101))):
        raise ValueError("incomplete shock sweep")
    return {key: [{n: simulate(case, site["flux"], route) for n, case in cases.items()}
                  for route in site["routes"]] for key, site in sites.items()}


if __name__ == "__main__":
    d = Path(sys.argv[1])
    contents = generate(json.loads((d/"sites.json").read_bytes()),
                        json.loads((d/"cases.json").read_bytes()))
    (d/"population.json").write_text(json.dumps(contents, sort_keys=True, separators=(",",":")))
