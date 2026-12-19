# Increment 670 — Top-level invalid token isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Scope: valid prefix objects followed by malformed top-level tokens and EOF-boundary violations.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [ ] Add bounded fuzz coverage for illegal and unknown top-level token kinds after valid objects.
  - [ ] Cover a token appearing after EOF as a separate boundary mode.
  - [ ] Assert exact error message and source position for each failure mode.
  - [ ] Assert no partial Program is returned and the cursor reflects the failing token / consumed EOF boundary.
  - [ ] Assert repeated Parse returns the identical cached error and preserves parser state.
  - [ ] Keep all tests in `parser/parser_test.go`.
  - [ ] Update plan, development plan, status, and development log.
  - [ ] Record formatting, focused/full tests, fuzz, race, and coverage accurately; do not claim unexecuted checks.
- CI policy: CI failures do not block independent development increments.
