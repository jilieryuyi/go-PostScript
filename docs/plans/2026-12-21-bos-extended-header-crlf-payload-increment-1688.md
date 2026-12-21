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
Test commits: f577355, bb7348e, 5e01ab0, 1be3d47, b799364. Fixture was corrected so CR is the final extended-header byte; the test now compares Next() and All() diagnostics and cursor state. Plan commit: 99bc3e2b05be36e3114fedf142e29bce8aee7d2d. Hosted validation pending.
