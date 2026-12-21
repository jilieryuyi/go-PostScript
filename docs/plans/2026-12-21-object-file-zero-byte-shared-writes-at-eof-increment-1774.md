# Increment 1774 — zero-byte writes at shared EOF

## Goal
Lock down the shared File endpoint state when a Write does not append any bytes after EOF has already been observed.

## Coverage
- A non-empty Write returns n=0, err=nil from the endpoint. File.Write normalizes this to io.ErrShortWrite and must not clear observed EOF.
- Write(nil) returns 0, nil and must not clear observed EOF.
- BytesAvailable remains -1 and subsequent Read remains io.EOF in both cases.
- Both subtests live in object/object_test.go alongside shared endpoint state-transition tests.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## CI
- Source commit: 49341151be25604ebcc62bed6b21ac808a643365.
- Go CI #5137 / run 50834112637 is queued. Previous runs #5131–#5136 were also queued at latest inspection; reconcile actual outcomes and repair any failures.

## File organization
- Reuse object/object_test.go; do not create another test file for these adjacent state-machine cases.
