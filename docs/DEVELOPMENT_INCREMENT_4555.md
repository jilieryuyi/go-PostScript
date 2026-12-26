# Development increment 4555 — exact miter threshold fixture correction

## Reported failure

The subtest `TestMiterLimitComparisonIsInclusiveAtExactRatio/one_representable_step_below_bevels` observed miter coverage when the configured limit was `1.4142135623730949`.

## Root cause

The first correction fixed that one-ULP mismatch but still sampled a full stroked path. The two stroke legs independently covered the chosen pixel, so the pixel could not distinguish the miter triangle from the bevel triangle.

## Correction

- Use axis-aligned perpendicular segments so normalized directions are exactly `(1, 0)` and `(0, -1)`, giving an exact `sqrt(2)` ratio.
- Invoke `drawJoinAffine` directly on a blank surface instead of stroking the full path; this prevents the two stroke legs from masking the join geometry.
- Sample pixel `(9, 9)`, inside the miter triangle and outside the bevel triangle.
- Keep production rendering code unchanged.

## Validation

```sh
gofmt -w graphics/state_test.go
go test ./graphics -run '^TestMiterLimitComparisonIsInclusiveAtExactRatio$' -count=1
go test ./... -json -timeout=300s
```

The second correction is implemented. Formatting and Go test execution remain pending; no passing result is claimed.

