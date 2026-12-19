# Increment 1068 — BOS extended-header and record-tag fixtures

## Objective
Correct three stale BOS tests identified by the archived Go CI #3155 Race diagnostics. The extended-header fixtures currently leave the extended top-level count at zero, and the unused-tag test modifies the first record even though that record's second byte is the valid sequence tag.

## Scope
- Set the extended top-level count to one in the two extended-size error fixtures.
- Construct a second object record and set its unused tag byte non-zero in the malformed-record test.
- Keep changes in the existing `lexer/lexer_test.go`; no production changes and no new test files.

## Acceptance criteria
- [ ] Extended-size-exceeds-input fixture reaches the declared-size validation branch.
- [ ] Extended-size-smaller-than-header fixture reaches the minimum-header-size validation branch.
- [ ] Non-zero unused tag test corrupts a subsidiary record, not the first record's sequence tag.
- [ ] Focused/full Lexer tests pass in CI; other failures remain tracked.
- [ ] Update development plan, status, and log incrementally.
