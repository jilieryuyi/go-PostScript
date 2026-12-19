# Increment 675 — Cross-token mixed cyclic BOS graph fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Scope: fuzz shared/cyclic `BinaryObjectSequence` graphs referenced by multiple token roots, including a nested ordinary payload edge.
- Existing coverage review: deterministic tests already cover mutual BOS pointer cycles, shared BOS roots, cyclic BOS parsing, and AST independence. This increment varies scalar payloads, metadata, root order, and token source positions through one bounded fuzz target.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [ ] Add bounded fuzz coverage for shared cyclic BOS graph roots across multiple tokens.
  - [ ] Include mixed ordinary slice payload edges in the source graph and verify snapshot graph identity/detachment.
  - [ ] Exercise forward/reverse token root order and distinct token source positions.
  - [ ] Parse each root and verify finite cycle closure, leaf payload preservation, and independent AST materialization.
  - [ ] Verify post-construction source graph mutations do not leak into parser snapshot or parsed results.
  - [ ] Keep tests in `parser/parser_test.go`; avoid production changes unless a defect is found.
  - [ ] Update this plan and all three development tracking documents.
  - [ ] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.
