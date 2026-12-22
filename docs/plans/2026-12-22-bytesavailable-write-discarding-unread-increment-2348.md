# Increment 2348 — BytesAvailable after WriteDiscardingUnread

## Goal
Verify that BytesAvailable reflects the exact readable count after WriteDiscardingUnread decides whether to preserve or discard wrapper-level pushback.

## Scope
- Module: object.
- Extend the existing table-driven TestFileWriteDiscardingUnreadPreservesPushbackUntilBytesCommit in object/object_test.go.
- No production change unless a concrete defect is exposed.
- Ignore CI outcomes.

## Coverage
- Zero-byte write with an error: retain pushback and count it.
- Zero-byte write without an error (short write): retain pushback and count it.
- Partial commit with and without writer error: discard pushback after at least one byte commits.
- Full commit: count remaining source plus committed output.
- Invalid writer count: preserve pushback and do not count uncommitted output.
- Expected availability is derived from the remaining source byte, committed output, and retained pushback.

## Status
- [x] Regression assertions added to the existing object test.
- [x] Static review of all table cases and expected counts completed.
- [x] Development plan, status, and log updated.
- [ ] Focused test execution pending.
- [ ] go test ./object -count=1 pending.
- [ ] go test ./... -count=1 -v -timeout 10s pending.

## Validation limitation
The connected GitHub repository interface can inspect and update files but has no local Go shell. No runtime test pass is claimed. CI outcomes are ignored.

## Commit
4bf432c4aede05cfd5ec427de5338515875cda6e
