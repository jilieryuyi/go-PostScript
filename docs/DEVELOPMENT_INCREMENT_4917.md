# Increment 4917 — harden PDF literal-string escape boundaries

## Change
- The PDF object-reference scanner now explicitly rejects a backslash with no following byte at the end of a literal-string extent.
- A backslash followed by CRLF is consumed as one PDF line-continuation sequence.
- Added a valid CRLF-continuation fixture containing reference-like text inside a literal string, ensuring it cannot synthesize an indirect reference.
- Added a dangling-escape fixture with complete object offsets so the regression exercises the literal-string scanner rather than failing extent preconditions.

## Validation
- The user reported `go test ./... -json -timeout=300s` passed on parent HEAD `cbac8f1f118499f6939c40da81ac7ad256bd5b2e` (2026-12-27), before this increment.
- The new code and regressions have not been executed in this GitHub editing environment.
- Required follow-up on this exact revision: `gofmt`, `go test ./render -run TestValidatePDFObjectReferences -count=1`, and `go test ./... -json -timeout=300s`.

## Next
- Continue auditing PDF literal-string escape handling and object-boundary validation.
- Preserve escaped delimiters, nested literal strings, comments, names, arrays, dictionaries, and stream payload handling.
