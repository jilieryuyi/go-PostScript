# Development increment 4558 — page-trailer bounds with non-sequential page ordinals

## Scope

Verify that deferred page-level bounds are associated with the current page declaration, not inferred from its numeric ordinal.

## Regression coverage

- Three page declarations appear with ordinals `3, 1, 2`.
- Each page declares `PageBoundingBox` and `PageHiResBoundingBox` as `(atend)`.
- Each page trailer supplies unique integer and fractional HiRes bounds.
- Assertions preserve declaration-order `PageDetails`, original ordinals, and the correct `PageBoundsAt(index)` for every page.

## Validation

```sh
gofmt -w document/document_test.go
go test ./document -run '^TestParseDSCPageTrailerBoundsFollowDeclarationOrderNotOrdinal$' -count=1
go test ./... -json -timeout=300s
```

The user subsequently reported `go test ./... -json -timeout=300s` passing with this regression included. Increment 4558 is complete based on that reported validation.

