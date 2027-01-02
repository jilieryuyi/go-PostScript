# Development Plan Update — Increment 6058

- Extend the PDF stream dictionary scanner regression table to cover octal-escaped delimiters and malformed literal-string termination.
- Keep the change scoped to lexical parser tests; preserve existing real EPS/PDF fixtures and sample assets.
- Focused validation: `go test ./render -run '^TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters$' -count=1`.
- Require a fresh user-provided root debug log before marking the increment verified.
