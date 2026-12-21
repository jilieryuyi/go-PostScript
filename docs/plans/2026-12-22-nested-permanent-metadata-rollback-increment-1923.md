# Increment 1923 — Nested panic restores inner permanent dictionary metadata

## Goal
Exercise cross-context rollback when a nested interpreter callback corrupts its own permanent dictionary metadata and replaces its dictionary-stack backing slice before panicking.

## Coverage
- [x] Outer execution has an active temporary dictionary scope and stable permanent dictionary identities.
- [x] Inner execution corrupts systemdict, userdict, user-dictionary identity, and dictionary-stack backing storage, then panics.
- [x] Inner Execute restores its dictionary-stack identity, entries, and permanent metadata.
- [x] Outer permanent metadata and active temporary scope remain unchanged and usable.
- [x] Both interpreters release execution resources; inner interpreter remains reusable.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Regression coverage implementation: 100%.
- Production code change: none; existing rollback paths are being tested in nested independent-context conditions.
- Validation: pending; no local test execution is claimed.
- Test commit: `14c4ccba0e730515448aaf96f328786571b5a09a`.
