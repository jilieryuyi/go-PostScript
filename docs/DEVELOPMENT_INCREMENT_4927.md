# Increment 4927 — repair malformed PDF whitespace rune literals

## Reported failure
The user supplied a compile-stage failure from Increment 4926:
`render/pdf.go:747:30` and `render/pdf.go:748:16`: more than one character in rune literal.

## Root cause
The four PDF whitespace rune literals in the inline-image hexadecimal-string validator were emitted with doubled backslashes, so Go parsed them as multi-character rune literals.

## Change
Corrected the literals to the standard Go escapes for tab, line feed, form feed, and carriage return. The validation policy and Increment 4926's stricter `EI` token boundary are otherwise unchanged.

## Validation
- Fix committed to remote `main`.
- User's failure is the validation result for the previous revision, not this fix.
- Required on this exact revision: `gofmt -w render/pdf.go render/render_test.go`, focused inline-image tests, `go test ./... -json -timeout=300s`, and `go vet ./...`.
- **Status: SOURCE PATCHED / REMOTE REVIEW PENDING / VALIDATION PENDING.**

## Next
Run the focused tests and full suite on the corrected revision; then continue hardening inline-image parsing only after compilation and regressions are verified.
