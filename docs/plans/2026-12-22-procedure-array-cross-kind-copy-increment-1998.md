# Increment 1998 — Cross-kind Procedure/Array alias copy

## Scope
Verify overlapping copy semantics when one operand is a Procedure and the other is an Array view over the same backing storage.

## Findings
Existing tests already covered overlapping Array views and overlapping Procedure interval views. The missing case was cross-kind aliasing: a Procedure's child slice overlapping an Array view that shares the Procedure identity's access state.

## Changes
- Added TestProcedureAndArrayViewCopyCrossKindAliasing to vm/vm_test.go.
- Covered a Procedure source copied into an overlapping Array-view destination.
- Covered an Array-view source copied into a Procedure destination.
- Asserted stable source-snapshot results in shared backing storage.
- Asserted destination kind and exact Procedure identity semantics.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

No production change was justified. Related coverage remains consolidated in vm/vm_test.go.
