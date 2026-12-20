# Increment 1326 — VM callback integrity repair

## CI evidence
Go CI #3479 on older source `ac98697882aab970b282c04b036fe9529c7b2412` reached race/fuzz/vet steps and reported four VM failures. The same VM source/tests remain in current main.

## Changes
- Snapshot dictionary-stack entries around each operator callback. For extension callbacks, reject changes in length or entry identity; built-in `begin` and `end` are exempt because they are the language's controlled scope operators.
- Preserve the existing callback-error priority and rollback contract. Update the compound panic test to assert the panic remains the primary error while rollback still restores context state.
- Update the permanent-dictionary metadata test to expect the more specific permanent-dictionary integrity diagnostic.
- Correct the exhausted-budget reuse assertion: the context budget is 10, so steps remain 10 after a subsequent rejected execution attempt.

## Checklist
- [x] Extract exact CI failures and inspect the relevant implementation/tests.
- [x] Add callback dictionary-stack membership integrity check.
- [x] Align test expectations with documented VM behavior.
- [ ] Run focused VM tests and full Go test suite.
- [ ] Run race detector, all fuzz targets, and go vet.
- [ ] Verify Lexer/Parser 100.0% statement coverage.

## Validation
Changes are based on CI log evidence and source review. No local Go test execution or CI pass is claimed; latest current-source run #3483 was pending with zero jobs at the time of the change.
