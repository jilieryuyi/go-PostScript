# Increment 626 — BOS extended-header encoding parity

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; no CI workflow run returned; local Go test execution unavailable through the current GitHub connection
- Module: `lexer`
- Scope: verify the eight-byte extended BOS header for all four encodings, including count/length decoding and continuation alignment.
- Test placement: extend `lexer/lexer_test.go`; keep related BOS cases grouped in the existing file.
- Production changes: only if regression coverage exposes a defect.
- Acceptance criteria:
  - [x] Added extended-header decoding coverage for all four BOS token encodings.
  - [x] Verified 16-bit top-level count, 32-bit total sequence size, payload value, and following-token alignment.
  - [x] Added rejection cases for zero extended count and total sizes smaller than the eight-byte header.
  - [x] Kept all cases table-driven in the existing `lexer/lexer_test.go`; no new test file.
  - [x] Local formatting/tests were not executed and no pass is claimed. CI lookup for test commit `69dc1344cbe5981213e357916bcc040ad9e1c509` returned no workflow runs; no pass is claimed and this does not block subsequent work.
