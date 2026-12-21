# Increment 1688 — Extended BOS header CRLF into payload

## Scope
Cover the CRLF boundary between the final byte of the extended BOS size field and the first byte of its payload.

## Checklist
- [x] Construct an extended header ending in CR with LF at the payload boundary.
- [x] Exercise the short-payload validation path after the staged four-byte size read.
- [x] Assert cursor offset, line, column, and pendingCR state.
- [x] Keep the regression in lexer/lexer_test.go.
- [ ] Run gofmt and focused tests.
- [ ] Run full tests, Race, configured Fuzz jobs, Vet, and Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: f577355; fixture correction: bb7348e. Plan commit: 99bc3e2b05be36e3114fedf142e29bce8aee7d2d. Hosted validation pending.
