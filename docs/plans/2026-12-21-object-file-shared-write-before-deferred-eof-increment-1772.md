# Increment 1772 — shared File endpoint write before deferred EOF observation

## Goal
Verify that appending data through a shared reader/writer endpoint correctly invalidates an EOF that has been latched internally but not yet delivered to the caller.

## Scope
- Exercise a shared endpoint whose Read returns final data and io.EOF in the same call.
- Write to the same endpoint before the deferred EOF is observed.
- Assert that a successful append clears both File.eof and pendingErr == io.EOF.
- Assert that BytesAvailable exposes appended data and that Read consumes it before EOF is observed again.
- Keep the regression adjacent to existing shared-endpoint tests in object/object_test.go.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## CI tracking
- Latest source commit: 3fc1f8b593be265f580aa141e29db94c4b7587f0.
- Go CI #5134 / run 50833406009 is queued.
- Earlier runs #5131–#5133 are also queued and have no executed job steps at the latest inspection.
- Continue development while queued runs remain pending; reconcile every completed run and repair failures.

## File organization
- Keep all shared endpoint state-transition regressions in object/object_test.go.
- Do not create a separate test file for this increment.
