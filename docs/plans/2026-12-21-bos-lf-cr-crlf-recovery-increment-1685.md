# Increment 1685 — BOS recovery across LF, CR, and CRLF

## Scope
Extend the staged malformed-BOS recovery test so line-ending accounting is verified for all supported single- and two-byte line endings.

## Checklist
- [x] Cover LF, standalone CR, and CRLF after the recoverable integer in each malformed BOS payload.
- [x] Assert the second malformed BOS error position at line 2, column 1.
- [x] Assert the following valid BOS starts at line 3, column 1.
- [x] Assert repeated EOF has the exact final offset, line, and column.
- [x] Cover all four BOS encodings and normal/extended headers.
- [x] Keep tests in lexer/lexer_test.go; no new test file.
- [ ] Run gofmt and focused tests.
- [ ] Run full tests, Race, configured Fuzz jobs, Vet, and Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: 3ab61cf. Plan commit: 1fa3fcb2f51d53127a2602cedcfc331761c9517a. Hosted validation pending.
