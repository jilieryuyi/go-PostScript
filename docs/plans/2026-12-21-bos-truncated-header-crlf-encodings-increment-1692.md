# Increment 1692 — Truncated-header CRLF recovery across BOS encodings

## Scope
Exercise the CRLF split between the initial three-byte BOS header and an incomplete extended-header read across all four BOS token encodings.

## Checklist
- [x] Cover token types 128, 129, 130, and 131.
- [x] Compare Next() and All() initial truncation diagnostics.
- [x] Verify pendingCR and cursor state before recovery.
- [x] Verify recovered integer and stable EOF positions.
- [x] Keep tests in lexer/lexer_test.go.
- [ ] Run gofmt and focused tests.
- [ ] Run full tests, Race, configured Fuzz jobs, Vet, and Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: 2be127f. Plan commit: 7f82ef72946386abf1a8e1eea46d05e969b9d909. Hosted validation pending.
