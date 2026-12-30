"""Generate fictional outpost utility ledgers from a frozen Atlas snapshot.

The founding flux ratio is a scenario input. All terrain, routes, engineering
coefficients and supply rules below are invented. The model tests narrative
sensitivity only. Neither planetary conditions nor habitability are inferred.
A four-person service outpost is a separate accounting boundary from R012.
"""
from pathlib import Path
import hashlib
import json
import math
import sys


def routes(site):
    # Stable fictional local relief shared by all visits to this host.
    a, b, c = hashlib.sha256(site.encode()).digest()[:3]
    distance = 4 + a % 9
    rise = 200 + b % 1001
    return [
        ("Ridge crossing", distance, rise),
        ("Valley bypass", distance + 3 + c % 10, rise // 5),
    ]


def project(flux, route, damages):
    """Integer kWh and litres, fixed daily 24 L demand. No partial trips."""
    if type(flux) not in (int, float) or not math.isfinite(flux) or flux <= 0:
        raise ValueError("Missing or invalid projected flux")
    name, km, climb = route
    # Round-trip km plus accumulated ascent. No regenerative braking.
    cost = math.ceil(km * 0.6 + climb / 100)
    # Illustrative capped collection and thermal overhead per doubling
    # of incident flux away from the fiction's 1 Earth-flux design point.
    capacity = min(48, 24 * flux)
    load = 16 + math.ceil(6 * abs(math.log2(flux)))
    energy, water = 28, 36
    days = []
    for day in range(10, 15):
        damage = damages[day - 10]
        if type(damage) is not int or not 0 <= damage <= 100:
            raise ValueError("Invalid daily damage")
        solar = round(capacity * (1 - damage / 100))
        available = energy + solar
        served = min(available, load)
        haul = cost if available - served >= cost else 0
        remaining = available - served - haul
        spill = max(0, remaining - 64)
        energy = remaining - spill
        delivered = 24 if haul else 0
        consumed = min(water + delivered, 24)
        water += delivered - consumed
        days.append(dict(day=day, solar=solar, load=load, served=served, haul=haul,
                         spill=spill, energy=energy, delivered=delivered,
                         consumed=consumed, water=water, unserved=load-served,
                         shortage=24-consumed))
    return dict(name=name, km=km, climb_m=climb, haul=cost, days=days,
                energy=energy, water=water,
                unserved=sum(d['unserved'] for d in days),
                shortage=sum(d['shortage'] for d in days))


def build(atlas, cases):
    profiles = {str(n): [d['society']['state']['damage'] for d in cases[str(n)]['days']]
                for n in range(101)}
    events = {e['id']: e for e in atlas['events']}
    result = {}
    for record in atlas['records']:
        event = events[record['source_event']]
        if (record['id'] in result or event['type'] not in ('ORIGIN', 'SETTLE') or
                any(event[k] != record[k] for k in ('site', 'civ', 'year'))):
            raise ValueError("Ambiguous founding record")
        flux = event['local_flux']
        site = record['site']
        pair = []
        for path in routes(site):
            route = project(flux, path, profiles['60'])
            scenarios = {}
            for key, damages in profiles.items():
                sample = project(flux, path, damages)
                scenarios[key] = {k:sample[k] for k in ('days','energy','water','unserved','shortage')}
            route['scenarios'] = scenarios
            pair.append(route)
        best = min(range(2), key=lambda i: (pair[i]['shortage'], pair[i]['unserved'],
                                           -pair[i]['energy'], pair[i]['haul']))
        result[record['id']] = dict(
            site=site, flux=flux, founding=event['id'], terrain="Fictional ridge and valley",
            routes=pair, best=best, grade="SYNTHETIC_UTILITY_EXERCISE",
            units="Founding Earth flux ratio; round-trip km; ascent m; kWh; water L",
            limits="Invented terrain and costs. Separate fixed outpost, no R012 stock transfers.")
    return result


if __name__ == '__main__':
    source = Path(__file__).resolve().parents[1] / 'workbench' / 'atlas.json'
    result = build(json.loads(source.read_text()), json.loads((Path(sys.argv[1]) / "cases.json").read_text()))
    (Path(sys.argv[1]) / 'sites.json').write_text(json.dumps(result, sort_keys=True, separators=(",",":")))
