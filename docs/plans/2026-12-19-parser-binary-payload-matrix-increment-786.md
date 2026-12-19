# Increment 786 — Binary object payload matrix and top-level count validation

- [x] Inspect parser binary-sequence entry checks and binary object type validation.
- [x] Archive this plan on main before implementation.
- [ ] Add fuzz/property tests to existing `parser/parser_test.go`; no additional test file.
- [ ] Cover valid payload representations and metadata for supported binary object types (Null, Integer, Real, Name, Boolean, String, ImmediatelyEvaluatedName, Mark).
- [ ] Assert materialized Node kind, token kind/value, executable semantics, and ordering across a mixed top-level object list.
- [ ] Cover invalid TopLevelCount values: negative, zero, greater than object count, and valid boundary equal to object count.
- [ ] Cover nested binary array chains at maxDepth boundary and above it, checking diagnostic and parser rollback.
- [ ] Keep production code unchanged unless a reproducible defect is demonstrated.
- [ ] Record CI results independently; CI failure does not block development.
- [ ] Local gofmt, focused fuzz, package/full tests, race, and vet remain pending unless executed.
