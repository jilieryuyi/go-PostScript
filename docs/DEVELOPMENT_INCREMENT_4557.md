# Development increment 4557 — page-trailer bounds across DSC line endings

## Scope

Extend the page-trailer deferred-bounds parser coverage to all supported DSC line endings.

## Regression coverage

- LF, CR-only, and CRLF line endings.
- Page-level `%%PageBoundingBox: (atend)` and `%%PageHiResBoundingBox: (atend)` declarations.
- Distinct integer and fractional HiRes values supplied after `%%PageTrailer`.
- Correct page-local stored values and effective `PageBoundsAt(0)` result.

## Validation

```sh
gofmt -w document/document_test.go
go test ./document -run '^TestParseDSCPageTrailerAtEndBoundingBoxesAcrossLineEndings$' -count=1
go test ./... -json -timeout=300s
```

Validation is pending. The user's preceding full-suite pass predates this new regression.

