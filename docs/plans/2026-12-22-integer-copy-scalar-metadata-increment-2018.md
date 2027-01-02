# Increment 2018 — Integer copy scalar object metadata

## Scope
Verify integer-count `copy` preserves the complete representation of scalar PostScript objects, not only their Kind and Value.

## Cases
- Null, Real, Boolean, executable Name, LiteralName, executable ImmediateName, and Mark values.
- Mixed scalar sequence copied as a whole, preserving order and the Executable attribute.

## Acceptance criteria
- The resulting operand stack equals the original scalar sequence followed by an identical duplicate sequence.
- No scalar kind, value, ordering, or Executable metadata is lost.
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
