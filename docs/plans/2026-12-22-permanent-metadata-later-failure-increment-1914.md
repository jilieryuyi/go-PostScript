# Increment 1914 — Restore permanent dictionary metadata after later failure

## Goal
Cover the combined failure path where an extension callback corrupts permanent dictionary metadata and a later program object raises an ordinary execution error.

## Coverage
- [x] Mutate SystemDictionary, UserDictionary, and userDictionaryIdentity from a registered callback.
- [x] Trigger an undefined-name error after the callback returns successfully.
- [x] Verify all permanent metadata pointers are restored.
- [x] Verify dictionary-stack depth, identity, order, and Current are restored.
- [x] Verify execution resources are released and the interpreter remains reusable.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Regression coverage implementation: 100%.
- Production logic change: not required; this increment covers the interaction between existing metadata-integrity cleanup and ordinary execution rollback.
- Validation: pending; no local test execution is claimed.
- Test commit: `8a54ee04821cdb37a10163408b16aeb78afe07d1`.
