# B4 — conditional continuous-time reference, R008

**Engineering comparator, not admitted physical CHZ.** B4 computes exact
membership in an explicitly specified interpolant. B1's Kopparapu 2014
one-Earth-mass conservative HZ radii are evaluated at known phase-0 model
samples. For adjacent samples, each radius is assumed affine in *linear
stellar age*. Intersection of two closed affine inequalities gives the
entry/exit time without a sampled-time discretization. This is intentionally
not B2's linear-temperature/log-luminosity/log-age interpolation and is
not any claim about the true shape between samples. No extrapolation;
non-main-sequence intervals are excluded, unsupported temperature or
over-cap spacing between phase-0 samples is UNKNOWN, and either breaks
continuity. Gap cap is explicit in the result. Longest contiguous and
total dwell are distinct. Isolated boundary contact has zero duration.
Windows reference the exact source row indices, not observations.

## Source and admission
* Official MIST published model format and example
  https://mist.science/read_mist_models_demo.html confirm the v1.0, MESA 7503,
  initial solar mass, solar scaled, rotation 0.4 demo and phase convention
  (0 = main sequence). These are configuration-level corroborations, not
  equivalence of all track bytes.
* Official grids https://mist.science/model_grids.html list v1.2 and v2.5,
  including track archives. No exact v1.0 upstream byte pin or explicit
  redistribution license was established from the official materials.
  The v1.2 archive is 107 MB and a distinct model release, not evidence that
  the v1.0 mirror equals upstream. Citation guidance
  https://www.mist.science/references.html is not a data license.
* Choi et al. 2016, DOI 10.3847/0004-637X/823/2/102; Kopparapu et al. 2014,
  DOI 10.1088/2041-8205/787/2/L29.
* Comparator: Tuchow & Wright (2024), *HZ_evolution*, RNAAS 8(10), 248,
  https://arxiv.org/abs/2409.19073 and
  https://github.com/nwtuchow/HZ_evolution . It calculates instellation,
  time in/out of HZ and CHZ; requires user-supplied stellar model and HZ
  formulation, default MIST via isochrones. No matched published numerical
  benchmark for B3's exact model pin, conservative HZ definition, linear-radius
  interpolation and phase-only interval was established. No comparator code
  executed or imported. Production data license, v1.0 upstream equivalence,
  and independent published physical benchmark all remain HOLD.

## Bounded public runner
Use B3's read-only, hash-pinned mirror fetch in a disposable runner. No
raw model file in artifact, no vendor source/code, no private scenarios.

```sh
go test ./...
go test -race ./...
go vet ./...
python3 tools/fetch_mist_b3.py /tmp/mist.track.eep
go run ./cmd/b4track -input /tmp/mist.track.eep -orbit 1 -max-gap-log-years 0.1 > /tmp/b4.json
go run ./cmd/b4track -input /tmp/mist.track.eep -orbit 1 -max-gap-log-years 0.1 > /tmp/b4repeat.json
cmp /tmp/b4.json /tmp/b4repeat.json
python3 tools/verify_b4track.py /tmp/mist.track.eep /tmp/b4.json
rm /tmp/mist.track.eep
```

Analytic controls: constant solar temperature and sqrt(L) affine from 0.5
to 2 yields a closed-form entry at sqrt(0.356) and exit at sqrt(1.107) for
1 AU. Reverse crossing, adjacent union, unknown gaps, unsupported phase,
malformed domain and point contact exercise bounds. Independent Python
oracle uses direct powers for B1, cut-and-midpoint interval classification
rather than the Go inequality clipping algorithm; compares durations and
all windows, and reports same-eligible-pairs B3 lower bound. All results remain
conditional on fixed orbit, phase convention and interpolation hypothesis.
No planetary atmosphere, XUV, binary or life validation. CPE local reuse of
B1 and B3 parser, shared explicit evidence and closed affine interval primitive.
