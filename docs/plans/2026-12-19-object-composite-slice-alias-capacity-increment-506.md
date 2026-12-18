# Increment 506 — composite Slice aliasing and capacity isolation

## Goal
Verify nested Array/String slice views preserve intended backing-storage sharing while restricting view capacity so append cannot overwrite elements outside the selected interval.

## Checklist
- [x] Inspect Array.Slice and String.Slice implementations; both use full-slice expressions to cap capacity.
- [x] Inspect existing object-layer Slice boundary/access tests.
- [x] Add nested Array view mutation and append-detachment coverage.
- [x] Add nested String view mutation and append-detachment coverage.
- [x] Add empty-view append isolation coverage for both composite types.
- [x] Reuse object/object_test.go; no additional test file.
- [ ] Run gofmt on object/object_test.go.
- [ ] Run go test ./object.
- [ ] Run go test ./vm.
- [ ] Run go test ./....

## Expected semantics
Slice views share writes within their selected interval. Their capacity equals their length, so append must allocate detached storage and must not overwrite adjacent parent elements. Nested views preserve sharing within the nested interval. Empty views must not expose spare parent capacity.

## Validation policy
Do not claim tests passed unless commands execute. CI failures do not block development; record only observed workflow metadata and never infer a root cause from missing logs.

## Current verification
- Source inspection confirms both Slice implementations use a full-slice expression: values[start:end:end] and bytes[start:end:end].
- Local formatting and Go tests have not yet been executed.
- CI for test commit 8bb47c9d3c0c235a8a83013241017f59df4b2e5e: Go CI Run 50412920209 and Runner Diagnostic Run 50412920130 both failed. Their job records expose steps=null and logs_url=null; root cause is unknown.
