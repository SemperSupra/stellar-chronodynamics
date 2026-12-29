# Synthetic history inspection v1

Use workbench.Inspect(raw, id) for discovery or InspectPinned(raw, expectedSHA, id)
to require a trusted lowercase SHA-256 digest of all original bytes including whitespace.
The caller supplies bytes. Inspection performs no I/O and records no approvals.
The digest binds bytes and cannot identify the author.

Supply UTF-8 dossier-history JSON of at most 4 MiB containing exactly one steady
and one disrupted SYNTHETIC history. Days increase strictly. Each day supplies
society.events (array or null). Events contain day, kind and signed integer before
and after values. The combined maximum is 1000 events. The disrupted record must
support a complete neutral F4 review. Other model fields remain unvalidated.
Only use producer JSON with unique keys. Go JSON decoding accepts duplicate keys.

An empty id lists summaries. A history name selects a summary. Append a colon
and decimal day to select the original day. Each evidence ID selects an event
and has the form histories.json:sha256:HEX:HISTORY:DAY:INDEX with a zero-based
index within the day. Order follows the input. Preserve limitations on display.
These records support literal inspection only. They do not establish causal
effects, observations, author identity or accepted story content.

The envelope contains schema_version v1, operation inspect, status OK or ERROR,
source_sha256 (empty for oversized input), evidence_ids, result, limitations
and optional error.code. Errors have null result and empty evidence_ids.
INVALID_INPUT denotes bad JSON, shape or missing/malformed pin. STALE_REVISION
denotes a different digest. VALIDATION_FAILED denotes semantic rejection.
LIMIT_EXCEEDED covers input or event bounds. NOT_FOUND indicates no such record.
Tests require the Go toolchain and Python 3 for independent enumeration.
