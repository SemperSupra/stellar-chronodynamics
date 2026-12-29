# B1 — Static published habitable-zone reference screen

**Candidate evidence:** INFERRED_REFERENCE_FROM_SYNTHETIC_INPUT. This is a
bounded implementation of a published **climate-model** flux reference, not
evidence of real life, planetary habitability, stellar evolutionary history or
a qualified source of astrophysical tracks. The fixture measurements are
explicitly fictional. Native compilation and execution results, independently
replayed, belong in the exact-head qualification receipt.

## Published reference and numerical contract

Kopparapu et al. (2014), *Habitable Zones Around Main-Sequence Stars:
Dependence on Planetary Mass*, ApJ Letters 787 L29, Eq. 4 and Table 1;
[DOI 10.1088/2041-8205/787/2/L29](https://doi.org/10.1088/2041-8205/787/2/L29).

The conservative inner edge is the one-Earth-mass runaway-greenhouse
reference and the outer edge is the maximum-greenhouse reference. Set
`x = T_eff - 5780 K` and calculate the effective incident flux in units
of solar irradiance at Earth:

```text
S_eff = S0 + a*x + b*x^2 + c*x^3 + d*x^4
```

| Reference boundary | S0 | a | b | c | d |
| --- | ---: | ---: | ---: | ---: | ---: |
| Runaway greenhouse, 1 Earth mass | 1.107 | 1.332e-4 | 1.580e-8 | -8.308e-12 | -1.931e-15 |
| Maximum greenhouse | 0.356 | 6.171e-5 | 1.698e-9 | -3.198e-12 | -5.575e-16 |

Radial boundaries in astronomical units follow
`r_AU = sqrt((L/L_sun) / S_eff)`. The polynomial reference is applied only
for inclusive effective temperatures 2600–7200 K and affirmative
single-main-sequence applicability. There is no extrapolation beyond
that interval. A nominal orbital distance smaller than the inner radial
boundary is INSIDE_INNER_EDGE, larger than the outer radial boundary is
OUTSIDE_OUTER_EDGE, otherwise WITHIN_REFERENCE. These labels describe only
a position relative to the reference boundaries.

## Run and machine interface

```sh
go run ./cmd/hz -input fixtures/hz-reference.json
```

The standard library CLI accepts one local JSON array of 1–10 non-null
objects (at most 65,536 bytes), rejects unknown fields, duplicate snapshot
IDs, malformed/trailing data, and invalid supplied nonpositive numeric
values, and emits one machine-readable JSON object on stdout. Errors are
nonzero exit with stderr diagnostics. The fixture contains ten snapshots;
the CLI does not use a network or request credentials.

Each input includes `id`, `temperature_k` (effective stellar temperature
in kelvin), `luminosity_solar` (ratio to solar bolometric luminosity),
`orbit_au` (nominal radial distance from star), and
`single_main_sequence` (affirmative applicability flag, not inferred).
Numeric fields may be null when unknown. The output contains
`schema: "stellar-chronodynamics.hz-reference.v0"`,
`evidence_class: "INFERRED_REFERENCE_FROM_SYNTHETIC_INPUT"`, and
`results` in original order. Each result contains status/reason and optional
reference fluxes and radii. Missing stellar input, out-of-domain temperature
or unsupported applicability yields UNKNOWN and no calculated boundary.
Missing orbit yields UNKNOWN but known stellar inputs can still produce
reference bounds; a missing distance is never guessed.

## Independently calculated expected reference witnesses

Rounded here for readability; machine checks should use tolerances rather
than compare decimal display strings.

| Synthetic snapshot | Inner flux (Earth=1) | Outer flux (Earth=1) | Inner AU | Outer AU | Expected status |
| --- | ---: | ---: | ---: | ---: | --- |
| solar-reference | 1.107000 | 0.356000 | 0.950443 | 1.676004 | WITHIN_REFERENCE |
| cool-reference | 0.921975 | 0.232979 | 0.104146 | 0.207177 | INSIDE_INNER_EDGE |
| hot-reference | 1.273657 | 0.426771 | 1.981339 | 3.422846 | OUTSIDE_OUTER_EDGE |
| luminosity-scaling | 1.107000 | 0.356000 | 1.900886 | 3.352008 | WITHIN_REFERENCE |
| cool-limit | 0.912899 | 0.222762 | 0.074007 | 0.149818 | WITHIN_REFERENCE |
| hot-limit | 1.296364 | 0.435629 | 1.756574 | 3.030204 | WITHIN_REFERENCE |
| missing-temperature | — | — | — | — | UNKNOWN |
| missing-luminosity | — | — | — | — | UNKNOWN |
| unsupported-architecture | — | — | — | — | UNKNOWN |
| missing-orbit | 1.107000 | 0.356000 | 0.950443 | 1.676004 | UNKNOWN |

The luminosity-scaling case holds temperature fixed and quadruples luminosity;
both radii double. The nominal solar calculation is a reference at prescribed
`T_eff = 5780 K`, not a fresh measurement of the actual Sun.

## What this does not establish

This implementation does not execute HZ_evolution, VPLanet or published
stellar tracks, fit age or metallicity, resolve stars in binaries/triples,
handle time-varying eccentric insolation, stellar evolution, XUV activity,
tidal effects, atmospheric escape, cloud dynamics, actual planetary
mass or atmospheric chemistry, model uncertainty or infer a biosphere.
The single-main-sequence flag must be supported by separately admitted
source evidence when using real catalogs; it must not be derived from an
arbitrary default. No compatibility or colony decision may be inferred
from this static flux screen alone. Published track reproduction, its
license and dependency admission, uncertainty provenance, and independent
reference checks remain prerequisites for full Batch B scientific
qualification.
