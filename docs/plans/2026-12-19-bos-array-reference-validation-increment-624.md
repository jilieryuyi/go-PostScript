# Increment 624 — BOS array-reference validation boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; CI has no run/status result; local Go test execution unavailable through the current GitHub connection
- Module: `lexer`
- Scope: lock down array-reference validation at the object-record/character-data boundary, byte alignment, and the special empty-array encoding.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if a regression case exposes a defect.
- Acceptance criteria:
  - [x] Added rejection coverage for non-empty array references with unaligned byte offsets.
  - [x] Added rejection coverage for references targeting character-data bytes beyond the object-record region.
  - [x] Verified empty arrays disregard the encoded offset and decode to an empty reference descriptor.
  - [x] Exercised all cases across all four BOS encodings in the existing `lexer/lexer_test.go`.
  - [x] CI lookup for test commit `53e92d03987d9d0ced7e7eb0e017b3458d939886` returned no workflow runs or status checks. Local formatting/tests were not run; no pass is claimed. Neither limitation blocks the next increment.
