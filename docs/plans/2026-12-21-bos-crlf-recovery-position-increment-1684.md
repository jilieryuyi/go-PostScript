# Increment 1684 — BOS recovery across CRLF boundaries

## Scope
Exercise source-position continuity when malformed BOS payload text contains CRLF and recovery proceeds into a second malformed BOS and then a valid BOS.

## Checklist
- [x] Use CRLF after the recoverable integer in each malformed payload.
- [x] Assert the second BOS error is at line 2, column 1.
- [x] Assert payload-boundary cursor positions after both malformed BOS records.
- [x] Assert the second recovered integer is on line 2 and the following valid BOS begins on line 3.
- [x] Cover all four BOS encodings and normal/extended headers.
- [x] Reuse lexer/lexer_test.go; no new test file.
- [ ] Run gofmt and focused tests.
- [ ] Run full tests, Race, configured Fuzz jobs, Vet, and Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: 1aa1848. Plan commit: 6502600e652a218b2272c819c803147db05b4a12. Hosted validation pending.
