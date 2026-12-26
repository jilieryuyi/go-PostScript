# Development increment 4552 — affine miter scale invariance

## Scope

Strengthen numerical regression coverage for the shared affine miter-vector calculation after the degenerate and near-reversal cases.

## Changes

- Extend the existing graphics state test file; do not create a one-purpose test file.
- Verify that the normalized miter vector and ratio remain invariant for equal and unequal segment lengths.
- Exercise very small (`1e-150`) and very large (`1e150`) finite coordinate scales.
- Keep production geometry unchanged: the increment is a targeted test-only hardening step.

## Validation

Not run in the GitHub editing environment; no Go runtime is exposed by the connected repository tools.

Run locally:

```sh
gofmt -w graphics/state_test.go
go test ./graphics -run '^TestAffineMiterVector(IsInvariantToSegmentScale|DegenerateAndNearReversal)$' -count=1
go test ./... -json -timeout=300s
go vet ./...
```

The user-reported full-suite pass on the preceding revision is not treated as validation of this newly added test.
