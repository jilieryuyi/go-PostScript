# Increment 1687 — Mixed line endings during staged BOS recovery

## Scope
Vary the line ending independently between consecutive malformed BOS payloads to catch state leakage across recovery boundaries.

## Checklist
- [x] Retain LF, CR, CRLF, and split-CRLF cases.
- [x] Add LF followed by split CRLF.
- [x] Add split CRLF followed by standalone CR.
- [x] Assert recovery token/error positions and stable EOF through the shared matrix.
- [x] Cover four BOS encodings and normal/extended headers.
- [x] Keep all cases in lexer/lexer_test.go.
- [ ] Run gofmt and focused tests.
- [ ] Run full tests, Race, configured Fuzz jobs, Vet, and Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: 7f8244a. Plan commit: cc18464e581d0aa493467767a655455800ad0afa. Hosted validation pending.
