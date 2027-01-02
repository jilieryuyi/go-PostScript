# Increment 2059 — read-string target access matrix

## Scope
Complete writable-target access coverage for the paired readstring and readhexstring operators.

## Work and acceptance
- [x] Audit both operators: they require a writable ReadWrite destination and validate access before reading input.
- [x] Add one grouped table-driven matrix for both operators across ReadWrite, ReadOnly, ExecuteOnly, and NoAccess.
- [x] Verify successful reads return the expected substring and true completion flag, and update the shared backing string.
- [x] Verify rejected access modes preserve the complete operand stack, destination bytes/access mode, and unread input.
- [x] Reuse the existing TestReadStringOperatorFullPartialAndValidation group in vm/vm_test.go; no new test file or production change.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
Added the grouped access matrix to vm/vm_test.go in commit 70c174f363a16b4d262904b371b6e837a2518b4e. Both read operators are exercised for all four string access modes. The ReadWrite case checks decoded content, returned substring, and completion flag; restricted modes check failure atomicity and prove the input stream was not consumed.

## Status
Test authoring committed on main in 70c174f; formatting follow-up committed in faacc89885f668f6e293c920dafcf0b9a53d1e03. Runtime validation and hosted CI acceptance pending. No test pass is claimed.
