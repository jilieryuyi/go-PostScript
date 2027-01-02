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
- [x] Add object-level permission matrix and monotonicity tests.
- [x] Add VM permission-denial and failure-atomicity tests.
- [x] Fix access operators to reject nil execution contexts.
- [x] Archive status and development log.
- [x] Inspect CI; runner failures provide no execution evidence.

## Validation policy
Do not report tests as passing without actual execution output. CI runner failures do not block implementation.


## Implementation record
- Added dictionary permission matrix coverage for ReadWrite, ReadOnly, ExecuteOnly and NoAccess, including denied read/write/delete behavior and monotonic permission transitions.
- Added VM operator coverage for load/store/where/known/get/undef/put; rejected operations must preserve operand stack and dictionary entries.
- Hardened readonly/executeonly/noaccess against nil execution contexts.
- Object tests remain in `object/object_test.go`; VM tests remain in `vm/vm_test.go`.
- Access operator implementation commit: `9619ffa1606964301d74dcc9a66b67bedefe3590`.
- Object test commit: `fab9bbedd96524c9a0d7a07a25686b249cc013ce`.
- VM test commit: `cd5394469400506c5f1f6642dc65cf5691be69e2`.
- Test execution and gofmt are not yet verified.


## CI inspection record
- Go CI run `50349608811`, job `155323136292` (`test`): failed with null `steps` and `logs_url`.
- Runner Diagnostic run `50349608731`, job `155323135255`: failed with null `steps` and `logs_url`.
- Both runs correspond to VM test commit `cd5394469400506c5f1f6642dc65cf5691be69e2`. No test or formatting execution is evidenced.
