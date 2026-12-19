# Increment 548 — procedure scope single-batch scheduling

## Finding
`pushProcedureScope` checked marker and body capacity together, but committed the scope with a marker Push followed by a separate body batch. The combined preflight made ordinary capacity failure safe, yet the scope was represented by two mutations.

## Change
- Build one pending execution sequence containing procedure children followed by the control marker.
- Commit it through `pushExecutionObjects`, providing one capacity check and one append.
- Add `TestPushProcedureScopeCommitsBodyAndMarkerAtomically` to the existing `vm/vm_test.go`.
- Verify overflow leaves pre-existing execution work unchanged and successful scheduling executes the body before its marker.
- No new test file.

## Validation
- Remote source, test, and archive checks only.
- Local gofmt, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection.
- CI outcome checked after commit.

## Checklist
- [x] Schedule procedure body and marker as one batch.
- [x] Add grouped atomicity and order regression tests.
- [ ] Run gofmt and Go tests.
- [ ] Record CI outcome.
