# Increment 1285 — preserve operand stack across stop

Date: 2026-12-20
Branch: `main`

## Evidence
- Adobe PostScript Language Reference, Third Edition, operator details for `stop`: it pops the execution stack down to the `stopped` operator, pushes `true` on the operand stack, and explicitly does not affect the operand or dictionary stacks. Objects pushed during the stopped context remain.
- Current `vm/vm_test.go::TestStoppedCatchesStopAndReturnsFalseOnNormalCompletion` executes integer literal `9` before `stop`, then incorrectly asserts the operand stack is empty when stop is caught. This contradicts the language reference.
- Runtime `operatorStop` removes the nearest stopped execution marker and pending execution work, then pushes true; it does not clear operand values. The runtime behavior is consistent with the reference. This increment must correct the test, not production code.

## Tasks
- [x] Archive this plan before editing source/tests.
- [x] Updated the existing test to assert integer `9` remains after both normal completion and caught stop (`36d03ff`).
- [ ] Keep the regression in `vm/vm_test.go`; do not create a new test file.
- [x] Reconciled Increment 1275's stopped/stop operand-stack question with the PLRM: existing runtime behavior is correct; the old test expectation was wrong.
- [ ] Validate the focused test and full suite through CI; inspect Race and remaining checks.
- [ ] Do not mark runtime or test validation complete until actual CI results are available.

## Validation
- Static source/test inspection and Adobe PLRM specification review only before the test edit.
- Go CI #3430 (run `50572763541`, job `156048273397`) is still queued and targets source commit `c417ec5b5dcaefce40e0463e02b2f4a0c7a3f50c`.
- No local Go test execution is available; no passing test result is claimed.

## Acceptance
- Test verifies that `stop` unwinds execution work but preserves operand-stack values already produced.
- No production behavior change.
- Existing VM test file remains the single home for this regression.
