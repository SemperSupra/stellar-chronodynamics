# E4A/B — stock accounting and scripted technology gates

Public synthetic engineering contract, not chemistry or scientific forecasts.
Five independent integer resource dimensions: food (fictional kg), water
(fictional L), energy (fictional kWh), oxygen (fictional kg) and material
(fictional kg). These are declared scenario units rather than measured rates.

Go API: `Run(Input) (Result,error)`, no external dependencies, files, network or
side effects. Inputs carry 1–365 days, initial stock, constant daily demanded
stock, scheduled arrivals, scripted technology unlock dates/dependencies and
ordered production recipes. Every quantity is 0–10^9, recipe capacity 1–1000
runs/day. Schedule limits: 4096 deliveries, 64 technologies and 64 recipes.
Integer arithmetic remains within signed 64-bit bounds.

Every day executes arrivals, availability of declared technology, then recipes
in supplied priority order, then consumption. Prerequisites must have strictly
earlier unlock dates; dates are scenario assumptions, not an endogenous research
simulation. Multiple arrivals on one day aggregate. Each recipe debits every
input and credits outputs for feasible whole runs, constrained by capacity and
the most limiting input. Output may feed later recipes that day; it does not
recursively increase the same recipe's capacity. Daily unmet demand cannot be
silently made negative or deferred. A recipe's status is TECH_LOCKED,
RESOURCE_STARVED, PARTIAL or FULL. Invalid inputs return an error with no result.

Per dimension and day:

  opening + delivered + produced = closing + recipe inputs + consumed
  demand = consumed + unmet

The ledger and production statuses expose a deterministic basis for narrative
events: resource shortfall, technology becoming available, a production
bottleneck and supply recovery. The ledger does not prove physical resource
conversion or causation, and does not model transit losses, variable or adaptive
demand, starvation survival, technology discovery, individual demographics,
energy efficiency, recycling, waste, infrastructure damage or climate. Do not
claim closed-system mass/energy conservation because fictional recipes transform
between dimensions without chemical accounting. Later integration should
consume the explicit day-indexed ledger, not invent missing observations.

Test: from repository root, `go test ./e4stock`. Tests exercise five independent
bottlenecks, strict temporal technology gates, same-day delivery aggregation,
ordered production, no recursive self-fueling in a single recipe invocation,
shortfalls, deterministic replay, full schedule bounds and atomic rejections.
