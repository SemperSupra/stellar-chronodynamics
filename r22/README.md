# R22 temporal sensitivity

Run the public paired workflow on the experiment branch. Pin World Systems to the revision in the workflow. Use a single live catalog acquisition for all arms. Archive the raw inputs and reports. The first run uses unmodified R22. Apply windows.patch only to the disposable checkout. A second run with all windows open must exactly match the first. Then apply the Stellar M0 windows to all four policies, including the geography-only reference. The latter is geography plus the temporal constraint in the trial.

The 2460 epoch maps to zero elapsed Gyr. M0 endpoints need sub-year precision. Use annual midpoint sampling and synthetic monotone flux ramps that close in alphabetical host order every 15 years from 2490 through 2595. These deliberately extreme stress inputs have no astrophysical interpretation. The analytical crossing times must match the M0 output exactly.

Only continuous intervals starting at 2460 are supported. Require the source to remain open at departure and destination through maturation (exclusive upper bound, including maturation beyond the 2580 census). Reject infeasible routes before scheduling and allow alternatives. Counts are cumulative arrivals and maturities, not surviving populations. No migration or mortality model. R22 environmental eligibility, global maturation lag and fictional FTL are unchanged. Compare event hashes per matched cell, never treat cells as independent observations or life probabilities.

## Counterbalanced follow-up

Rotate the eight Stellar output windows cyclically through all hosts. Shift zero is the original trial. Each host gets every closing date once. Compare 8 × 1,584 rows against the same unchanged baseline. The histogram counts cells with changed event hashes in exactly 0 through 8 rotations. Rotations share inputs and are not independent samples or an exhaustive permutation study.

The per-row event lists follow receipt row order. closed_by_census counts arrivals whose destination window closes by 2580 after successful maturation. These are exposures to a modeled threshold crossing. No death, evacuation, adaptation or abandonment is inferred.
