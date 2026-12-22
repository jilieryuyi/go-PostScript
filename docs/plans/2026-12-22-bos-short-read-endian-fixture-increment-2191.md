# Increment 2191 — BOS short-read endian fixture correction

Date: 2026-12-22

## Root cause
The failing test `TestTokenFileOperatorShortReadsDeferReaderErrorUntilFollowingASCIIToken` built every encoding with a big-endian BOS header and big-endian integer record. For type 131 (little-endian native-real encoding), the decoder correctly interpreted those bytes as little-endian, producing an implausibly large declared frame size; parsing then reported `extended sequence length exceeds input size`. The same fixture was also incorrect for type 129.

## Changes
- [x] Build normal BOS headers according to the encoding byte order: big-endian `type,1,0,12`; little-endian `type,1,12,0`.
- [x] Build extended BOS headers according to byte order: big-endian `type,0,0,1,0,0,0,16`; little-endian `type,0,1,0,16,0,0,0`.
- [x] Encode the integer record in the same byte order as the BOS stream.
- [x] Keep all existing chunk sizes (1 and 3), all four BOS types, and normal/extended coverage in the existing `vm/vm_test.go`; no new test file and no production code changes.

## Validation
- [ ] Run `go test ./vm -run '^TestTokenFileOperatorShortReadsDeferReaderErrorUntilFollowingASCIIToken$' -count=1 -v`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- CI results are intentionally ignored per project instruction.

## Status
Fixture correction committed; local test execution/verification remains pending because this GitHub workflow does not provide a local Go test runner.

## Follow-up — repeated failure report reconciliation (2026-12-22)

- [x] Re-fetched current `main`: `vm/vm_test.go` blob is `47d0108e3f71278d699448d4868e0dd5af17023a`; the endian-correct fixture from commit `84aea4e7a21d985f166057f47d8e3cc576e2fadd` is present.
- [x] Verified the reported source location: current `vm/vm_test.go:37734` is the `t.Fatal(err)` branch for pushing the file operand inside the `readToken` helper. The BOS error assertion is currently at line 37737. Therefore the reported `vm_test.go:37734: BOS token: ...` does not match the current main file's line mapping and is evidence that the failing test was run from a different/older checkout.
- [x] Rechecked the production scanner and lexer header layouts: both recognize extended headers from top-level count zero; type 129/131 use little-endian u16/u32 lengths. The committed test fixture now follows those layouts.
- [ ] Re-run after syncing the test worktree to the latest `origin/main`; capture `git rev-parse HEAD` and the current failing line if any.
- [ ] Run the focused test and full Go suite locally. CI remains intentionally ignored.
- No further code changes made: do not duplicate or overwrite the already-committed endian fix based on a failure report whose line number does not match current main.
