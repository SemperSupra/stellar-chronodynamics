# Colonization slice E1 — bounded synthetic demonstration

This independent slice of Stellar Chronodynamics DLE #1 tests a finite food-stock / shipment / shortage / recovery mechanism and narrative projection. It uses no existing game engine, protected data or unpublished story. It does NOT validate real human survival, population evolution, ecological feasibility, transport engineering, or the long-term civilization model.

## Run (Go 1.22+, standard library)

```sh
go test ./...
go test -race ./...
go vet ./...
go run ./cmd/colonization -input fixtures/colony-rescue.json
go run ./cmd/colonization -input fixtures/colony-late-rescue.json
go run ./cmd/colonization -input fixtures/colony-isolated.json
```

CLI emits one JSON object (schema, evidence_class, result, stories), and errors to stderr with nonzero exit. The input is an explicitly fictional single supplier/single resource model. Day is an integer tick; quantities are whole kg food, demand and production kg/day; no astrophysical or nutritional calibration. Shipment is removed from supplier and credited only on arrival; the greenhouse output is a specified external production inflow (its inputs are NOT modeled in this slice), not a scientifically validated recipe. Source, destination, in-transit and consumption are reconciled; unmet demand is separate. Day order: arrival, production, dispatch, demand, decline/recovery state. No death rate, native ecosystem, automatic colonization or real site facts inferred. Story snippets are ordered patterns over events, not invented causal proof. Input IDs must be fictional and non-sensitive. Unknown fields refused; local scenarios only. No external service, install, credentials, data transfer or paid resources.

## Roadmap within existing E and F

- E1 bounded finite stocks and narrative projection: verify three fixtures, independent tests, conservation and transit/shortage timing. No operational promotion on source alone.
- E2 lifecycle, explicit founding manifest, multiple stocks and material/energy/time accounting; resource production requires equipment, labor, energy and material inputs; test conservation with negative controls.
- E3 transport graph, delayed shipments, dependency failure, alternatives and physically constrained routes; integrate catalog/habitat through explicitly versioned interfaces only after their own gates pass.
- E4 local environmental stress/mitigation, capability DAG (discovery/knowledge/research/commissioning/upkeep), population accounting and reversible decline; no free production.
- E5 multiple polities, regression and knowledge/archival perspective; inverse scenario search with explicit assumptions and counterfactual causal evidence.
- F: independent scientific and story-utility assessment, accessible human/automation/agent projections (EN/DE/TH target); effective-context holdout, step-size sensitivity, source and uncertainty provenance. Story plausibility is not probability calibration.

No merge or release follows from an experiment PASS. Maintain existing private canon boundary and independent scientific A–D workstreams.
