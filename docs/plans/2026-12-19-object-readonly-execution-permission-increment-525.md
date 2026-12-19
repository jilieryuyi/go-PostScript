# Increment 525 — ReadOnly composites retain execute permission

## Goal
Correct PostScript access semantics so ReadOnly arrays and strings remain executable while writes stay forbidden. Keep ExecuteOnly executable and NoAccess non-executable.

## Checklist
- [x] Inspect Access, accessCanRestrict, Array.CanExecute, String.CanExecute, and interpreter execution paths.
- [ ] Correct the execute-permission matrix for ReadOnly arrays and strings.
- [ ] Add grouped object-layer permission-matrix and monotonic-restriction tests in existing object/object_test.go.
- [ ] Add VM regressions proving ReadOnly arrays and strings execute, while NoAccess composites do not.
- [ ] Keep tests in existing module test files; do not create one-test files.
- [ ] Run gofmt, go test ./object, go test ./vm, and go test ./... where execution is available; never claim unrun tests passed.
- [ ] Record actual CI status and any environment limitations.
- [ ] Update docs/DEVELOPMENT_STATUS.md and docs/DEVELOPMENT_LOG.md.

## Findings
- PostScript ReadOnly removes write permission but preserves read and execute permission.
- ExecuteOnly preserves execute permission while removing read and write permission.
- NoAccess removes all permissions.
- Current Array.CanExecute and String.CanExecute incorrectly reject ReadOnly.
- Current accessCanRestrict incorrectly treats ReadOnly as non-executable, which also prevents valid monotonic transitions to ReadOnly from executable states.

## Test organization
- Object access matrix and SetAccess transition coverage: existing object/object_test.go.
- Interpreter execution behavior: existing vm/vm_test.go.
- No new test files.

## Validation policy
Local Go commands must be run before being marked passed. CI failures are recorded but do not block the next increment.
