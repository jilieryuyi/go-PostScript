# Development increment 4560 — descending DSC page order preserves declaration order

## Scope

Ensure `%%PageOrder: Descend` is retained as metadata without reordering page records or misaligning page-local bounds.

## Regression coverage

- Three pages are declared in source order with ordinals `3, 2, 1`.
- `%%PageOrder: Descend` and `%%Pages: 3` are present.
- Each page has a distinct `%%PageBoundingBox`.
- Assertions verify the page-order metadata, source-order ordinals, and `PageBoundsAt(index)` values.

## Validation

```sh
gofmt -w document/document_test.go
go test ./document -run '^TestParseDSCDescendingPageOrderPreservesDeclarationOrderAndBounds$' -count=1
go test ./... -json -timeout=300s
```

Validation is pending. The user's preceding full-suite pass predates this new regression.
