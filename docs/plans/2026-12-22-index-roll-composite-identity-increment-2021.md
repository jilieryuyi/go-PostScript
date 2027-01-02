# Increment 2021 — Composite identity and metadata through index/roll

## Scope
Verify stack selection and rotation preserve complete object representations for composite values.

## Cases
- `index` duplicates an executable array while retaining its backing reference and Executable flag.
- `roll` rotates a mixed array, string, executable name, and procedure sequence.
- Exact stack equality plus explicit backing-reference and procedure-identity assertions.

## Acceptance criteria
- `index` and `roll` preserve composite reference identity and object metadata.
- Rotation order is correct and no object is rewritten.
- Tests remain grouped in `vm/vm_test.go`; no additional test file.
- No production change unless a regression test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Regression test committed; validation pending. Local Go execution is unavailable in this workflow.
