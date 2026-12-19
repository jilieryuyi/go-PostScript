# Increment 672 — Nested parser failure state consistency fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Scope: mixed nested composite failures at varying nesting depths, with a valid top-level prefix.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [ ] Add bounded fuzz coverage for nested mixed Array/Procedure/Dictionary structures at multiple depths.
  - [ ] Inject illegal token, mismatched closing delimiter, explicit EOF, and absent EOF at the deepest level.
  - [ ] Verify exact error type, message, and position for each failure mode.
  - [ ] Verify failed nested parse returns no partial Program, rolls cursor back to the outer composite opener (after valid prefix), and restores depth to zero.
  - [ ] Verify repeated Parse returns the identical cached error and preserves cursor/depth.
  - [ ] Keep tests in `parser/parser_test.go`; no production changes unless a reproducible defect is exposed.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.
