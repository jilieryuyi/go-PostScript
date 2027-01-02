# Increment 675 — Cross-token mixed cyclic BOS graph fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Scope: fuzz shared/cyclic `BinaryObjectSequence` graphs referenced by multiple token roots, including a nested ordinary payload edge.
- Existing coverage review: deterministic tests already cover mutual BOS pointer cycles, shared BOS roots, cyclic BOS parsing, and AST independence. This increment varies scalar payloads, metadata, root order, and token source positions through one bounded fuzz target.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [x] Add bounded fuzz coverage for shared cyclic BOS graph roots across multiple tokens.
  - [x] Include mixed ordinary slice payload edges in the source graph and verify snapshot graph identity/detachment.
  - [x] Exercise forward/reverse token root order and distinct token source positions.
  - [x] Parse each root and verify finite cycle closure, leaf payload preservation, and independent AST materialization.
  - [x] Verify post-construction source graph mutations do not leak into parser snapshot or parsed results.
  - [x] Keep tests in `parser/parser_test.go`; avoid production changes unless a defect is found.
  - [x] Update this plan and all three development tracking documents.
  - [x] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.

- Implementation: `parser/parser_test.go`, `FuzzParserSharedCyclicBOSRootsAcrossTokens`.
- Fuzzes two token roots sharing one cyclic BOS sequence, plus an ordinary String token whose mutable slice payload points into the same source graph; varies scalar value, sequence metadata, source positions, and root order.
- Verifies shared detached snapshot identity, nested byte-slice isolation, finite parsed cycle structure, preserved leaf values and positions, independent AST materialization, and cached Parse identity.
- Test commit: `78935160c1ca424e4155d3544ba593a5a70019fd`.
- Local gofmt, focused/full tests, active fuzzing, race testing, and coverage have not been executed; no pass is claimed.

- GitHub Actions for test commit `78935160c1ca424e4155d3544ba593a5a70019fd`: Go CI run 50445621976 and Runner Diagnostic run 50445622002 failed; both job records expose empty step lists, cause unconfirmed. CI failure does not block independent development.
