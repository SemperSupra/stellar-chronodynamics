# E4C/E4D — fictional ecology and resilience kernel

This additive, deterministic, standard-library Go package models a caller-authored
story policy. It does not import the stock/technology kernel and can be verified
against independent shortfall observations. In integrated use the caller must
derive the five observations from the stock ledger, not fabricate them.

## Contract

- Call `Run(Input) (Result, error)`. Input requires 1–3,650 consecutive
  one-based daily observations, initial population 1–1,000,000,000, bounded
  refuge capacity, scores 0–100, and `0 < stress_threshold < crisis_threshold <= 100`.
- `Observation.Shortfall` is exactly five ordered integral values: food,
  water, energy, oxygen, material. Each is nonnegative. Only whether a value
  is positive is consumed by this kernel; its unit and amount remain evidence
  in the originating resource ledger. JSON callers must validate exact array
  cardinality at ingestion; Go arrays are fixed-length typed input.
- Every observation is validated before processing; invalid input returns an
  error and a zero result. No partial history is returned.
- Daily order is explicit: record number of resource types with shortfall;
  apply damage shock; repair damage unless energy or material shortfall;
  apply pressure shock, one caller-defined shortfall increment (if any), one
  damage increment (if damage remains), and requested pressure relief; process
  requested evacuation or return; classify state. Scores saturate at 0 and
  100 after each operation. Repairs and relief are caller-authorized fictional
  score adjustments, not resource debits or physical quantities.
- Evacuation is bounded by population and available refuge capacity. Return is
  bounded by refuge population and permitted only if pressure/damage are below
  the stress threshold and no resource shortfall is observed. Simultaneous
  opposing transfers are invalid. There are no births, deaths, external
  arrivals, travel delays or in-transit losses. The sum of colony and refuge
  people equals the initial population on every day.
- Classification: `ABANDONED` means zero remaining colonists; `CRISIS`
  means at least one score reaches the crisis threshold; `STRAINED` means
  at least one score reaches the stress threshold or any resource type has a
  shortfall; otherwise `STABLE`. These are policy labels, not survival
  probability, ecological equilibrium or a real-world evacuation decision.
- Output always carries `SYNTHETIC`. Rows reference zero-based event indices in
  chronological evaluation order. Events describe observed model state changes
  and limited/blocked requests. Each day may have no events. Stage transitions
  use explicit old/new named states; transfer events record colony before/after
  (the refuge balance is complementary); numeric pressure/damage events
  record affected scores, and limited request events record requested/actual.
  `SHORTFALL_OBSERVED` records the number of shortfall resource types rather
  than summing unlike units. No causal inference outside the model is warranted.

## Qualification

`go test ./e4eco` — independent expected five-day crisis/restoration/abandonment/
return journey, event-index and chronological checks, deterministic bytes,
five resource-specific repair/return gates (including MaxInt64 presence),
nine explicit threshold boundaries, three saturation days, five refuge
capacities, and 24 invalid-input atomic refusals. Local Go compiler not
available on authoring host; run native Go/race/vet in the owning public
free-tier workflow and retain exact-head evidence before admission.

## Scope limits and CPE

No ecology, physiology, actual atmospheric pressure, causally estimated
infrastructure failure, lifespan, demographic growth, transit, or scientifically
calibrated resilience. No repair/relief resource consumption; an integration
must either explicitly allocate these from the stock/technology ledger or
retain them as exogenous fictional requests. Population transfer is a custody
account, not a logistics route; stock demand in another kernel is not
automatically recalculated from this history. A continuous interdependent model
requires a later coupled time-step and qualified feedback contract.

CPE disposition: reusable local pure transition kernel, per-day bounded custody,
typed resource-presence guards, explicit exogenous intervention vs observed
state, zero-based provenance pointers, and independent counterexamples. Do not
extract a shared package or alter donor repositories until another qualified
consumer establishes the need.
