# Increment 1241 — Explicit exec array semantics and VM regression-fixture corrections

Date: 2026-12-20
Branch: `main`

## Evidence and scope
- CI #3350 is still queued and currently has one queued `test` job; it targets code SHA `63cc0286c9a0c0da7512925d938fed2140722703`.
- Race diagnostics show the detached-array-snapshot test uses `NewOperatorRegistry()` but executes the standard `exec` name. That registry intentionally has no standard operators, so the failure is a test-fixture registration defect, not missing `exec` registration.
- The same test suite needs to distinguish automatic execution of executable arrays from explicit `exec` invocation of a literal array. Current `operatorExec` delegates to `scheduleObject`, which treats a non-executable array as a literal and does not execute its contents.
- Mixed array/procedure result test pops the operand stack while asserting bottom-to-top source order; `Pop` is LIFO, so its assertion must inspect bottom-based positions.
- Other Loop/Repeat/Stopped symptoms remain under investigation; do not change their expected values or runtime semantics without deterministic reproduction.

## Tasks
- [x] Archive this incremental plan before source changes.
- [x] Verify the custom registry fixture and LIFO assertion mismatch from current test source.
- [x] Add explicit-exec scheduling so `exec` executes arrays independent of their executable attribute while preserving access checks and detached snapshots.
- [x] Correct the snapshot test to use the standard registry plus its custom mutating operator.
- [x] Correct malformed/non-executable array tests to exercise explicit `exec` rather than implicit executable-array dispatch.
- [x] Correct mixed array/procedure assertion to inspect source order without LIFO inversion.
- [x] Keep all VM tests in `vm/vm_test.go`.
- [ ] Inspect fresh CI #3358 on the current test-fixture commit; continue Loop/Repeat/Stopped root-cause investigation based on fresh logs on the new source commit; continue Loop/Repeat/Stopped root-cause investigation based on fresh logs.
- [ ] Restore Parser coverage and target 100.0% Lexer/Parser coverage.

## Validation
No local Go execution is available through the GitHub contents interface. CI is the validation authority for this increment. Do not report tests as passing until the matching commit's workflow completes.

## Status
Plan archived. Explicit-exec implementation and test-fixture corrections committed. CI #3358 is queued for the latest test commit; validation is pending. Nested Stopped observer-depth fixture is corrected; CI validation and Parser coverage remain open.
