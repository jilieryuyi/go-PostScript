# Increment 1690 — Extended-header CRLF failure cursor parity

## Scope
Compare Next() and All() on the malformed extended BOS header whose final header byte is CR and first payload byte is LF.

## Checklist
- [x] Require matching malformed-BOS diagnostics from Next() and All().
- [x] Require identical final offset, line, column, and pendingCR state.
- [x] Reuse lexer/lexer_test.go.
- [ ] Run gofmt and focused tests.
- [ ] Run full tests, Race, configured Fuzz jobs, Vet, and Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: b799364. Plan commit: 736dcb1358d85bf3277a9eae9523d216ce427f62. Hosted validation pending.
