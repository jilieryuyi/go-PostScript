# Increment 1363 — Correct Parser BOS depth, AST-shape, cursor, and cycle-parity regressions

Date: 2026-12-20
Branch: `main`
CI evidence: run #50589152149 / job #156098994082 (completed failure)

## CI results
- Lexer and Parser statement coverage: 100.0% each (Lexer 750/750; Parser 704/704).
- Go formatting: passed.
- Lexer fuzz, Parser source fuzz, Parser arbitrary-token-stream fuzz: passed.
- `go vet ./...`: passed.
- VM tests and VM race tests: passed.
- Parser tests and Parser race tests fail in five test groups. Diagnostics show the failures are stale AST-shape/depth/cursor/cycle expectations, plus unresolved Type-6 resolver semantics.

## Failure analysis
1. `TestNewWithMaxDepthAndSystemNameResolver`: input has one ASCII array plus one BOS wrapper; depth 2 is valid. The test's expected reject/boundary values are off by one, and it skips the BOS wrapper when asserting the AST shape.
2. `TestParseSourceWithMaxDepthAndSystemNameResolver`: AST path includes outer array -> inner array -> BOS wrapper -> name; assertion currently stops at the BOS wrapper.
3. `TestParseRepeatedBOSTokensResetCycleExpansionState`: two BOS tokens plus EOF leave cursor at position 3, not 4.
4. `FuzzParseSourceWithSystemNameResolverParity`: index 10 is deliberately unresolved; Type-6 values must remain EncodedSystemName when resolver returns not-found.
5. `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity`: when traversal starts at Y, X->Y closes directly at the already-active Y node; the helper incorrectly expects an additional Y expansion.

## Plan

| Item | Work | Status |
|---|---|---|
| 1363.1 | Archive CI evidence and verify failure locations | [x] Complete |
| 1363.2 | Correct BOS depth boundary and wrapper-aware AST assertions | [ ] Pending |
| 1363.3 | Correct repeated-BOS cursor expectation | [ ] Pending |
| 1363.4 | Correct unresolved Type-6 fuzz parity assertion | [ ] Pending |
| 1363.5 | Correct cycle graph assertion for Y-rooted traversals | [ ] Pending |
| 1363.6 | Re-run CI; verify Parser tests/race while preserving 100% coverage | [ ] Pending |

## Guardrails
- Stay on `main`.
- Keep Parser tests in `parser/parser_test.go`; do not create a test file.
- Change production code only if a corrected semantic test exposes a real implementation defect.
- Do not claim CI green until the complete run finishes successfully.
