# Increment 1040 — Safe formatting of arbitrary Resolver panic values

Date: 2026-12-20
Branch: `main`

## Goal
Ensure reporting a Resolver panic cannot itself panic when the recovered value implements a hostile `String()` or `Error()` method. The cached typed error must remain safely printable and preserve the original recovered value.

## Scope
- Change `ResolverPanicError.Error()` to avoid formatting arbitrary recovered values with `%v`, which can invoke caller-controlled Stringer/Error methods.
- Keep the original panic value available through `ResolverPanicError.Value`.
- Add focused regression coverage in existing `parser/parser_test.go`; do not create a new test file.
- Verify both Stringer and error-like panic payloads can be formatted without re-entering user code.
- Update plan/status incrementally and inspect CI; do not claim unexecuted tests passed.

## Checklist
- [x] Inspect current ResolverPanicError.Error implementation and panic-value preservation tests.
- [x] Archive this plan before implementation.
- [ ] Make Error formatting safe for arbitrary panic payloads without calling user-defined formatting methods.
- [ ] Add grouped hostile-Stringer regression test to existing `parser/parser_test.go`.
- [ ] Verify the original panic value is preserved and Error() remains stable/non-panicking.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [ ] Inspect CI jobs/logs and record actual status.
