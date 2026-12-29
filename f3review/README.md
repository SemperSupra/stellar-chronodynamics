# F3 bounded narrative review ledger

The package is a first operator-directed narrative review candidate. Call
`f3review.Run(input)` with explicitly synthetic candidate events, stable IDs,
source/day/zero-based event references, explicitly supplied preference kinds
and ordered operator decisions (the fixture demonstrates JSON shapes).
The caller must validate source identity and witness content against their
source ledger before invoking this package. This package never authenticates
references or persons and does not guarantee edited wording is entailed by
the evidence.

Two modes distinguish scripted fixture decisions from caller-supplied,
unverified operator review. Preference scoring is transparent: +2 for favored
kinds, -2 for avoided kinds, otherwise zero; sort by descending score, then
day and ID. Preferences never automatically accept or reject. Every candidate
starts pending. EDIT is an explicit wording revision, keeps original text and
witnesses and leaves the candidate pending. ACCEPT or REJECT is terminal for
this review instance; a new review instance is needed to reconsider. Each
decision must include consecutive sequence, exact current revision and text,
actor label and reason. Contradictions or stale decisions fail the complete
pure run. No partial output, external mutation, automatic preference
learning or factual claims. Accepted/rejected/pending are separate lists;
revision audit retains original witness locators and exact before/after
wording. Source locators are caller supplied, not authenticated.

`fixtures/operator-synthetic.json` is a scripted, fictional operator trace,
not Mark's preferences or review. Test: `go test ./f3review`.
No CLI or UI yet; a caller can decode JSON and invoke Run, then encode the
result. An actual human-in-loop demonstration and preference update,
evidence-resolution adapter, and UX qualification remain separate gates.

CPE: local explicit preference/rank separation, immutable evidence witness
references and compare-and-revise state transitions; no new shared package
extraction.
