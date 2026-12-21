# Increment 1887 — stopped-scope unwind releases pending references

## Goal
Verify that `stop`-style removal of a stopped execution scope releases references held by discarded pending work without disturbing work below the scope.

## Scope
- Add one focused regression to the existing `vm/vm_test.go` execution-stack test group.
- Schedule an outer pending item, then a stopped marker with reference-bearing procedure children.
- Remove through the stopped marker and verify the outer item remains.
- Verify all backing slots are zero after the outer item is consumed.
- No production change unless the regression reveals a defect.

## Validation
- [ ] `gofmt`
- [ ] `go test ./vm -run TestExecutionStackStoppedUnwindReleasesPendingReferences`
- [ ] `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser coverage gates
- [ ] Hosted CI terminal success

## Progress
- [x] Regression added to existing VM test file.
- [x] No additional test file or production change.
- [ ] Local and hosted validation pending.
