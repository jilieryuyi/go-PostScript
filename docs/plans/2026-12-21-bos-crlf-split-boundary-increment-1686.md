# Increment 1686 — CRLF split at BOS payload boundaries

## Scope
Exercise the lexer's deferred CRLF state when a binary object sequence ends immediately after CR and the matching LF is the first byte after the opaque payload.

## Checklist
- [x] Add a split-boundary variant: CR is inside each malformed BOS payload, LF is outside it.
- [x] Exercise the boundary twice during staged recovery.
- [x] Verify following malformed BOS and valid BOS positions remain line 2 and line 3.
- [x] Cover all four BOS encodings and normal/extended headers.
- [x] Keep tests in lexer/lexer_test.go.
- [ ] Run gofmt and focused tests.
- [ ] Run full tests, Race, configured Fuzz jobs, Vet, and Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: 3671060. Plan commit: 90e6cd2ba22a2d71723e4dcfc506e962774b0e7c. Hosted validation pending.
