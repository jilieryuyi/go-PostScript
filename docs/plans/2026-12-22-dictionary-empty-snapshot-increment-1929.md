# Increment 1929 — Distinguish empty readable dictionary snapshots

## Goal
Make the Dictionary.Entries contract unambiguous: readable dictionaries return a detached, non-nil snapshot even when empty; ExecuteOnly and NoAccess dictionaries continue to return nil.

## Findings and changes
- [x] Audited the public Array, String, and Dictionary access/snapshot APIs and their VM consumers.
- [x] Found that append([]Entry(nil), empty...) returned nil for a readable empty dictionary, making it indistinguishable from the documented denied-read result.
- [x] Changed Entries to allocate and copy the result, preserving a non-nil empty snapshot for readable dictionaries.
- [x] Added a regression test for empty ReadWrite and restricted dictionaries in existing object/dictionary_test.go.
- [x] Kept the change in the existing object package files; no new test file.
- [ ] gofmt and focused object tests.
- [ ] Full Go tests, Race, configured Fuzz, Vet, coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Implementation: 100%.
- Validation: pending; no local Go execution is claimed.
- Test commit: b085c827761596d2b911a455f4ecdb15fe9b326f.
- Production commit: 05f114dff3910f8fabe13502abd23dad1847bd6f.
