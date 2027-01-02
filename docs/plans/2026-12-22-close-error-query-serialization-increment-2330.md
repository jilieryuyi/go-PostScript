# Increment 2330 — CloseError query serialization

## Goal
Verify CloseError is serialized with an in-flight Close and reports the completed terminal error.

## Scope
- Correct Increment 2329's invalid test setup: a FileReadOnly instance must be constructed with a non-nil reader.
- Extend TestConcurrentFileClosePreservesFirstCloseError in object/object_test.go.
- Query CloseError while the underlying Close is blocked; verify the query waits until the terminal transition completes and then returns the first Close error.
- Preserve the existing assertions for concurrent second Close, retained error, and exactly-once endpoint close.
- No production change and no new test file unless a defect is exposed.

## Acceptance
- [x] Supply an empty reader to the read-only concurrent Close fixture.
- [x] Verify second Close waits for the first endpoint Close and returns nil afterward.
- [x] Verify concurrent CloseError waits for the in-flight Close to finish.
- [x] Verify CloseError returns the first underlying Close error after completion.
- [x] Verify underlying Close is invoked exactly once.
- [ ] Run focused concurrent Close test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally; ignore CI.

## Status
Test setup corrected and regression expanded; static review complete. Local Go runtime validation pending.

## Implementation
- Constructor fix: 0f135746f1fb58e340736ec27e19f81c118a0689.
- Concurrent CloseError coverage: 95218d2516530817a5f762c0fe572aa35e9fd057.
