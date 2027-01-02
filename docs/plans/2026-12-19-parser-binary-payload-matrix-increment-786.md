# Increment 786 — Binary object payload matrix and top-level count validation

- [x] Inspect parser binary-sequence entry checks and binary object type validation.
- [x] Archive this plan on main before implementation.
- [x] Add fuzz/property tests to existing `parser/parser_test.go`; no additional test file.
- [x] Cover valid payload representations and metadata for supported binary object types (Null, Integer, Real, Name, Boolean, String, ImmediatelyEvaluatedName, Mark).
- [x] Assert materialized Node kind, token kind/value, executable semantics, and ordering across a mixed top-level object list.
- [x] Cover invalid TopLevelCount values: negative, zero, greater than object count, and valid boundary equal to object count.
- [x] Cover nested binary array chains at maxDepth boundary and above it, checking diagnostic and parser rollback.
- [x] Kept production code unchanged; tests-only increment.
- [x] Record CI results independently; CI failure does not block development. Go CI (run `50461312501`) and Runner Diagnostic (run `50461312531`) failed for implementation commit `214216fdee6d10b55e5d27054ccb78b8fec035ee`; both job records have no steps or logs URL, so root cause remains unknown.
- [ ] Local gofmt, focused fuzz, package/full tests, race, and vet remain pending unless executed.
