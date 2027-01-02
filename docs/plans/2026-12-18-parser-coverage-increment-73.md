# Runtime dictionary increment 73 — ordered dictionary container

Date: 2026-12-18

## Goal

Add a reusable runtime dictionary data structure to the object package without conflating it with PostScript operator execution or inventing reference-identity semantics for composite keys.

## Implementation

- Added `object.Dictionary` and `object.Entry` in `object/dictionary.go`.
- Added fixed-capacity construction, insertion-order preservation, lookup, insertion, replacement, deletion, length/capacity accessors, and detached entry snapshots.
- Added scalar-key payload validation. Composite keys are rejected explicitly until reference-identity semantics are modeled.
- Added concentrated tests to the existing `object/object_test.go`; no extra test file.
- Updated README in English and Chinese.

## Increment tasks

- [x] P73-01: Define ordered dictionary and entry representation.
- [x] P73-02: Implement capacity, Get, Put, Delete, Len, Capacity, and Entries.
- [x] P73-03: Validate supported scalar key kinds and payload types.
- [x] P73-04: Test replacement, order, snapshot isolation, capacity, deletion, nil receiver, invalid keys, and key-kind distinction.
- [x] P73-05: Document current semantics and explicit composite-key limitation.
- [x] P73-06: Trigger Go CI and Runner Diagnostic; inspect job steps.
- [ ] P73-07: Run gofmt, go test ./..., race, vet, fuzz, and package coverage when a runner executes steps.
- [ ] P73-08: Collect real Lexer / Parser coverprofiles and verify 100.0% statement coverage.

## Validation and limitations

- Source, tests, README, and this plan are committed on `main`.
- Go CI run `50267673292` and Runner Diagnostic run `50267673343` failed with job summaries containing `steps: null`. No validation command ran.
- No local Go test or coverage run is available. No passing test result or coverage percentage is claimed.
- The dictionary currently supports scalar keys with type-specific equality. Composite keys are intentionally rejected because reference identity is not yet represented. Name and literal-name kinds remain distinct in this model; full PLRM equality and access semantics remain future work.

## Completion

The ordered dictionary data structure and module-local tests are committed. Execution-based validation and 100% Lexer / Parser coverage acceptance remain pending.
