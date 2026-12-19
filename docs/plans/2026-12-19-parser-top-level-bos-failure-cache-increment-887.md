# Increment 887 — top-level BOS failure and Parse cache consistency

- [x] Confirm the current `main` head and inspect Parser Parse caching, BOS preflight, and existing grouped regression tests.
- [x] Archive this increment plan before implementation.
- [ ] Add a regression with a valid first top-level BOS root followed by a malformed second BOS root.
- [ ] Verify the first root's Resolver callback occurs, while the malformed second root's preflight prevents its Resolver callback.
- [ ] Verify Parse returns a nil Program and the exact second-root SyntaxError location/message.
- [ ] Verify parser cursor remains at the failing root, depth is balanced, and repeated Parse returns the cached result/error without repeating Resolver side effects.
- [ ] Keep the test in `parser/parser_test.go`; do not add a new test file.
- [ ] Update the development plan, status, and log incrementally.
- [ ] Inspect CI; infrastructure failures do not block the next increment.
- [ ] Run gofmt, focused Parser tests, and `go test ./...` only if a local Go runtime is available; do not claim unexecuted validation.

## Completion
Implementation/source assertions: pending. Runtime validation: pending. CI: pending.
