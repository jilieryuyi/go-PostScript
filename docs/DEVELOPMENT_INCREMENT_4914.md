# Increment 4914 — reject trailing operands in PDF resource dictionary values

## Change
- Tightened PDF resource dictionary scalar/name/reference value validation. After consuming the expected value, the validator now requires the next significant token to be a valid following dictionary key or the dictionary close.
- Preserved the existing writer-specific brace-delimiter behavior, including its non-empty following-key requirement.
- Added table-driven regression cases for trailing boolean, number, literal string, array, and nested-dictionary operands after the expected font `/Type /Font` value.

## Validation
- The user reported `go test ./... -json -timeout=300s` passed on HEAD `d9f5058f5dd748ae4b7719abad3c3c1cf2f81c70` (2026-12-27), which includes the Increment 4914 code and regression cases.
- `gofmt`, the focused `TestValidatePDFResourceObjectTypes`, and `go vet ./...` remain unverified in this GitHub editing environment.

## Next
- Continue auditing PDF resource dictionary value parsing for malformed trailing operands and token-boundary ambiguities.
- Keep the PDF writer's legitimate serialization forms covered by positive fixtures to avoid rejecting valid output.
