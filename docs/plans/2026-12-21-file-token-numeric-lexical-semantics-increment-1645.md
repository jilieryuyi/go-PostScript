# Increment 1645 — file token numeric lexical semantics

## Goal
Verify that the file-form `token` operator delegates numeric syntax consistently with the PostScript lexical grammar and preserves the stream boundary after each atomic number.

## Scope
- Signed decimal integer token.
- Signed decimal exponent-form real token, including uppercase exponent marker and explicit exponent sign.
- Radix integer token using the PostScript `base#digits` form.
- Confirm the one-byte whitespace terminator is consumed and the following sentinel remains unread.

## Implementation and validation
- [x] Extend the existing `TestTokenOperatorFileFormConsumesAndPreservesPLRMDelimiters` table in `vm/vm_test.go`.
- [x] Reuse numeric spellings already covered by the consolidated Lexer conformance tests.
- [x] Assert the runtime object kind/value and the next unread file byte.
- [x] Keep all file-token cases in the existing VM test file; no new helper or test file.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run `go test ./...`, race, configured fuzz jobs, Vet, and the 100% Lexer/Parser coverage gates.
- [ ] Reconcile hosted CI for the source commit; repair any evidenced failure and continue development.

## Progress
Test-only increment committed directly to `main`; hosted validation is pending.
