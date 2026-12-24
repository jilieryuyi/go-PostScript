# Increment 3571 — Structural Parser PARSE-01..11 assertion audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Scope

Assertion-level review of all eleven structural Parser requirements against PLRM §§3.2.2, 3.3.2 and 3.12.2 and the current Parser implementation/tests. No production changes or additional tests were justified.

## Requirement findings

- PARSE-01: empty and trivia-only inputs, top-level sequence order, root token spans across trivia, and failure atomicity are directly tested.
- PARSE-02: atom AST nodes preserve token kinds, values and executable attributes. Evidence includes ASCII scalar/name/string cases and binary boolean, null, mark and encoded system-name forms, including malformed-payload rejection.
- PARSE-03/04: arrays remain literal; procedures are executable; nested composite children retain their own local attributes. Empty composites and mixed nested structures are covered.
- PARSE-05/06: dictionaries remain literal and preserve operand sequence. Odd operand counts, non-name keys, mixed key types and nested values are accepted structurally. Pairing/key validity remains execution-time dictionary semantics and is deliberately not a Parser syntax error.
- PARSE-07: ordinary, literal and immediately-evaluated name attributes are preserved. Resolver integration resolves only when requested and retains unresolved BOS encoded-name objects as typed data; no execution is performed by parsing.
- PARSE-08: tests cover all six cross-kind opener/closer combinations, crossed mixed nesting, unexpected/extra top-level closers and EOF termination. Diagnostics assert the offending token or EOF position; nested failures roll back parser state.
- PARSE-09: exact token spelling and source slices are preserved for composite openers and children; root spans across comments/trivia and mixed newline diagnostics are asserted.
- PARSE-10: exact nesting-depth acceptance/rejection is tested for array, procedure and dictionary, including homogeneous arrays and BOS composition. Nested parse failures restore enclosing cursors/depth and ParseSource does not return partial Programs.
- PARSE-11: synthetic BOS and homogeneous arrays are composed inside ASCII containers. All four BOS byte-order/native-real variants have shared/cyclic array-reference parser coverage. Native external corpus remains a separate open-evidence requirement (BOS-10), not something synthetic tests can close.

## Evidence map

- Implementation: `parser/parser.go` — `ParseSource`, `Parser.parse`, `parseObject`, `parseComposite`, `parseDictionary`, `validateTokenSourceSpan`, `validateAtomPayload`, `binaryObjectNodeWithResolverBudget`.
- Tests: `parser/parser_test.go` — `TestParseSourceEmptyAndTriviaOnly`, `TestParseSourceTopLevelTriviaPreservesRootSpans`, `TestParseSourceTopLevelTriviaPreservesFailureAtomicity`, `TestParseAllAtomKinds`, `TestParseAtomKindsAndExecutionAttributes`, `TestParseBinaryObjectSequenceNullMarkAndEncodedName`, `TestParseEmptyNestedCompositeStructures`, `TestParseASCIICompositeExecutableAttributes`, `TestParseCompositeExecutableAttributesAreLocal`, `TestParseDictionaryOperandOrderAndNesting`, `TestParseDictionaryPreservesOperandSequence`, `TestParserDictionaryPreservesStructuralOperands`, `TestParseSourceWithSystemNameResolverPreservesNameAttributes`, `TestParseSourceWithSystemNameResolverPreservesUnresolvedBOSNames`, `TestParseMismatchedAndUnterminatedDelimiters`, `TestParseNestedCompositeEOFDiagnostics`, `TestParseCompositeMismatchedClosersReportExactPosition`, `TestParseCrossedMixedCompositeClosersReportExactTokenAndRollback`, `TestParseValidRootsThenExtraTopLevelClosersPreserveFailureBoundary`, `TestParseCompositeTokensPreserveExactSourceSpans`, `TestCompositeDiagnosticsTrackMixedNewlineSourcePositions`, `TestParseCompositeKindsHonorExactDepthBoundaries`, `TestParseHomogeneousArrayHonorsEnclosingCompositeDepth`, `TestNestedCompositeFailureRollsBackEveryEnclosingCursor`, `TestParseDictionaryFailuresRestoreCursorAndDepth`, `TestParseSourceBOSInsideNestedDictionaryArrayProcedure`, `TestParseSourceBOSSharedArrayReferencesAcrossByteOrders`, `TestParseSourceBOSCyclicReferencesAcrossByteOrders`.

## Result

- PARSE-01 through PARSE-11: assertion-level audit complete; no demonstrated structural parsing gap in the reviewed requirements.
- Updated `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` with precise evidence and scope boundaries.
- Reused `parser/parser_test.go`; no new tests, test files or production changes.
- User reported latest-main `go test ./... -count=1 -v -timeout 300s` passed; accepted without rerunning. CI ignored.
- Overall LanguageLevel 3 parsing conformance remains open: Parser static audit does not close Binary Token/BOS normative gaps or external corpus evidence.

## Next

Audit standard Binary Token requirements BT-01..BT-13 against PLRM §3.14.1 Tables 3.25–3.26, distinguishing exhaustive byte-domain tests from sampled numeric payloads and implementation-specific host-native formats.