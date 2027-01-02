# Increment 1880 — execution stack Clear releases pending references

## Goal
Lock down the execution stack's reference-release guarantee when Clear discards pending executable objects and control markers.

## Scope
- Add one focused regression beside existing execution stack tests in `vm/vm_test.go`.
- Populate live stack slots with a string payload, procedure children, and a repeat marker that retains a snapshot value.
- Inspect the original backing slots after Clear and require every formerly live slot to contain the zero object.
- Verify stack capacity remains reusable and a subsequent Push/Pop succeeds.
- No new test file and no production change unless the test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused test: `go test ./vm -run TestExecutionStackClearReleasesPendingObjectsAndControlMarkers`
- [ ] Full `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [x] Hosted Go CI run `50868050957` created for test commit `7eda8549`; its current job state is recorded in the development log.

## Progress
- [x] Regression added to the existing VM test file.
- [x] Test commit: `7eda854938b37fb8b68eb22fa46129705852c1ec`.
- [ ] Local execution and hosted CI validation pending.
