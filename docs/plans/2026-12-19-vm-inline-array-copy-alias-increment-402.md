# Increment 402 — VM inline Array copy 别名与失败原子性

## Goal
Cover the legacy `Object.Children` array representation in `copy`, complementing the existing `*object.Array` slice-view tests.

## Audit findings
- `runtimeArray` snapshots both managed `*object.Array` values and inline `Children` values.
- Managed arrays enforce source readability and destination ReadWrite access; inline arrays have no separate access metadata.
- Destination length is checked before writes; after validation, built-in slice copy cannot fail midway.
- Existing overlap tests cover managed slices, but inline Children aliasing and short-destination atomicity were not explicitly locked down.

## Scope
- Add forward/backward overlapping inline-Children tests in the existing array-copy test function.
- Add inline Children short-destination failure test asserting destination and operands remain unchanged.
- No production change unless tests expose a defect; no new test file.
- Update plan, status, and log.

## Checklist
- [x] Inspect runtimeArray representations and existing managed-array coverage.
- [x] Add forward/backward inline Children overlap regression tests; the implementation snapshots source values before writing.
- [ ] Add inline Children short-destination atomicity regression test.
- [x] Update plan, status, and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; record actual execution.
- [x] Inspect push CI: Runner Diagnostic run 50386633086 and Go CI run 50386633072 failed with `steps=null`; no validation steps ran. Classified as recurring CI/Runner infrastructure failure.
