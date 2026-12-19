# Increment 680 — Shared BOS array-reference range error isolation fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Goal: exercise malformed Type 9 array-reference ranges when two distinct roots converge on the same malformed array record.
- Existing unit tests cover individual range failures; this increment targets graph-level failure propagation and state restoration.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Cases: negative offset, offset beyond sequence, and a range whose end exceeds the object sequence.
- Acceptance:
  - [ ] Deterministic bounded fuzz seeds cover every malformed range class.
  - [ ] Exact SyntaxError message and source position are checked for both roots.
  - [ ] Caller-owned true/false path marks are preserved after each failure.
  - [ ] An independent valid scalar remains parseable after malformed roots.
  - [ ] Retrying the failed root yields a stable error and unchanged path map.
  - [ ] No production changes unless a defect is found.
  - [ ] Update plan, development log, and status.
  - [ ] Record that tests/coverage are pending unless actually executed; CI does not block development.
