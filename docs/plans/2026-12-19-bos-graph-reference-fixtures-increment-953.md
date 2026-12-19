# BOS mixed-root and graph reference metadata fixture cleanup — Increment 953

## Evidence

CI #2509 (commit `df6fad2`) has cleared the BOS wrapper matrix and cycle EOF failures from the prior run. Remaining Parser failures include:
- `FuzzParserBinarySequenceMixedTopLevel`: its Type 9 array reference omits the matching record `Length`.
- `FuzzParserBinarySequenceMalformedGraph`: the default reference omits `Length: 1`, masking intended out-of-range/negative/unsupported-object error precedence.
- `FuzzParserBinarySequenceSharedAndCyclicReferences`: shared and cyclic Type 9 records omit `Length`; assertions expect flattened Program roots instead of one BOS wrapper.
- `FuzzParserBinarySequenceEnvelopeMetadata`: top-level array materialization assertion stops at the wrapper's root array rather than its scalar child.

## Scope

- Supply correct Type 9 Length metadata in valid and malformed-reference fixtures, preserving the deliberate mismatch case.
- Align shared-reference AST assertions with the BOS wrapper and cycle semantics.
- Correct envelope materialization assertion to inspect wrapper -> root array -> scalar.
- Edit only existing `parser/parser_test.go`; no production change.

## Checklist

- [x] Inspect CI #2509 diagnostics and identify missing reference metadata and wrapper traversal.
- [x] Archive plan before implementation.
- [x] Added Type 9 Length metadata to mixed-root, malformed-graph base, shared-reference, and cycle fixtures; retained the deliberate mismatch case.
- [x] Updated development plan/status/log; CI will run against the new graph fixture commit.

## Acceptance

Valid graph fixtures pass metadata preflight, malformed fixtures reach their intended validation branch, and AST assertions follow the BOS wrapper structure.
