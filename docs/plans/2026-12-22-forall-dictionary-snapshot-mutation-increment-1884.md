# Increment 1884 — forall dictionary mutation snapshot

## Goal
Verify that `forall` iterates a detached dictionary key/value snapshot even when its procedure mutates the source dictionary during iteration.

## Scope
- Add one regression to the existing `vm/vm_test.go`.
- Start with two dictionary entries; overwrite one value from the procedure.
- Assert the iteration output retains both original key/value pairs and the source dictionary reflects the mutation.
- Reuse the existing VM test file; no production change unless the test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused test: `go test ./vm -run TestForallUsesDictionarySnapshotWhenProcedureMutatesSourceDictionary`
- [ ] Full `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [x] Hosted CI run `50869200697` created for test commit `76fa4342`; current state: queued (no conclusion yet).

## Progress
- [x] Regression added to existing VM test file.
- [x] Test commit: `76fa43428bcd0f786aae9e1fa12d9567fa387dfd`; final spacing-only follow-up: `80cf743523dd54799ffa1282b66c0bde099ab60d`.
- [ ] Local execution and hosted CI validation pending.
