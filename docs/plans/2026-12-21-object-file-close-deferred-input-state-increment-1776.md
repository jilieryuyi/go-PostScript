# Increment 1776 — Close with deferred input error and pushback

## Goal
Lock down terminal Close behavior when a ReadWrite File has an unobserved deferred reader error and a wrapper pushback byte.

## Coverage
- Read returns data while deferring a non-EOF reader error.
- UnreadByte creates wrapper pushback before Close.
- Close flushes output and closes the endpoint exactly once.
- Close does not drain the input stream and does not surface an unobserved deferred read error.
- All endpoint references, deferred error, pushback, and wrapper state are released.
- Repeated Close is a no-op.
- Test is in object/object_test.go; sequenceFileReader records read-call count to verify no extra drain.

## Validation
- [ ] gofmt
- [ ] go test ./object
- [ ] go test ./...
- [ ] go test -race ./...
- [ ] configured fuzz, Vet, and coverage gates
- [ ] GitHub Actions CI

## Source commits
- 0bc5642236a012ee1a14caca988623c2855a104f
- 22ce77c068cdb13bda9e3e21d41332a5df43215d

## CI
- Lookup the run corresponding to the latest source SHA and monitor queued runs #5139 and earlier. No test success is claimed before execution.

## File organization
- Reuse object/object_test.go and the existing sequenceFileReader helper.
