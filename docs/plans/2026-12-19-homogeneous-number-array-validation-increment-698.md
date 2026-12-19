# Increment 698 — Homogeneous number-array payload validation

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Close parser test gaps around the `HomogeneousNumberArray` token branch without creating another test file. Exercise malformed container payloads, malformed elements, successful integer/real materialization, depth-limit behavior, source positions, parser rollback/caching, and ensure no partial Program escapes on failure.

## Planned work
- [ ] Inspect existing homogeneous-number-array tests and avoid duplicating covered cases.
- [ ] Extend the existing `parser/parser_test.go` with a cohesive table-driven test for invalid payload shapes and valid mixed numeric values.
- [ ] Verify exact error position, nil Program on failure, and stable cached error identity across repeated Parse calls.
- [ ] Verify successful values retain integer/real token kinds and source positions.
- [ ] Verify max-depth rejection for the homogeneous array branch.
- [ ] Keep production code unchanged unless the new test reveals a concrete defect.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md` incrementally; mark implementation and validation separately.
- [ ] Execute gofmt, focused parser tests, full tests, fuzz/race/vet, and coverage when an executable Go environment is available. Do not claim unrun checks passed.

## Test organization
All cases stay in `parser/parser_test.go`; no new test file.
