# Increment 1040 — Safe formatting of arbitrary Resolver panic values

Date: 2026-12-20
Implementation commits: `401bb5889908380452ae8934282fc09d1a33adfc` (safe error formatting), `4efef7151cd91a679d651f5943bf41baba76dfab` (Stringer regression), `bae26f97f8ce973ddfd8966245da57fd2ea4a1fe` (Stringer and error payload coverage)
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
- [x] Change `ResolverPanicError.Error()` to format only the recovered value's dynamic type with `%T`; this preserves the value in `Value` without invoking user-defined formatting methods.
- [x] Add grouped Stringer and error-like hostile payload subtests to existing `parser/parser_test.go`; no new test file.
- [x] Verify the original panic value is preserved and repeated `Error()` calls produce stable output without invoking the hostile `String()` or `Error()` methods.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `bae26f97f8ce973ddfd8966245da57fd2ea4a1fe`: Go CI #3123 (`50517224985`) is pending with zero jobs allocated; Runner Diagnostic #2737 (`50517224935`) has one validation job queued with no steps/logs.
