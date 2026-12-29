# E3 — Integrated synthetic transport, settlement and food-resilience experiment

**Evidence class: SYNTHETIC.** This public-safe, bounded engineering slice
composes two existing qualified source snapshots without modifying their
original branches or promoting either from engineering to scientific
qualification. The compilation and actual execution results belong to the
separate E3 exact-head qualification receipt.

## Source and interfaces

- E1 (logistics, food custody, chronology, and evidence-indexed narrative):
  public draft #4, head `5b420aad983bb95caa65780459417989705fad51`.
- E2 (founding manifest and population transfer, atomic commissioning,
  five-input production): public draft #5, head
  `b776192d5cbc1fdfc4d0371b56c5517f52e76d92`.
- E3 is a new bounded adapter with no new service dependency. It invokes
  the two models under an explicit absolute calendar and reprojects stock,
  population, event chronology, and narrative references.
- Independent expected results below were calculated from the declared
  fixtures. They are **not a claim that the Go CLI has already run**.

Run from repository root with the Go toolchain:

```sh
go run ./cmd/integrated -input fixtures/integrated-transit.json
go run ./cmd/integrated -input fixtures/integrated-timely.json
go run ./cmd/integrated -input fixtures/integrated-delayed.json
go run ./cmd/integrated -input fixtures/integrated-blocked.json
```

The input is one JSON object no larger than 65,536 bytes. Unknown fields,
trailing values, null, oversized files, malformed JSON and semantic errors
return nonzero status with diagnostics on stderr. On success stdout is a
JSON object with schema `stellar-chronodynamics.integrated.v0`,
`evidence_class: "SYNTHETIC"`, and a `result` representing the bounded
experiment. No network services, shell invocation or secrets are needed.

## Semantics

`days` is the exclusive horizon: day zero is the first simulated day and
the last simulated day is `days - 1`. Founding departure and arrival are
absolute `depart_day` and `arrival_day`; the arrival must follow departure.
Before departure the manifest is held at the source. When departed, it is
held in transit until arrival. Founder count moves once, from source to
transit to colony.

At founding arrival, the requested construction and production budgets are
applied using the E2 calculation. No partial commissioning debit is made
if inputs are inadequate. A completed founding with blocked commissioning
is an OUTPOST, not a simulator error, and has no production effect.
Production is a single batch, not a self-replenishing sequence.

`resupply_depart` and `resupply_arrival` are days relative to the
founding arrival, not calendar days. Positive resupply is a single food
shipment from remaining source stock. Demand begins on the founding arrival
day. A shipment arriving at the start of a day can satisfy that day's
demand. A decline flag indicates current unmet simulated food demand;
recovery means the subsequent day's demand is fully met, **not** a
medical or demographic assessment.

Each stock dimension is separately reconciled over source, colony,
in-transit, consumed inputs and modeled outputs:

`source + colony + transit + consumed = initial source + produced`

Food, water and materials are integers in kg; energy is usable kWh,
labor is available work-hours. Energy and labor are separate budgets,
not components of a mass balance. The population count is also reconciled
over source, colony and in-transit. Narrative references are zero-based
event indexes in the integrated ledger, not proof of causal attribution.

## Expected fixture witnesses

All examples begin with 12 people at the source and four prospective
settlers. Baseline manifest includes 10 kg food, 8 kg water, 15 kg
material, 20 kWh energy and 10 labor-hours. Commissioning consumes
4 kg material, 3 kWh and 2 labor-hours; two fictional production jobs consume
2 kg water, 4 kg material, 4 kWh and 2 labor-hours and produce 10 kg food.
Thus immediately after successful commissioning and production, the colony
has 20 kg food, 6 kg water, 7 kg material, 13 kWh and 6 labor-hours.

| Fixture | Stage | Source / transit / colony people | Food at source / transit / colony (kg) | Consumed / unmet food (kg) |
| --- | --- | --- | --- | --- |
| integrated-transit | IN_TRANSIT | 8 / 4 / 0 | 90 / 10 / 0 | 0 / 0 |
| integrated-timely | COMMISSIONED | 8 / 0 / 4 | 70 / 0 / 5 | 35 / 0 |
| integrated-delayed | COMMISSIONED | 8 / 0 / 4 | 65 / 0 / 10 | 35 / 10 |
| integrated-blocked | OUTPOST | 8 / 0 / 4 | 90 / 0 / 0 | 10 / 15 |

The delayed case consumes existing 20 kg food on absolute days 3–6;
has unmet demand on days 7–8; receives 25 kg on day 9 and resumes full
demand on days 9–11. The timely case receives 20 kg on day 6, meeting
demand throughout days 3–9. The blocked case has only 3 kg commissioning
material and therefore no commissioning debit or production, exhausts
10 kg food over days 3–4, then records unmet demand for days 5–7.
The in-transit case departs on day 1 and has no founding arrival before
the horizon ends on day 3.

## Boundaries

All numbers are explicit fictional fixtures. There is no physical
propulsion, route geometry, distance, fuel, transport loss, crew demand
in flight, atmosphere, irradiation, real stellar/planetary inputs,
population growth/death, settlement viability model, biology,
self-sufficiency claim, or calibrated chemistry. Conservation is
bookkeeping within the declared hypothetical recipes; it does not prove
physical conservation of material or energy. Food demand is modeled after
arrival only; water, energy, material and labor are finite initial
construction/production budgets, not continuing physiological demand.
Facility prerequisites, maintenance, environmental adaptation,
multiple-source logistics and multi-generational development remain
future work. No extrapolation from these witnesses to scientific reality
or release acceptance is warranted.
