# Increment 2099 — Close waits for an in-flight Read

## Goal
Verify that `File.Close` serializes behind a Read that has already entered the underlying reader, rather than closing/releasing the file while the read is still using its endpoint.

## Scope
- Reuse `object/object_test.go` and keep the regression with the existing File lifecycle tests.
- Use a blocking reader controlled by channels; no new test file.
- Assert Read completes with its byte before Close completes, then assert the file reaches its terminal closed state.
- No production change unless the regression exposes a real lifecycle defect.

## Acceptance
- [x] Archive this plan before implementation.
- [x] Add a channel-controlled in-flight Read/Close serialization regression in the existing object test file.
- [x] Verify Close remains blocked while the reader is blocked.
- [x] Release the reader and verify Read and Close both complete successfully in order.
- [x] Verify terminal state and capability revocation after Close.
- [x] Record commits and progress in the development plan, status, and log.
- [ ] Local gofmt and focused/full tests, Race, configured Fuzz, Vet, and coverage (runtime validation pending; CI results are ignored).

## Status
Implemented; runtime validation pending. No production change or new test file.

- Test commit: `56f700d09175124ef00d30b2bf7bad4b04f8ab9e`.
- Plan/status/log updates: `ca464d9`, `7c5e7b8`, `97f6db4`.
