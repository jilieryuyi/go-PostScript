# Increment 633 — BOS mixed object graph and data-region integration

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: combine array references, Name/String payload references, and unreachable object records in the same BOS payload; verify record-count and data-boundary consistency.
- Test placement: append to `lexer/lexer_test.go`; keep same-module tests together.
- Production changes: only for a demonstrated decoding defect.
- Acceptance criteria:
  - [ ] Decode nested array references whose target records include Name/String values.
  - [ ] Decode multiple objects sharing one character-data region while preserving distinct references.
  - [ ] Verify unreachable subsidiary records are still parsed and validated.
  - [ ] Reject top-level counts and array references that exceed the record region in mixed payloads.
  - [ ] Run CI lookup and record local test limitations accurately; CI failure does not stop development.
