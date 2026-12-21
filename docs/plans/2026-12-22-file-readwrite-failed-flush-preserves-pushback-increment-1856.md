# Increment 1856 — failed shared Flush preserves pushed-back input

## Goal
Verify a shared ReadWrite Flush that publishes output and then fails does not discard an existing wrapper pushback byte or lose the newly published input.

## Coverage
- Reuse `sharedFlushAppendStream` and `object/object_test.go`.
- Have the shared reader return the initial final bytes together with deferred EOF; push back the final byte.
- Configure output Flush to publish staged bytes and return a sentinel error.
- Assert Flush returns the original error, leaves the file open, retains the pushed-back byte, and invalidates stale EOF so published data is reachable.
- Read the pushed-back byte followed by the newly published bytes exactly once; then verify stable EOF.
- Keep test cases in the existing object test file.

## Progress
- [x] Add regression for failed output Flush with wrapper pushback and deferred EOF in `object/object_test.go`.
- [x] Assert the pushed-back byte precedes the published bytes, all data is delivered exactly once, and EOF is restored after consumption.
- [ ] Review formatting and run focused/full Go tests.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures without stopping development.

Status: planned; implementation pending.
