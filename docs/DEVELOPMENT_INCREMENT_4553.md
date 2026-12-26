# Development increment 4553 — inclusive affine miter-limit boundary

## Scope

Lock down the exact inclusive comparison at the PostScript miter-limit threshold in the raster renderer.

## Changes

- Add a right-angle stroke whose normalized miter ratio is exactly `sqrt(2)`.
- Assert that an equal limit keeps the miter tip.
- Assert that the immediately preceding representable float bevels the join.
- Use a pixel covered by the miter tip but outside the bevel wedge, so the test checks rendered output rather than only helper metadata.

## Validation

The user reported a passing full suite on the preceding revision. This increment was added afterward and has not yet been executed in a Go runtime.

```sh
gofmt -w graphics/state_test.go
go test ./graphics -run '^TestMiterLimitComparisonIsInclusiveAtExactRatio$' -count=1
go test ./... -json -timeout=300s
```

