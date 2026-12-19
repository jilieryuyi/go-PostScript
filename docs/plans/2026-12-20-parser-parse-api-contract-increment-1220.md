# Increment 1220 — Parser Parse API contract and memoization semantics

Date: 2026-12-20
Branch: main
Base HEAD: fb4268dea2bc3eb1f6e1c84d285517db675a05d5

## Goal
Complete the planned Parser public-API review by making the already-tested single-flight and cached-result behavior explicit in the exported Parse documentation.

## Review
- Inspected the public Parser constructors, Parse/ParseSource entry points, source-order preflight, resolver execution, composite parsing rollback, and BOS materialization boundary.
- Existing Parser tests already cover sequential and concurrent cached success/failure, resolver single-flight, resolver panic conversion/caching, and independent-parser reentrancy.
- The exported Parse comment previously described grammar behavior but omitted the important ownership contract: all calls return the same cached Program pointer. Callers sharing a Parser therefore must not mutate that result.
- Documented the single-flight/cached outcome contract, read-only caller expectation, and resolver callback/panic behavior. No parser algorithm change was justified by this static review.
- CI #3324 remains queued without executed steps; this documentation change is not represented as a test fix.

## Checklist
- [x] Inspect current main HEAD and canonical CI run/job.
- [x] Review Parser public entry points and existing memoization/concurrency tests.
- [x] Confirm same cached Program pointer semantics are already tested.
- [x] Clarify exported Parse API documentation in parser/parser.go.
- [x] Keep Parser tests consolidated in parser/parser_test.go; no extra test file.
- [x] Archive plan and update progress documents.
- [ ] Run gofmt and go test ./... on current source.
- [ ] Verify Lexer and Parser statement coverage at 100.0%.
- [ ] Verify race, fuzz targets, and go vet on current source.

## Next increment
Increment 1221: resume executable Parser/Lexer validation when a runner is available; use the first current-main logs and coverage profiles to identify uncovered statements and reproducible defects.
