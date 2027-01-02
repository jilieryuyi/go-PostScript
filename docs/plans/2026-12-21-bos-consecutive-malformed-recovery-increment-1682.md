# Increment 1682 — Recovery across consecutive malformed BOS sequences

## Scope
Exercise repeated recovery when multiple malformed BOS sequences occur in one input, with ordinary PostScript tokens and a valid BOS sequence remaining after each failure.

## Checklist
- [x] First malformed BOS payload recovers as an integer token.
- [x] A second malformed BOS is reported at its own start and leaves the cursor at its payload boundary.
- [x] The second payload recovers through All() as an integer.
- [x] A following valid BOS is decoded and its object value is verified.
- [x] Normal and extended headers across BOS encodings 128–131.
- [x] Keep tests in lexer/lexer_test.go; no new test file.
- [ ] Run gofmt and focused tests.
- [ ] Run full tests, race, configured fuzz jobs, vet, and Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commits: 08de716 and dbcbcb4. Hosted validation pending.
