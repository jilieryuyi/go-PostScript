# Increment 287 — dictionary access permissions and VM operators

## Goal
Verify that dictionary read/write permissions are enforced consistently through both object APIs and PostScript VM operators, and that rejected operations preserve operands and dictionary contents.

## Audit
- Dictionary.Get rejects ExecuteOnly and NoAccess.
- Dictionary.Put/Delete reject every mode except ReadWrite.
- VM load/store/where/known/undef/get/put delegate to these object-level checks, but operator stack mutation order needs explicit regression coverage.
- readonly/executeonly/noaccess use monotonic access restriction helpers; ensure tests verify the state transition and prevent permission escalation.

## Scope
- Add focused object dictionary tests for ReadWrite, ReadOnly, ExecuteOnly, NoAccess behavior and monotonic restrictions.
- Add VM operator tests for load/known/get read failures and store/undef/put write failures.
- Verify operands and dictionary entries remain unchanged on denied operations.
- Keep tests in existing object/object_test.go and vm/vm_test.go; do not create one-off test files.
- Archive plan, status and log before completion.

## Checklist
- [x] Audit dictionary access API and operator delegation.
- [ ] Add object-level permission matrix and monotonicity tests.
- [ ] Add VM permission-denial and failure-atomicity tests.
- [ ] Fix any implementation inconsistency revealed by tests.
- [ ] Archive status and development log.
- [ ] Inspect CI and attempt local tests when repository checkout is available.

## Validation policy
Do not report tests as passing without actual execution output. CI runner failures do not block implementation.
