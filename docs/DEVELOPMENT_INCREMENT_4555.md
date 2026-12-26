# Development increment 4555 — exact miter threshold fixture correction

## Reported failure

The subtest `TestMiterLimitComparisonIsInclusiveAtExactRatio/one_representable_step_below_bevels` observed miter coverage when the configured limit was `1.4142135623730949`.

## Root cause

The original path used diagonal perpendicular segments. Their normalized components were rounded before `affineMiterVector` calculated the ratio, producing `1.414213562373095`, one ULP below `math.Sqrt2` (`1.4142135623730951`). Therefore `math.Nextafter(math.Sqrt2, 0)` equaled the actual computed ratio. The production comparison `ratio <= MiterLimit` correctly retained the miter.

## Correction

- Use axis-aligned perpendicular segments so normalized directions are exactly `(1, 0)` and `(0, -1)`.
- Their normalized miter vector is exactly `(1, 1)`, whose `math.Hypot` is `math.Sqrt2`.
- Sample pixel `(9, 9)`, inside the miter extension and outside the bevel wedge for the revised geometry.
- Keep production rendering code unchanged.

## Validation

```sh
gofmt -w graphics/state_test.go
go test ./graphics -run '^TestMiterLimitComparisonIsInclusiveAtExactRatio$' -count=1
go test ./... -json -timeout=300s
```

Validation is pending; the previous failure is not represented as a passing test.

