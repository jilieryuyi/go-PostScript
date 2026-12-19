# Increment 626 — BOS extended-header encoding parity

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: verify the eight-byte extended BOS header for all four encodings, including count/length decoding and continuation alignment.
- Test placement: extend `lexer/lexer_test.go`; keep related BOS cases grouped in the existing file.
- Production changes: only if regression coverage exposes a defect.
- Acceptance criteria:
  - [ ] Decode extended headers for all four BOS token encodings.
  - [ ] Verify 16-bit top-level count, 32-bit total sequence size, payload value, and following-token alignment.
  - [ ] Reject zero extended top-level count and total sizes smaller than the extended header.
  - [ ] Keep the tests table-driven and avoid creating another test file.
  - [ ] Record test/CI availability accurately; CI failures do not block further work.
