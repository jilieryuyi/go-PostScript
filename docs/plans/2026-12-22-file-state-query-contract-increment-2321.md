# Increment 2321 — File endpoint and deferred-input state queries

## Goal
Complete direct regression coverage for the public File state-query methods that describe endpoint ownership and wrapper-managed input state.

## Findings
Static audit found that HasCloser(), HasDeferredDataEOF(), and HasPendingByte() had no direct assertions in object/object_test.go, despite being public state-query APIs.

## Changes
- Extend TestFileObjectAccessAndLifecycle to check HasCloser before Close and all endpoint/pending-state queries after Close.
- Extend TestFileReadDataAndEOFState to check deferred data+EOF and pushback state across UnreadByte, pushback consumption, and deferred EOF delivery.
- Extend TestNilFileReceiverPublicMethodContract to verify all three query methods safely return false for a nil receiver.
- Keep coverage in object/object_test.go; no production changes and no new test file.

## Validation
- [x] Regression assertions added and reviewed against method implementations.
- [ ] Run focused File tests, object package tests, and full Go test suite locally.
- CI results are intentionally ignored per repository workflow.
