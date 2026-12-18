# Increment 389 — VM 字典 copy 容量失败原子性

## Goal
Lock down dictionary `copy` failure semantics at the VM operator boundary when merging source entries with destination-only entries would exceed destination capacity.

## Audit
- `operatorCopy` peeks both operands and calls `Dictionary.CopyFrom` before consuming either operand.
- `CopyFrom` builds a candidate entry slice and checks final capacity before assigning it to the destination.
- Existing tests cover access failures and successful alias replacement; an explicit VM-level capacity-overflow assertion for both operand stack and destination snapshot is valuable.

## Scope
- Add one focused test to existing `vm/vm_test.go`; no new test file.
- Arrange one overlapping key and one source-only key while destination already contains a destination-only key, so the merged result exceeds capacity.
- Assert the operator errors, both operands remain byte-for-byte-equivalent at the Object-slice level, and destination entries/values remain unchanged.
- No production changes unless the test exposes a defect.

## Checklist
- [x] Inspect current main and existing dictionary copy/access/capacity tests.
- [x] Add VM-level capacity-overflow atomicity test in existing vm/vm_test.go.
- [x] Assert source-only key is not partially inserted and overlapping destination value is not overwritten.
- [x] Assert destination entry snapshot and operand stack remain unchanged after failure.
- [x] Keep tests consolidated; no new test file and no production code changes.
- [ ] Run gofmt, focused VM tests, and go test ./...; execution unavailable through current GitHub operations, validation remains unverified.
- [x] Update cumulative plan, status, log, and standalone plan archive.
- [ ] Inspect push CI; CI/runner failures are non-blocking.

## Validation targets
- Copy fails when the merged dictionary would exceed capacity.
- Destination entries remain identical to their pre-operation snapshot.
- The original destination value for an overlapping key remains intact.
- No source-only entry leaks into destination.
- Both copy operands remain on the operand stack after failure.
