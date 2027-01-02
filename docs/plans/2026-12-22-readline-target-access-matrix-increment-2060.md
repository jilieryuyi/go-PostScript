# Increment 2060 — readline target access matrix

## Scope
Complete writable-target access coverage for the readline file operator.

## Work and acceptance
- [x] Audit readline destination validation and confirm it checks writability before consuming input.
- [x] Add a grouped ReadWrite, ReadOnly, ExecuteOnly, and NoAccess target matrix.
- [x] Verify ReadWrite returns the line substring and true terminator flag while updating shared backing storage.
- [x] Verify restricted targets preserve operands, destination bytes/access mode, and the first unread input byte.
- [x] Extend the existing TestReadLineOperatorTerminatorsAndBoundaries group in vm/vm_test.go; no new test file or production change.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
Added the access-mode matrix to vm/vm_test.go in commit f2f97606a8c48741ea210ab8f3e6d06e40d64e78. The test verifies both successful line extraction and failure atomicity before any input byte is consumed.

## Status
Test authoring committed on main in f2f9760; formatting follow-up committed in 4a7bf1dad1117d06dc7b195b444a3d6b5671c2cb. Runtime validation and hosted CI acceptance pending. No test pass is claimed.
