# Increment 1643 — file token string escape semantics

## Goal
Strengthen the VM-level contract for PostScript string decoding through the file-form `token` operator. Reuse the existing consolidated `vm/vm_test.go` coverage rather than creating another test file.

## Scope
- Verify an octal escape consumes no more than three digits and leaves the following digit as ordinary string data.
- Verify octal values are reduced to one byte, including the 400-octal boundary.
- Verify an escaped CRLF sequence is treated as a line continuation and contributes no string byte.
- Verify an otherwise unrecognized escape removes the backslash and preserves the escaped character.
- Verify the byte following each completed string token remains unread.

## Implementation and validation
- [x] Extend `TestTokenFileOperatorNestedCompositeBoundaries` with grouped string-decoding cases.
- [x] Assert decoded string values and preserve the existing trailing-byte boundary assertion.
- [x] Keep all cases in `vm/vm_test.go`; add no helper or test file.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run `go test ./...`, race, configured fuzz jobs, Vet, and coverage gates; fix any failures and continue.
- [ ] Reconcile hosted CI for the source commits and update this plan/status/log with the final outcome.

## Progress
Implementation is committed to `main`; hosted validation is pending. No production-code change was needed because the Lexer already implements these escape rules; this increment adds the missing file-token/VM integration assertions.

## Follow-up
- [x] Assert through the runtime `*object.String` payload and its `Text()` method, matching the VM object representation.
- Source follow-up commit: e91ffe9.
