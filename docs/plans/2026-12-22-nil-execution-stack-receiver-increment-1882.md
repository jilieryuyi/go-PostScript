# Increment 1882 — nil execution stack receiver contract

## Goal
Lock down the nil-receiver behavior of execution-stack methods and the bulk scheduling helper.

## Scope
- Add one focused regression to existing `vm/vm_test.go`.
- Verify Len, Push, Pop, Clear, procedure-scope scheduling, marker lookup/removal, and batch scheduling are safe on a nil receiver.
- Assert the documented zero/false results and error classes without relying on panic behavior.
- No new test file and no production change unless the test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused test: `go test ./vm -run TestExecutionStackNilReceiverOperations`
- [ ] Full `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [x] Hosted CI run `50868675485` created for test commit `45a550b1`; current state: queued (no conclusion yet).

## Progress
- [x] Regression added to existing VM test file.
- [x] Test commit: `45a550b15e4c3a077e3de4e8c81095ed2a272254`.
- [ ] Local execution and hosted CI validation pending.
