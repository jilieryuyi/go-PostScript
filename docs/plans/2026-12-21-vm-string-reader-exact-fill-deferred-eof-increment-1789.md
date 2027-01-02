# Increment 1789 — defer EOF when string-reader destination fills exactly

## Goal
Protect exact-capacity readstring/readhexstring operations from probing past the destination boundary and prematurely consuming a deferred EOF (including automatic file close).

## Scope
- Extend vm/vm_test.go beside existing file-reader EOF lifecycle coverage.
- Exercise readstring and readhexstring with one-byte chunked reads whose final byte is returned together with io.EOF.
- Assert the exact-fill call returns a full result while leaving the file open and closer untouched.
- Execute the same operator again and assert the deferred EOF then yields an empty/incomplete result and closes the file exactly once.
- Reuse vmChunkedTerminalReader and vmCountingCloser; no new test file/helper or production change.

## Progress
- [x] Audited readStreamByte, operatorReadString, operatorReadHexString, and existing exact-capacity tests.
- [x] Added table-driven exact-fill/deferred-EOF regression coverage for readstring and readhexstring.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and repair evidenced failures.

Status: regression coverage committed; validation pending.
Source commit: 09d053acd66e31e513dfbcfb9783a9eb1eaa5331.
