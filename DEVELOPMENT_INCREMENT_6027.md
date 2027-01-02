# Increment 6027 — Exercise shared image color-space normalization

## Change

- Corrected the formatting of the shared image color-space normalization helper introduced in Increment 6026.
- Added table-driven unit coverage for the zero-value RGB compatibility default, supported Gray/RGB values, and unsupported enum boundaries (3 and 255).
- Kept the test in the existing render package test file to avoid unnecessary test-file fragmentation.

## Validation

Local execution is pending:

```sh
go test ./render -run '^(TestNormalizeImageColorSpace|TestVectorBackendsRejectInvalidImageColorSpace)$' -count=1
```

The checked-in root `debug.log` predates this increment and is not validation evidence.
