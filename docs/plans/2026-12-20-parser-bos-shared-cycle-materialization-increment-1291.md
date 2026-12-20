# Increment 1291 — investigate Parser BOS shared/cyclic materialization

Date: 2026-12-20
Branch: `main`

## Evidence
CI #3441 run `50574696087` (source `7b580ac`) reported Parser failures in:
- shared/cyclic reference expansion and path restoration;
- BOS nodes embedded in source Procedures, Dictionaries, and nested composites;
- resolver traversal order and repeated-token snapshot isolation;
- source position reconciliation and failure cursor semantics.

The diagnostics artifact `17344843085` contains no `WARNING: DATA RACE`; the Race step failed because package tests failed. Lexer/Parser coverage results for #3441 were Lexer 99.9% and Parser 100.0%. Increment 1290 adds the missing Lexer branch regression and fixes the mixed-CRLF expected column; CI #3443 is validating those changes.

## Investigation scope
Start with `binaryObjectNodeWithResolverBudgetDepthImpl` and existing Parser tests:
- `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure`
- `TestParseSharedNestedBOSRecordsFromDistinctTokenRoots`
- `TestParseSourceBOSInsideProcedurePreservesSiblingOrder`
- `TestParseSourceBOSInsideNestedDictionaryArrayProcedure`
- `TestParseSharedCyclicBOSRootsPreserveResolverTraversalOrder`

Do not assume all failures are production defects. For each failure:
1. Reconstruct the exact record graph and root-relative object view.
2. Check whether offsets are relative to the current BOS sequence view or the underlying shared backing array.
3. Check the intended cycle rule and whether shared descendants should be expanded independently.
4. Check whether the test expects a particular resolver callback order that is actually required by the parser API.
5. Distinguish stale fixture metadata from materializer defects before changing assertions or production code.

## Tasks
- [x] Archive this plan before implementation.
- [x] Waited for CI #3443 to finish before source edits; inspected its test and race diagnostics.
- [x] Built a failure matrix from CI #3443 diagnostics: 27 Parser and 33 VM top-level failures; zero race detector warnings.
- [x] Traced the root-relative slice-view cases; identified omitted BOS wrapper/root nesting in several test expectations. Corrected the overlapping-view cycle and transitive-root assertions.
- [x] Corrected direct path expectations for shared cyclic descendants and node-budget rollback expectation after failed transactional materialization.
- [x] Corrected BOS wrapper/root nesting expectations in Procedure and nested composite tests; resolver traversal order remains under review.
- [ ] Implement only the smallest behavior correction supported by the API/PLRM semantics; otherwise repair demonstrably invalid test fixtures.
- [ ] Keep tests in existing `parser/parser_test.go`; no new test file.
- [ ] Re-run CI and require the relevant Parser tests, Race, Fuzz, Vet, and 100% Lexer/Parser coverage.

## Validation
- CI #3441 completed with test and Race failure; diagnostics artifact `17344843085` contains 86 top-level failed test entries across Parser and VM, and zero race detector warnings.
- CI #3443 run `50575079539` is validating source `9d460b0`; at plan creation its arbitrary-token parser fuzz stage is in progress.
- No local Go test execution is available.

## Acceptance
- Root-relative references resolve against the correct BOS view.
- Shared descendants expand independently per root while cycle closures terminate deterministically.
- Failure rollback restores caller-owned path marks and materialization budget.
- Source-composite sibling order and resolver call order are deterministic.
- Parser failures are resolved by evidence-based production fixes or corrected invalid fixtures, not blanket expectation weakening.


## Implementation checkpoint (2026-12-20)
- [x] Parser test corrections committed in `5ec4cd6` and `c9eaf4b`.
- [ ] CI run for the latest source commit pending; do not mark any corrected test as passed until CI confirms.
- [ ] Remaining Parser resolver/snapshot/position tests and VM execution/dictionary-stack failures remain open.


## CI #3445 checkpoint and follow-up changes
- [x] CI #3445 run `50575626390`, source `c9eaf4b`: format passed; both Lexer and Parser coverage gates passed at 100.0%; all three Fuzz targets and Vet passed; tests and Race failed, zero race warnings.
- [x] Diagnostics artifact `17345388898` shows 21 Parser and 33 VM top-level failures.
- [x] Follow-up Parser fixture changes committed in `f51b628`, `238afb9`, and `ba5e104`.
- [ ] CI #3448 validation pending; no local test execution is available.
