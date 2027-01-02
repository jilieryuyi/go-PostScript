# Increment 1893 — Nested dictionary-stack replacement rollback isolation

## Goal
Verify that a nested interpreter's DictionaryStack identity and permanent dictionary metadata integrity failure is rolled back locally and does not affect an outer interpreter using an independent context.

## Scope
- Two interpreters share one operator registry but own separate execution contexts.
- The nested operator installs a replacement DictionaryStack and mutates SystemDictionary/UserDictionary pointers.
- Nested Execute must reject the replacement and restore its original dictionary stack and permanent metadata.
- The outer callback handles the nested error and completes its own program.
- Reuse `vm/vm_test.go`; no production change unless a defect is exposed.

## Validation
- [ ] `gofmt`
- [ ] `go test ./vm -run TestNestedIndependentContextDictionaryStackReplacementRollbackIsIsolated`
- [ ] `go test ./...`
- [ ] Race, configured Fuzz, Vet, coverage gates
- [ ] Hosted CI terminal success

## Progress
- [x] Regression added to existing VM test file.
- [x] No new test file or production change.
- [ ] Local and hosted validation pending.
