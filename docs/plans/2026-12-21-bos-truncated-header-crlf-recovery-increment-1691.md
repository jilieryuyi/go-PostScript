# Increment 1691 — CRLF recovery after truncated extended BOS header

## Scope
Cover a CRLF pair split between the completed three-byte BOS header read and an incomplete four-byte extended-header read. The LF remains for the next lexer operation to consume.

## Checklist
- [x] Assert truncated extended-header diagnostic.
- [x] Assert cursor remains at offset 4, line 2, column 1 with pendingCR set.
- [x] Assert Next() resumes at the correct position and produces integer 42 followed by stable EOF.
- [x] Assert All() reports the same initial error and its subsequent call recovers to identical tokens and positions.
- [x] Keep the regression in lexer/lexer_test.go.
- [ ] Run gofmt and focused tests.
- [ ] Run full tests, Race, configured Fuzz jobs, Vet, and Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: 6958936. Plan commit: e9b75c5446829bd5ed618ad375161de88c36f684. Hosted validation pending.
