# Increment 1777 — Read queued behind Close-time Flush

## Goal
Verify File's mutex protects the entire Close lifecycle, including its output Flush, against concurrent reads.

## Coverage
- A ReadWrite File begins Close and blocks inside the writer's Flush.
- A concurrent Read starts while Close holds the File lock.
- After Flush is released, Close calls the endpoint closer and completes.
- The waiting Read observes a closed-file error and cannot access the underlying reader.
- Close-time Flush and endpoint Close each run exactly once.
- Reuse object/object_test.go and blockingFileFlusher.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## Source commit
- df628deabbd0d9cd6c400c6dd4ffda495f444e42

## CI
- Lookup and monitor the run corresponding to the source commit. No test success is claimed before execution.

## File organization
- Keep this regression in object/object_test.go.
