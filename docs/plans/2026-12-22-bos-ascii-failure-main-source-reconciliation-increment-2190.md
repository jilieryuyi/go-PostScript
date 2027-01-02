# Increment 2190 — BOS/ASCII failure report reconciliation

Date: 2026-12-22

## Scope
Reconcile the reported 219 failures in `TestTokenFileOperatorBOSFollowedByASCIIObject` against the current `main` source before changing BOS decoding behavior.

## Findings
- [x] Read the current `vm/vm_test.go` from `main` and verified the current `TestTokenFileOperatorBOSFollowedByASCIIObject` fixture constructs all four BOS encodings with normal/extended headers, uses little-endian record bytes for types 129/131, and appends the ASCII name delimiter.
- [x] Verified the current test accepts both supported runtime representations of the one-element BOS wrapper: a runtime `*object.Array` (using `Len/Get`) and inline `Children`; it then checks the root integer 42.
- [x] Verified the current test expects the following unescaped `x` as executable `NameKind`.
- [x] Verified `vm/operator.go` currently reads exactly the BOS frame based on its declared normal/extended length, byte order and total size, then passes only that frame to `parseOneTokenSource`; following ASCII bytes are not included in the BOS decoder input.
- [x] Compared the reported assertion text `want one-element wrapper / true` with current `vm/vm_test.go`: that assertion belongs to `TestTokenFileOperatorSequentialBOSReadsPreserveIndependentRoots`, not `TestTokenFileOperatorBOSFollowedByASCIIObject`. The current latter test has no such assertion and its wrapper checks explicitly accept the runtime Array representation shown in the failure log.
- [x] Current main source therefore does not reproduce the reported test name/assertion combination. The report is consistent with a test execution checkout older/different from the current remote `main`; do not change valid BOS runtime representation or endian decoding to satisfy stale assertions.

## Plan and status
- [x] Source/test reconciliation completed.
- [ ] Obtain the exact test worktree HEAD and confirm it is synchronized to remote `main`.
- [ ] Re-run the named BOS/ASCII test on that exact source, then run `go test ./... -count=1 -v -timeout 10s` locally; ignore all CI results.
- Status: **diagnosis complete; execution-worktree synchronization and local validation pending**.
- No production code or test changes in this increment; no new test files.
