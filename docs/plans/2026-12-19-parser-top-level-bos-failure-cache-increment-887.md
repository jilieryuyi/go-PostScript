# Increment 887 — top-level BOS failure and Parse cache consistency

- [x] Confirm the current `main` head and inspect Parser Parse caching, BOS preflight, and existing grouped regression tests.
- [x] Archive this increment plan before implementation.
- [x] Added `TestTopLevelBOSFailureCachesErrorAfterEarlierRoot` with a valid first root followed by a malformed second BOS root; the malformed reference is reached through a nested Type 9 array reference.
- [x] Asserted the first root invokes Resolver once and second-root preflight prevents its callback.
- [x] Asserted nil Program and exact out-of-sequence SyntaxError location/message at the second root.
- [x] Asserted cursor/depth remain `1/0`; repeated Parse returns the identical cached error and does not repeat Resolver side effects.
- [x] Kept the regression in `parser/parser_test.go`; no new test file.
- [ ] Update the development plan, status, and log incrementally.
- [x] Inspected CI runs #2754 and #2368; both jobs returned `steps=null` with no test output. A follow-up correction commit `583df1e` fixed the malformed fixture to make the invalid reference reachable; its push lookup returned no runs. Infrastructure failure does not block the next increment.
- [ ] Run gofmt, focused Parser tests, and `go test ./...` only if a local Go runtime is available; do not claim unexecuted validation.

## Completion
Implementation/source assertions: complete. Runtime validation: pending. CI: pending.
