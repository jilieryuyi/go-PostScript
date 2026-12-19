# Increment 1039 — Resolver panic recovery and cached error consistency

Date: 2026-12-20
Branch: `main`

## Goal
Make Parser behavior deterministic when a caller-provided system-name Resolver panics. A panic must not leave sync.Once completed with an empty Program and nil error; repeated and concurrent Parse callers must observe one stable cached error.

## Scope
- Add a dedicated exported error type for Resolver panics, preserving the recovered panic value for diagnostics.
- Recover only around the one-time Parse execution boundary so sync.Once always stores a non-nil error when a Resolver panics.
- Keep ordinary parser errors and successful parses unchanged.
- Add tests to the existing `parser/parser_test.go`; do not create a new test file.
- Cover sequential repeated Parse and concurrent callers; assert no partial Program, stable error identity, and one Resolver invocation.
- Update development plan/status incrementally and inspect CI. Do not claim tests passed unless actually executed.

## Checklist
- [x] Inspect Parser.Parse sync.Once behavior and resolver call sites.
- [x] Archive this plan before implementation.
- [ ] Add a dedicated Resolver panic error type and recovery at the Parse once boundary.
- [ ] Add grouped sequential and concurrent panic regression tests in `parser/parser_test.go`.
- [ ] Review panic value preservation, cached error identity, callback count, and nil Program behavior.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [ ] Inspect CI jobs/logs and record the actual state.
