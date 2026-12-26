# Development increment 4559 — conflicting duplicate page-trailer bounds

## Scope

Make the parser's duplicate-bound consistency rule explicit for values supplied in page trailers.

## Regression coverage

- A page declares integer and HiRes bounds as `(atend)`.
- Identical repeated integer and HiRes values in `%%PageTrailer` are accepted.
- Conflicting repeated integer values are rejected with `ErrInvalidDSC`.
- Conflicting repeated HiRes values are rejected with `ErrInvalidDSC`.

## Validation

```sh
gofmt -w document/document_test.go
go test ./document -run '^TestParseDSCPageTrailerBoundsRejectConflictingDuplicates$' -count=1
go test ./... -json -timeout=300s
```

The user subsequently reported `go test ./... -json -timeout=300s` passing with this regression included. Increment 4559 is complete based on that reported validation.
