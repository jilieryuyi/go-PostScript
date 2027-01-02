# Increment 1927 — Dictionary entry snapshots respect read access

## Goal
Close a public object-model access-control gap: Dictionary.Get rejects reads from ExecuteOnly and NoAccess dictionaries, but Entries previously exposed the complete entry slice without checking access.

## Implementation
- [x] Make Entries return a detached entry snapshot only when the dictionary is readable (ReadWrite or ReadOnly).
- [x] Return nil for nil, ExecuteOnly, and NoAccess dictionaries, preserving the existing no-error method signature.
- [x] Preserve shallow payload semantics and detached entry-slice behavior for readable dictionaries.
- [x] Add a table-driven regression test to existing object/dictionary_test.go.
- [x] Audit VM's Entries call site: forall already checks dictionary access before enumerating.
- [ ] gofmt and focused object/VM tests.
- [ ] Full Go tests, Race, configured Fuzz, Vet, coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Production fix: implemented.
- Regression coverage: implemented.
- Validation: pending; no local Go execution is claimed.
- Production commit: bc3f3e5047b280a0e3255d11beea1385ce0bae12.
- Test commit: 138f30b8163b6030ef69ed2291af7f640d56ca55.
