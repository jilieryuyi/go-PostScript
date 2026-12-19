# Increment 674 — Cross-token overlapping payload view fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Scope: fuzz slice geometry and root ordering for overlapping mutable payload views supplied by separate tokens.
- Existing coverage review: deterministic tests already verify shared payload identity, reverse-order overlap, nested payloads, and BinaryObjectSequence graph cycles. This increment adds bounded geometry variation across token roots rather than duplicating those fixed examples.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [ ] Add bounded fuzz coverage for overlapping `[]any` and `[]byte` views rooted in separate tokens.
  - [ ] Vary backing length, overlap boundary, view order, and slice capacities within safe bounds.
  - [ ] Verify snapshot views preserve shared backing and overlap at the expected element.
  - [ ] Verify writes through one snapshot view are visible through the other, while caller-owned backing remains unchanged.
  - [ ] Verify root order does not change the alias relationship.
  - [ ] Keep tests in `parser/parser_test.go`; no production changes unless a reproducible defect is exposed.
  - [ ] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.
