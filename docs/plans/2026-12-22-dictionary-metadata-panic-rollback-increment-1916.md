# Increment 1916 — Restore dictionary entries and permanent metadata after panic

## Goal
Exercise one panic-cleanup transaction in which a registered extension callback corrupts dictionary-stack membership and all permanent dictionary metadata before panicking.

## Coverage
- [x] Replace a permanent dictionary-stack entry and truncate the live stack in one callback.
- [x] Corrupt SystemDictionary, UserDictionary, and userDictionaryIdentity before panic.
- [x] Verify dictionary-stack identity, depth, entry order, and original backing entries are restored.
- [x] Verify permanent metadata and Current resolve to the original dictionaries.
- [x] Verify execution resources are released and interpreter reuse succeeds.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Regression coverage implementation: 100%.
- Production logic change: not required; the increment combines dictionary-entry and permanent-metadata corruption in the existing panic rollback path.
- Validation: pending; no local test execution is claimed.
- Test commit: `57b3e33edd26c5c750b454f37d109167dabcacf0`.
