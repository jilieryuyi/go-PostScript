# Development Increment 6054 — reject stray PDF dictionary delimiters

## Changes
- Updated the PDF stream dictionary scanner to reject a closing parenthesis outside a literal string.
- Updated the scanner to reject a single closing angle bracket; only the paired `>>` dictionary delimiter is accepted in dictionary context.
- Added malformed-input regression cases for both delimiters while retaining the existing literal-string and dictionary nesting coverage.

## Validation
The root `debug.log` remains historical Increment 6005 output and does not validate this change. Tests have not been executed through the GitHub editing connection.

Focused command:
`go test ./render -run '^TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters$' -count=1`

**Status: PARSER FIX AND REGRESSION TESTS COMMITTED / LOCAL VALIDATION PENDING.**
