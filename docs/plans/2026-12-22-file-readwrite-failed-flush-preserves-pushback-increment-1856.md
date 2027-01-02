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
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures without stopping development.

## Validation status
- Initial test commit `ab0e94af` is covered by Go CI #5246 (`50860549723`); its `test` job remains queued with no executed steps.
- Final buffer/assertion correction committed as `a491ea61`; Go CI #5248 (`50860802527`) covers this final test commit. Its `test` job is queued with no executed steps.
- Local clone/test attempt failed before checkout because the environment could not resolve github.com; formatting and all Go validation gates remain pending.

Status: regression implementation committed; validation pending.
