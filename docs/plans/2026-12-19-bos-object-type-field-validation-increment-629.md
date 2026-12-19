# Increment 629 — BOS object type and field validation

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; CI Go run queued; local Go test execution unavailable through this GitHub connection
- Module: `lexer`
- Scope: validate legal field combinations for supported BOS object record types and rejection of reserved/invalid fields.
- Test placement: extend the existing `lexer/lexer_test.go`; no new test files.
- Production changes: only if the new cases expose a reproducible decoder defect.
- Acceptance criteria:
  - [x] Added a valid mixed record sequence spanning Null, Integer, Real, system Name, Boolean, empty String, empty Array, and Mark.
  - [x] Added valid and invalid Boolean, Null, Mark, Integer, and Real field-combination coverage.
  - [x] Covered reserved Name lengths, successful system-name resolution, and unresolved system-name rejection.
  - [x] Covered invalid non-empty String/Name ranges and empty String offset disregard.
  - [x] Covered empty Array offset disregard, non-empty aligned array range bounds, and unaligned array offsets.
  - [x] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed. CI Go run `50438221466` for test commit `c7816601c31460e588bf70a09c7933ad2ad0c9a7` is queued; job `test` has not started and reports no steps yet. No CI pass is claimed.
