# Increment 628 — BOS truncation recovery cursor behavior

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: lock down lexer cursor behavior after a truncated BOS payload error, without changing the established malformed-record recovery contract.
- Test placement: extend existing `lexer/lexer_test.go`.
- Production changes: only if the current behavior is inconsistent or unsafe.
- Acceptance criteria:
  - [ ] A truncated payload error is reported at the BOS token start.
  - [ ] The incomplete payload remains unconsumed after the error.
  - [ ] A subsequent `Next` can scan ordinary text at the payload start, preserving token offsets and EOF behavior.
  - [ ] Cover all four BOS encodings.
  - [ ] Record local test and CI availability without claiming unexecuted tests passed.
