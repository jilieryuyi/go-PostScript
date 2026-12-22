# Increment 2180 — Bare-CR pushback regression reconciliation

## Failure analysis
The reported failures mix stale test expectations and test-harness mistakes; the current production stream logic was checked before changing it.

1. `TestReadLineBareCRPushbackIsConsumedByStringReaders/readhexstring` used `readhexstring` to inspect the trailing space. That operator correctly ignores PostScript whitespace, so it cannot return the space as a byte. The regression now uses `readstring` for that final byte check. The same test also incorrectly expected caller-owned `readstring`/`readhexstring` files to close on EOF; it now asserts they remain open.
2. `TestReadLineBareCRPushbackIsConsumedByToken` used the unescaped name `next` but expected `LiteralNameKind`. It now expects executable `NameKind`.
3. The current main fixture for `TestTokenAndReadLineOperatorsShareCRPushback/token_consumes_CR_delimiter_before_readline` is already the atomic token stream `x\\rZ\\n`; token consumes the CR delimiter and readline then reads `Z`. The submitted failure is consistent with an older composite-string fixture or stale worktree, not current main.

## Changes
- Only update the related tests in the existing `vm/vm_test.go`.
- Do not change production stream code or add another test file.

## Progress
- [x] Inspect current main implementations of readline, token, readstring/readhexstring, and File.UnreadByte.
- [x] Make the readhexstring trailing-byte assertion use readstring, which preserves the whitespace byte rather than skipping it.
- [x] Correct EOF lifecycle expectations for caller-owned readstring/readhexstring files.
- [x] Correct the unescaped-name expectation to executable NameKind.
- [x] Verify the shared Token/ReadLine CR fixture in main is already `x\\rZ\\n`.
- [ ] Run focused tests and `go test ./... -count=1 -v -timeout 10s` in a synchronized local main worktree; CI results ignored.

Status: test corrections committed; Go execution remains pending because this GitHub source-editing workflow does not provide a local Go runtime.
