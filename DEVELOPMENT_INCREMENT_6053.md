# Development Increment 6053 — cover array nesting in PDF stream dictionary scanning

## Changes
- Extended the PDF stream-keyword scanner regression table with a valid array containing a nested dictionary.
- Added malformed cases for an unmatched array close and an unterminated array.
- Kept the existing fake dictionary-close case, so the tests distinguish valid nested structure from premature outer-dictionary termination.

## Validation
The root `debug.log` is still historical Increment 6005 output and does not validate this change. Tests have not been executed through the GitHub editing connection.

Focused command:
`go test ./render -run '^TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters$' -count=1`

**Status: REGRESSION TESTS COMMITTED / LOCAL VALIDATION PENDING.**
