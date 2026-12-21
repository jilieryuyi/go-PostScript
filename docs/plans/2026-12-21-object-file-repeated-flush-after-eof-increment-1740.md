# Increment 1740 — repeated input Flush after observed EOF

## Goal
Verify that input-side flushfile remains idempotent after EOF has already been observed and never consults a one-shot/non-conforming reader again.

## Tasks
- [x] Reuse the existing scripted sequenceFileReader and File Flush test group.
- [x] Add a regression with EOF followed by deliberately unexpected data.
- [ ] Assert repeated Flush calls succeed, BytesAvailable remains -1, and subsequent Read remains EOF.
- [ ] Run gofmt and focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI for all main-branch commits and fix evidenced failures without stopping implementation.

## Constraints
- Keep the regression in object/object_test.go; do not add a new test file.
- No production change unless the regression exposes a defect.
- Continue directly on main.

## Acceptance
A previously observed EOF remains stable across repeated input Flush calls; the scripted post-EOF data is never consumed, and the file remains open.
