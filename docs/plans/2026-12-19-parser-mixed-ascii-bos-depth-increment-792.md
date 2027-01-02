# Increment 792 — Mixed ASCII/BOS composite depth accounting

- [x] Inspect existing ASCII depth, nested BOS depth, and binary-array depth fuzz targets.
- [x] Identify uncovered combination: BOS array-reference chains embedded inside nested ASCII composites.
- [x] Add bounded fuzz coverage to existing `parser/parser_test.go`; no new test file.
- [x] Generate mixed array/procedure/dictionary nesting around a BOS root array and nested binary array references.
- [x] Exercise exact max-depth success and one-level-over failure for mixed nesting.
- [x] Assert AST nesting/order and complete cursor/depth restoration on success/failure.
- [x] Assert failure publishes no partial Program and points to the BOS source position.
- [x] Assert repeated Parse returns the cached error after overflow.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [x] Record CI result; CI failures do not block development.
- [x] Mark implementation complete and validation pending separately in the plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` beside the existing composite-depth and binary-sequence fuzz targets. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.
## Implementation outcome
- Added `FuzzParserMixedASCIIBOSDepthAccounting` to existing `parser/parser_test.go`; no new test file.
- Generates nested ASCII arrays/procedures/dictionaries containing a BOS root array and a nested binary-array-reference chain.
- Exercises the exact computed maximum depth (success) and one level below it (expected binary-object depth error).
- Verifies AST nesting and terminal integer value, complete parser cursor/depth on success, no partial Program on failure, BOS error position, rollback, and cached repeated error.
- No production code changes.
- Runtime validation (gofmt, fuzz execution, parser/full tests, race, vet) remains pending; no pass claimed.
- CI: no push workflow runs were returned for implementation commit `e4233658cd047296b286ecae39911b9d18229704`; CI outcome unavailable and does not block development.
