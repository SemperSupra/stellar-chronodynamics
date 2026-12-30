"""Bounded reference adapter. No catalog-derived claims about life or history.

The source knots below are the CC BY 4.0 excerpt from PR #9's
fixtures/stellartrack-bhac15-excerpt.json. Changes: compact data layout and
log-age interpolation, with no phase inference. The live check reads and
discards source bytes. No external data or network is needed for run().
"""
import hashlib
import math
from decimal import Decimal
from urllib.request import urlopen

SOURCE = "https://zenodo.org/records/15729114/files/BHAC15-M1p000.txt?download=1"
CREDIT = "Soucasse and Nicholls 2025, stellar_evolution_tracks/Baraffe v1, DOI 10.5281/zenodo.15729114, CC BY 4.0, BHAC15-M1p000.txt, first four data rows, selected columns and phase UNKNOWN"
COMMIT = "71e8c4c6f8fa01af0eea73fac52273945262fb5b"
KNOTS = ((5.693063, 4397, .508), (5.699731, 4397, .503),
         (5.713101, 4396, .493), (5.719800, 4396, .488))
# JPL https://ssd.jpl.nasa.gov/astro_par.html
AU = 149597870700.0
GM = 1.32712440041279419e20


def reference(log_age):
    """1 M_sun model only. Interpolate log10 L and Teff against log10 age."""
    if not math.isfinite(log_age) or not KNOTS[0][0] <= log_age <= KNOTS[-1][0]:
        return None
    for (a, t, l), (b, u, m) in zip(KNOTS, KNOTS[1:]):
        if a <= log_age <= b and b-a <= .02:
            f = (log_age-a)/(b-a)
            return dict(age_years=10**log_age, luminosity_solar=10**(l+f*(m-l)),
                        teff_k=t+f*(u-t), phase="UNKNOWN",
                        mode="KNOT" if log_age in (a, b) else "INTERPOLATED")
    return None


def orbit(a, e, p, luminosity):
    """One osculating ellipse in its own plane, first sample at periapsis."""
    if not (all(math.isfinite(x) for x in (a, e, p, luminosity))
            and 0 <= e < 1 and min(a, p, luminosity) > 0):
        raise ValueError("invalid orbital element")
    trace = []
    for i in range(9):
        # E - e sin E is monotonic for bounded elliptic orbits.
        mean = math.tau*i/8
        lo, hi = 0., math.tau
        for _ in range(64):
            mid = (lo+hi)/2
            if mid-e*math.sin(mid) < mean:
                lo = mid
            else:
                hi = mid
        E = 0. if i in (0, 8) else (lo+hi)/2
        x, y = a*(math.cos(E)-e), a*math.sqrt(1-e*e)*math.sin(E)
        radius = math.hypot(x, y)
        trace.append(dict(elapsed_days=i*p/8, radius_au=radius,
                          true_anomaly_deg=math.degrees(math.atan2(y,x)) % 360,
                          flux_earth=luminosity/(radius*radius)))
    return trace


def positive(v):
    return type(v) in (float, int) and math.isfinite(v) and v > 0


def assess(s):
    a, mass, e, p, lum = [s.get(k) for k in
                           ("orbit","mass","eccentricity","period_days","lum")]
    result = dict(status="UNKNOWN", planet=s.get("planet"), phase="UNKNOWN",
                  orbit_samples=[], stellar_track="UNMATCHED")
    if not all(positive(v) for v in (a,mass,p,lum)):
        return dict(result, reason="missing or invalid orbit, mass, period or luminosity")
    predicted = math.tau*math.sqrt((a*AU)**3/(mass*GM))/86400
    residual = abs(predicted/p-1)
    result.update(period_days=p, kepler_days=predicted, period_residual=residual)
    if residual > .05:
        return dict(result, status="HOLD", reason="period mismatch exceeds 5% screening rule")
    if type(e) not in (int,float) or not 0 <= e < 1:
        return dict(result, reason="missing or invalid eccentricity")
    return dict(result, status="CONDITIONAL", orbit_samples=orbit(a,e,p,lum),
                time_mean_flux_earth=lum/(a*a*math.sqrt(1-e*e)))


def run(data):
    stars = {}
    for s in data["stars"]:
        anchor = s.get('planet')=='GJ 436 b' and all(s.get(k) is None for k in ('mass','eccentricity','period_days'))
        if anchor:
            s = dict(s,mass=.445,eccentricity=.1616,period_days=2.64389803)
        item = assess(s)
        if anchor:
            item['supplement']=dict(source='https://arxiv.org/pdf/1907.05906',table=1,
                mass_solar=.445,eccentricity=.1616,period_days=2.64389803,
                note='Mixed sources. Axis and luminosity remain NASA composite values.')
        stars[s['id']]=item
    if len(stars) != len(data["stars"]):
        raise ValueError("duplicate stellar id")
    ages = sorted([k[0] for k in KNOTS]+[(a[0]+b[0])/2 for a,b in zip(KNOTS,KNOTS[1:])])
    samples = [reference(x) for x in ages]
    for row in samples:
        # Intentionally fictional test planet around the *reference*, not a host.
        row["reference_orbit"] = orbit(1.,.1,math.tau*math.sqrt(AU**3/GM)/86400,
                                       row["luminosity_solar"])
    return dict(stars=stars, reference=dict(source=SOURCE,credit=CREDIT,revision=COMMIT,
                samples=samples,orbit="1 au e=0.1 test particle", phase="UNKNOWN"),
                parameter_source="https://ssd.jpl.nasa.gov/astro_par.html",
                catalog="https://exoplanetarchive.ipac.caltech.edu/docs/API_PS_columns.html",
                limits=["Do not transfer the young solar-mass reference to catalog hosts.",
                        "No phase-qualified evolutionary matches or predictions of habitability.",
                        "The period consistency screen is heuristic. Composite elements can be dependent.",
                        "Catalog orbit snapshots assume periapsis at time zero and constant luminosity.",
                        "No orientation, perturbations, resonances, orbital migration or host accelerations."])


def verify_live():
    with urlopen(SOURCE, timeout=30) as r:
        raw = r.read(131073)
    if len(raw)>131072 or hashlib.md5(raw).hexdigest() != "2f7570cb8e6aa9f3daed18e5bee7b91c":
        raise ValueError("source identity mismatch")
    rows = []
    for line in raw.decode("ascii").splitlines():
        try:
            values = tuple(Decimal(c) for c in line.split()[:4])
        except ArithmeticError:
            continue
        if len(values)==4:
            rows.append(values)
        if len(rows)==4:
            break
    expected=[tuple(Decimal(str(v)) for v in (1,*k)) for k in KNOTS]
    if rows!=expected:
        raise ValueError("published knots mismatch")
    print("BHAC15 SOURCE PASS 4 rows SHA256", hashlib.sha256(raw).hexdigest())


if __name__=="__main__":
    verify_live()
