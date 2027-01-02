# Increment 4919 — honor PDF delimiter grammar for braces

## Change
- Removed `{` and `}` from both `pdfContentTokensContext` and the indirect-reference scanner delimiter predicates, keeping tokenization consistent with PDF lexical grammar.
- Removed their special-case handling as scanner boundaries. Square brackets remain the array delimiters; braces now stay inside regular PDF tokens.
- Added two malformed indirect-reference fixtures: one with a brace embedded in the object-number operand and one with a brace between the two numeric operands. Both must be rejected rather than silently losing token context at a non-delimiter.

## Validation
- The user reported `go test ./... -json -timeout=300s` passed on parent HEAD `81e6a369121200b974b18695c535094ceae0777c` (2026-12-27), before this increment.
- The code and regression tests have not been executed in this GitHub editing environment.
- Required follow-up on this exact revision: `gofmt`, `go test ./render -run TestValidatePDFObjectReferences -count=1`, and `go test ./... -json -timeout=300s`.

## Next
- Continue auditing token boundaries against PDF lexical grammar.
- Preserve comments, names, literal/hex strings, arrays, dictionaries, references, and stream-payload isolation.
