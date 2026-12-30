# Atlas of fictional civilizations

Run python3 -m unittest discover -s atlas then python3 atlas/build.py. Open evidence/Atlas.html offline. Reuse evidence/astrometry.csv for exact replay. The JSON file contains the ledger and author copies. The visitor display is a storytelling filter, not access control. HTML and JSON include all spoilers.

NASA PSCompPars supplies nominal positions, motions, luminosity, age and orbit. See stars.py for missing-data exclusions and reference assumptions. Nearest 32 eligible hosts within 40 pc, one representative planet per star. Over ±100 kyr the simulator approximates motion by constant velocity and uses an illustrative local stellar evolution slope of +8% luminosity per Gyr normalized to each present value. This is not a phase-calibrated track. A single flux proxy adjusts time to construct an enclosed habitat. No natural habitability or species origin inference.

Three prescribed waves use different speeds, maturation lags and preferred fluxes. The observer clock is years from now. Each settlement dispatches at most one expedition after maturation. A moving target must be intercepted and the outpost must mature before the scripted end. Each pair of contemporaneous settlements from different cultures can exchange one immediate round-trip signal. Last broadcast is a scenario cutoff, not proof of extinction.

Following the World Systems R31 distinction between ledger and observation, registration cites a founding event. The civic law, disputed testimony and oral tradition are separate fictional author claims. Local copies cite their parent edition. Discovery requires a later foundation at the site after the earlier wave ends and within 150 kyr of inscription. A partial gloss cites the original write event. Discovery triggers a local preservation amendment. No inference of legal compliance, true translation or actual historical contact. R31 conceptual alignment only, no native engine import.


## Four independent research layers

Check out SemperSupra/oxce-world-systems at fcf7a0cf6b7bc263fbee812d672b87e3fc5c244f under world/ or set R31_DIR to its rdte/world-systems/r31 directory. Run python3 -m unittest discover -s atlas, then python3 atlas/replay.py for the fixed 32-star offline edition (stellar-chronodynamics run 52687337706, STARS64, PSCompPars snapshot SHA256 58a880f9a97feccf15e194cacbf9332cc61edeb83aae1740f772a6486c89eb2e). python3 atlas/build.py instead fetches the expanded catalog if evidence/astrometry.csv is absent. Use a fresh directory for new schema. These are separate editions. Never impute absent measurements.

- Stellar reference: BHAC15 1 solar mass excerpt and interpolated points with a test orbit. Credit Soucasse and Nicholls (2025), https://doi.org/10.5281/zenodo.15729114 under https://creativecommons.org/licenses/by/4.0/ . See science.py for changes and live validation. No matched host histories. GJ 436 b mixed-source fallback from Table 1 at https://arxiv.org/abs/1907.05906 only when mass, eccentricity and period are all absent. The snapshot has no usable orbital supplement for other stars. Conditional Kepler samples are synthetic in phase.
- Alternative societies: resource accounting on isolated sites. This branch does not rewrite the authored expansion ledger or run R018 relief logistics.
- Native R31: use its immutable ledger, observation, assertion and archive APIs. Preserve signed years with positive storage ticks. Recoveries depend on original deposits.
- Law: one municipal charter per site founding. Discoveries trigger synthetic petition, judgment, amendment and sunset. Local rulings do not automatically bind other settlements. Replay law.as_of for surviving clauses. The separate law journal retains provenance but later decrees have not been transmitted as discoverable inscriptions.

Research desk follows year and site filters. It is an author tool even while viewing visitor excerpts.

## Convergence edition

Run the replay and tests above with pinned R31. Replay now reads expanded32.json from the STARS64 snapshot in public run 52810944466. near.csv comes unchanged from World Systems R34 at the same pin. The present-only census adds static systems, not trajectories. The solar control in population.py cannot stand in for individual host histories.

Five batches cover coupled expansion and finite cargo, petitions and emergency law, signal and tablet delivery, rival readings and population coverage. Research desk distinguishes authored, isolated and coupled scenarios. The aid comparison keeps expansion enabled in both arms. Distress travels at c and shipments at 0.02c. Centralized target occupancy, thousand-year accounting, reproducible routing and hypothetical resource units are simplifying assumptions. No reuse of R018 daily units. Political responses are synthetic templates. A delivered packet is not automatically adopted. Rival translations use only visible glosses. Neither is evidence of the missing words.

CPE disposition: local experiments only. Compare aid on/off with shipment conservation, observer time and missing text controls. No general causal welfare, population, or phase qualification claim.
