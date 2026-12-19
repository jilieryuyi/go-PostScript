# Increment 1230 — PostScript round tie semantics

Date: 2026-12-20
Branch: `main`

## Goal
Correct `round` for real operands to match Adobe PostScript Language Reference: when a value is equally close to two integers, return the greater integer. In particular, `-6.5 round` returns `-6.0`.

## Tasks
- [ ] Replace away-from-zero rounding with the PostScript tie-toward-positive-infinity rule.
- [ ] Add positive and negative half-integer, adjacent-fraction, signed-zero, and large-magnitude tests to existing `vm/vm_test.go`.
- [ ] Preserve integer operand type and existing finite-input / stack atomicity behavior.
- [ ] Run gofmt, full tests, exact Lexer/Parser 100.0% statement coverage, race, fuzz targets, and vet through CI.
- [ ] Fix reproducible defects without weakening quality gates.

## CI context
Go CI #3332 (run `50556292873`) remains queued with no runner steps for source commit `6aad957c00879aa818bb8a689aa5837980692d62`. No validation result is inferred.

## Status
Plan archived before source modification.
