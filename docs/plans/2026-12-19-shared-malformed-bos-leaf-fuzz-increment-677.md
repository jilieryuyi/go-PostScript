# Increment 677 — Shared malformed BOS leaf error-path isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Scope: fuzz multiple parent roots that converge on one malformed BOS leaf, then traverse a valid independent root and retry failed roots.
- Existing coverage review: deterministic tests verify malformed shared leaves and restoration of caller path marks. This increment varies malformed payload text, source positions, root ordering, and pre-existing path-map entries while asserting exact error stability.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [ ] Add bounded fuzz coverage for multiple roots sharing a malformed leaf.
  - [ ] Verify both root paths return identical SyntaxError message and source position.
  - [ ] Verify pre-existing true/false path marks are preserved and introduced marks are removed after every failure.
  - [ ] Verify a valid independent root succeeds after failures and failed roots remain reproducibly failing on retry.
  - [ ] Verify the successful result retains the expected token kind/value and source positions.
  - [ ] Keep tests in `parser/parser_test.go`; no production changes unless a defect is exposed.
  - [ ] Update this plan and all development tracking documents.
  - [ ] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.
