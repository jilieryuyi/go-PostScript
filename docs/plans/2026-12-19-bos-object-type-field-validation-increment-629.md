# Increment 629 — BOS object type and field validation

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `lexer`
- Scope: validate legal field combinations for supported BOS object record types and rejection of reserved/invalid fields.
- Test placement: extend the existing `lexer/lexer_test.go`; no new test files.
- Production changes: only if the new cases expose a reproducible decoder defect.
- Acceptance criteria:
  - [ ] Cover a valid mixed record sequence spanning supported object types.
  - [ ] Cover valid and invalid Boolean, Null, Mark, Integer, and Real field combinations.
  - [ ] Cover reserved Name length values and invalid system-name resolution.
  - [ ] Cover invalid non-empty String/Name data ranges and empty-value offset disregard.
  - [ ] Cover empty and non-empty Array field combinations and record-region validation.
  - [ ] Run/query validation where available and record unavailable execution honestly.
