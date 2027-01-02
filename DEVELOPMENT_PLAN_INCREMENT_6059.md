# Development Plan Update — Increment 6059

- Enforce the PDF stream EOL delimiter between the exact /Length payload and the endstream keyword.
- Add regression coverage for all PDF EOL forms, missing EOL, endstream token suffixes, trailing garbage, and permitted trailing comments.
- Preserve the /Length payload boundary: the delimiter EOL is not included in the declared stream length.
- Focused validation: `go test ./render -run '^(TestPDFColorSpaceLookupStreamBoundaries|TestPDFColorSpaceLookupStreamEndstreamBoundaries)$' -count=1`.
- Require fresh local test output before marking the change verified.

Validation review also checks that regression fixtures contain actual EOL bytes and that context cancellation during trailing-trivia scanning is propagated.
