# Increment 1386 — Parser composite grammar and delimiter ownership audit

Date: 2026-12-20
Branch: `main`
Scope: Parser grammar for arrays, procedures and dictionaries; nested delimiter ownership, EOF handling, depth limits, cursor rollback and failure atomicity.

## Goals

1. Cross-check PLRM composite productions and parser dispatch for arrays, procedures and dictionaries.
2. Verify nested mixed composites, correct delimiter ownership, crossed/mismatched closers, and unterminated input.
3. Verify configured depth limits at exact boundaries, including rollback of cursor/depth state.
4. Verify dictionaries preserve operand order and do not incorrectly impose execution-time key/value semantics during parsing.
5. Verify top-level parse failure does not publish a partial Program and repeated Parse calls preserve the cached result/error.
6. Keep all related Parser tests in `parser/parser_test.go`; do not split the module's test suite.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1386.1 | Map parser productions and dispatch for all composite kinds | [x] Completed — reviewed `parseObject`, `parseComposite`, `parseDictionary`, `parseTokens`, and `Parse`. |
| 1386.2 | Inventory valid nested and mixed-composite tests | [x] Completed — verified coverage for empty composites, nested dictionaries, mixed recursive AST shape, sibling ordering, and every lexer token kind. |
| 1386.3 | Inventory malformed delimiter and EOF diagnostics | [x] Completed — verified mismatched/crossed closers, nested delimiter ownership, unterminated composites, exact source positions, and nested EOF rollback cases. |
| 1386.4 | Verify depth accounting and parser-state rollback | [x] Completed — verified exact depth boundaries across all three composite types, deepest-opener diagnostics, cursor/depth restoration, and cached failures. |
| 1386.5 | Verify top-level failure atomicity and recovery contracts | [x] Completed — verified no partial Program publication, cached errors, explicit caller skip/recovery behavior, and repeated failure isolation. |
| 1386.6 | Apply evidence-backed parser fixes and add regression cases if needed | [x] Completed — current implementation and consolidated tests cover the audited cases; no reproducible defect or missing normative case found. |
| 1386.7 | Validate full source with CI, coverage, race, fuzz and vet | [x] Completed — run #3541 reached terminal failure: formatting and Lexer coverage gates failed; baseline tests were skipped. Race, Lexer fuzz, both Parser fuzz steps and vet passed. Remediation is tracked in Increment 1387. |

## Evidence

Production review:
- `parser/parser.go`: `Parse`, `parse`, `parseTokens`, `parseObject`, `parseComposite`, `parseDictionary`, and `endPosition`.

Existing consolidated tests in `parser/parser_test.go`:
- Valid grammar/AST: `TestParseTopLevelAndComposites`, `TestParseNestedComposites`, `TestParseEmptyAndValidDictionaries`, `TestParseDictionaryOperandOrderAndNesting`, `TestValidMixedCompositeRootsPreserveRecursiveASTShape`, `TestParseDeepMixedCompositeTreePreservesOrder`, `TestParserDispatchesEveryLexerKind`.
- Delimiters/EOF: `TestParseMismatchedAndUnterminatedDelimiters`, `TestNestedDelimiterOwnershipAcrossCompositeLevels`, `TestParseCrossedMixedCompositeClosersReportExactTokenAndRollback`, `TestParseNestedCompositeEOFAfterClosedChildrenReportsOuterBoundary`, `TestParseUnterminatedCompositeKindsReportTheirOwnBoundary`.
- Depth/rollback: `TestParseNestingLimit`, `TestParseMixedCompositeNestingLimitReportsDeepestOpeningAndRollsBack`, `TestParseCompositeKindsHonorExactDepthBoundaries`, `TestCompositeDepthIsRestoredAfterEveryExit`, `TestCompositeParsersRollbackCursorOnFailure`, `TestNestedCompositeFailureRollsBackEveryEnclosingCursor`.
- Atomicity/recovery: `TestParseDiscardsPartialProgramAfterCompositePrefixFailure`, `TestParseCompositeFailureAllowsExplicitCallerSkipAndRecovery`, `TestRepeatedCompositeFailuresDoNotContaminateLaterParsing`, `TestParseFailureAfterSuccessfulRootsPreservesFailedCompositeBoundary`, `FuzzParserCompositeDelimiterBoundaryMatrix`, `FuzzParserManyRootFailureAtomicity`.

No new test file or duplicate test was created. Existing tests are already concentrated in the module's single test file.

## CI dependency

- Source-validation run #3541 / ID `50596740286` targets source SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315`.
- Its latest checked status is `queued`; the `test` job is also `queued`.
- Recheck before closing this item. Do not infer success from an earlier source revision.
- This increment is documentation-only and does not trigger Go-source path filters.

## Guardrails

- Continue directly on `main`.
- Keep Parser tests together in `parser/parser_test.go`.
- Preserve the separation between syntactic structure and runtime dictionary semantics.
- Do not alter correct parser behavior without a reproduced defect or specification gap.
- Keep CI validation pending until a terminal, verifiable result exists.

## Incremental archive update

- Parser composite grammar, delimiter ownership, EOF diagnostics, depth accounting and failure atomicity review completed.
- Existing tests cover the reviewed paths in `parser/parser_test.go`; no source change or additional test was justified.
- CI #3541 rechecked: still queued. Validation remains open.

## CI follow-up (run #3541, live observation)

The previously queued run has started. The current source SHA is `3c271215d7bac0bf541776b97cf66fdc3c9ca315`.

Observed job results so far:
- Go formatting check: **failed**; `go test ./...` was skipped as a consequence.
- Lexer coverage: 765/767 statements (99.7392%); two uncovered blocks are in `decodeASCII85Token`'s defensive decoder-error branch and `ascii85DecodedCapacity`'s `ordinary > maxInt-8` guard.
- Parser coverage: 704/704 statements (100.0%).
- Coverage gate: failed because Lexer is below 100%.
- Race detector: passed.
- Lexer fuzz: passed.
- Parser source fuzz: passed.
- Parser arbitrary-token fuzz: still running at the latest poll; `go vet` has not started yet.

The coverage artifact was inspected directly. The capacity guard appears mathematically unreachable for nonnegative `int` input because the computed ordinary expansion is at most approximately four-fifths of `MaxInt`; confirm exact line mapping and remove/refactor only after the CI job completes. The decoder-error regression fixture currently uses a byte that the standard decoder ignores rather than an input that actually exercises its error return; investigate a minimal one-digit partial tuple fixture.

Do not mark CI complete or claim the source suite passed: the baseline test step was skipped. Wait for terminal job logs to identify the formatting failure, then prepare a source-fix increment and re-run validation.

## Terminal CI result

- Run #3541 (ID `50596740286`) completed with conclusion `failure` for source SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315`.
- Formatting failed on one extra blank line in `lexer/lexer_test.go`.
- Lexer coverage was 99.7% (765/767 statements); Parser coverage was 100.0% (704/704).
- `go test ./...` was skipped; race, Lexer fuzz, Parser source fuzz, Parser token-stream fuzz, and `go vet` passed.
- See Increment 1387 for the concrete remediation and new CI run.
