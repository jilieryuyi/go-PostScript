# Increment 1283 — historical CI compile-failure audit

Date: 2026-12-20
Branch: `main`

## Evidence
- Historical Go CI #3420 (run `50570567969`, source `c75282cf7e0d81b0a4a476940670e0050dadde14`) failed at formatting and compilation.
- The decisive compile error was `lexer/binary.go:603:4: end declared and not used`. The same build error then caused package tests, coverage collection, fuzzing, and vet to fail; these secondary failures are not independent defects.
- Current `main` no longer declares the unused `end` variable in the BOS array-reference branch. The Lexer history contains subsequent BOS offset/boundary fixes, including `df2e1758` and `5f92e44c`.
- Current source head is `c417ec5b5dcaefce40e0463e02b2f4a0c7a3f50c`; Go CI #3430 (run `50572763541`) targets this source commit and remains pending with its job queued and zero steps.
- Current branch HEAD is documentation-only commit `3c94111be7cfe26b429d96acdfd5eae01fbb567b`; the CI workflow only triggers on Go source, module files, or workflow files, so this docs commit does not trigger/cancel Go CI.

## Tasks
- [x] Archive this plan before updating the status documents.
- [x] Retrieve and inspect CI #3420's full job log.
- [x] Identify the primary compile failure and distinguish cascading failures.
- [x] Verify the current BOS array-reference implementation no longer contains the unused variable.
- [x] Confirm CI #3430 still targets the latest source commit and remains queued.
- [ ] Preserve CI #3430 until it starts; avoid source pushes that cancel it.
- [ ] When CI starts, inspect formatting and compilation first, then full tests, coverage, Race, fuzz, and Vet.
- [ ] Fix only failures reproduced against current source; keep module tests grouped in existing test files.

## Acceptance
- The historical unused-variable compile error is recorded as fixed in current source, not reported as a current failure.
- CI #3430 is not reported as passed until a completed result is observed.
- No new runtime feature is layered onto an unverified baseline.
