# Parser token fixtures and BOS graph — Increment 974

## Baseline evidence
Runner Diagnostic #2570 (commit `b0792eb6e4038627546086af17f0d5e780161857`) completed the full test step with failure. The log reports 421 top-level failing tests across Lexer, Object, and Parser. Parser failures repeatedly show `invalid token source span: start offset N, end offset 0`, before intended BOS/composite assertions execute. The same run passed the Lexer and Parser statement-coverage gates (100% each); this is not a passing test suite.

## Scope
- Work directly on `main`; re-fetch file SHAs before edits and reconcile concurrent commits.
- Inspect Parser synthetic-token construction patterns and fix only fixtures whose intended semantics require a valid span. Preserve explicit malformed-span tests.
- Separate Parser preflight/source-span failures from actual BOS graph materialization failures.
- Fix BOS reference graph defects only when a failing assertion demonstrates a production behavior bug; retain depth, cycle, shared-branch, resolver-order, and node-budget invariants.
- Keep Parser tests grouped in `parser/parser_test.go`; no test-file proliferation.
- CI failures do not block implementation, but each verification result must be recorded accurately.

## Checklist
- [ ] Inventory Parser tests that construct non-zero Start positions without a matching End.
- [ ] Repair shared fixture helpers or targeted fixtures without weakening malformed-span coverage.
- [ ] Re-run Runner Diagnostic and classify remaining Parser failures by root cause.
- [ ] Resolve demonstrated BOS graph/depth defects in production code.
- [ ] Update status, log, and development plan incrementally.
- [ ] Record full-suite, coverage, race, fuzz, and formatting results independently.

## Acceptance
Parser fixtures reach the behavior under test with valid source spans; deliberately malformed spans remain rejected. BOS graph behavior passes cycle/shared-reference/depth invariants. No test pass is claimed without fresh CI evidence.
