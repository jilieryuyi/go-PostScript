# Increment 2329 — Concurrent File Close error retention

## Goal
Specify and lock down the behavior of concurrent Close calls when the first underlying endpoint Close fails.

## Scope
- Add one focused test to object/object_test.go, adjacent to the existing File Close serialization tests.
- Block the first underlying Close, start a second File.Close call, and verify the second call waits for the first terminal transition.
- Verify the first caller receives the underlying error, the second caller observes the already-closed no-op result, and CloseError retains the first error.
- Verify the underlying endpoint is closed exactly once.
- No production changes or new test files unless the regression exposes a defect.

## Acceptance
- [x] Add concurrent Close regression using the existing blockingFileCloser fixture.
- [x] Assert second Close cannot finish before the first endpoint Close is released.
- [x] Assert first Close returns the endpoint error and second Close returns nil.
- [x] Assert CloseError retains the first Close error and the endpoint is closed exactly once.
- [ ] Run focused concurrent Close test, go test ./object -count=1, and go test ./... -count=1 -v -timeout 10s locally; ignore CI.

## Status
Regression committed; static review complete. Local Go runtime validation pending.

## Implementation
- Test commit: 16485f9eddf096b5cb8bda7f2b6b01cd629ab2d9.
