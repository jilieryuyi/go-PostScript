# Increment 416 — Dictionary Copy normalizes destination snapshots

## Goal
Make Dictionary Copy robust when the destination contains legacy/internal snapshots with equivalent key aliases or malformed keys, matching the normalization already applied to source snapshots.

## Audit
- CopyFrom already normalizes source aliases: first occurrence controls key position/canonical representation and last occurrence supplies the value.
- Destination entries were copied verbatim into the candidate. A legacy destination containing String/Name or Integer/Real aliases could therefore retain duplicate logical keys after a successful Copy.
- A malformed destination key was not validated by CopyFrom and could survive a successful operation.
- Ordinary dictionaries created and mutated through the public API already maintain canonical keys; the new behavior is a defensive normalization/validation path for legacy or internally assembled states.

## Changes
- Extract shared normalizeDictionaryEntries helper in object/dictionary.go.
- Normalize and validate both destination and source snapshots before merging.
- Preserve first-occurrence ordering/canonical key and last-occurrence value for equivalent entries.
- Return a destination-specific validation error for malformed destination keys before mutating the dictionary.
- Extend object/object_test.go with duplicate destination alias merge and malformed destination atomicity cases.
- No new test files.

## Checklist
- [x] Audit source normalization and destination candidate construction.
- [x] Reuse one normalization helper for both snapshots.
- [x] Cover destination duplicate name aliases and source overwrite.
- [x] Cover malformed destination key rejection and exact state preservation.
- [x] Keep tests in object/object_test.go; no new test file.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [ ] Inspect push CI; CI failures do not block subsequent work.

## Validation targets
- Successful Copy collapses duplicate logical keys in a legacy destination before source merge.
- Existing destination key order remains first-occurrence order; last duplicate value wins unless overwritten by source.
- Malformed destination keys reject CopyFrom without changing source or destination.
