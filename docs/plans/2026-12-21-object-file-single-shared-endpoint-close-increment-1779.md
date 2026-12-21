# Increment 1779 — One shared object across reader, writer, and closer

## Goal
Exercise the resource-ownership boundary where one concrete object implements io.Reader, io.Writer, io.Closer, and Flush, and is supplied for all three File endpoints.

## Coverage
- Construct a ReadWrite File with the same sharedFlushAppendStream instance as reader, writer, and closer.
- Verify shared reader/writer identity detection.
- Write staged output, then Close; Flush must publish output before endpoint Close.
- Verify exactly one Flush and one Close call, and that endpoint Close observes the published output.
- Verify Close does not drain input, releases all endpoint references and sharedIO state, and repeated Close is idempotent.
- Keep coverage in object/object_test.go and reuse sharedFlushAppendStream.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## Source commit
- 92d4a1ec8f8b4343a2afa78fad59ad798647914e

## CI
- Lookup and monitor the run corresponding to the source commit. No test success is claimed before execution.

## File organization
- No new test helper or test file.
