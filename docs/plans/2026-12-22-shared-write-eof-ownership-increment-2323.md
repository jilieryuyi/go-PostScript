# Increment 2323 — Shared write EOF-ownership epoch transitions

## Goal
Lock down EOF-origin metadata behavior around writes to shared ReadWrite endpoints.

## Findings
The implementation intentionally starts a fresh EOF ownership epoch only after a shared write commits at least one byte. A zero-progress failed write must preserve the current EOF epoch. Existing tests checked stream visibility and EOF return values, but did not directly assert ownership metadata for both sides of this boundary.

## Changes
- Extend TestReadWriteFileSharedWriteReopensEOFForCommittedBytesWithError to mark the previous EOF owner and assert committed bytes (including partial writes and writes returning an error) clear stale EOF ownership.
- Extend the existing zero-progress shared-write retry subtest to assert a failed zero-byte write preserves observed EOF and its owner, while a later successful retry clears the old ownership epoch.
- Keep tests in object/object_test.go; no new test file and no production change.

## Validation
- [x] Regression assertions added and reviewed against File.write.
- [ ] Run focused shared ReadWrite tests, object package tests, and full Go suite locally.
- CI results are intentionally ignored per repository workflow.
