# Increment 2009 — Cross-kind copy access precedence

## Scope
Verify source readability and destination writability precedence across Array/Procedure copy directions.

## Cases
- ExecuteOnly Procedure source to ReadOnly Array destination.
- ExecuteOnly Array source to ReadOnly Procedure destination.
- ExecuteOnly Procedure/Array sources with writable opposite-kind destinations.
- ReadOnly destinations take precedence over source-length mismatch in both directions.

## Acceptance criteria
- Error identifies the first applicable access/validation failure.
- Full operand stack remains unchanged after every failure.
- Destination backing storage remains unchanged after every failure.
- Tests stay grouped in vm/vm_test.go; no extra test file.
- No production changes absent a demonstrated defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Implemented; validation pending. Local Go execution is unavailable in this workflow.
