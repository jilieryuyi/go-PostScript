# Increment 1917 — Panic rollback after dictionary backing-slice replacement

## Goal
Verify that Execute restores dictionary-stack entries and permanent dictionary metadata when an extension callback replaces the stack's backing slice entirely before panicking.

## Coverage
- [x] Replace the dictionary stack's values with a separately allocated one-entry slice.
- [x] Corrupt SystemDictionary, UserDictionary, and userDictionaryIdentity before panic.
- [x] Verify original stack identity, depth, entry order, and Current are restored.
- [x] Verify execution resources are released and interpreter reuse succeeds.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Regression coverage implementation: 100%.
- Production logic change: not required; the existing transaction snapshot restores entries independently of the callback's replacement backing slice.
- Validation: pending; no local test execution is claimed.
- Test commit: `bdb513ab747d9ea0dbf01d76da2b2736e08dfd12`.
- Plan and preservation commit: `5e7898d9e6806bab78006e6a514b81ca5dece29e`.
