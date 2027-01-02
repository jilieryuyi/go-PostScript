# Increment 4916 — reject unmatched PDF literal-string closers

## Change
- The PDF indirect-reference scanner now rejects a closing parenthesis encountered outside a literal string.
- Added a regression fixture where a dictionary contains an unmatched `)` before an otherwise valid reference.
- The regression expects the object-reference validation stage to reject the malformed object.

## Validation
- The user reported `go test ./... -json -timeout=300s` passed on parent HEAD `7a2242e6afe9312bb8704f8ccf55abd597e75b6e` (2026-12-27), before this increment.
- The new code and regression have not been executed in this GitHub editing environment.
- Required follow-up on this exact revision: `gofmt`, `go test ./render -run TestValidatePDFObjectReferences -count=1`, and `go test ./... -json -timeout=300s`.

## Next
- Continue checking PDF lexical delimiter symmetry and malformed nested object boundaries.
- Preserve valid escaped literal strings, comments, names, arrays, dictionaries, and stream data.
