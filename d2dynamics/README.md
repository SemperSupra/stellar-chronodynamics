# D2 — time-dependent reference R009

**Candidate, not scientific qualification.** NASA Exoplanet Archive [PSCompPars documentation](https://exoplanetarchive.ipac.caltech.edu/docs/API_PSCompPars_columns.html) establishes the column units: degrees RA/Dec, pc distance, mas/year proper motion, km/s stellar radial velocity. The [TAP service](https://exoplanetarchive.ipac.caltech.edu/docs/TAP/usingTAP.html) is queried for only the three D1 case-study hosts. Exact returned bytes and the query are saved; duplicate identical rows collapse, contradictory or missing rows become UNKNOWN. There is no calendar epoch inferred from query or receipt date. The reference assumes source positions are coeval and PMRA is the tangent-plane mu-alpha-star, and positive RV is recession. These conventions are conditional; archive columns do not establish the epoch or explicitly state the PMRA cos-declination convention. The zero-offset reference uses only position data. Nonzero offsets cannot be evaluated if either proper-motion component, RV, or RV limit status is missing or invalid.

For offsets within ±1000 Julian years only, use rectilinear p(t)=p(0)+v*t with radial and tangent-plane basis terms. A per-host envelope bounds componentwise perturbations of nominal distance and velocity at fixed nominal RA/Dec, using maximum absolute signed published errors where both exist. Pair bounds use the triangle inequality. These are conditional sensitivity envelopes, **not** confidence intervals, simultaneous probability, or full measurement uncertainty. Angular errors, covariance, frame/epoch transformations, accelerations and Galactic dynamics are not modeled. Pair distances do not establish transit routes, propulsion feasibility, civilization dates, or catastrophe events. Missing errors produce null bounds rather than fabricated precision. Valid nominal references may still exist without bounds. Source hashes are propagated, not authenticated by the general-purpose CLI; independent raw-source replay verifies the exact hosted fetch.

Reproduction from repository root (free public NASA source, Python standard library, Go):

```sh
python3 d2dynamics/tools/fetch.py /tmp/wbp-d2
go test ./d2dynamics/...
go run ./d2dynamics/cmd/d2 -input /tmp/wbp-d2/input.json > /tmp/wbp-d2/result.json
python3 d2dynamics/tools/verify.py /tmp/wbp-d2
```

The Python independent oracle verifies extraction and source digest, Cartesian references using a separately derived trigonometric expression and AU conversion, pair distances, status, expected bounds, and row coverage. It explicitly fails the demonstration if no nonzero-offset source references can be populated. Network retrieval success and exact source completeness are conditional on archive availability.
