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
| 1363.2 | Correct BOS depth boundary and wrapper-aware AST assertions | [x] Complete |
| 1363.3 | Correct repeated-BOS cursor expectation | [x] Complete |
| 1363.4 | Correct unresolved Type-6 fuzz parity assertion | [x] Complete — Type-3 and Type-6 misses covered |
| 1363.5 | Correct cycle graph assertion for Y-rooted traversals | [x] Complete |
| 1363.6 | Re-run CI; verify Parser tests/race while preserving 100% coverage | [ ] Pending |

## Guardrails
- Stay on `main`.
- Keep Parser tests in `parser/parser_test.go`; do not create a test file.
- Change production code only if a corrected semantic test exposes a real implementation defect.
- Do not claim CI green until the complete run finishes successfully.


## Implementation progress
- [x] Corrected `TestNewWithMaxDepthAndSystemNameResolver`: depth 1 rejects the BOS wrapper; depth 2 accepts it; assertions now include the BOS wrapper node and verify the resolved child.
- [x] Corrected `TestParseSourceWithMaxDepthAndSystemNameResolver` to traverse outer array -> inner array -> BOS wrapper -> resolved name.
- [x] Corrected repeated-BOS parser cursor expectation to position 3 (two BOS tokens plus EOF).
- [x] Corrected resolver parity fuzz assertions for deliberately unresolved Type-6 and Type-3 names (retain `EncodedSystemName` and execution attributes).
- [x] Corrected Y-rooted cyclic graph expectation: X->Y closes immediately because Y is already active on the traversal path.
- [x] Test changes committed in `335dc98d9389003f7474dfd3349c6dc992bd181c`, `c89ea32f911b8b0d1bea4cd68ec4fc011c95c959`, and `3b8ccb63c029b6a024ffbaa610083cd88aa24acd`.
- [x] New CI #50589732929 detected for latest commit; pending at last check. Earlier run #50589654421 was cancelled by a subsequent push.
- [ ] Inspect full test/race/fuzz/vet results for the latest commit.
