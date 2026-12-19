# Increment 1212 — Correct concrete test defects from CI diagnostics

- Branch: `main`
- Status: Targeted test fixes committed; fresh CI pending
- Goal: repair test defects directly demonstrated by CI #3302 without weakening behavior assertions.

## Work plan
- [x] Inspect Parser package failures and the panic site in the transitive overlapping byte-view test.
- [x] Fix the test's out-of-range indexing: use full-capacity reslices before comparing backing-array overlap at indices beyond the visible slice length.
- [x] Inspect VM operand-stack test failure against the documented bottom-indexed `At` contract.
- [x] Correct the test to query bottom index 0 for the first pushed value; keep the subsequent read-only stack-top assertion.
- [x] Keep both fixes in existing consolidated module test files.
- [x] Commit directly to `main`.
- [ ] Verify gofmt and full test results on the latest CI run.
- [ ] Continue classifying remaining Lexer, Parser, and VM failures from actual logs; fix source behavior or test expectations only after tracing each contract.
- [ ] Verify Parser coverage, race, fuzz, and vet after package tests are stable.

## Evidence and changes
- CI #3302 (commit `c932b0339464547e5e9bf46b2e323164c6a250c5`) showed Parser tests now compile and Parser source fuzz passed, but package tests exposed an out-of-range panic in `TestNewPreservesTransitiveOverlappingByteViewsAcrossTokenAndBOSRoots`. The test compared `firstSnapshot[2]` while the slice length was 1 despite capacity 4. It now creates full-capacity views before address comparisons.
- The same run showed `TestOperandStackBoundariesAndOrder` expected `At(1)` to return the first pushed value. The API contract and implementation are bottom-indexed, so the first value is at `At(0)`; the test now checks index 0.
- The earlier CI #3302 gofmt failure identified remaining Parser fixture alignment; increment 1211 follow-up commit `43c866a7ca23ba34a016e29807fc127a40afd73a` corrected the exact fixture formatting.
- Other Lexer/Parser/VM failures remain open and are not silently reclassified as passing.

## Test organization
No new test files. Parser changes stay in `parser/parser_test.go`; VM changes stay in `vm/vm_test.go`.

## Validation
- [x] Targeted test corrections committed.
- [ ] Fresh CI validation pending.
- [ ] No test-pass claim until latest CI completes.
