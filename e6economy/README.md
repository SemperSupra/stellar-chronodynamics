# E6 bounded multi-location economy
`Run(Input)(Result,error)` composes E5Resource.Step / E4 stock witnesses. Exactly
four locations (colony, refuge, resident transit, fragment), canonical output
order, one-based days 1–365. Population and labor schedules supplied explicitly
per day (not automatic migration). A technology's own prerequisites must have
strictly earlier unlock dates; recipe prerequisites must all unlock strictly
before the production day. The gate passes a copied prerequisite-free recipe
to the existing E5 worker-cap adapter, not an unchecked CLI assertion.
Each location draws per-person demand, consumes local stock, and pays an
all-or-none daily maintenance bill (E5 repair receipt). Shipments arrive at
start of designated day. After local use/maintenance, dispatch attempts in
explicit input order debit exactly the full cargo or none. Cargo remains in
a separate in-flight escrow ledger until arrival; it is not the resident
transit food store. Pending end-of-horizon cargo remains in combined custody.
Global identity each day, independently per five resource dimensions:
opening resident stores + cargo + produced = closing stores + cargo + recipe
inputs + consumed + maintenance. No external supply beyond initial resources.
Local E5 bounds hold; cumulative checked arithmetic is bounded by four stores
and at most 128 shipments each <= 1e9 per dimension.
`go test ./e6economy` exercises delayed and blocked fixture contrasts, repeat
determinism, local unmet demand, locked/unlocked production, no partial costs,
shipment priority, in-flight end custody and sixteen negative controls. 
Fictional quantities, no transportation physics, real demographic or
ecological predictions, no science admission. E6 CPE candidate is the
composition pattern (delayed escrow + local pure step + global invariant);
no cross-project extraction or generalization.
