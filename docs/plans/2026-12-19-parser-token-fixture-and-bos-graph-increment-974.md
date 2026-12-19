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
- [x] Inventory Parser tests that construct non-zero Start positions without a matching End.
- [x] Repair targeted fixtures without weakening malformed-span coverage.
- [x] Classify baseline Parser failures: source-span fixture errors, omitted BOS metadata handling, cycle-closure leaf depth, and BOS wrapper-vs-object AST shape.
- [x] Align BOS preflight array-reference metadata validation with the established zero-means-omitted compatibility rule.
- [ ] Update status, log, and development plan incrementally.
- [ ] Record full-suite, coverage, race, fuzz, and formatting results independently.

## Acceptance
Parser fixtures reach the behavior under test with valid source spans; deliberately malformed spans remain rejected. BOS graph behavior passes cycle/shared-reference/depth invariants. No test pass is claimed without fresh CI evidence.


## Implementation record

- `f4fb0409` and `4cfb216d`: completed missing zero-width End positions on targeted synthetic Parser tokens, including nested composite, unknown-kind, BOS, malformed-payload, and failure-path fixtures. Explicit malformed-span tests remain unchanged.
- `e8802e97`: aligned Parse preflight with `binaryObjectNodeWithResolverBudget`: a zero BOS object Length means legacy metadata omitted; non-zero declared lengths must still match the reference payload.
- `b05e0e5a`: completed the source span in the missing-EOF dictionary fixture so the intended unterminated-dictionary behavior is exercised.
- Parallel main-branch work `d28fa9e9` introduced the zero-length BOS metadata compatibility rule in the materializer; this increment aligned preflight with that rule rather than duplicating or reverting it.
- Parallel Lexer work `97dbd368` corrected line-ending fixtures to use actual newline bytes; its own plan/status entry is maintained separately.

## Verification

- [ ] Fresh Runner Diagnostic #2581 for `b05e0e5a` pending; full-suite, coverage, race, fuzz, and formatting results are not yet available.
- Baseline Runner Diagnostic #2570 failed the full suite (421 top-level failing tests across Lexer/Object/Parser) despite 100% Lexer/Parser statement coverage. Its Parser errors included stale source spans and BOS metadata compatibility failures; it predates the fixes above.


## Additional BOS graph assertion corrections

- `10070e63`: cycle tests now assert the explicit repeated-reference node as the finite leaf, one level below the final expanded record; the closing node retains its own array kind and executable metadata.
- `7586a5af`: corrected shared cyclic sibling AST depth, independent expansion checks, and path-local depth-boundary assertions; corrected the declared length on the cyclic range fixture.
- `6e6ef895`: resolver-order test now distinguishes the BOS token wrapper from its single top-level object before inspecting sibling branches.
- `d356a958`: enclosing-composite depth test uses a valid one-record BOS envelope, isolating the envelope's depth contribution from a nested child array.

## Verification update

- [ ] Runner Diagnostic #2585 and later queued runs have not started; fresh full-suite, race, fuzz, and formatting evidence remains pending.
- The earlier #2570 output predates the latest changes and must not be used as a result for the current HEAD.


## Reachability preflight correction

- `7b88452e`: removed eager validation of every object-table record. Preflight now walks only declared top-level roots and their reachable references, using the shared traversal budget and no caller resolver. Unreferenced tail records are not materialized and therefore cannot invalidate an otherwise valid sequence. Referenced tail records remain validated by the same recursive preflight.
- `bb8bc511`: added the missing EOF marker to the shared-sequence identity test; parser input contract requires a terminated token stream.
- `92c5c7f6`: corrected the reference-graph traversal tests to inspect the BOS wrapper separately from its single top-level array object, and to follow the explicit cycle-closing leaf node.

## Cycle and graph test corrections already recorded

- `10070e63`, `7586a5af`, `6e6ef895`, `d356a958`, `b07617d2`, `111720bf`: mutual/self-cycle closure, repeated cyclic siblings, BOS root wrapper, resolver branches, and depth fixtures now assert the actual materialized tree shape. No production cycle traversal limit or malformed-span check was relaxed.

## Verification

- [ ] Runner Diagnostic #2587 and subsequent current-HEAD runs remain queued. The latest full-suite result, coverage, race, fuzz, and formatting checks are pending.
- Previous #2570 result (421 top-level failures, despite 100% Lexer/Parser statement coverage) is baseline evidence only and predates the fixes in this increment.


## Source-level BOS and error-boundary follow-up

- `46d2fdba`: corrected the finite IEEE-754 test to inspect the atom beneath the BOS wrapper. Fixed-point matrix now starts at scale 1 because BOS Type 2 scale 0 denotes IEEE-754 binary32, not fixed-point integer.
- `a74a7bcc`: interleaved multiple-BOS source test now expects one wrapper node per BOS token, with the scalar value beneath it.
- `6d7237c6`: corrected inline UTF-8, out-of-order string offsets, shared inline payload, and nested-array source tests to traverse the BOS wrapper.
- `cce8ae48`: byte-order equivalence compares semantic AST data while excluding the raw BOS envelope bytes, which necessarily differ across encodings.
- `3227cc35`: source failure-atomicity uses an unmatched closing delimiter; `@` is a valid PostScript name and never produced an Illegal token.
- `85451448` and `59dc3373`: malformed BOS bytes are asserted as lexer errors at the source boundary. Parser rollback/cache tests now use explicit synthetic token streams to exercise parser-side invalid-object errors after earlier roots.
- `80e13247`: deep nested and top-level BOS failure/cache tests use well-formed token spans and manually constructed malformed object payloads, keeping lexical and parser error responsibilities separate.

## Current CI evidence

- Go CI #2986 on `80e132474cd23502ffae898cb12ef5c493ea7f3f`: Go formatting passed; full `go test` step failed; 100% Lexer/Parser coverage gate failed. Coverage reports uploaded. Race step was still running at last check.
- Runner Diagnostic #2600 for the same SHA is queued. Job log retrieval currently returns a transient BlobNotFound/404, so exact failure names remain pending.
- [ ] Triage current-HEAD test failures once Runner Diagnostic #2600 or Go CI logs become available.


## Nested resolver path assertion follow-up

- `f9ea3867`: corrected three ParseSource resolver tests to distinguish the BOS token wrapper, its top-level object array, and nested/shared array nodes. The expected resolver occurrence order and resolved-name attributes are unchanged; only the AST traversal depth in the assertions was corrected.
- All changes remain in `parser/parser_test.go`.
