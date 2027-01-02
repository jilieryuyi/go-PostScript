# Increment 1881 — marker-only scheduling for empty procedures

## Goal
Exercise the minimum-capacity boundary of procedure-scope scheduling when the procedure body is empty.

## Scope
- Add one focused regression to existing `vm/vm_test.go`.
- Use a one-slot execution stack and a valid Repeat marker with remaining count one.
- Verify scheduling commits exactly one marker and no body entries, marker metadata is snapshotted, Pop releases the backing slot, and the stack returns to empty.
- No new test file and no production change unless the test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused test: `go test ./vm -run TestPushProcedureScopeSchedulesEmptyProcedureAsMarkerOnly`
- [ ] Full `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [x] Hosted CI run `50868414704` created for test commit `90f9affb`; current state: queued (no conclusion yet).

## Progress
- [x] Regression added to existing VM test file.
- [x] Test commit: `90f9affb7b6bec5e4a7c60d5eb50ec8285391de6`.
- [ ] Local execution and hosted CI validation pending.
