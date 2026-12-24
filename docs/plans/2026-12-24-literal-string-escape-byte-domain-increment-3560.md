# Increment 3560 — Literal-string escape byte-domain and octal audit

## Goal
Strengthen the PLRM Third Edition §3.2 parenthesized literal-string escape evidence without expanding the repository's test-file count.

## Scope
- Every possible byte immediately following a backslash.
- Named escapes (n, r, t, b, f).
- Escaped parentheses and backslash.
- Octal escapes with one, two, and three digits, including the byte-width boundary and fourth-digit termination.
- Unknown escapes, which discard the backslash and preserve the following byte.
- Physical LF, CR, and CRLF line continuation and following-token source positions.

## Implementation
- Extend the existing lexer/lexer_test.go only.
- Add a 256-value table/domain loop checking decoded bytes, token text/span, and EOF.
- Add focused octal width/value and continuation-position assertions.
- Do not change production code unless a concrete PLRM discrepancy is reproduced.

## Acceptance
- [x] Static audit of scanString.
- [x] Exhaustive 256-byte escape-follower matrix added.
- [x] Octal 1/2/3 digit and fourth-digit boundary cases added.
- [x] LF/CR/CRLF continuation position cases added.
- [x] Existing Lexer test file reused; no new test file.
- [ ] User-reported go test ./... -count=1 -v -timeout 300s passes.
- [x] CI results explicitly ignored.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / LOCAL VALIDATION PENDING.

## Next
Continue PLRM §3.2 lexical inventory with escape interactions, nested strings, and source-position boundaries. Prioritize confirmed conformance gaps over synthetic test-volume growth.
