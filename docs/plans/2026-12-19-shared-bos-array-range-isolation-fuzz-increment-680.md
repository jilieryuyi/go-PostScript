# Increment 680 — Shared BOS array-reference range error isolation fuzz

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Goal: exercise malformed Type 9 array-reference ranges when two distinct roots converge on the same malformed array record.
- Existing unit tests cover individual range failures; this increment targets graph-level failure propagation and state restoration.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Cases: negative offset, offset beyond sequence, and a range whose end exceeds the object sequence.
- Acceptance:
  - [x] Deterministic bounded fuzz seeds cover every malformed range class.
  - [x] Exact SyntaxError message and source position are checked for both roots.
  - [x] Caller-owned true/false path marks are preserved after each failure.
  - [x] An independent valid scalar remains parseable after malformed roots.
  - [x] Retrying the failed root yields a stable error and unchanged path map.
  - [x] No production changes unless a defect is found.
  - [x] Update plan, development log, and status.
  - [x] Record that tests/coverage are pending unless actually executed; CI does not block development.

- Implementation: `FuzzBinaryObjectNodeSharedArrayRangeErrorIsolation` in `parser/parser_test.go`.
- Cases: negative offsets, offsets beyond the sequence, and ranges extending beyond the sequence end.
- Both roots converge on the same malformed Type 9 record; caller path map, source positions, independent scalar parsing, and retry stability are asserted.
- No production changes and no additional test file.
- Test commit: `751304409bc13897420e247107f454ffacaca241`.
- Static review complete. gofmt, Go tests, active fuzzing, race, vet, and coverage were not executed; no pass is claimed.
- Push workflow lookup returned no workflow runs.
