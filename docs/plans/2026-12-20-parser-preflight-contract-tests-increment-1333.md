# Increment 1333 — Parser preflight contract test reconciliation

Date: 2026-12-20
Target branch: `main`
Base: `291a9c8c312f44414bacb6703dfcdd9ac388583f`

## Evidence

- CI #3491 (older source `d7efde91`) exposed stale Parser assertions: EOF cursor accounting, runtime-vs-preflight cursor state, cached Resolver expectations after preflight failure, and one BOS reference diagnostic.
- CI #3491 also exposed several more complex nested BOS snapshot/alias and binary source-position failures. These are not changed in this increment because they require implementation-level investigation.
- CI #3495 for source `c337d15d` remains queued with no runner assigned; its result is not yet available.

## Plan

- [x] Reconcile EOF cursor accounting: successful parsing consumes all roots and the terminal EOF token.
- [x] Reconcile failure cursor semantics: stream preflight failures leave cursor at zero; runtime Illegal-token failure retains the cursor after successfully parsed preceding roots.
- [x] Reconcile cached resolver side-effect expectations: when full-stream preflight fails, the resolver is never called, including on repeated cached Parse calls.
- [x] Align BOS out-of-range reference diagnostic assertion with the current implementation wording.
- [ ] Run focused Parser tests and the complete suite on current main once CI obtains a runner.
- [ ] Investigate remaining nested BOS snapshot/alias, payload-validation, and binary source-position failures; fix implementation only after tracing clone/preflight invariants.
- [ ] Reconcile VM tests on the latest source and validate full CI.
- [ ] Verify gofmt, full tests, race, fuzz, vet, and 100.0% Lexer/Parser statement coverage.

## Files

- `parser/parser_test.go`: updated existing Parser assertions only; no new test file.
- `docs/plans/2026-12-20-parser-preflight-contract-tests-increment-1333.md`: incremental plan archive.
- `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, `DEVELOPMENT_LOG.md`: incremental progress.
