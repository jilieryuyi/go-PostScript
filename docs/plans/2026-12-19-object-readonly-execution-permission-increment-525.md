# Increment 525 — ReadOnly composites retain execute permission

## Goal
Correct PostScript access semantics so ReadOnly arrays and strings remain executable while writes stay forbidden. Keep ExecuteOnly executable and NoAccess non-executable.

## Checklist
- [x] Inspect Access, accessCanRestrict, Array.CanExecute, String.CanExecute, and interpreter execution paths.
- [x] Correct the execute-permission matrix for ReadOnly arrays and strings.
- [x] Add grouped object-layer permission-matrix and monotonic-restriction tests in existing object/object_test.go.
- [x] Add VM regressions proving ReadOnly arrays and strings execute, while NoAccess composites do not.
- [x] Keep tests in existing module test files; do not create one-test files.
- [ ] Run gofmt, go test ./object, go test ./vm, and go test ./... where execution is available; never claim unrun tests passed.
- [x] Record actual CI status and any environment limitations.
- [x] Update docs/DEVELOPMENT_STATUS.md and docs/DEVELOPMENT_LOG.md.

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

## Implementation
- Updated Array.CanExecute and String.CanExecute so ReadOnly preserves execute permission.
- Updated accessCanRestrict so transitions to ReadOnly remain executable and ReadOnly -> ExecuteOnly is a valid further restriction.
- Corrected an existing slice-access test that incorrectly expected a ReadOnly array to reject reads.
- Added a consolidated r/w/x permission matrix and monotonic transition coverage in object/object_test.go.
- Added interpreter-level ReadOnly array/string execution and NoAccess rejection regressions in vm/vm_test.go.
- Commits: 6221a8bb44f180f26a22d2a85f688e0a91e8f61d, cfe50d7666135a7f10520d879840c0ef56412b63, e7c2f43176c24db11d083fe13f829da7186c6825, 81fadf5bd990b2423eb1a71ee126f3c323ad8206, afea3ef083be31cc600397158e27efbc544faf93.
- Local gofmt and Go tests: not executed through the current environment; no local pass is claimed.
- CI: Go CI Run 50416890076, 50416901998, 50416914140, and 50416933996 failed; Runner Diagnostic Run 50416889924, 50416901967, 50416914180, and 50416933941 failed. Job step arrays were empty and log downloads returned BlobNotFound, so the failure cause is unknown. CI failures do not block the next increment.
