# Increment 792 — Mixed ASCII/BOS composite depth accounting

- [x] Inspect existing ASCII depth, nested BOS depth, and binary-array depth fuzz targets.
- [x] Identify uncovered combination: BOS array-reference chains embedded inside nested ASCII composites.
- [ ] Add bounded fuzz coverage to existing `parser/parser_test.go`; no new test file.
- [ ] Generate mixed array/procedure/dictionary nesting around a BOS root array and nested binary array references.
- [ ] Exercise exact max-depth success and one-level-over failure for mixed nesting.
- [ ] Assert AST nesting/order and complete cursor/depth restoration on success/failure.
- [ ] Assert failure publishes no partial Program and points to the BOS source position.
- [ ] Assert repeated Parse returns the cached error after overflow.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [ ] Record CI result; CI failures do not block development.
- [ ] Mark implementation and validation separately in the plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` beside the existing composite-depth and binary-sequence fuzz targets. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.