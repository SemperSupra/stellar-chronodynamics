# B2: tabulated stellar-track adapter (bounded candidate)

This workcell composes B1 without reimplementing its published polynomial. It
does **not** solve stellar structure/evolution, calculate continuous HZ dwell
duration, infer atmospheric retention, estimate XUV history, or qualify life.
It samples a supplied fixed-mass track and evaluates the static B1 reference at
discrete requested ages only. No mass/metallicity/orbit integration or extrapolation.

## Reproduce

From repository root, Go 1.22 or compatible:

```sh
go test ./...
go test -race ./...
go vet ./...
go run ./cmd/stellartrack -input fixtures/stellartrack-synthetic.json > /tmp/synthetic.json
go run ./cmd/stellartrack -input fixtures/stellartrack-bhac15-excerpt.json > /tmp/bhac15.json
python3 tools/verify_stellartrack.py /tmp/synthetic.json /tmp/bhac15.json
```

Optional live independent source-byte verification on a public CPU runner,
in a separate network-dependent cell:

```sh
python3 tools/verify_bhac15_source.py
```

No external dependencies, credentials, or persistent downloads. This optional
check downloads a single bounded public CC BY dataset file, checks its
published checksum and exact four selected rows, reports SHA-256, then
discards source bytes. Network failure is distinct from core tests.

## Contract

- Rows and query ages strictly increasing log10(years), bounded 0–15;
  temperatures in K and log10 luminosity in solar units. Rows and query
  lists each bounded 4096; CLI max 1 MiB.
- Exact row selection is distinct from interpolation. Interpolate temperature
  and log-luminosity linearly against log-age (a numerical convention,
  not verified stellar physics); luminosity = 10^log-luminosity. Never
  extrapolate. Caller must set a positive maximum accepted bracket gap;
  missing endpoint fields, excessive gaps and out-of-track ages yield UNKNOWN.
- Supplied model phase is explicit. B1 requires affirmative single-main-sequence
  applicability; inference from age, temperature or mass alone is forbidden.
  An interpolated bracket must have the affirmation on both endpoints.
  That affirmation is a caller assumption; source verification alone does
  not verify phase. In all other cases B1 emits UNKNOWN without boundaries.
  No claim that two affirmed endpoints prove all phases between them.
- Query emits track/source status, actual row indices, optional measured fields,
  and nested B1 result/reason. Generic CLI cannot authenticate supplied
  source labels; emits UNVERIFIED_TRACK_INPUT_NUMERICAL_REFERENCE even for a
  known fixture. Evidence receipts and pinned source checks stay separate.
- A fixed orbit is merely a scenario for radial screening, not actual planetary
  evolution. No continuous HZ crossing times inferred from sparse samples.

## Real model excerpt (not observational measurements)

Dataset: Laurent Soucasse and Harrison Nicholls (2025), *stellar_evolution_tracks/
Baraffe*, Zenodo version v1, 2025-06-24, DOI
[10.5281/zenodo.15729114](https://doi.org/10.5281/zenodo.15729114).
[Record and license](https://zenodo.org/records/15729114) explicitly identify
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
Source paper: Baraffe et al. (2015), *New evolutionary models for pre-main
sequence and main sequence low-mass stars down to the hydrogen-burning limit*,
[10.1051/0004-6361/201425481](https://doi.org/10.1051/0004-6361/201425481).
Source file:
[BHAC15-M1p000.txt](https://zenodo.org/records/15729114/files/BHAC15-M1p000.txt?download=1);
catalog MD5 `2f7570cb8e6aa9f3daed18e5bee7b91c`.
Record accessed 2026-12-29. Based on the visible numerical data in the public
source, only the first four 1 M_sun rows' log-age, temperature and log-luminosity
columns were transcribed to JSON; phase was added as UNKNOWN. Attribution and
transformation here apply to the excerpt only. This is reference model
output, not a measured solar history. No third-party model code is incorporated.
The source table has no affirmative main-sequence phase field, so model
samples correctly do NOT emit HZ radii: they remain UNKNOWN pending independent
phase evidence. This preserves the B1 admission rule.

Independent midpoint witnesses: log-age 5.696397 has T=4397 K, logL=0.5055;
log-age 5.706416 has T=4396.5 K, logL=0.498; exponential conversion checked
independently. Source-byte download/hash check remains NOT_RUN until the
optional hosted step succeeds; the web-visible row inspection is not equivalent.

For actual HZ history, compare specific full-track model families and phase
markers, independently validate interpolation against published values and
then independently reproduce benchmark CHZ durations. Candidate comparators:
Tuchow & Wright (2024), *HZ_evolution*,
[arXiv:2409.19073](https://arxiv.org/abs/2409.19073),
[MIT-licensed repository](https://github.com/nwtuchow/HZ_evolution)
with separate stellar-grid dependency; [MIST model grids](https://mist.science/model_grids.html).
No comparator code or models executed or embedded here. Real phase/HZ
oracle, low-mass XUV contrast, and late entry bench remain HOLD.
