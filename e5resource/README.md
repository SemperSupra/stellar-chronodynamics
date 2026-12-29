# E5A/B synthetic custody bridge and day-step

`Handoff(integrated.Scenario, oxygen)` executes (rather than trusts)
the E3 founding witness. It refuses waiting/transit/outpost or residual
cargo. The opening time is E3's exclusive horizon, in absolute
zero-based days. Four resource dimensions map by name; the caller
supplies explicitly external fictional oxygen. The complete E3 result
is retained, including labor-hours, source stock, source residents,
consumed/produced quantities and event chronology. No conversion of
labor-hours to persons or commodification of workers occurs here.
Prior pressure/decline is retained in the witness but is not mapped to
some numerical environmental score without a separate assumption.

`Step` receives opening residents, per-person demand, available workers
(up to opening residents), delivery, optional prerequisite-free recipe
and proposed action costs. It uses the frozen E4 one-day ledger for
delivery, production, then consumption. One fictional run per worker
per day caps recipe throughput. No technology status is invented;
recipes with dependencies are refused pending a gate-aware adapter.
Repair then travel each require the complete nonzero cost and consume
it atomically after ordinary demand. Repair/travel payments here are
resource accounting facts, not permission to travel or proof of a
completed repair; the caller must apply admitted actions and should
not supply a cost for a structurally refused action. The day ledger's
Stock is prior to intervention; Closing and the two Spent vectors
constitute the additional reconciliation. All future opening stocks
remain within E4 bounds; oversized state is refused, never clipped.

Population change, transit duration, births/deaths, habitat damage,
risk, resource sufficiency in refuge and technological progression
are not enacted here. Populations and units are fictional controls.
Demand uses opening population; if a demographic event occurs within
the day, the next day reflects it. Explicitly bounded no overflow,
determinism, input refusal and per-resource reconciliation witnesses
are provided in the tests. Hosted Go execution is the qualifying
runtime; local Go unavailable.

CPE: local pure composition of immutable E3/E4 sources, handoff
conservation, external-declaration provenance, typed opening state
and all-or-none intervention debits. No shared extraction.
