# Increment 1099 — Resolver panic(nil) containment and cache stability

## Goal
Lock down the resolver panic-containment contract for an explicit `panic(nil)` in both ASCII EncodedName and BOS encoded-name materialization paths.

## Findings
- `resolveSystemName` converts recovered resolver panics into `*ResolverPanicError`.
- Existing tests cover pointer, string, Stringer, and error panic values, sequential and concurrent Parse callers, and BOS mid-resolution failure.
- The Go module targets Go 1.22. On supported Go versions, `panic(nil)` is recovered as a non-nil runtime panic value; this boundary is not explicitly asserted by the current grouped Parser tests.
- A regression here could otherwise turn a resolver panic into a successful or malformed parse result, or cause a second callback on cached Parse.

## Incremental checklist
- [x] Inspect `resolveSystemName`, module Go version, and existing resolver panic/cache tests.
- [x] Confirm the new case is distinct from existing panic-value and concurrent single-flight coverage.
- [x] Archive this plan before changing tests.
- [x] Add grouped subtests in `parser/parser_test.go` for ASCII and BOS encoded-name resolver paths using `panic(nil)`.
- [x] Assert nil Program, non-nil `*ResolverPanicError`, non-nil recovered Value, stable cached error identity, exactly one Resolver call, and restored Parser cursor/depth.
- [x] Keep all related tests in the existing Parser test file; do not create a new test file.
- [ ] Inspect fresh Go CI and Runner Diagnostic runs; investigate logs if jobs start.
- [ ] Do not mark tests passed unless actual execution logs confirm success.

## Implementation state
- Test commit: `96c45aaecdc66deb21335b7f0c043e1944923fea`.
- The new regression is grouped in `parser/parser_test.go`; no production code or new test file was added.

## Validation state
- Branch: `main`.
- Starting HEAD: `7cc74c02ce309f93afee65ec1e32660605bcd22c`.
- Starting Go CI #3205 (run `50529259500`) had no jobs at inspection.
- Runner Diagnostic #2819 (run `50529259433`) had a queued validation job without execution logs.
- Local Go test execution is not available through the GitHub repository connection; verification remains pending until CI supplies logs.


## Post-commit CI observation
- Go CI #3206: run `50529473239`, pending with no jobs allocated.
- Runner Diagnostic #2820: run `50529472918`, validation job `155912477657` queued with no steps/logs.
- No local test runner is available through this connection. Focused tests, `go test ./...`, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
