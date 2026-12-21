# Increment 1773 — partial shared writes around deferred EOF

## Goal
Verify the shared File endpoint correctly reconciles a partially successful Write with a deferred EOF from a preceding Read.

## Coverage
- A shared Reader/Writer returns final data together with io.EOF.
- A subsequent Write appends a prefix and returns n>0 with a non-nil writer error.
- File.Write must preserve the writer error while clearing stale deferred EOF because bytes were appended.
- BytesAvailable and Read must expose and consume the appended prefix.
- A zero-byte failed Write must not clear deferred EOF.
- A short Write with n>0 and nil endpoint error must return io.ErrShortWrite while clearing stale EOF and exposing the appended prefix.
- Both cases and the small embedded endpoint helper live in object/object_test.go.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## CI
- Source commit: 5e392bf3b740f9099c566a0d1d7697f070f269be.
- Recent queued runs are recorded in DEVELOPMENT_PLAN.md; monitor terminal outcomes and repair failures.

## File organization
- Reuse object/object_test.go; do not create a dedicated test file for these closely related cases.
