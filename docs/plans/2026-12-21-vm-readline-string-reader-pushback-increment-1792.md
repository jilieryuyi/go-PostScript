# Increment 1792 — share readline bare-CR pushback with string readers

## Goal
Verify that bytes pushed back by readline's bare-CR lookahead are visible to readstring and readhexstring on the same File stream.

## Scope
- Extend vm/vm_test.go with one table-driven test for both string-reading operators.
- For readstring, verify the pushed-back first byte begins the returned string.
- For readhexstring, verify the pushed-back first hex nibble combines with the following nibble.
- Verify trailing data is preserved, deferred EOF is not observed prematurely, and the file closes exactly once when a later read observes EOF.
- Reuse existing chunked reader and counting closer; no new test file/helper or production change.

## Progress
- [x] Audited readline pushback and readstring/readhexstring shared File read paths.
- [x] Added table-driven cross-operator coverage for readstring and readhexstring.
- [x] Asserted returned data, trailing-space preservation, deferred EOF lifecycle, and exactly-once close.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and repair evidenced failures.

Status: regression coverage committed; validation pending.
Source commits: 697f9a77dfdcb85223199d6a6285fbf64ddb1f47, 3ce36b246bb222807b08df85f24a5a588faf14fe.
