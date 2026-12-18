# Increment 267 — execstack in control scopes and nested procedures

## Goal
Exercise execution-stack inspection from real interpreter execution, not only hand-built stack fixtures. Verify private control markers stay hidden while pending language objects remain visible.

## Scope
- [x] Add interpreter-level `repeat` coverage: snapshot sees the pending continuation but not the repeat marker.
- [x] Add interpreter-level `loop` coverage: snapshot includes pending `countexecstack` and `exit`, while hiding the loop marker.
- [x] Add interpreter-level `stopped` coverage: snapshot excludes the stopped marker and normal completion still returns false.
- [x] Check count at the exact execution point after `execstack`; count excludes the currently executing operator and private markers.
- [x] Add nested procedure execution coverage: the inner procedure snapshot includes the outer procedure's remaining continuation in bottom-to-top order.
- [x] Assert execution stack is empty after normal control-scope completion.
- [x] Keep tests in existing `vm/vm_test.go`; no additional test file.
- [ ] Run gofmt, focused VM tests, and `go test ./...`.
- [ ] Inspect CI after the test commit and record whether test steps actually ran.

## Validation caveat
The previous increments' environment could not resolve github.com and CI jobs repeatedly failed with empty step lists. Do not claim formatting or tests passed unless a runner actually executes them.


## CI validation record
- Test commit: `dc763240eff186ba8a9bd302b5af7ce44725a960`.
- Runner Diagnostic run `50341886699` (job `155296329492`) failed with an empty steps list.
- Go CI run `50341886708` (job `155296324429`) failed with an empty steps list.
- Neither job executed test steps. gofmt, focused VM tests, and `go test ./...` remain unverified; no pass is claimed.
