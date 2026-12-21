# Increment 1824 — Preserve shared EOF after unsuccessful writes

## Goal
Ensure a shared ReadWrite file does not clear an already observed EOF unless a write actually appends bytes.

## Scope
- Add a compact table-driven regression test in the existing `object/object_test.go`.
- Cover zero-byte writes with a host error, zero-byte short writes, and invalid writer counts.
- Verify unsuccessful writes do not make `BytesAvailable` claim data exists and do not cause a subsequent Read to lose stable EOF.
- No production change unless the regression test exposes a defect.

## Progress
- [x] Add `TestReadWriteFileDoesNotClearSharedEOFWithoutSuccessfulWriteBytes`.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, vet, and coverage gates.
- [ ] Inspect and remediate hosted CI results.

Status: test implementation committed in `1ee8c7c`; validation pending.
