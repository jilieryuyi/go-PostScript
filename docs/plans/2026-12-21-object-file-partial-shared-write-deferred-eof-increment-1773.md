# Increment 1773 — partial shared writes around deferred EOF

## Goal
Verify the shared File endpoint correctly reconciles a partially successful Write with a deferred EOF from a preceding Read.

## Coverage
- A shared Reader/Writer returns final data together with io.EOF.
- A subsequent Write appends a prefix and returns n>0 with a non-nil writer error.
- File.Write must preserve the writer error while clearing stale deferred EOF because bytes were appended.
- BytesAvailable and Read must expose and consume the appended prefix.
- A zero-byte failed Write must not clear deferred EOF.
- Both cases and the small embedded endpoint helper live in object/object_test.go.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## CI
- Source commit: 7c6b465a4661d621cb99a57b8c8f1d967501c56c.
- Recent queued runs are recorded in DEVELOPMENT_PLAN.md; monitor terminal outcomes and repair failures.

## File organization
- Reuse object/object_test.go; do not create a dedicated test file for these closely related cases.
