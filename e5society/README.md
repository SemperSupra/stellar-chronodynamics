# E5C/D bounded fictional society and logistics

The package takes a previous state and explicit next-day scenario action. It
keeps disjoint colony, transit, refuge and fragment custody and worker/dependent
cohorts; scheduled births/deaths adjust total population; maturity adjusts only
the worker subset. Fragmentation creates a separate faction's person custody,
not a new physical location, polity simulation or separate economic engine.

Order: due arrival, shock/maintenance decay, paid repair, generation boundary,
births/deaths/maturation, fragmentation, paid departure. Departure on day d
with positive duration n arrives at start of day d+n; one voyage at a time.
Inbound refuge seats are reserved before departure. Costs must be authorized
and debited in the caller's resource ledger (boolean receipt per request only);
Step does not charge commodities or independently authenticate the receipt.
No dependent cohort can be counted as worker. All custody and worker balances
are checked per step. Paid but infeasible departure rejects the entire step;
an unpaid request is recorded as blocked without transfer or restoration.

When coupling resource demand, use residents and worker capacity at the start
of the resource day, including already-due colony arrivals; day-end changes
take effect in the next day's resource demand. No consumption in refuge,
transit or fragment custody is implemented here. Distinct resource ledgers
and receipts are needed before asserting global welfare/resource sufficiency.

All data are **SYNTHETIC**: thresholds (damage 20/50), maintenance scores,
generation timing, births, deaths, maturity and fragmentation are explicit
scenario choices. No demographic, physical, habitat viability, or scientific
causation prediction. No interstellar trajectory or actual generational time
scale is inferred; no policy social organization beyond faction custody.

Independent test controls: four-day demographic/repair/departure/arrival/
fragment journey, all-person/worker balance, replay and event chronology;
unpaid vs paid restoration/travel and pre-arrival custody; 27 atomic invalid
cases and seven damage-boundary cases. Local Go not assumed available;
hosted exact-head qualification required.
