# Increment 1559 — dictionary copy access and merge behavior

## Goal
Cover dictionary copy permission checks, merge semantics and atomic failure through the VM operator.

## Scope
- ReadOnly source dictionaries remain readable and copyable.
- ExecuteOnly and NoAccess source dictionaries are rejected without operand consumption or destination mutation.
- ReadOnly destination dictionaries reject copying atomically.
- Existing destination keys are replaced while destination-only keys are retained.
- Capacity is checked against the merged unique-key set; failure preserves every destination entry.
- Keep tests in existing vm/vm_test.go.

## Acceptance
- [ ] ReadOnly source copy succeeds.
- [ ] ExecuteOnly/NoAccess source failures are atomic.
- [ ] ReadOnly destination failure is atomic.
- [ ] Merge and replacement semantics are verified.
- [ ] Capacity failure preserves full destination snapshot.
- [ ] Hosted CI result is inspected and recorded.


## Follow-up — Increment 1560
- Added malformed payload, mixed operand-type, and empty dictionary boundary regressions in the existing VM test file.
