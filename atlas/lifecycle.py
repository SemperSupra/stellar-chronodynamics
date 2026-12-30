"""Synthetic isolated settlement trajectories, separate from the authored ledger.

Counterfactual opportunity model only. One potential society per catalog site,
no inference of life. A single time step represents 1,000 years. Renewal and
activity are dimensionless scenario controls, not demographic estimates.
"""
import math

PREFERRED = {"Hot": 2.4, "Temperate": 1.0, "Cold": 0.035}
STEP = 1000
KINDS = ("EMERGE", "DECLINE", "RECOVER", "EXTINCT")


def environmental_rate(star, year, profile):
    """Match the Atlas proxy flux history. Unknown or pre-formation is excluded."""
    age, lum, orbit = (star.get(k) for k in ("age", "lum", "orbit"))
    if not all(type(x) in (float, int) and math.isfinite(x) and x > 0
               for x in (age, lum, orbit)) or age + year / 1e9 <= 0:
        return None
    flux = lum * (1 + 0.08 * year / 1e9) / (orbit * orbit)
    if not math.isfinite(flux) or flux <= 0:
        return None
    return round(30 / (1 + abs(math.log2(flux / PREFERRED[profile]))))


def trajectory(site, profile, samples):
    """Run one independent society. A depleted reserve cannot self-reseed."""
    civ = profile + " · " + site
    state, stock, scale, ceiling = "LATENT", 0, 0, 20
    events = []
    for year, rate in samples:
        if state == "EXTINCT":
            break
        if rate is None:
            state = "UNKNOWN"
            break
        kind = None
        if state == "LATENT":
            # A preindustrial resource endowment accumulates after background costs.
            stock = min(100, max(0, stock + rate - 5))
            if stock == 100:
                scale, state, kind = 1, "ACTIVE", "EMERGE"
                reason = "Local surplus reached the founding threshold."
        else:
            # Renewable stock grows before use, with a finite storage ceiling.
            stock = max(0, min(100, stock + stock * rate // 100) - scale)
            if stock == 0:
                scale, state, kind = 0, "EXTINCT", "EXTINCT"
                reason = "Reserve exhausted. This independent polity ends."
            elif state == "ACTIVE" and stock < 45:
                scale, state, kind = max(1, scale // 3), "DECLINING", "DECLINE"
                reason = "Reserve below 45. Activity contracts to conserve resources."
            elif state == "DECLINING" and stock >= 65:
                ceiling, state, kind = scale, "ACTIVE", "RECOVER"
                reason = "Reserve restored. Activity stays capped at its reduced level."
            elif state == "ACTIVE" and stock >= 65:
                scale = min(ceiling, scale + 2)
        if kind:
            events.append(dict(year=year, type=kind, site=site, civ=civ,
                               text=reason, reserve=stock, scale=scale, renewal=rate))
    return dict(site=site, civ=civ, profile=profile, state=state,
                reserve=stock, scale=scale), events


def run(data):
    start, end = data["start"], data["end"]
    if type(start) is not int or type(end) is not int or start >= end:
        raise ValueError("Invalid lifecycle interval")
    sites, events, seen = [], [], set()
    for star in sorted(data["stars"], key=lambda s: s["id"]):
        site = star["id"]
        if not site or site in seen:
            raise ValueError("Missing or repeated host")
        seen.add(site)
        profile = max(PREFERRED, key=lambda p: environmental_rate(star, start, p) or 0)
        samples = ((year, environmental_rate(star, year, profile))
                   for year in range(start + STEP, end + 1, STEP))
        result, changes = trajectory(site, profile, samples)
        sites.append(result)
        events.extend(changes)
    events.sort(key=lambda e: (e["year"], e["site"]))
    return dict(grade="SYNTHETIC_ISOLATED_COUNTERFACTUAL", events=events, sites=sites,
                counts={k: sum(e["type"] == k for e in events) for k in KINDS},
                assumptions=dict(step_years=STEP, preferred_flux=PREFERRED.copy(),
                    renewal="30 / (1 + absolute log2 flux mismatch), rounded",
                    reserve_capacity=100, background_cost=5,
                    decline_below=45, recover_at=65,
                    scope="Independent polities. Extinction ends a polity, not a species. "
                          "No cross-site trade, imposed end dates or life inference."))
