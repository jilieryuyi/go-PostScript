# Increment 1879 — partial shared Write error preserves pushback

## Goal
Cover the combined state transition where a shared ReadWrite endpoint returns a positive partial write count plus an error while the File wrapper holds both deferred EOF and an UnreadByte pushback.

## Scope
- Reuse `sharedPartialWriteErrorStream` in the existing `object/object_test.go`.
- Verify a positive partial write reopens the shared read side even when the Writer also returns an error.
- Verify the original write error is returned and the pushed-back byte remains queued.
- Verify BytesAvailable includes pushback and newly appended data, and reads deliver them in order before EOF.
- No new test file; no production change unless the regression demonstrates a defect.

## Validation
- [ ] gofmt
- [ ] Focused test: `go test ./object -run TestReadWriteFilePartialSharedWriteErrorPreservesPushbackAndReopensEOF`
- [ ] Full `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [x] Hosted Go CI run `50867724157` created for test commit `59685bac`; job state recorded below.

## Progress
- [x] Regression added to the existing object test file.
- [x] Test commit: `59685bac9ee7b46892793e02b8a0f2de2e228517`.
- [ ] Local execution and hosted CI validation pending.
