

### Increment 98 — repeated empty BOS end-boundary references

- Added two distinct array records that reference the same zero-length boundary at the object-table end.
- Asserted both nodes materialize empty, the following sibling integer 73 is preserved, and mutating one node's child slice does not affect the other.
- Test commit: `9e3fb9eedc52f4919502642fbfbcd863da186aee`; plan: `docs/plans/2026-12-18-parser-coverage-increment-98.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 98 — exact CI evidence

- Go CI Run `50288478771` (#1612), Job `155112342884`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50288478629` (#1226), Job `155112341685`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- No Go test output or coverage artifact is available. The regression remains execution-unverified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.


### Increment 99 — mixed empty and self-cyclic BOS graph

- Added a graph combining an object-table-end zero-length array sibling with a self-referential array sibling.
- Verified max depth 2 rejects cycle closure at depth 3, while max depth 3 accepts a finite cycle leaf; the empty sibling remains empty.
- Test commit: `0d9d351e3ac26a24df6e0e31f034f4426ba1d899`; plan: `docs/plans/2026-12-18-parser-coverage-increment-99.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 99 — exact CI evidence

- Go CI Run `50288729874` (#1613), Job `155113179581`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50288729811` (#1227), Job `155113179466`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- No Go test output or coverage artifact is available. The regression remains execution-unverified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.


### Increment 100 — mixed empty and mutual-cycle BOS graph

- Added an object-table-end empty-array sibling beside a two-node mutual cycle.
- Verified cycle closure at depth 4 rejects with max depth 3 and succeeds with max depth 4; the empty sibling and both traversal directions close to the expected finite AST shape.
- Test commit: `d1b97e918d2c219f85b2677d8535c517f97b4daa`; plan: `docs/plans/2026-12-18-parser-coverage-increment-100.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 100 — exact CI evidence

- Runner Diagnostic Run `50288962512` (#1228), Job `155113971978`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Go CI Run `50288962617` (#1614), Job `155113972337`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- No Go test output or coverage artifact is available. The regression remains execution-unverified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.


### Increment 101 — cyclic sibling cleanup after later branch failure

- Extended the existing child-failure path restoration test with a completed two-node cycle in the first sibling and an invalid atom in a later sibling.
- Asserted path-map cleanup after failure, then repaired the atom and retried using the same map; the cycle re-expands to a finite tree and the sibling materializes integer 11.
- Test commit: `bc54696e20d471746c53070c73be972cf975b847`; plan: `docs/plans/2026-12-18-parser-coverage-increment-101.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 101 — exact CI evidence

- Go CI Run `50289268852` (#1615), Job `155115007489`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50289268794` (#1229), Job `155115006601`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- No Go test output or coverage artifact is available. The regression remains execution-unverified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.


### Increment 102 — caller-owned binary reference path marks

- Extended the existing path-restoration test with a caller-prepopulated ancestor mark, a child cycle that closes against that mark, and a later malformed sibling.
- Verified failure cleanup preserves exactly the caller-owned mark; after repairing the sibling, retry with the same map succeeds, closes the cycle finitely, and materializes integer 17.
- Reused `parser/parser_test.go`; no new test file or top-level test function; no production code change.
- Plan: `docs/plans/2026-12-18-parser-coverage-increment-102.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 103 — explicit false caller-owned path entries

- Fixed recursive path cleanup to preserve both pre-existing key presence and value, including explicit false entries; only newly introduced keys are deleted.
- Extended the existing Parser path-restoration test with failure and successful retry assertions for a caller-owned false entry.
- No new test file or top-level test function.
- Plan: docs/plans/2026-12-18-parser-coverage-increment-103.md.
- Test execution and independent Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 104 — nested caller-owned path marks

- Extended the existing path-restoration test to cover two nested array frames whose path entries were both pre-populated as false, alongside unrelated true and false caller entries.
- A malformed deepest sibling must unwind both frames while preserving exact key presence and values; after repairing the sibling, retry with the same map must preserve the map and materialize integers 29 and 31.
- Reused the existing Parser test file and test function; no production changes or new test files.
- Plan: `docs/plans/2026-12-18-parser-coverage-increment-104.md`.
- Test execution and independent Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 105 — path restoration after cycle depth rejection

- Extended the existing path-restoration test with a two-array mutual cycle and caller-owned false marks on both active recursion frames, plus unrelated true/false entries.
- Verified maxDepth 2 rejects the cycle-closing node at depth 3 with the expected SyntaxError and restores the exact caller map; retrying the same graph/map at maxDepth 3 closes the cycle finitely and preserves all marks.
- Reused the existing Parser test file/function; no production changes or new test files.
- Plan: docs/plans/2026-12-18-parser-coverage-increment-105.md.
- Test execution and independent Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 106 — repeated shared-cycle sibling expansion

- Extended the existing path-restoration test with two distinct siblings that both traverse the same self-cyclic descendant, followed by a malformed final sibling.
- Verified failure unwinds all transient path marks; after repairing the final sibling to integer 37, retrying with the same map independently expands both cycle branches and leaves no path marks.
- Reused the existing Parser test file/function; no production changes or new test files.
- Plan: docs/plans/2026-12-18-parser-coverage-increment-106.md.
- Test execution and independent Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 107 — mixed empty/shared-cycle references and depth retry

- Extended the existing path-restoration test with an empty-array sibling, two nested wrappers to one shared self-cycle, and a direct reference to that cycle.
- Verified maxDepth 3 rejects a wrapped cycle-closing node and restores caller-owned true/false path entries exactly; retrying the same graph/map at maxDepth 4 preserves the empty array and finitely closes all three cycle paths.
- Reused the existing Parser test file/function; no production changes or new test files.
- Plan: docs/plans/2026-12-18-parser-coverage-increment-107.md.
- Test execution and independent Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 108 — multi-level shared-cycle wrappers and repeated failure recovery

- Extended the existing path-restoration test with two differently deep wrapper chains converging on one self-cycle and a trailing out-of-range reference.
- Verified depth rejection at maxDepth 5, range rejection on retry at maxDepth 8, and exact caller-owned path-map preservation after both failures. After repairing the final object to integer 41, retrying the same graph/map independently closes both cycle chains and materializes the integer.
- Reused the existing Parser test file/function; no production changes or new test files.
- Plan: docs/plans/2026-12-18-parser-coverage-increment-108.md.
- Test execution and independent Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 109 — cross-linked cyclic component traversal and recovery

- Extended the existing path-restoration test with a three-node strongly connected component A → B → C → {A, B}, entered independently from each node, followed by an out-of-range reference.
- Verified the range SyntaxError after recursive expansion, exact caller-owned path-map preservation, and successful retry after repairing the final object to integer 43.
- Reused the existing Parser test file/function; no production changes or new test files.
- Plan: docs/plans/2026-12-18-parser-coverage-increment-109.md.
- Test execution and independent Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 110 — connected strongly connected components and staged retry

- Extended the existing path-restoration test with two connected cyclic components: A ↔ B reaches D ↔ E, F points to E, and the root also enters D directly.
- Verified nested-component depth rejection at maxDepth 5, trailing reference-range rejection on retry at maxDepth 8, exact caller path-map preservation after both failures, and successful finite expansion after repairing the final object to integer 47.
- Reused the existing Parser test file/function; no production changes or new test files.
- Plan: docs/plans/2026-12-18-parser-coverage-increment-110.md.
- Test execution and independent Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.


### Increment 111 — empty arrays, shared cycle entries and staged reference validation

- Extended the existing path-restoration test with an empty-array sibling, two independent entries into one shared two-node SCC, and a final reference repaired through negative-offset, out-of-range and integer states.
- Verified both validation errors, exact caller-owned path-map preservation after each failure, and successful retry with an empty array, two finite cycle expansions and integer 53.
- Reused the existing Parser test file/function; no production changes or new test files.
- Plan: docs/plans/2026-12-18-parser-coverage-increment-111.md.
- Test execution and independent Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.

### Increment 132 — composite-kind exact depth boundaries

- Added one grouped Parser test for all three ASCII composite root kinds (Array, Procedure, Dictionary), each accepted at maxDepth 1.
- Added both Array → Procedure → Dictionary and Dictionary → Procedure → Array nested paths; each rejects at maxDepth 2 and accepts at maxDepth 3.
- Checked the exact rejected opener position, cursor rollback, EOF consumption, and depth restoration.
- Reused `parser/parser_test.go`; no new test file and no production change.
- Plan: docs/plans/2026-12-18-parser-coverage-increment-132.md.
- Test execution and independent Lexer / Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.

### Increment 133 — Lexer hexadecimal primitive boundaries

- Extended the existing `TestHexDecode` with `isHex` accepted/rejected boundaries, all 16 `hexValue` mappings in both cases, and `lower` conversion / identity boundaries.
- Added empty-input success and independent invalid-high / invalid-low nibble checks to `hexDecode`; retained short and excess input checks.
- Reused `lexer/lexer_test.go`; no production changes or new test files.
- Plan: docs/plans/2026-12-18-lexer-coverage-increment-133.md.
- Test execution and independent Lexer / Parser coverprofiles remain pending; 100.0% statement coverage is not measured or accepted.

- Verification update: Go 1.23.2 is present, but source checkout failed on GitHub DNS. Go CI #1661 returned a failed job with no steps and its log endpoint returned NOT_FOUND; Runner Diagnostic #1275 failed. No test execution or coverage percentage is established.

### Increment 134 — Lexer whitespace and comment terminator matrix

- Expanded existing trivia test coverage for all six PostScript whitespace bytes and three non-whitespace near-misses.
- Added explicit token-position checks for comment termination at LF, CR, CRLF, and Form Feed, and comment-at-EOF behavior.
- Reused `lexer/lexer_test.go`; no new test file or production change.
- Plan: docs/plans/2026-12-18-lexer-coverage-increment-134.md.
- Actual Go test and coverprofile results remain pending; 100.0% statement coverage is not measured or accepted.

- Verification update: Go CI #1662 and Runner Diagnostic #1276 both failed without job steps; log retrieval returned NOT_FOUND for both. Local checkout remains blocked by GitHub DNS. No tests / coverprofiles are established; 100.0% statement coverage remains unmeasured.

### Increment 135 — Lexer nested string and malformed-string boundaries

- Added escaped-parenthesis behavior within multiple levels of nested literal strings; validated decoded content, original spelling, and following token offset.
- Added exact LexError assertions for unterminated nested strings and EOF after a trailing escape.
- Reused existing test functions in lexer/lexer_test.go; no production code changed.
- Plan: docs/plans/2026-12-18-lexer-coverage-increment-135.md.
- Test execution and coverprofiles are pending; 100.0% statement coverage remains unmeasured.

- Verification update for Increment 135: Go CI #1664 and Runner Diagnostic #1278 failed without job steps; both log retrieval attempts returned NOT_FOUND. Local checkout remains blocked by GitHub DNS. No tests or coverprofiles are established; 100.0% statement coverage remains unmeasured.

### Increment 136 — Lexer hexadecimal-string position and EOF matrix

- Added exact malformed-hex-byte positions after all seven PostScript whitespace byte / sequence cases: NUL, TAB, LF, FF, CR, CRLF, and SPACE.
- Added opening-delimiter error-position checks for unterminated hex strings at immediate EOF and after CRLF.
- Reused existing TestLexHexErrorPositionAfterCRLF in lexer/lexer_test.go; no production code changed.
- Plan: docs/plans/2026-12-18-lexer-coverage-increment-136.md.
- Test execution and coverprofiles are pending; 100.0% statement coverage remains unmeasured.

- Verification update for Increment 136: Go CI #1665 and Runner Diagnostic #1279 failed without job steps; both log retrieval attempts returned NOT_FOUND. Local checkout remains blocked by GitHub DNS. No tests or coverprofiles are established; 100.0% statement coverage remains unmeasured.

### Increment 137 — Lexer ASCII85 terminator and EOF boundaries

- Added incremental scanner checks for missing ASCII85 terminators, lone trailing tilde, non-terminating tilde sequence, and extra tilde before a terminator candidate.
- Asserted error category / message and exact opening delimiter position after CRLF while confirming the preceding Name token is returned independently.
- Reused `TestLexASCII85TerminatorAndEOFBoundaries` in `lexer/lexer_test.go`; no production code changed.
- Plan: `docs/plans/2026-12-18-lexer-coverage-increment-137.md`.
- Test execution and coverprofiles are pending; 100.0% statement coverage remains unmeasured.

- Verification update for Increment 137: Go CI #1666 and Runner Diagnostic #1280 failed without job steps; both log retrieval attempts returned NOT_FOUND. Local checkout remains blocked by GitHub DNS. No tests or coverprofiles are established; 100.0% statement coverage remains unmeasured.

### Increment 138 — Lexer ASCII85 adjacent-token and line-position matrix

- Added coverage for empty ASCII85 strings and direct adjacency between empty / non-empty ASCII85 strings.
- Asserted exact following Integer token offset / line / column after CR, LF, and CRLF following the terminator and within encoded payload before the terminator.
- Checked decoded value, raw token text, EOF offset, and token boundaries in `TestLexASCII85EmptyAndFollowingTokenPositions` in `lexer/lexer_test.go`.
- No production code changed. Plan: `docs/plans/2026-12-18-lexer-coverage-increment-138.md`.
- Test execution and coverprofiles are pending; 100.0% statement coverage remains unmeasured.

- Verification update for Increment 138: Go CI #1667 and Runner Diagnostic #1281 failed without job steps or logs_url. Local checkout remains blocked by GitHub DNS. No tests or coverprofiles are established; 100.0% statement coverage remains unmeasured.

### Increment 139 — Lexer ASCII85 composite delimiter and comment boundaries

- Added composite delimiter coverage for array, procedure, and dictionary tokens immediately following ASCII85 strings.
- Added comment-ending matrix (LF, CR, CRLF) and asserted the next integer token's exact position.
- Added a consistency assertion comparing repeated `Next()` calls with `All()` for the same source sequence.
- Test: `TestLexASCII85CompositeDelimiterAndCommentBoundaries` in `lexer/lexer_test.go`; no production code changed.
- Plan: `docs/plans/2026-12-18-lexer-coverage-increment-139.md`.
- Test execution and coverprofiles remain pending; 100.0% statement coverage remains unmeasured.

- Increment 139 verification: Go CI #1669 and Runner Diagnostic #1283 failed without usable job steps or logs_url. Tests and coverprofiles were not executed; 100.0% statement coverage remains unmeasured.

### Increment 140 — Lexer ASCII85 name, string, whitespace, and EOF boundaries

- Added adjacency cases for ASCII85 followed by LiteralName, ImmediatelyEvaluatedName, ordinary parenthesized String, and hexadecimal String.
- Asserted token kinds, values, source text, exact Start / End positions, and EOF offset.
- Added mixed space/TAB/comment cases terminated by LF, CR, and CRLF; asserted following-name positions and stable repeated EOF.
- Tests: `TestLexASCII85AdjacentNamesAndStringForms` and `TestLexASCII85MixedWhitespaceCommentAndStableEOF` in `lexer/lexer_test.go`.
- No production code changed. Plan: `docs/plans/2026-12-18-lexer-coverage-increment-140.md`.
- Test execution and coverprofiles remain pending; 100.0% statement coverage remains unmeasured.

- Increment 140 verification: Go CI #1671 and Runner Diagnostic #1285 failed without usable job steps or logs_url. Local Go commands and coverprofiles were not executed; 100.0% statement coverage remains unmeasured and unaccepted.

### Increment 141 — Lexer error recovery state and byte-position boundaries

- Added deterministic post-error `Next()` state coverage for malformed hexadecimal and ASCII85 strings, asserting the next valid integer token and its position.
- Added EOF stability after unterminated ASCII85 / parenthesized strings / trailing escapes.
- Added UTF-8 byte-offset and byte-column assertions for literal names and parenthesized strings, including token source spans.
- Tests: `TestLexErrorsLeaveDeterministicNextState`, `TestLexUnterminatedErrorsReachStableEOF`, and `TestLexUTF8PositionsUseByteOffsetsAndColumns` in `lexer/lexer_test.go`.
- No production code changed. Plan: `docs/plans/2026-12-18-lexer-coverage-increment-141.md`.
- Test execution and coverprofiles remain pending; 100.0% statement coverage remains unmeasured.

- Increment 141 verification: Go CI #1672 and Runner Diagnostic #1286 failed without usable job steps or logs_url. No local test execution or coverprofile is established; 100.0% statement coverage remains unmeasured.

### Increment 142 — Lexer binary-token error recovery boundaries

- Added deterministic cursor-recovery coverage for malformed binary Boolean, unresolved system-name, invalid fixed-point header, and unsupported encoded user-name tokens.
- Asserted that a subsequent Next() returns the trailing Name token at the exact post-error byte offset.
- Test: TestLexBinaryTokenErrorsLeaveDeterministicNextState in lexer/lexer_test.go. No production code changed.
- Plan: docs/plans/2026-12-18-lexer-binary-error-recovery-increment-142.md.
- Test execution and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

### Increment 143 — ParseSource lexical failure atomicity

- Added a source-to-AST integration regression proving valid prefix objects are not returned as a partial Program when a later string token is unterminated.
- Asserts original *lexer.LexError, exact byte offset / line / column, and message.
- Test: TestParseSourceEndToEnd subtest in parser/parser_test.go. No production code changed.
- Plan: docs/plans/2026-12-18-parser-source-lexical-atomicity-increment-143.md.
- Test execution and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

### Increment 144 — Parser top-level cursor invariants

- Added cursor assertions to token-stream boundary coverage for missing EOF, trailing tokens after EOF, and composite rollback.
- Added top-level valid-prefix / Illegal-token failure regression, checking nil Program, SyntaxError position, retained failing-token cursor, and stable cached error on repeated Parse.
- Tests: TestParseTokenStreamBoundaries and TestParseTopLevelFailureKeepsCursorAndCachedErrorStable in parser/parser_test.go. No production code changed.
- Plan: docs/plans/2026-12-18-parser-top-level-cursor-invariants-increment-144.md.
- Test execution and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

### Increment 145 — Parser atom payload validation matrix

- Extended malformed atom payload cases for nil Integer / Real and invalid LiteralName / ImmediatelyEvaluatedName values.
- Every malformed atom follows a valid Integer prefix; assertions cover nil Program, concrete SyntaxError, exact position/message, cursor retention at the malformed token, and cached error identity on repeated Parse.
- Test: TestParseRejectsMalformedAtomPayloads in parser/parser_test.go. No production code changed.
- Plan: docs/plans/2026-12-18-parser-atom-payload-matrix-increment-145.md.
- Test execution and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

### Increment 146 — Parser atom source/value consistency

- Extended TestParseAllAtomKinds to validate source spelling and semantic value as distinct Token fields across numbers, name forms, escaped names, and escaped strings.
- For every AST atom, checks Token.Text equals `source[Start.Offset:End.Offset]`, span bounds are valid, and Token.Kind / Value / Executable are correct.
- Test: TestParseAllAtomKinds in parser/parser_test.go. No production code changed.
- Plan: docs/plans/2026-12-18-parser-atom-source-value-consistency-increment-146.md.
- Test execution and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

### Increment 147 — Parser token position metadata

- Added TestParsePreservesAtomSourcePositions: successful AST atoms retain the exact Token.Start / End structs.
- Added TestParseAtomPositionErrorUsesStartAndKeepsCursor: malformed atom payload errors point to Token.Start, preserve failure cursor, and retain cached error identity on repeated Parse.
- Source-relative offset/span validity is intentionally not enforced by Parser because Parser has no original source bytes; it remains a Lexer/source-producer contract.
- Tests are in parser/parser_test.go. Plan: docs/plans/2026-12-18-parser-token-position-metadata-increment-147.md.
- Tests and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

### Increment 148 — Parser nested Dictionary rollback

- Added TestParseNestedDictionaryFailureRollsBackAndCachesError for nested dictionary mismatched-delimiter handling.
- Covers precise error anchor/message, outermost parser cursor rollback, and cached error identity across repeated Parse.
- Retains existing Dictionary contract: ordered operands are preserved without parser-level key/value pairing or key-type validation.
- Test is in parser/parser_test.go. Plan: docs/plans/2026-12-18-parser-nested-dictionary-rollback-increment-148.md.
- Tests and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

### Increment 149 — Parser mixed composite failure rollback

- Added TestParseMixedCompositeFailureRollsBackAndCachesError for cross-kind Array → Procedure → Dictionary → Array nesting.
- Exercises a mismatched ProcedureEnd inside the innermost Array and checks exact error anchoring.
- Verifies all enclosing parser frames unwind: top-level cursor returns to zero and composite depth returns to zero.
- Repeated Parse preserves cached error identity and parser state.
- Test is in parser/parser_test.go. Plan: docs/plans/2026-12-18-parser-mixed-composite-failure-increment-149.md.
- Tests and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

### Increment 150 — Parser mixed composite EOF rollback

- Added TestParseMixedCompositeEOFUnwindsAndCachesError for cross-kind Array → Procedure → Dictionary → Array EOF truncation.
- Covers explicit EOF and absent EOF token streams, exact end-position semantics, full cursor/depth unwind, and cached error stability.
- Test is in parser/parser_test.go. Plan: docs/plans/2026-12-18-parser-mixed-composite-eof-increment-150.md.
- Tests and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

### Increment 151 — Parser illegal token before EOF

- Added TestParseMixedCompositeIllegalTokenBeforeEOFUnwindsAndCachesError for an Illegal token inside a mixed composite tree, followed by EOF.
- Covers error precedence and exact position, full parser cursor/depth unwind, and cached error stability.
- Test is in parser/parser_test.go. Plan: docs/plans/2026-12-18-parser-illegal-token-before-eof-increment-151.md.
- Tests and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

 
### Increment 152 — Parser unknown token kind

- Added TestParseMixedCompositeUnknownTokenKindUnwindsAndCachesError for the default unknown-token-kind branch under mixed nested composites.
- Covers exact error message / position, full cursor and depth rollback, and cached error stability.
- Test is in parser/parser_test.go. Plan: docs/plans/2026-12-18-parser-unknown-token-kind-rollback-increment-152.md.
- Tests and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

 
### Increment 153 — Parser composite executable attribute locality

- Added TestParseCompositeExecutableAttributesAreLocal for mixed nested Procedure / Array / Dictionary AST shape.
- Covers executable vs literal semantics and confirms child execution flags are not inherited from composite parents.
- Test is in parser/parser_test.go. Plan: docs/plans/2026-12-18-parser-composite-executable-locality-increment-153.md.
- Tests and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

 
### Increment 154 — BOS array executable attribute locality

- Added TestParseBOSArrayExecutableAttributesRemainLocal for BOS wrapper and nested Type 9 array executable-attribute locality.
- Covers nested array, literal name, and executable name mapping without parent/child attribute leakage.
- Test is in parser/parser_test.go. Plan: docs/plans/2026-12-18-bos-array-executable-locality-increment-154.md.
- Tests and coverprofiles remain pending; Lexer / Parser 100.0% statement coverage remains unmeasured.

 
### Increment 155 — BOS cycle-closing array attribute preservation

- Added a regression test for executable-attribute preservation on a cycle-closing Type 9 array.
- Covers finite cycle closure and reference-path cleanup.
- Test is colocated in parser/parser_test.go. Plan: docs/plans/2026-12-18-bos-cycle-closing-array-attributes-increment-155.md.
- Tests and coverage remain pending; no pass percentage is claimed.


### Increment 156 — BOS depth budget across ASCII composite kinds

- Added cross-container BOS depth-boundary coverage for ASCII Array, Procedure, and Dictionary.
- Verifies failure rollback/cache stability and exact-boundary AST acceptance.
- Test is colocated in parser/parser_test.go. Plan: docs/plans/2026-12-18-bos-depth-across-ascii-composites-increment-156.md.
- Tests and coverage remain pending; no pass percentage is claimed.


### Increment 157 — BOS default depth limit for referenced array chains

- Added a default-depth boundary regression for deeply nested Type 9 array references.
- Covers 255-level acceptance and 256-level rejection at the default limit of 256, plus AST and failure-state assertions.
- Test is colocated in parser/parser_test.go. Plan: docs/plans/2026-12-18-bos-default-depth-chain-increment-157.md.
- Tests and coverage remain pending; no pass percentage is claimed.


### Increment 158 — BOS top-level isolation and failure atomicity

- Added cross-top-level cycle-isolation coverage and Parse-level partial-result suppression for malformed later BOS roots.
- Verifies parser error location, cursor/depth state, and cached error identity.
- Test is colocated in parser/parser_test.go. Plan: docs/plans/2026-12-18-bos-top-level-isolation-increment-158.md.
- Tests and coverage remain pending; no pass percentage is claimed.
undefinedundefinedundefined

## Increment 233 — resolver-aware source parsing lexical failure
- [x] Added an end-to-end resolver-aware source parsing test with two BOS system-name references followed by malformed string syntax.
- [x] Checks resolver invocation order, nil partial Program, and preservation of the original lexical error type / position / message.
- [x] Tests remain consolidated in `parser/parser_test.go`; no new test file.
- [ ] Runtime execution and coverage measurement remain unverified.

## Increment 234 — nil system-name resolver API equivalence
- [x] Added end-to-end API equivalence coverage for nil resolver behavior with executable/literal Type 3 and Type 6 BOS names.
- [x] Verifies deep AST equality, encoded indices/literal bits, token kinds, and AST execution attributes.
- [x] Tests remain consolidated in `parser/parser_test.go`; no new test file.
- [ ] Runtime execution and coverage measurement remain unverified.

## Increment 235 — mixed BOS system-name resolver outcomes
- [x] Added end-to-end mixed resolver outcome coverage in one BOS sequence: resolved executable Type 3, unresolved literal Type 3, and resolved Type 6.
- [x] Verifies resolver invocation order/count, resolved token values, unresolved encoded metadata, and AST execution attributes.
- [x] Tests remain consolidated in `parser/parser_test.go`; no new test file.
- [ ] Runtime execution and coverage measurement remain unverified.

## Increment 236 — repeated BOS system-name references
- [x] Added source-to-AST coverage proving repeated identical BOS name indices are resolved independently per occurrence.
- [x] Covers successful empty-string Type 3 literal name followed by a distinct Type 6 immediate name; checks callback order/count and AST semantics.
- [x] Existing Lexer tests already cover repeated-index resolution and empty-success semantics; no duplicate Lexer coverage added.
- [ ] Runtime execution and coverage measurement remain unverified.

## Increment 237 — BOS byte-order AST equivalence
- [x] Added source-to-AST equivalence coverage for normal BOS variants 128, 129, 130, and 131.
- [x] Covers Type 3 executable/literal and Type 6 name records; verifies resolver invocation order/count, token kinds/values, and execution attributes.
- [x] Compares complete ASTs across equivalent byte-order encodings.
- [ ] Runtime execution and coverage measurement remain unverified.

## Increment 238 — inline BOS payload metadata integration
- [x] Added public `ParseSource` integration coverage for an executable Type 3 inline UTF-8 name and a literal Type 5 inline UTF-8 string.
- [x] Verifies inline payload offsets/byte lengths are decoded into exact AST values and preserves token/execution semantics.
- [ ] Runtime execution and coverage measurement remain unverified.

## Increment 239 — out-of-order inline payload offsets
- [x] Added public `ParseSource` coverage for multiple BOS inline strings whose physical payload order differs from object-record order.
- [x] Verifies AST ordering, exact string values, token kinds, and literal execution attributes are preserved.
- [ ] Runtime execution and coverage measurement remain unverified.

## Increment 240 — shared inline payload references
- [x] Added public `ParseSource` coverage where a Type 3 inline name and Type 5 inline string reference the same byte range.
- [x] Verifies independent AST token kinds, values, order, and executable/literal semantics.
- [ ] Runtime execution and coverage measurement remain unverified.

## Increment 241 — nested arrays with inline payloads
- [x] Added public `ParseSource` coverage combining nested Type 9 array references with inline Type 5 string and Type 3 literal name records.
- [x] Verifies nested AST shape, exact values/token kinds, literal semantics, and shared referenced records across paths.
- [ ] Runtime execution and coverage measurement remain unverified.


## Increment 242 — nested BOS system-name resolution
- [x] Added public `ParseSourceWithSystemNameResolver` coverage for system-name records nested beneath a Type 9 array reference.
- [x] Verifies resolver traversal order and distinct Type 3 executable, Type 3 literal, and Type 6 AST semantics.
- [ ] Runtime execution and coverage measurement remain unverified.


## Increment 243 — shared nested BOS name resolver occurrences
- [x] Added public `ParseSourceWithSystemNameResolver` coverage for one Type 3 name object referenced through two nested Type 9 array paths.
- [x] Verifies per-occurrence resolver invocation for the same object index and distinct resolved AST values.
- [x] Verifies executable Name semantics are preserved on both paths.
- [ ] Runtime execution and coverage measurement remain unverified.


## Increment 244 — source-level BOS dictionary integration
- [x] Added source-level coverage for a BOS array embedded as a dictionary value.
- [x] Verifies nested array materialization and its integer leaf.
- [x] Verifies dictionary operand order and following sibling key/value preservation.
- [ ] Runtime execution and coverage measurement remain unverified.


## Increment 245 — nested composite BOS rollback
- [x] Covers malformed BOS under Dictionary -> Array nesting with a valid preceding operand.
- [x] Covers rollback to a non-zero entry cursor and non-zero entry depth.
- [x] Covers stable BOS error message/source position and retry without token consumption.
- [ ] Runtime execution and coverage measurement remain unverified.


## Increment 246 — repeated BOS token expansion isolation
- [x] Covers two BOS token occurrences sharing one self-referential sequence.
- [x] Verifies independent cycle-path state and finite AST expansion per token.
- [x] Verifies token-specific source spans and no aliasing between materialized AST nodes.
- [ ] Runtime execution and coverage measurement remain unverified.


## Increment 247 — overlapping BOS success/failure isolation
- [x] Covers two BOS token object-table views sharing overlapping backing storage.
- [x] Covers first-token successful AST materialization followed by second-token malformed payload failure.
- [x] Verifies source-position accuracy, cursor rollback/stability, and isolation of the earlier AST.
- [ ] Runtime execution and coverage measurement remain unverified.


## Increment 248 — shared nested BOS records from distinct token roots
- [x] Covers two BOS tokens with overlapping object-table views and different root records.
- [x] Verifies shared nested graph records expand into independent AST trees.
- [x] Verifies token-specific spans, AST mutation isolation, caller-input isolation, and successful parser completion.
- [ ] Runtime execution and coverage measurement remain unverified.


## Increment 249 — shared cyclic BOS roots across tokens
- [x] Covers two declared BOS roots entering a shared mutual-cycle graph at different nodes.
- [x] Covers repeated use of that graph by two tokens with distinct source spans.
- [x] Verifies cycle closure is finite and independently materialized, sibling leaf values remain intact, and AST mutations do not cross token boundaries.
- [x] Verifies exact max-depth acceptance and one-level-below atomic failure.
- [ ] Runtime execution and coverage measurement remain unverified.


## Increment 250 — shared cyclic roots with depth and failure isolation
- [x] Covers shallow and deep roots converging on the same mutual-cycle object records.
- [x] Covers exact max-depth acceptance for both entry paths and one-level-below rejection for the deeper path.
- [x] Covers shared traversal-path map reuse across failure, success, and retry.
- [x] Verifies traversal cleanup preserves caller-owned marks and does not contaminate the other root.
- [ ] Runtime execution and coverage measurement remain unverified.


## Increment 251 — empty and adjacent ranges around shared BOS cycles
- [x] Covers zero-length array reference at the exact sequence end alongside non-empty adjacent ranges.
- [x] Covers an outer root combining empty, cyclic, and primitive siblings.
- [x] Covers direct entry into the same shared cycle from another root.
- [x] Verifies finite cycle closure, preserved sibling order and leaf values, and traversal-path cleanup.
- [ ] Runtime execution and coverage measurement remain unverified.


### Increment 768 — BOS empty-reference parse failure atomicity

- Added `FuzzParserBOSEmptyReferenceFailureAtomicity` to `parser/parser_test.go`.
- Covers parse-level failure atomicity for multiple empty Type 9 roots, generated negative/beyond-end offsets, and non-zero parser entry cursors.
- Verifies no partial Program escapes, exact BOS SyntaxError position, cursor/depth restoration, and cached error identity.
- Runtime execution and coverage measurement remain pending; no coverage percentage or passing test result is claimed.


### Increment 769 — Nested Array BOS failure rollback

- Added `FuzzParserNestedArrayBOSErrorRollback` to `parser/parser_test.go`.
- Covers BOS materialization failures inside one to four nested ordinary Arrays, including a non-zero top-level parser cursor.
- Verifies diagnostic-position/rollback-cursor independence, no partial Program, complete depth unwind, and cached error stability.
- Runtime execution and coverage measurement remain pending; no coverage percentage or passing test result is claimed.


### Increment 770 — Procedure BOS failure rollback

- Added `FuzzParserNestedProcedureBOSErrorRollback` to `parser/parser_test.go`.
- Covers BOS materialization failures inside one to four nested ordinary Procedures, including a non-zero top-level parser cursor.
- Verifies diagnostic-position/rollback-cursor independence, no partial Program, complete depth unwind, and cached error stability.
- Runtime execution and coverage measurement remain pending; no coverage percentage or passing test result is claimed.


### Increment 771 — Dictionary BOS failure rollback

- Added `FuzzParserNestedDictionaryBOSErrorRollback` to `parser/parser_test.go`.
- Covers BOS materialization failures inside one to four nested Dictionaries, including a non-zero top-level parser cursor.
- Verifies diagnostic-position/rollback-cursor independence, no partial Program, complete depth unwind, and cached error stability.
- Runtime execution and coverage measurement remain pending; no coverage percentage or passing test result is claimed.


### Increment 772 — Mixed composite BOS failure rollback

- Added `FuzzParserMixedCompositeBOSErrorRollback` to `parser/parser_test.go`.
- Covers BOS materialization failures nested within two to six heterogeneous Array, Procedure, and Dictionary wrappers.
- Verifies diagnostic-position/rollback-cursor independence, no partial Program, complete depth unwind, and cached error stability.
- Runtime execution and coverage measurement remain pending; no coverage percentage or passing test result is claimed.


### Increment 773 — BOS and ordinary-token interleaving consistency

- Added `FuzzParserBOSOrdinaryTokenInterleaving` to `parser/parser_test.go`.
- Covers multiple valid BOS objects interleaved with ordinary operands before a malformed BOS sequence, plus an unreachable trailing operand.
- Verifies successful-prefix cursor advancement, failing-token cursor preservation, exact diagnostic position, no partial Program, and cached error stability.
- Runtime execution and coverage measurement remain pending; no coverage percentage or passing test result is claimed.


### Increment 774 — Composite and BOS maximum-depth boundaries

- Added `FuzzParserCompositeDepthBoundaries` to `parser/parser_test.go`.
- Covers heterogeneous Array, Procedure, and Dictionary nesting at the exact configured depth and one level beyond.
- Covers BOS child acceptance below the limit and rejection at the limit.
- Verifies exact diagnostics, outermost cursor rollback, no partial Program, depth restoration, and cached error stability.
- Runtime execution and coverage measurement remain pending; no coverage percentage or passing test result is claimed.


### Increment 775 — Deep mixed-composite BOS levels

- Added `FuzzParserDeepCompositeBOSLevels` to `parser/parser_test.go`.
- Covers BOS tokens at root and successive nested Array, Procedure, and Dictionary levels.
- Exercises the deepest allowed BOS depth and the first rejected depth.
- Verifies successful consumption, exact overflow position, outermost rollback, nil partial Program, depth restoration, and cached error stability.
- Runtime execution and coverage measurement remain pending; no coverage percentage or passing test result is claimed.


### Increment 776 — Sequential composite depth recovery

- Added `FuzzParserSequentialCompositeDepthRecovery` to `parser/parser_test.go`.
- Covers multiple successful top-level composite siblings before a later over-depth sibling, with mixed Array, Procedure, and Dictionary nesting.
- Verifies successful-prefix consumption, rollback only to the failing sibling opener, exact overflow location, no partial Program, depth restoration, cached error identity, and isolation of a fresh Parser instance.
- Runtime execution and coverage measurement remain pending; no coverage percentage or passing test result is claimed.


### Increment 777 — Nested composite syntax-error rollback

- Added `FuzzParserNestedCompositeErrorRollback` to `parser/parser_test.go`.
- Covers malformed closing delimiters at variable levels of mixed Array, Procedure, and Dictionary nesting after a valid top-level prefix.
- Verifies exact error location/message, no partial Program, rollback to the failing top-level opener, successful-prefix cursor preservation, depth restoration, and cached error stability.
- Runtime execution and coverage measurement remain pending; no coverage percentage or passing test result is claimed.


## Increment 1 — end-to-end radix parsing integration
- [x] Added `TestParseSourceEveryRadixDigitValue` to the existing parser test module.
- [x] Verifies the complete source → lexer → parser path for every legal digit in every radix 2..36, including uppercase letters and multi-digit accumulation.
- [x] Checks exact Integer AST values and preservation of source spelling and byte offsets.
- [ ] Runtime test and coverage execution remain unverified; no coverage percentage claimed.

- [ ] CI execution not successful: Go CI #2650 and Runner Diagnostic #2264 failed with empty step lists; logs unavailable (`BlobNotFound`). Runtime validation remains pending.


## Increment 811 — finite real payload validation
- [x] Parser rejects NaN and positive/negative infinity in caller-provided ASCII Real token payloads.
- [x] Parser rejects non-finite binary real object values and homogeneous number-array real elements.
- [x] Tests cover all three paths and preserve valid zero, maximum finite, and signed smallest-subnormal values.
- [ ] Runtime tests and coverage not executed; no coverage percentage claimed.

- [ ] CI execution not successful: Go CI #2653 and Runner Diagnostic #2267 failed with empty step lists; logs unavailable (`BlobNotFound`). Runtime validation remains pending.


## Increment 812 — raw BOS IEEE-754 parser integration
- [x] End-to-end raw BOS real-record coverage added to the existing parser test module.
- [x] Tests exercise all four byte-order/native-real header variants.
- [x] NaN and ±Inf must be rejected; finite float32 signed zero, subnormal, normal, and maximum values must survive as Real AST atoms, preserving negative zero.
- [ ] Runtime tests and coverage not executed; no coverage percentage claimed.

- [ ] CI execution not successful: Go CI #2654 and Runner Diagnostic #2268 failed with empty step lists; logs unavailable (`BlobNotFound`). Runtime validation remains pending.


## Increment 813 — fixed-point numeric source-to-AST matrix
- [x] Added end-to-end Parser coverage for BOS type-2 fixed-point records across scales 0–31 and signed 32-bit boundaries in both byte orders.
- [x] Added end-to-end homogeneous-array coverage for all 16-bit and 32-bit fixed-point scales, both byte orders and signed extrema.
- [x] Asserted exact scaled values and Integer-versus-Real AST token kinds.
- [ ] Runtime tests and coverage not executed; no coverage percentage claimed.

- [ ] CI execution not successful: Go CI #2656 and Runner Diagnostic #2270 failed with empty step lists; logs unavailable (`BlobNotFound`). Runtime validation remains pending.


## Increment 814 — decimal real signed-zero and underflow
- [x] Added end-to-end Parser regression coverage for signed decimal zero, including exponent/trailing-dot spellings.
- [x] Added positive/negative underflow-to-zero and minimum subnormal bit-pattern assertions.
- [x] Verified intended exact IEEE-754 bit preservation at both Lexer token and Parser AST boundaries.
- [ ] Runtime tests and coverage not executed; no coverage percentage claimed.

- [ ] CI execution not successful: Go CI #2657 and Runner Diagnostic #2271 failed with empty step lists; logs unavailable (`BlobNotFound`). Runtime validation remains pending.


## Increment 815 — promoted decimal integer rounding boundaries
- [x] Added Lexer coverage for int64 maximum/minimum and the first out-of-range decimal integers.
- [x] Added exact float64 bit assertions around the 2^63 rounding tie and adjacent representable values for both signs.
- [x] Added Parser source-to-AST checks proving promoted decimal integers and equivalent scientific-notation reals produce identical bits and Real token kinds.
- [ ] Runtime tests and coverage not executed; no coverage percentage claimed.

- [ ] CI execution not successful: Go CI #2659 and Runner Diagnostic #2273 failed with empty step lists; logs unavailable (`BlobNotFound`). Runtime validation remains pending.


## Increment 816 — decimal exponent boundaries
- [x] Added Lexer coverage for long zero-padded exponent fields and signed/case variants.
- [x] Added maximum finite, minimum subnormal, and negative underflow bit-pattern checks.
- [x] Added numeric overflow diagnostic and token-start position assertions; malformed exponent spellings remain names.
- [ ] Runtime tests and coverage not executed; no coverage percentage claimed.

- [ ] CI execution not successful: Go CI #2660 and Runner Diagnostic #2274 failed with empty step lists; logs unavailable (`BlobNotFound`). Runtime validation remains pending.


## Increment 817 — decimal exponent token boundaries and source spans
- [x] Added Lexer regression coverage for multiple exponent-form Real tokens in one source stream.
- [x] Covered token text/value and exact source spans across CRLF comment termination, tab separation, and LF.
- [x] Checked EOF location after the final token.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing test result is claimed.
- [x] No push workflow run was returned for test commit `31f5645`.



## Increment 818 — decimal exponent source-to-AST integration
- [x] Added Parser end-to-end coverage through the public `ParseSource` entry point.
- [x] Covers positive/negative exponent forms, leading-dot mantissa, minimum positive subnormal, negative underflow signed zero, and maximum finite float64.
- [x] Verifies AST Real kinds, original token spelling, exact IEEE-754 bit patterns, and byte-accurate spans across CRLF/LF.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] No push workflow run was returned for test commit `d6c1cba`.



## Increment 819 — decimal exponent malformed-name and overflow diagnostics
- [x] Added Parser public-API coverage for malformed exponent-like spellings retained as executable Name atoms.
- [x] Added overflow propagation coverage asserting original Lexer error type, message, and source position.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] No push workflow run was returned for test commit `9a73944`.



## Increment 820 — numeric token classes inside composite objects
- [x] Added Parser regression coverage for mixed numeric/name token classes inside arrays, procedures, and dictionaries.
- [x] Verifies integer, decimal Real, exponent Real, literal numeric-looking names, and malformed numeric-like executable names preserve expected classification.
- [x] Checks composite node kinds, child ordering, spelling, values, and executable flags.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] No push workflow run was returned for test commit `84830a4`.



## Increment 821 — composite delimiter diagnostics after exponent operands
- [x] Added Parser coverage for unterminated arrays, procedures, and dictionaries following exponent Real operands.
- [x] Added mismatched-delimiter cases and asserted exact syntax diagnostic positions.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] No push workflow run was returned for test commit `11b3c10`.



## Increment 822 — mixed nested composites and depth boundaries
- [x] Added mixed nested array/procedure/dictionary/array AST coverage at the exact configured maximum depth.
- [x] Added one-level-over-limit test asserting the rejected composite opener position.
- [x] Added deeply nested mismatched delimiter test asserting the offending closer position.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] Push workflows for test commit `73f8115` failed with empty job steps and unavailable logs (Go CI #2666; Runner Diagnostic #2280); this does not establish a test-code failure.


## Increment 823 — default composite nesting limit boundary
- [x] Added public-API coverage for the default 256-level nesting limit.
- [x] Verifies exact-limit nested arrays parse with full AST depth.
- [x] Verifies depth 257 is rejected at the 257th opener with exact byte/line/column position.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] No push workflow run was returned for test commit `d00c9cf`.



## Increment 824 — nested composite trivia and source-position preservation
- [x] Added nested mixed-composite coverage with comments and mixed CRLF/LF line endings.
- [x] Verifies exact token spans for nested array/procedure/dictionary openers and leaf atoms, plus AST key/value order.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] Go CI #2668 and Runner Diagnostic #2282 failed for test commit `2f9157c`, but both jobs had no steps and no logs URL; treat as infrastructure/diagnostic gap.



## Increment 825 — empty nested composites and EOF diagnostics
- [x] Added AST coverage for empty arrays, procedures, dictionaries, and combinations nested inside each other.
- [x] Added nested EOF diagnostics for array, procedure, and dictionary contexts, including CRLF line-position handling.
- [x] Assertions include exact diagnostic text and EOF byte/line/column.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] Go CI #2669 and Runner Diagnostic #2283 failed for test commit `a2f8335`, but both jobs had no steps and no logs URL; treat as infrastructure/diagnostic gap.



## Increment 826 — lexical delimiters and adjacent token boundaries
- [x] Added string-payload delimiter isolation coverage for parentheses, escaped delimiters, backslashes, composite delimiter spellings, and comment markers.
- [x] Added adjacent composite/literal-name/immediately-evaluated-name/string boundary coverage.
- [x] Checks AST ordering, token kinds, source spellings, decoded string/name values, and executable flags.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] No push workflow run was returned for test commit `da7e023`.



## Increment 827 — executable and literal name attributes in nested contexts
- [x] Added nested procedure and dictionary coverage for executable Name, LiteralName, and ImmediatelyEvaluatedName.
- [x] Verifies AST order, original token spelling, decoded name values, token kinds, and executable flags.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] No push workflow run was returned for test commit `3b89452`.



## Increment 828 — escaped names, empty names, and lexical error propagation
- [x] Added parser coverage for hexadecimal-escaped name bytes (space, hash, slash) across executable, literal, and immediately evaluated names.
- [x] Added empty literal and immediately evaluated name cases, preserving token kind and empty decoded value.
- [x] Added public ParseSource checks that malformed/incomplete name escapes propagate Lexer errors at exact source positions.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] No push workflow run was returned for test commit `67a2cc0`.



## Increment 829 — escaped names as dictionary keys and nested values
- [x] Added dictionary key/value coverage for escaped whitespace, angle-bracket, hash, and slash bytes.
- [x] Added nested array and procedure name cases to ensure escaped bytes remain name data rather than structural delimiters.
- [x] Verifies dictionary ordering, source spellings, decoded values, and executable flags.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] No push workflow run was returned for test commit `a14b1df`.



## Increment 830 — multibyte and escaped delimiter name decoding
- [x] Added UTF-8 multi-byte name decoding coverage using consecutive hexadecimal byte escapes.
- [x] Added mixed ordinary/escaped byte and upper/lowercase hexadecimal coverage.
- [x] Added escaped parentheses, brackets, braces, angle brackets, percent, slash, and hash within nested names.
- [x] Checks source spelling, decoded values, token classes, AST nesting/order, and executable flags.
- [ ] Runtime tests and coverage measurement remain unverified; no coverage percentage or passing result is claimed.
- [x] No push workflow run was returned for test commit `aeb785b`.



## Increment 831 — escaped-name source positions and error propagation
- [x] Validates escaped-name token spans across comments and LF/CRLF/CR line endings.
- [x] Validates original source slices and parser AST nested token positions.
- [x] Validates malformed hexadecimal name escape error type and exact byte offset/line/column.
- [ ] Runtime validation and coverage measurement remain pending; no passing result or coverage percentage claimed.
- [x] No push workflow run returned for test commit `2e463f7`.



## Increment 832 — empty-name boundaries and nested malformed-name propagation
- [x] Covers empty literal and immediately-evaluated name token kinds, spelling, values, and ordering adjacent to delimiters/comments.
- [x] Covers nested array/procedure AST placement after comment skipping.
- [x] Covers exact malformed hexadecimal name error type and location in array, dictionary, and nested procedure contexts.
- [ ] Runtime validation and coverage measurement remain pending; no pass or coverage percentage claimed.
- [x] No push workflow run returned for test commit `a17ba7a`.

 
## Increment 833 — escaped-name arbitrary-byte round-trip fuzzing
- [x] Added `FuzzParserEscapedNameByteRoundTrip` to the existing `parser/parser_test.go`.
- [x] Seeded empty, ASCII, delimiter, whitespace, control, high-bit, and mixed binary name bytes.
- [x] Exercised public `ParseSource` using `#XX` escapes and asserted byte-exact decoded payload, token kind, source spelling, AST placement, and exact source span.
- [ ] Runtime tests and independent Lexer/Parser coverage measurement remain unexecuted; no passing result or percentage is claimed.
- [x] No push workflow run was returned for implementation commit `0ff53d48ee898e9980e152e729fa9684fb84620c`.


 
## Increment 834 — opaque binary payload CRLF boundary fuzzing
- [x] Added `FuzzLexerAdvanceOpaqueCRLFBoundarySplits` to the existing `lexer/lexer_test.go`.
- [x] Fuzzes arbitrary byte payloads at every split position, including CRLF split boundaries.
- [x] Asserts intermediate byte offset, line/column, pendingCR state, and final equivalence with an independent reference model.
- [ ] Runtime tests and independent Lexer/Parser coverage measurement remain unexecuted; no passing result or percentage is claimed.
- [x] No push workflow run was returned for implementation commit `3c979284b7d5191c3bed0a07d188976dd6e690b5`.

 
## Increment 835 — binary token truncation and bounds fuzzing
- [x] Added `FuzzLexerBinaryTokenTruncationAndBounds` to the existing `lexer/lexer_test.go`.
- [x] Exercises binary token introducers 128–159 at every payload prefix length.
- [x] Validates LexError types/positions, successful token spans/source text, and lexer state bounds.
- [ ] Runtime tests and independent Lexer/Parser coverage measurement remain unexecuted; no passing result or percentage is claimed.
- [x] Go CI run `50469503189` and Runner Diagnostic run `50469503158` failed with empty job step lists; root cause is undetermined.

 
## Increment 836 — BOS decoder structural bounds fuzzing
- [x] Added `FuzzDecodeBinaryObjectSequenceBounds` to the existing `lexer/lexer_test.go`.
- [x] Fuzzes BOS type, top-level count, header size, and arbitrary payloads across byte-order variants.
- [x] Validates successful sequence metadata, top-level bounds, and all array-reference ranges.
- [ ] Runtime tests and independent Lexer/Parser coverage measurement remain unexecuted; no passing result or percentage is claimed.
- [x] No push workflow run was returned for implementation commit `70b04af0c05cd1ee5deb24f755dd34554a34eeea`.

 
## Increment 837 — BOS system-name index and resolver fuzzing
- [x] Added `FuzzBOSSystemNameIndexResolution` to the existing `lexer/lexer_test.go`.
- [x] Exercises Type 3/6 records with arbitrary unsigned 32-bit indices and resolver hit/miss behavior.
- [x] Verifies unresolved descriptor metadata, literal semantics, and exact resolver-returned bytes.
- [ ] Runtime tests and independent Lexer/Parser coverage measurement remain unexecuted; no passing result or percentage is claimed.
- [x] No push workflow run was returned for implementation commit `bdfa7714b41228e9d2e443809be797d754bebe28`.

 
## Increment 838 — BOS string-area reference boundary fuzzing
- [x] Added `FuzzBOSStringAreaReferenceBoundaries` to the existing `lexer/lexer_test.go`.
- [x] Covers shared and overlapping string/name references, zero-length strings, out-of-range offsets, alignment, and record-area overlap.
- [x] Verifies successful string/name values against exact source slices.
- [ ] Runtime tests and independent Lexer/Parser coverage measurement remain unexecuted; no passing result or percentage is claimed.
- [x] No push workflow run was returned for implementation commit `9bba12b5283dc9ad5cf70e770ce17c400370d59a`.

 
## Increment 839 — BOS array graph boundary fuzzing
- [x] Added `FuzzBOSArrayReferenceGraphBoundaries` to the existing `lexer/lexer_test.go`.
- [x] Covers cyclic, nested, shared, empty, aligned, unaligned, and out-of-range array references.
- [x] Verifies flat reference representation and bounded object-table ranges for successful decodes.
- [ ] Runtime tests and independent Lexer/Parser coverage measurement remain unexecuted; no passing result or percentage is claimed.
- [x] No push workflow run was returned for implementation commit `1ebdea893ca385d5d6a4a7645f48c0d0b7142e83`.

 
## Increment 840 — BOS scalar object field invariants
- [x] Added scalar-object fuzz coverage to `lexer/lexer_test.go`.
- [x] Covers null, integer, real/fixed-point, boolean, and mark encodings, including reserved fields and numeric boundaries.
- [ ] Runtime tests and independent Lexer/Parser coverage measurement remain unexecuted; no pass or percentage is claimed.
- [x] CI run 2686 and diagnostic run 2300 failed with no step summaries; job logs unavailable, cause undetermined.

 
## Increment 841 — BOS undefined object type rejection
- [x] Added fuzz coverage for undefined BOS object type codes in the existing Lexer test file.
- [x] Covers reserved codes 7, 8, and 11–127 with executable-bit variants.
- [ ] Runtime tests and Lexer/Parser coverage measurement remain pending; no pass or percentage is claimed.
- [x] No push workflow run was returned for implementation commit `c37bc01001cdd2f04bfbb91a3806ffa9dd1b5e6f`.

 
## Increment 842 — BOS name/string reference boundaries
- [x] Added name/string reference fuzz coverage in the existing Lexer test file.
- [x] Covers shared/overlapping data ranges, empty strings, system-name indexes, and malformed offsets/lengths.
- [ ] Runtime tests and Lexer/Parser coverage measurement remain pending; no pass or percentage is claimed.
- [x] No push workflow run was returned for implementation commit `bc5aa5f5c6e7edc667dc400d1e6705f136898ea4`.

 
## Increment 843 — BOS object/data region boundary fuzzing
- [x] Added object/data region boundary fuzzing to the existing Lexer test file.
- [x] Covers multiple strings, aligned/unaligned boundaries, shared/overlapping references, empty strings, and invalid ranges.
- [ ] Runtime tests and Lexer/Parser coverage measurement remain pending; no pass or percentage is claimed.
- [x] CI runs Go CI #2690 and Runner Diagnostic #2304 were created and queued at inspection.

 
## Increment 844 — BOS sequence framing and header-length fuzzing
- [x] Added normal/extended BOS header and payload framing fuzz coverage.
- [x] Covers all four BOS token types, declared lengths, truncation, and trailing-source boundaries.
- [ ] Runtime tests and Lexer/Parser coverage measurement remain pending; no pass or percentage is claimed.
- [x] No push workflow run was returned for implementation commit `3a5f81fb88811cde6e13c9ee98b3d21bb5e6973d`.

 
## Increment 845 — BOS opaque payload line-ending continuity
- [x] Added fuzz coverage for CR/LF/CRLF within BOS opaque payloads and CRLF split across payload/token boundaries.
- [x] Checks positions across two BOS tokens and intervening ordinary text for all four token types.
- [ ] Runtime tests and Lexer/Parser coverage measurement remain pending; no pass or percentage is claimed.
- [x] Runner Diagnostic run #2306 was queued; no Go CI run was returned at inspection.


## Increment 1154 — nil versus non-nil zero-capacity payload slices
- [x] Added `TestNewPreservesNilAndNonNilZeroCapacityPayloadSlices` to the existing `parser/parser_test.go`.
- [x] Covered nil and non-nil empty `[]any`, `[]byte`, and BOS object-table slices with zero capacity.
- [x] Asserted snapshot nilness and exact len/cap metadata, plus BOS payload pointer detachment.
- [ ] Runtime tests and independent Lexer/Parser coverage measurement remain unexecuted; no passing result or coverage percentage is claimed.
- [ ] Current commit CI and Runner Diagnostic outcomes pending.
- Test commit: `118506ac7bed1e4fc8f253bdcae1c89b14ff3108`.

- CI follow-up: Go CI run `50541693367` is pending with no jobs; Runner Diagnostic run `50541693403` is queued with job `155950772917` not started and no steps/logs. Lexer/Parser coverage remains unmeasured; no pass or percentage is claimed.


## Increment 1154 reconciliation
- Removed the redundant `TestNewPreservesNilAndNonNilZeroCapacityPayloadSlices` regression after confirming broader existing tests already cover nil/non-nil empty slices and BOS tables. No coverage claim is based on the removed test.

## Increment 1155 — Parser source-position helper boundary matrix
- [x] Added `TestParserSourcePositionHelperBoundaryMatrix` to the existing `parser/parser_test.go`.
- [x] Covers coordinate validity, offset/line delta rules, CRLF split boundary exception, coordinate completeness, and position ordering.
- [ ] Runtime tests and statement coverage measurement remain pending; no pass or percentage is claimed.
- Test commit: `e7f6f553ea837615cb1318a6ad8f489cc829684a`.
- CI run `50541959233` pending; Runner Diagnostic `50541959264` queued.


## Increment 1155 correction
- Removed the duplicate Parser helper-matrix test in commit `c8ba1af5d49362f237151fae16055b714448ba9d`; the existing `TestParserValidationHelperContracts` already covers the same helper cases. No new Parser coverage is attributed to Increment 1155.

## Increment 1156 — Lexer decimal-radix prefix classifier
- [x] Added `TestHasDecimalRadixPrefixBoundaries` to existing `lexer/lexer_test.go`.
- [x] Isolated the prefix-classification contract from radix-value/suffix validation.
- [ ] Lexer and Parser statement coverage profiles are not yet available; 100% gates remain unverified.
- Test commit: `8c04d8af5ee559a431cdc8b064c87ffb6f9102c5`.
- Go CI `50542294870` pending without jobs; Runner Diagnostic `50542294853` queued with job `155952632905` not started.


## Increment 1157 — coverage audit and CI queue status
- [x] Re-audited the recent Parser depth-overflow, binary array range, and nil materialization-budget edge cases; existing Parser tests already exercise these paths. No duplicate tests added.
- [x] Confirmed the Increment 1155 helper-matrix test was removed; do not attribute additional Parser coverage to it.
- [x] Increment 1156 adds focused Lexer prefix-classification cases in the existing lexer/lexer_test.go.
- [ ] Runtime statement-coverage profiles remain unavailable. Go CI `50542294870` is pending without jobs; Runner Diagnostic `50542294853` is queued without started steps.
- No 100% coverage claim is made until actual `go tool cover` output is available.


## Increment 1158 — pre-coverage audit
- [x] Reviewed Lexer numeric grammar, string/name scanners, ASCII85, whitespace/comments, CRLF and binary token boundary tests; no distinct untested contract was established from source review.
- [x] Reviewed Parser token traversal and binary object materialization wrapper paths against existing grouped tests.
- [ ] Coverage profiles are still unavailable. Go CI 50542294870 has no allocated jobs; Runner Diagnostic 50542294853 has not started.
- No statement-coverage percentage is inferred from static inspection. Use actual `go tool cover -func` output to drive the next test increment.

- Follow-up: latest available Go CI/diagnostic runs remain attached to code commit `8c04d8af5ee559a431cdc8b064c87ffb6f9102c5`; documentation-only commits do not match the workflow path filters. No coverage artifact is available. Local clone fallback failed on `github.com` DNS resolution, so no local coverage profile was generated.


## Increment 1159 — hosted-runner backlog
- Go CI run `50542294870` remains pending with no jobs; Runner Diagnostic `50542294853` remains queued with no started steps or logs.
- Older diagnostic runs are also queued across the `ubuntu-24.04` and `ubuntu-slim` paths; this is not evidence of a runner-label-specific failure.
- No coverage artifacts are available. Local clone fallback failed because `github.com` DNS resolution is unavailable in this execution environment.
- Keep the 100.0% statement coverage gate. No test/coverage result is claimed; resume coverage-driven development once a runner produces profiles.


## Increment 1160 — stalled CI follow-up
- Rechecked current Actions state: Go CI `50542294870` is pending with zero jobs; Runner Diagnostic `50542294853` is queued with no started steps.
- No newer run for the latest documentation HEAD, no runner logs, and no coverage artifacts are available.
- The next Lexer/Parser test changes remain gated on actual `go tool cover -func` output or a concrete failing test. No coverage percentage or passing result is claimed.


## Increment 1161 — recovery path
- Added `docs/CI_RECOVERY.md` documenting how an authorized operator can manually dispatch Go CI, Runner Diagnostic, or the focused Parser and Lexer Coverage workflow on `main`.
- The focused workflow uploads `lexer.cover` and `parser.cover`; use `go tool cover -func` output to select follow-up tests.
- No coverage result is available yet. Keep both 100.0% statement-coverage gates unchanged.

## Increment 1162 — coverage evidence status
- No new Lexer or Parser coverage profile was produced in this increment.
- Go CI `50542294870` remains pending with zero jobs; Runner Diagnostic `50542294853` has a queued job with no started steps.
- Local clone/test execution was unavailable because `github.com` DNS resolution failed.
- Both package coverage percentages therefore remain unknown in this increment. The 100.0% statement-coverage gates are unchanged; do not infer a result from static review.

## Increment 1163 — coverage evidence remains blocked
- Rechecked pending and cancelled Go CI runs; the inspected runs have no allocated jobs, so no coverage step has executed and no profile can be downloaded.
- Both Lexer and Parser coverage remain unverified in this increment. The required 100.0% gates remain intact.
- Do not treat pending, queued, or cancelled runs as successful validation; resume coverage-driven test development only after real profiles are available.

## Increment 1164 — no new coverage evidence
- Go CI `50542294870` remains without jobs and has no coverage artifacts; diagnostic job `155952632905` is queued with no steps/logs.
- No coverage percentage is available for this increment. Both 100.0% statement coverage requirements remain enforced and unverified.
- Continue coverage-driven work only after obtaining real `lexer.cover` and `parser.cover` profiles.



### Increment 1194 — sequential Parser.Parse cache contract

- Added a single consolidated regression in `parser/parser_test.go` for repeated successful and failed `Parse` calls.
- Successful calls must return the same cached Program pointer and leave the parser cursor unchanged; failed calls must return the same cached SyntaxError instance and preserve its failure cursor.
- Test commit: `94c3ac935d65a85be86b5f66ad2229230d21f9f6`; plan: `docs/plans/2026-12-20-parser-parse-cache-increment-1194.md`.
- Local test execution and Parser/Lexer coverprofiles remain unverified; 100.0% statement coverage is not measured or accepted.


### Increment 1195 — coverage evidence gate remains blocked

- Go CI #3299 (`50550066755`) for Parser cache test commit `94c3ac935d65a85be86b5f66ad2229230d21f9f6` is Pending with zero jobs and no artifacts.
- No `parser.cover` or `lexer.cover` profile is available; statement coverage remains unknown, not 100% and not failed.
- Follow-up coverage patches are deliberately gated on real `go tool cover -func` output or concrete failing test evidence. The 100.0% requirements are unchanged.

### Increment 1196 — static test inventory (not coverage evidence)

- Current `parser/parser_test.go` contains 545 named test functions (static count on the current `main` snapshot).
- Existing test names already cover extensive topic groups: composite and dictionary parsing/rollback; BOS materialization, references, metadata and graph traversal; Resolver ordering, misses, panics and preflight; nesting-depth boundaries; token ordering/source spans; structural and atom payload validation; EOF framing; nil receivers; unknown token kinds; and cached parse failures.
- This inventory is a duplicate-avoidance aid only. Test-function count is not statement or branch coverage and cannot establish that any production statement executes.
- Go CI #3299 (`50550066755`) remains Pending with zero jobs and zero artifacts; no `parser.cover` or `lexer.cover` is available.
- Plan: `docs/plans/2026-12-20-parser-test-inventory-increment-1196.md`.