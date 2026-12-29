# Settlement slice E2 — synthetic founding and capacity gate

Independent, public-safe experiment within Stellar Chronodynamics. No private canon,
game engine, external services, dependencies or calibrated scientific inputs.
Evidence class is SYNTHETIC, including every resource and recipe in the examples.

## Run

With Go 1.22 or later:

```sh
go test ./...
go test -race ./...
go vet ./...
go run ./cmd/settlement -input fixtures/settlement-limited.json
go run ./cmd/settlement -input fixtures/settlement-missing-input.json
go run ./cmd/settlement -input fixtures/settlement-abundant.json
```

The supported CLI writes one JSON object with `schema`,
`evidence_class`, and `result`, using schema
`stellar-chronodynamics.settlement.v0`. It accepts a single non-null JSON object
of at most 65,536 bytes; unknown fields, trailing objects, invalid inputs and
simulation errors are rejected (nonzero exit, explanation on stderr). An ordinary
resource limitation is a modeled outcome, not a process error. For humans, the
result shows stage, people, resource balances, work completed, and events; for
automation and agents, use these same structured fields instead of scraping
prose. Current identifiers and messages are in English; DE/TH narrative
localization is not implemented.

## Input and meanings

All fields in the fixture are whole nonnegative integers. Quantities are
illustrative: Food, Water and Material are integer kilograms of usable stock,
Energy is an integer kWh budget, Labor is integer worker-hours. These units
are useful bookkeeping labels, not values calibrated to a real colony.
Labor and energy are budgets, not matter. All five dimensions remain separate.
The recipe's output is an explicit scenario assumption; the model does not
assert physical mass/energy conversion efficiency.

- `source`: usable resources held before dispatch; `source_people`: source
  population.
- `manifest`: founding allocation transferred once from source to the new
  colony. `settlers`: inhabitants transferred with it.
- `commission`: one indivisible input/output recipe. Missing any input leaves
  the outpost uncommissioned and does not partially debit commissioning inputs.
- `production`: input/output per job. Once commissioned, production is capped
  by requested jobs and available quantities across **all** input dimensions;
  outputs from the batch cannot fund that same batch.
- `requested`: desired production job count. This is one batch, not a
  population trajectory or an independent time series.

Events include FOUND, COMMISSIONED, PRODUCE and BLOCKED. The output stages
OUTPOST and COMMISSIONED distinguish arrival from functioning plant.
Conservation is per bookkeeping dimension, not a physical mass-balance claim
across unlike quantities: initial source + recipe-produced quantities equals
final source + colony + recipe-consumed quantities; founding transfers are
internal. People are conserved across founding.

## Predicted fixture receipts (to compare against actual CI output)

Numbers below are independent arithmetic expectations, not claims that this
implementation has executed.

| Fictional case | Stage | Completed jobs (requested 4) | Final colony food/water/material/energy/labor |
|---|---|---:|---|
| Limited | COMMISSIONED | 2 | 15 / 2 / 0 / 5 / 2 |
| Missing input | OUTPOST | 0 | 5 / 4 / 3 / 12 / 6 |
| Abundant | COMMISSIONED | 4 | 25 / 4 / 3 / 9 / 4 |

For the limited case, commission debits four material, three energy, two labor;
two production jobs debit two water, four material, four energy and two labor,
producing ten food. Final source: 25 / 36 / 32 / 28 / 14. Total consumed:
0 / 2 / 8 / 7 / 4. Total produced: 10 / 0 / 0 / 0 / 0.
Material stock is the bottleneck, not productive output per inhabitant.

For the missing-input case, founding is affordable, but three units of
manifest material cannot satisfy four required for commissioning. Final
source: 25 / 36 / 37 / 28 / 14; founding transfer only, no recipe consumption
or production. The negative control checks that an arrived outpost is not
silently treated as commissioned. The abundant case provides a larger
manifest with identical recipes, allowing all four jobs. Its final source:
25 / 32 / 25 / 20 / 10. Consumed: 0 / 4 / 12 / 11 / 6; produced:
20 / 0 / 0 / 0 / 0.

Each case transfers four settlers from a source of 12, yielding source people
8 and colony people 4. No births, deaths or migrations beyond that manifest.

## Limits and next step

No departure/arrival delay, replenishment, real power/habitat design, food
consumption, exposure, ecological compatibility, maintenance cycle,
technology regression, ancestry or validated survival probability is modeled
here. This is a gate and accounting experiment, independent of E1's food-only
time trajectory. Do not equate COMMISSIONED with long-term viability.
For a future integrated model, use versioned resource accounting and
location-specific recipes, verify temporal logistics and source/destination
custody, then bind scientifically qualified site inputs. Do not infer the
resources or inhabitants of real planets from fictional fixture inputs.
