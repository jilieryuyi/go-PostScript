# Increment 4918 — cover PDF reference integer parser boundaries

## Change
- Added direct table-driven unit coverage for `parsePDFReferenceIntegerToken`.
- Valid cases cover zero, ordinary positive/negative integers, an explicit plus sign, leading zeroes, and the platform's minimum and maximum `int` values.
- Invalid cases cover empty/sign-only tokens, decimal and non-digit content, embedded signs, leading/trailing whitespace, and positive/negative overflow.
- Integer boundaries are derived from the running architecture, keeping the test portable across 32-bit and 64-bit Go targets.

## Validation
- The user reported `go test ./... -json -timeout=300s` passed on parent HEAD `732fd6a33c0c3aab221a470a1d085d9641983556` (2026-12-27), before this increment.
- The new test has not been executed in this GitHub editing environment.
- Required follow-up on this exact revision: `gofmt`, `go test ./render -run 'TestParsePDFReferenceIntegerToken|TestValidatePDFObjectReferences' -count=1`, and `go test ./... -json -timeout=300s`.

## Next
- Continue validating PDF lexical token boundaries and malformed references.
- Preserve valid signed integer syntax, comments, literal strings, arrays, dictionaries, shared references, cycles, and stream payload handling.
