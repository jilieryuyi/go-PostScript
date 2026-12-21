# Increment 1950 — dictionary operator consistency audit

## Scope
Reviewed object.Dictionary and the VM dictionary operator family: def, load, store, where, get, put, known, undef, begin/end, and dictionary copy.

## Findings
- Dictionary key validation and canonicalization are centralized in object.Dictionary and normalizeRuntimeDictionaryKey.
- Scalar key semantics cover integer/real exact equality without lossy int64-to-float conversion; signed zero; NaN rejection; infinity equality; booleans; string/name aliases; and encoded system names.
- Dictionary mutation paths validate access and capacity before mutation. Replacement does not consume capacity; delete clears the vacated backing slot; undef followed by put reuses capacity.
- VM operators preserve operands and dictionary entries on invalid keys, inaccessible dictionaries, capacity failures, malformed contexts, and stack-overflow paths.
- Nested dictionary lookup, shadowing, read-only inner-scope barriers, nearest-definition store, where/load consistency, and interpreter rollback have dedicated regression coverage.
- Dictionary copy covers self-copy, alias merges, exact-capacity boundaries, read-only source/destination restrictions, malformed entries, and reference identity for composite values.
- No concrete correctness gap was found in this audit. Existing tests already cover the identified boundary matrix, so no duplicate test cases or production changes were added.

## CI and validation
- Latest observed workflow for prior test commit: #5354 remains queued; its test job is queued with no logs available.
- No local Go test, gofmt, Race, Fuzz, or Vet execution is claimed.

## Status
Audit complete; no redundant tests added. Continue with cross-interpreter integration regressions in Increment 1951.