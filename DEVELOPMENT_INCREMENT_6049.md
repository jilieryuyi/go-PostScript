# Development Increment 6049 — Lexical PDF lookup stream boundary

## Changes
- Replaced the lookup-stream decoder's raw `bytes.Index(">>")` and `bytes.Index("stream")` searches with a lexical scanner.
- The scanner balances nested dictionaries and skips comments, nested literal strings (including escaped characters), and hexadecimal strings before accepting the outer dictionary terminator and following `stream` keyword.
- Added regressions for nested dictionaries, comment text, literal-string text, hexadecimal-string text, and an unterminated outer dictionary.

## Validation
The repository root `debug.log` remains an Increment 6005 log and is stale. This GitHub editing connection cannot execute Go tests; no local pass is claimed.

Focused command:
`go test ./render -run '^(TestPDFColorSpaceLookupStreamBoundaries|TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters)$' -count=1`

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
