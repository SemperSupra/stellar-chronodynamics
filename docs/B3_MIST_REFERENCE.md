# B3: bounded phase-bearing model-track experiment

This is an experimental source comparison, not scientific admission. No real
star is identified with the model; a fixed 1 AU orbit is an explicit scenario.

MIST release v1.0, MESA revision 7503, 1.0 solar mass, solar scaled, rotation
v/vcrit 0.4. Primary source: Choi et al. (2016), *MESA Isochrones and Stellar
Tracks (MIST). I. Solar-Scaled Models*, DOI 10.3847/0004-637X/823/2/102,
https://mist.science/model_grids.html. Format/phase convention:
https://mist.science/read_mist_models_demo.html (PMS -1; MS 0; later
post-main-sequence phases outside B1). Read-only public educational mirror:
https://github.com/bethbiller/PHYS10045_MIST/tree/feb888eaecb162e3e7861572caf2e61b8c15c17f
file 00100M.track.eep, exact Git blob 0d23d85701d2c6e002f02a31597fff821b6fec09,
4,222,480 bytes; source header independently inspected at pin, 1710 rows,
77 columns. The mirror has no established redistribution license; **do not
vendor or redistribute the track**, retain checksum and aggregate results only.
Official model license and upstream-byte equivalence not established, so
production source admission remains HOLD. No vendor code executed.

Run in disposable public CPU job (Go 1.22.12):
```sh
python3 tools/fetch_mist_b3.py /tmp/mist.track.eep
go run ./cmd/b3track -input /tmp/mist.track.eep -orbit 1 > /tmp/b3.json
python3 tools/verify_mist_b3.py /tmp/mist.track.eep /tmp/b3.json
rm /tmp/mist.track.eep
```
Only verification receipts / derived aggregate outputs may be retained.
Parser uses named source columns and validates increasing finite ages.
B2 receives exact log-age samples and only source phase 0 qualifies for B1;
B1 evaluates 1-Earth-mass conservative reference, not actual planetary
habitability. At every supported main sequence sample, intersection is
max(inner) and min(outer). If any MS sample is unknown, the whole sampled
intersection is UNKNOWN. Empty intersection retains incompatible bounds.
Consecutive pairs with both endpoints inside reference yield sample-pair
duration; this is **not proof** of continuous membership between samples.
No extrapolation, no interpolation in this exact-sample experiment, no
claim of exact CHZ crossing times. It excludes PMS/post-MS and cannot establish
a true birth-to-present CHZ. Both data model and interpolation are uncertain.

Independent Python oracle uses direct powers of B1 coefficients (Kopparapu
et al. 2014 DOI 10.1088/2041-8205/787/2/L29), no Go/B2 code. Expected
synthetic tests: complete overlap, empty overlap, unknown gap, 10 malformed
track controls and duration calculations. The source experiment requires
checksum+headers and independent aggregate oracle. Do not equate oracle
agreement with physical validation.

Published scientific comparator is Tuchow & Wright (2024), *HZ_evolution*
(arXiv:2409.19073; https://github.com/nwtuchow/HZ_evolution). Matching stellar
version, orbit, phase range and CHZ interval definition needed before cross-
comparator admission. Neither its reference model nor benchmark execution is
claimed here. Full CHZ science remains HOLD pending matching published benchmark
and source license; no XUV, binary or life validation. CPE local reuse of
exact B2/B1 reference, explicit phase gating and independent aggregate oracle.
