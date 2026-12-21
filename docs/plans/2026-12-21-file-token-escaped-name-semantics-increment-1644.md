# Increment 1644 — file token escaped-name semantics

## Goal
Verify that the file-form `token` operator preserves the PostScript name rules already implemented by the Lexer, including the distinction between literal and immediately evaluated names.

## Scope
- Decode a `#xx` escape in a literal name, including an escaped whitespace byte.
- Preserve raw `#` as ordinary name data (PostScript names do not use PDF name escaping).
- Preserve the immediately evaluated-name object kind for a `//name` token.
- Verify opening delimiters remain unread after each atomic name token.

## Implementation and validation
- [x] Extend `TestTokenOperatorFileFormConsumesAndPreservesPLRMDelimiters` in `vm/vm_test.go`.
- [x] Assert token kind, decoded name value, and the next unread byte.
- [x] Keep related file-token cases grouped in the existing VM test file; no helper or new test file.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run `go test ./...`, race, configured fuzz jobs, Vet, and coverage gates; fix failures and continue.
- [ ] Reconcile hosted CI and update the development status.

## Progress
Test-only implementation committed to `main`; hosted validation is pending.
