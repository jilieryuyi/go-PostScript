# Increment 2182 — Preserve file position after malformed BOS token

## Failure
The file-token regression `TestTokenFileOperatorBOSUndefinedObjectTypesAreAtomic` reports that undefined BOS object record types (7, 8, 11–15, both executable-bit states) close the file before the following token can be read.

## Root cause
`scanFileToken` incrementally staged bytes and repeatedly called `parseOneTokenSource`. For a malformed binary object sequence, the lexer returned a parse error as soon as the complete sequence was staged. The scanner ignored that error while waiting for a successful parse, then continued reading until EOF. That consumed the following token and closed the file, violating token framing and error atomicity.

## Change
- Added `scanFileBinaryObjectSequence` in `vm/operator.go`.
- For BOS introducers 128–131, read the fixed normal/extended header, derive byte order and declared total sequence length, then read exactly the remaining bytes.
- Decode only after the complete frame is staged. A malformed complete sequence now returns its parse error while leaving the following byte/token unread and the file open.
- Truncated sequences still observe EOF and close the file through the existing token EOF lifecycle.
- Reused the existing `TestTokenFileOperatorBOSUndefinedObjectTypesAreAtomic` in `vm/vm_test.go`; no new test file was created.

## Progress
- [x] Trace failing test and identify scanner draining past a malformed length-framed BOS.
- [x] Implement exact-length BOS framing in the file token scanner.
- [x] Preserve the existing regression coverage for all undefined types and executable-bit variants, including recovery token `x`.
- [ ] Run focused BOS regression tests.
- [ ] Run full `go test ./... -count=1 -v -timeout 10s`.
- Status: implementation committed; Go test execution not available in this workflow, validation pending. CI results are intentionally ignored.
