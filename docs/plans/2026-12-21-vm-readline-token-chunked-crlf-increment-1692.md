# Increment 1692 — Chunked readline CRLF to token continuity

## Goal
A readline operation consuming a CRLF terminator split across short reads must leave the following token intact on the same PostScript file object.

## Scope
- Extend the existing mixed readline/token test matrix in vm/vm_test.go.
- Use the existing chunk-limiting reader with one-byte reads and actual CR/LF bytes.
- Assert the line text and subsequent literal-name token, success flags, and open-file lifecycle.
- Keep same-module coverage consolidated; do not add a standalone test file.

## Acceptance
- [x] Regression case added to the existing VM mixed file-stream test.
- [ ] gofmt and focused VM test pass.
- [ ] Full Go test suite, race detector, configured fuzz jobs, Vet, and Lexer/Parser coverage gates pass.
- [ ] Hosted CI result reconciled; any evidenced failure is fixed and rechecked.

## Status
Implementation added; validation pending.