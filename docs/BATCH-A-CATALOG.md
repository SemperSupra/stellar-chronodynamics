# Batch A — NASA archive census ingress (2026-12-28)

Entry point: go run ./cmd/catalog -live -out .local/catalog

A fixed, versioned NASA TAP ADQL query requests an intentionally narrow cohort: TRAPPIST-1, LHS 1140 and GJ 1002. This tests live catalog ingestion without attempting a full-galaxy census. Source: https://exoplanetarchive.ipac.caltech.edu/docs/TAP/usingTAP.html ; columns: https://exoplanetarchive.ipac.caltech.edu/docs/API_TD_columns.html

The snapshot preserves NASA catalog-composite fields, units, nulls and asymmetric +/- uncertainty values. It includes canonical query/URL, retrieved UTC time and original raw CSV SHA-256. Composite measurements may come from different publications. The output is **not** a published reference validation, does not certify planetary habitability, and cannot yield chronological habitable-zone windows without stellar evolution tracks.

CI runs two independent jobs in the same bounded public workflow: original synthetic temporal engine and network-based NASA census. Network or archive errors fail the catalog job rather than masquerading as science. Run URL, log and artifact hash must be recorded in public DLE. No private sources or secrets. Persist selected/approved catalog snapshots later only after audit of source licenses and dataset citation.

The offline parser uses synthetic fixtures for negative/positive tests, and labels offline input unverified. Only the live NASA archive fetch may receive the NASA_ARCHIVE_COMPOSITE_PARAMETERS grade.
