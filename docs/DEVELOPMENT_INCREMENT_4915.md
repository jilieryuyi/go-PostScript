# Increment 4915 — reject overflowing PDF indirect-reference integers

## Change
- The indirect-reference scanner now rejects a candidate ending in the reserved `R` token when either preceding integer operand is malformed or overflows the platform `int` range.
- Added regression fixtures for an overflowing object number and an overflowing generation number.
- Fixture object offsets are derived from the actual serialized bytes rather than hard-coded, so the cases remain stable if their text changes.

## Validation
- The user reported `go test ./... -json -timeout=300s` passed on parent HEAD `d9f5058f5dd748ae4b7719abad3c3c1cf2f81c70` (2026-12-27), before this increment.
- The new code and tests have not been executed in this GitHub editing environment.
- Required follow-up on this exact revision: `gofmt`, `go test ./render -run TestValidatePDFObjectReferences -count=1`, and `go test ./... -json -timeout=300s`.

## Next
- Continue auditing PDF reference-token grammar and malformed object boundaries.
- Preserve valid comments, literal strings, hexadecimal strings, arrays, and stream payload handling.
