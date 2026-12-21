# Increment 1749 — pending input state is inaccessible after Close

## Goal
Verify that wrapper-level pushback and reader availability state cannot leak through the public File API after Close.

## Tasks
- [ ] Add a focused subtest to the existing File.Close lifecycle test group.
- [ ] Read and UnreadByte to establish pending input, and verify BytesAvailable includes it while open.
- [ ] Close the file and verify Read, UnreadByte, and BytesAvailable all reject access.
- [ ] Verify access capabilities report disabled and repeated Close remains a no-op.
- [ ] Update development plan, status, and log.
- [ ] Run formatting, focused/full tests, race, configured fuzz, Vet, coverage gates; monitor CI and fix evidenced failures.

## Constraints
- Directly on main; reuse object/object_test.go, no new test file.
- No production changes unless the regression exposes a defect.

## Acceptance
After Close, pending pushback is inaccessible, availability queries return the closed-file error, CanRead/CanWrite are false, and repeated Close does not reopen or mutate the file.
