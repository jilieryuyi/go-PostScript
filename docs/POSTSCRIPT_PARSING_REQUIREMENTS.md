# PostScript LanguageLevel 3 Parsing Requirements Inventory

> Increment 3496 audit artifact. Scope: Adobe *PostScript Language Reference*, Third Edition (PLRM), ASCII syntax, structural parsing, standard Binary Token Encoding, Binary Object Sequence Encoding, and mixed scanning. This inventory is a traceability index over the detailed evidence in [SYNTAX_SUPPORT.md](SYNTAX_SUPPORT.md), not a claim that the entire parser is already 100% conformant.

## Status vocabulary

- **implemented**: implementation location identified.
- **tested**: named regression evidence exists in the consolidated module test suite and has been exercised in user-reported local full-suite runs where applicable.
- **conformant**: reserved for final PLRM-by-PLRM closure after all applicable evidence, real-corpus gaps, and differences are resolved. No row is promoted merely because code or a test exists.
- **open-evidence**: implementation/tests exist, but corpus breadth or final normative cross-check remains outstanding.
- **excluded**: explicitly outside the PLRM Third Edition LanguageLevel 3 syntax denominator.

Implementation/test references below are verified against the current main-branch syntax matrix and source. Test files remain consolidated in `lexer/lexer_test.go` and `parser/parser_test.go`.

## A. ASCII lexical conventions — PLRM §3.2.2

| ID | Normative requirement / boundary | Implementation | Existing regression evidence | State / remaining action |
|---|---|---|---|---|
| ASCII-01 | Six scanner whitespace bytes (NUL, HT, LF, FF, CR, SP); CR/LF/CRLF line accounting and non-whitespace neighbors | `lexer/lexer.go:isWhite, advance, advanceOpaque` | `TestLexAllWhitespaceAndCommentLineEndings` (all six separators, adjacent VT/DEL/A0 negatives, four comment terminators and EOF comment), `TestLexCRLFPositionAndOffsets`, `TestAdvanceOpaquePreservesCRLFAcrossSegments`, binary payload CR/LF boundary tests | assertion-audited against PLRM §3.2.2; all six whitespace bytes and adjacent negative controls have direct token/position assertions; CRLF across ordinary and opaque consumption is covered |
| ASCII-02 | Ten PostScript delimiters versus regular characters; executable/literal/immediately-evaluated name termination; high-bit name bytes | `isDelimiterOrSpace, scanWord, scanName` | `TestLexEveryDelimiterTerminatesLiteralName`, `TestLexExecutableNameKindsStopAtEveryDelimiter`, `TestLexNameDelimiterBoundaries`, `TestLexNamesPreserveNonASCIIBytesAndBytePositions`, `TestLexTopLevelByteDispatchExhaustive`, `TestLexHashDoesNotEscapeNameDelimiters` | assertion-audited against PLRM §3.2.2; all ten delimiter bytes are checked at literal/executable/immediately-evaluated name boundaries; high-bit bytes are preserved as name data with byte offsets; all 256 top-level byte values have dispatch expectations |
| ASCII-03 | `%` comments terminate at CR, LF, CRLF or FF; comments separate adjacent tokens and may end at EOF | `skipSpaceAndComments` | `TestLexAllWhitespaceAndCommentLineEndings` (all four terminators, exact next-token position and EOF comment), `TestLexFormFeedTerminatesComment`, `TestLexCommentSeparatesAdjacentTokens`, `TestLexCROnlyCommentAndPosition` | assertion-audited against PLRM §3.2.2; all terminators, CR-only repeated comments, token separation, and EOF handling have direct assertions |
| ASCII-04 | Signed decimal integer and real grammar, optional sign, integer/fraction digit alternatives, exponent marker/sign/digits, malformed numeric lookalikes | `parseNumber, numericSyntax, realSyntax, signedDecimalDigits` | `TestLexPLRMNumberGrammarConformance`, `TestLexPLRMNumericLookalikesRemainNames`, `TestPostScriptRealExponentGrammarMatrix` (216 valid exponent combinations plus malformed forms), `TestParseNumberStrictPostScriptForms` | assertion-audited against PLRM §3.2.2; Go `ParseFloat` acceptance is constrained by PostScript grammar before conversion; implementation-range policy is tracked separately in ASCII-06 |
| ASCII-05 | Radix integer base 2..36, unsigned digit syntax, case-insensitive digit values and per-base rejection boundary | `parseNumber, parseRadixBase, radixDigits` | `TestLexEveryRadixDigitBoundary` (all 35 bases, highest valid digit and first invalid digit), `TestLexEveryLegalRadixDigitValue` (all legal digit values in every base, including uppercase alphabetic digits and positional accumulation) | assertion-audited against PLRM §3.2.2; no additional case justified |
| ASCII-06 | Numeric value representation limits: signed 64-bit decimal integer boundary, unsigned 64-bit radix bit-pattern interpretation, decimal-to-real fallback, and finite float64/radix conversion limits | `parseNumber, numericSyntax, scanWord` | `TestLexNumericRangeAndRadixBoundaries`, `TestLexIntegerRangeSemantics`, `TestParseNumberIntegerRangeAndOverflow`, `TestLexNumericValuesOutsideImplementationRange`, `TestLexRejectsNumericValuesOutsideSupportedRange` | assertion-audited as implementation policy, not grammar: int64 endpoints, decimal overflow-to-real, radix uint64 bit-pattern mapping, uint64 overflow and float64 overflow are distinguished; syntactically numeric but unrepresentable values produce a positioned LexError; malformed lookalikes remain executable names |
| ASCII-07 | Parenthesized strings, nesting, escapes, octal escapes, line continuation | `scanString` | `TestLexEveryStringEscape`, `TestLexStringOctalEscapesExhaustive`, `TestLexStringLineContinuationPreservesSourcePositions` | assertion-audited; escape dispatch, octal digit boundaries, escaped delimiters, nested parentheses, physical line continuations and source-position preservation are covered; 256-byte literal-string domain is separately exercised by `TestLexLiteralStringByteDomainExhaustive` |
| ASCII-08 | Hex strings: six scanner whitespace bytes, case-insensitive hex digits, odd-nibble zero padding, invalid-byte position and unterminated EOF | `scanHexString, isHex, hexValue` | `TestLexHexStringsAcceptEveryPostScriptWhitespaceByte` (all six whitespace bytes, odd nibble across CRLF, exact token spelling/span), `TestLexHexErrorPositionAfterCRLF` (all whitespace and CRLF position), `TestLexHexStrings`, `TestLexHexErrorPointsAtInvalidByte` | assertion-audited against PLRM §3.2.2; valid/invalid byte and EOF paths have direct evidence |
| ASCII-09 | ASCII85: exact `!`..`u` alphabet, `z` tuple-boundary shorthand, five-digit 32-bit limit, 2–4 digit partial tuples, six scanner whitespace bytes, terminator and EOF | `scanASCII85, validateASCII85, ascii85DecodedCapacity` | `TestValidateASCII85Contract` (validator acceptance/rejection branches), `TestLexASCII85AcceptsEveryPostScriptWhitespaceByte`, `TestLexASCII85RejectsOutOfRangeDigitsAndOverflowingTuples`, `TestLexASCII85PartialTupleBoundaries`, `TestLexASCII85RejectsVerticalTabAsWhitespace`, `TestLexASCII85ErrorsPointToOpeningDelimiter` | assertion-audited; alphabet, tuple placement/range, partial tuple, whitespace and diagnostics are covered; capacity arithmetic has dedicated boundary tests |
| ASCII-10 | Executable/literal/immediately-evaluated names, empty name, regular-character and literal `#` semantics | `scanWord, scanName` | `TestLexEmptyAndImmediatelyEvaluatedNames`, `TestLexEveryDelimiterTerminatesLiteralName`, `TestLexNameHashSequencesAreNotByteEscapes`, `TestLexMalformedHashSequencesRemainNameData`, `TestLexHashIsOrdinaryPostScriptNameCharacter` | assertion-audited against PLRM §3.2.2; `#` remains an ordinary name byte, `#xx` is never PDF-style decoded, and executable/literal/immediately-evaluated name forms preserve spelling and delimiter boundaries |
| ASCII-11 | Array `[]`, procedure `{}`, dictionary `<< >>` structural tokens; only matching closers terminate each composite; unexpected, crossed, mismatched and unterminated delimiters reject deterministically | `lexer.Next; Parser.parseComposite, parseDictionary, parseObject` | `TestLexTopLevelByteDispatchExhaustive`, `TestLexUnexpectedClosingDelimiterRecovery`, `TestParseEmptyAndValidDictionaries`, `TestParseMismatchedAndUnterminatedDelimiters`, `TestParseUnexpectedClosingDelimiters`, `TestParseCompositeMismatchedClosersReportExactPosition` (all six cross-kind pairs), `TestParseCrossedMixedCompositeClosersReportExactTokenAndRollback`, `TestParseValidRootsThenExtraTopLevelClosersPreserveFailureBoundary`, `TestCompositeDepthRestoredAfterDirectParse` | assertion-audited; valid pairs, all six mismatched pairings, extra top-level closers, unterminated composites, exact diagnostics and parser rollback/depth restoration are directly asserted; dictionary operand pairing remains execution semantics, not syntax rejection |
| ASCII-12 | Token source spelling, exact byte offsets, line/column, opaque payload spans, CRLF handling and stable EOF position | `Token, token, position, advance, advanceOpaque` | `TestLexTokenTextAndPositions`, `TestLexAllWhitespaceAndCommentLineEndings`, `TestLexNamesPreserveNonASCIIBytesAndBytePositions`, `TestLexHexStringsAcceptEveryPostScriptWhitespaceByte`, `TestLexASCII85AcceptsEveryPostScriptWhitespaceByte`, `TestAdvanceOpaquePreservesCRLFAcrossSegments`, `TestParseCompositeTokensPreserveExactSourceSpans` | assertion-audited; exact raw spelling and byte spans are asserted across ASCII, high-bit names, encoded strings, CRLF and opaque binary segments; Parser retains composite span coverage |

## B. Structural Parser — PLRM §§3.2.2, 3.3.2, 3.12.2

| ID | Normative requirement / boundary | Implementation | Existing regression evidence | State / remaining action |
|---|---|---|---|---|
| PARSE-01 | Empty/trivia-only source and ordered top-level object sequence with trivia-independent spans and no partial Program on failure | `ParseSource, Parser.parse` | `TestParseSourceEmptyAndTriviaOnly`, `TestParseSourceTopLevelTriviaPreservesRootSpans`, `TestParseSourceTopLevelTriviaPreservesFailureAtomicity`, `TestParseSourceEndToEnd` | assertion-audited; empty, all six whitespace bytes, comment endings/EOF, mixed trivia, root order/spans and failure atomicity covered |
| PARSE-02 | Atomic objects preserve token kind/value and executable attribute: integer, real, boolean, null, mark, names and strings | `parseObject, validateAtomPayload` | `TestParseAllAtomKinds`, `TestParseAtomKindsAndExecutionAttributes`, `TestParsePreservesEmptyAndImmediatelyEvaluatedNameValues`, `TestParseBinaryBooleanAndHomogeneousArray`, `TestParseBinaryObjectSequenceNullMarkAndEncodedName`, `TestParseAcceptsValidAtomicTokenPayloads` | assertion-audited; ASCII atoms, binary boolean/null/mark/encoded-name forms and literal/executable name attributes have direct AST assertions |
| PARSE-03 | Literal arrays preserve ordered children, including empty and recursively nested array/procedure/dictionary/BOS values | `parseComposite, parseObject` | `TestParseTopLevelAndComposites`, `TestParseEmptyNestedCompositeStructures`, `TestParseNestedComposites`, `TestParseSourceBOSInsideNestedDictionaryArrayProcedure` | assertion-audited; empty, sibling, nested and mixed binary/ASCII structures retain child order |
| PARSE-04 | Procedures are executable composite objects with ordered children; nested arrays remain literal and child attributes do not inherit from parent | `parseComposite` | `TestParseASCIICompositeExecutableAttributes`, `TestParseCompositeExecutableAttributesAreLocal`, `TestParseEmptyNestedCompositeStructures` | assertion-audited; empty/nested bodies and local executable flags are asserted across mixed nesting |
| PARSE-05 | Dictionary delimiters preserve literal object identity, operand order, and nested composite values without execution | `parseDictionary` | `TestParseDictionaryOperandOrderAndNesting`, `TestParseDictionaryPreservesOperandSequence`, `TestParserDictionaryPreservesStructuralOperands`, `TestParseEmptyNestedCompositeStructures` | assertion-audited; empty, nested and mixed operand streams retain exact order and shape |
| PARSE-06 | Dictionary key type and even operand count are execution semantics; structural Parser must preserve odd counts, non-name keys and arbitrary operand types | `parseDictionary` | `TestParseDictionaryPreservesOperandSequence`, `TestParserDictionaryPreservesStructuralOperands` | assertion-audited; odd counts, non-name/mixed keys and nested values are explicitly accepted and preserved; no premature semantic validation |
| PARSE-07 | Executable/literal/immediately-evaluated name attributes preserved; optional system-name resolution does not execute objects or destroy unresolved encodings | `parseObject, resolver integration` | `TestParseSourceWithSystemNameResolverPreservesNameAttributes`, `TestParseSourceWithSystemNameResolverPreservesUnresolvedBOSNames`, `TestParseCompositeExecutableAttributesAreLocal`, `TestParseBinaryObjectSequencePreservesNameExecutionAttributes` | assertion-audited; ASCII and BOS name forms preserve literal/executable/immediate attributes; unresolved encoded names remain typed data |
| PARSE-08 | Mismatched, crossed, unexpected, extra and unterminated composites; deterministic diagnostics at offending closer or EOF | `parseComposite, parseDictionary, parseObject` | `TestParseMismatchedAndUnterminatedDelimiters`, `TestParseNestedCompositeEOFDiagnostics`, `TestParseCompositeMismatchedClosersReportExactPosition`, `TestParseCrossedMixedCompositeClosersReportExactTokenAndRollback`, `TestParseValidRootsThenExtraTopLevelClosersPreserveFailureBoundary` | assertion-audited; all six cross-kind closer pairs, nested crossings, top-level extras, EOF positions and failure rollback are covered |
| PARSE-09 | Exact token source spelling and spans across nested composites, comments, CR/LF/CRLF and mixed newline diagnostics | `validateTokenSourceSpan, parseComposite, parseDictionary` | `TestParseCompositeTokensPreserveExactSourceSpans`, `TestCompositeDiagnosticsTrackMixedNewlineSourcePositions`, `TestParseSourceTopLevelTriviaPreservesRootSpans`, `TestParseSourceBOSInsideNestedDictionaryArrayProcedure` | assertion-audited; exact source slices and root/composite token spans plus mixed-newline diagnostic positions are asserted |
| PARSE-10 | Configurable nesting depth across ASCII/BOS composites, transactional cursor/depth restoration and failure atomicity | `Parser.maxDepth, Parse preflight, parseComposite, parseDictionary` | `TestParseCompositeKindsHonorExactDepthBoundaries`, `TestParseHomogeneousArrayHonorsEnclosingCompositeDepth`, `TestNestedCompositeFailureRollsBackEveryEnclosingCursor`, `TestParseDictionaryFailuresRestoreCursorAndDepth`, `TestCompositeDepthRestoredAfterDirectParse`, `TestParseSourceTopLevelTriviaPreservesFailureAtomicity` | assertion-audited; exact accept/reject depth boundaries, shared composite budget, nested failure rollback and no partial Program are covered; implementation safety limit is documented separately from PLRM grammar |
| PARSE-11 | BOS and homogeneous-number-array nodes compose with enclosing ASCII arrays, procedures and dictionaries; references preserve shared/cyclic graph semantics | `parseObject, binaryObjectNodeWithResolverBudget` | `TestParseSourceBOSInsideNestedDictionaryArrayProcedure`, `TestParseHomogeneousArrayHonorsEnclosingCompositeDepth`, `TestParseSourceBOSSharedArrayReferencesAcrossByteOrders`, `TestParseSourceBOSCyclicReferencesAcrossByteOrders` | assertion-audited for synthetic fixtures; all four BOS encodings compose with ASCII structures and shared/cyclic reference behavior is covered; external native BOS corpus remains open under BOS-10 |

## C. Standard Binary Token Encoding — PLRM §3.14.1, Tables 3.25–3.26

| ID | Normative requirement / boundary | Implementation | Existing regression evidence | State / remaining action |
|---|---|---|---|---|
| BT-01 | Types 132/133 signed 32-bit integer, big/little endian | `lexer/binary.go:scanBinary` | `TestLexBinaryIntegerSignedBoundaries`, `TestLexBinaryIntegerTruncatedPayloadCursor`, `TestLexBinaryInt32DeterministicPayloadSamples` | assertion-audited; signed endpoints, truncation and 65,536 distinct reproducible full-period LCG payloads per byte order assert signed value, exact end offset and following-token continuity; full 2^32 payload domain is not exhaustively enumerated | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), type 132/133; §3.14.4 for signed integer byte order.
| BT-02 | Types 134/135 signed 16-bit and 136 signed 8-bit integers | `scanBinary` | `TestLexBinaryTokenPrimitives`, `TestLexBinaryPrimitiveTokensRejectEveryTruncatedHeaderAndPayload`, `TestLexBinaryIntegerPayloadDomainsExhaustive` | assertion-audited; all 65,536 raw 16-bit payloads in each byte order and all 256 raw 8-bit payloads assert signed interpretation and following-token continuity; every truncation boundary is separately rejected | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), types 134–136; §3.14.4 for signed representation.
| BT-03 | Type 137 fixed-point selector table, signed 32/16-bit payloads, scale and endian variants | `scanBinary` | `TestLexFixedPointRepresentationCodesExhaustive`, `TestLexBinaryFixedPointRepresentationBoundaries`, `TestLexFixedPointRejectsEveryUnassignedRepresentation` | assertion-audited; all 96 assigned selector bytes and 160 unassigned bytes are checked; signed/scale/endian payload behavior has boundary vectors, not exhaustive 16/32-bit value-domain enumeration | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), type 137; §3.14.4 for two's-complement fixed-point and scale interpretation.
| BT-04 | Types 138/139 IEEE binary32 big/little endian and 140 host-native real | `scanBinary` | `TestLexStandaloneBinaryRealIEEE754Boundaries`, `TestLexStandaloneBinaryRealTruncatedPayloadCursor` | assertion-audited; selected IEEE-754 vectors cover signed zero, infinities, NaN, subnormal/normal transitions and finite extrema in all three encodings; truncation/cursor checked; 2^32 bit patterns are not exhaustively enumerated | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), types 138–140; §3.14.4 for IEEE/native real representation.
| BT-05 | Type 141 boolean payload domain: only 0=false and 1=true; all other bytes invalid | `scanBinary` | `TestLexBinaryBooleanAcceptsOnlyAssignedPayloadBytes`, `TestLexBinaryTokenPrimitives`, `TestParseBinaryBooleanAndHomogeneousArray` | assertion-audited; all 256 payload bytes are checked through Next/All; only 0/1 accepted and subsequent token continuity asserted | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), type 141.
| BT-06 | Types 142–144 opaque strings with unsigned 8-bit and 16-bit BE/LE lengths, exact payload isolation and truncation | `scanBinary, advanceOpaque` | `TestLexBinaryStringLengthDomainsAndPayloadBoundaries`, `TestLexBinaryStringPayloadByteDomainExhaustive`, `TestLexBinaryPrimitiveTokensRejectEveryTruncatedHeaderAndPayload`, `TestLexBinaryPayloadPreservesExactOffsetsAndLineEndings` | assertion-audited; type-142 length domain 0–255 exhaustive; type-143/144 lengths test zero, 1, byte/signed boundaries and 65535 maximum; all 256 possible payload byte values tested for each encoding; opaque CRLF accounting, exact cursor, following-token continuity and truncated header/body covered | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), types 142–144; §3.14.1 “String Tokens” (p. 160) for opaque literal payload.
| BT-07 | Types 145/146 literal/executable system-name index and resolver behavior; index byte domain 0–255, Appendix F assigned 0–225 | `SystemNameResolver, PLRMSystemNameTable, scanBinary` | `TestLexBinarySystemNameIndexByteDomainExhaustive`, `TestLexBinaryTokensResolvePLRMSystemNames`, `TestPLRMSystemNameTableExhaustiveAssignedRanges` | assertion-audited; both token types cover all 256 indices without resolver (preserved encoded value/attribute), with PLRM table resolution for assigned range and explicit rejection of 226–255; continuation and All/Next parity asserted | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), types 145/146; §3.14.3 and Appendix F for system-name mapping.
| BT-08 | Type 149 homogeneous number arrays: signed fixed-point/IEEE/native representations, count byte order, payload bounds and AST materialization | `scanBinary; parser AST materialization` | `TestLexHomogeneousNumberArrayAssignedRepresentationsExhaustive`, `TestLexHomogeneousNumberArrayRepresentationBoundaries`, `TestLexHomogeneousNumberArrayRejectsEveryUnassignedRepresentation`, `TestParseSourceHomogeneousNumberArraysPreserveValuesAndSpans` | assertion-audited; all 100 assigned and 156 unassigned selectors covered; count byte order and representative zero/one/boundary counts, signed extrema, scale and IEEE/native vectors tested; payload truncation and AST spans checked; full numeric payload domains are not exhaustive | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), type 149; Figure 3.2 and Table 3.26 (p. 162) for header, count, selector and array semantics.
| BT-09 | Display PostScript user-name extensions 147/148 unsupported; unassigned token types 150–159 rejected | `scanBinary default/reserved handling` | `TestLexReservedAndUnassignedBinaryTokenErrors`, `TestParseSourceRejectsMalformedStandaloneBinaryPrimitivesAcrossContexts` | assertion-audited; 147/148 have explicit unsupported-extension diagnostics; each unassigned 150–159 byte has a direct error assertion and Parser propagation is covered | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), reserved 147/148 and unassigned 150–159.
| BT-10 | Binary introducer 128–159 boundaries, opaque payload isolation, and ASCII-to-binary-to-ASCII composition | `lexer.Next, scanWord, scanName, scanBinary` | `TestLexEveryBinaryIntroducerTerminatesAllNameForms`, `TestLexBinaryTokenIntroducersRemainDataInStringsAndComments`, `TestParseSourceMixedASCIIAndBinaryPrograms` | assertion-audited on synthetic fixtures; all 32 introducer bytes terminate three name forms and remain opaque data inside strings/comments; mixed parser fixtures verify token transitions; broader real-world mixed-encoding corpus remains open | Normative mapping: PLRM §3.14 (pp. 156–158) mixed ASCII/Binary scanning and token boundary rules.
| BT-11 | Type 149 selector assigned ranges (0–49, 128–177) and all unassigned byte rejection | `scanBinary` | `TestLexHomogeneousNumberArrayAssignedRepresentationsExhaustive`, `TestLexHomogeneousNumberArrayRejectsEveryUnassignedRepresentation` | assertion-audited; all 100 assigned and 156 unassigned selector bytes tested, including Next/All error parity and post-header cursor state | Normative mapping: PLRM §3.14.1, Table 3.26 (p. 162), homogeneous-array selector domain.
| BT-12 | Type 137 selector assigned ranges (0–47, 128–175) and all unassigned byte rejection | `scanBinary` | `TestLexFixedPointRepresentationCodesExhaustive`, `TestLexFixedPointRejectsEveryUnassignedRepresentation` | assertion-audited; all 96 assigned and 160 unassigned selector bytes tested, including Next/All error parity and cursor state | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), type 137 selector domain.
| BT-13 | Type 141 payload domain: only 0=false and 1=true; reject every other byte | `scanBinary` | `TestLexBinaryBooleanAcceptsOnlyAssignedPayloadBytes`, `TestLexBinaryTokenPrimitives` | assertion-audited; exhaustive 256-byte domain, token end/cursor, following token and Next/All parity covered | Normative mapping: PLRM §3.14.1, Table 3.25 (p. 159), type 141 boolean payload.

## D. Binary Object Sequence — PLRM §3.14.2 and number formats §3.14.4

| ID | Normative requirement / boundary | Implementation | Existing regression evidence | State / remaining action |
|---|---|---|---|---|
| BOS-01 | Four token variants select byte order and IEEE/native real | `scanBinaryObjectSequence, decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceNormalHeaderAndNestedArray`, `TestLexBinaryObjectSequenceRealAcrossAllByteOrderVariants` | assertion-audited; all four token variants tested for byte-order selection and IEEE/native-real decoding, including nested array composition and following-token continuity
| BOS-02 | Normal/extended headers, declared length and top-level count | `scanBinaryObjectSequence` | `TestLexBinaryObjectSequenceExtendedHeader`, `TestLexBinaryObjectSequenceHeaderLengthAndCursorBoundaries`, `TestLexBinaryObjectSequenceTruncatedHeaderBoundaries` | assertion-audited; normal/extended header boundaries, top-count/declared-length consistency, minimum header size, truncated staged headers and cursor/error positions covered across all four variants
| BOS-03 | Eight-byte record layout, supported object types and executable attributes | `decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceValidMixedObjectTypes`, `TestLexBinaryObjectSequenceExecutableBitAcrossSupportedObjectTypes`, `TestLexBinaryObjectSequenceRejectsEveryUndefinedObjectTypeCode` | assertion-audited; all 128 low-seven-bit object type codes × both executable-bit states × four variants checked; nine assigned types accepted and all unassigned codes rejected
| BOS-04 | Signed numeric values, real encodings and fixed-point scale | `decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceNativeRealUsesHostFormat`, `TestLexBinaryObjectSequenceFixedPointSignedBoundaries`, `TestLexBinaryObjectSequenceIntegerValueByteLanesExhaustive`, `TestLexBinaryObjectSequenceRealValueByteLanesExhaustive` | assertion-audited; integer and real raw-value byte lanes exercised for all four variants; signed endpoints, fixed-point scales and host-native real format covered; vectors do not enumerate every 32-bit value
| BOS-05 | String/name data-area offsets, exact-end, overlap and shared payload rules | `binaryPayloadRangeFits; decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceStringAndNameOffsets`, `TestLexBinaryObjectSequenceSharedAndOverlappingCharacterData`, `TestLexBinaryObjectSequenceCrossTypeSharedPayload`, `TestLexBinaryObjectSequenceCharacterDataOffsetByteLanesExhaustive` | assertion-audited; string/name/immediately-evaluated-name offset byte-lane patterns across four variants; exact-end, out-of-range, shared and overlapping character-data ranges covered; full uint32 offset domain is sampled by lane/boundary vectors, not exhaustive
| BOS-06 | Array reference alignment, ranges, shared/cyclic graphs and recursion | `BinaryArrayReference; parser graph materialization` | `TestLexBinaryObjectSequenceArrayReferenceGraph`, `TestParseBinaryObjectSequenceSupportsSharedAndMutualArrayReferences`, `TestParseBinaryObjectSequenceRecursiveArrayReference` | assertion-audited; aligned array offsets, ranges, shared/mutual/cyclic reference graphs and parser materialization covered; decoder retains descriptors rather than recursively traversing cycles
| BOS-07 | Zero-length array/string value field ignored; non-empty ranges validated | `decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceEmptyStringAndArrayIgnoreValueField` and adjacent zero-length boundary cases in `lexer/lexer_test.go` | assertion-audited; zero-length string/array ignore-value-field exception directly tested; non-empty range validation covered by offset/length boundary suites
| BOS-08 | Preserve tag only in a single-object top-level sequence emitted by `printobject`/`writeobject`; otherwise every object second byte is unused and must be zero | `decodeBinaryObjectSequence` | `TestLexBinaryObjectSequencePreservesTopLevelTag`, `TestLexBinaryObjectSequenceRecordTagByteDomainExhaustive`, `TestLexBinaryObjectSequenceTagOnlyForSingleTopLevelObject`, `TestLexBinaryObjectSequenceExtendedHeaderTagSemantics`, `TestLexBinaryObjectSequenceRejectsNonzeroSubsidiaryTagByte` | assertion-audited; all 256 tag values preserved for one-object sequences across four variants; multi-object top-level arrays reject nonzero first-record second byte; subsidiary nonzero bytes rejected
| BOS-09 | Truncation, malformed records, cursor atomicity and following-token continuity | `scanBinaryObjectSequence, advanceOpaque` | `TestLexBinaryObjectSequenceTruncatedPayloadRecoveryAcrossEncodings`, `TestLexBinaryObjectSequenceMalformedRecordRecoveryAcrossEncodings`, `TestParseObjectBinaryPayloadSuccessConsumesExactlyOneToken` | assertion-audited; truncation and malformed-record recovery covered across all four variants; failure leaves payload cursor untouched, success consumes exactly one BOS token and preserves following input
| BOS-10 | BOS combined with ASCII and other binary encodings in one stream | `lexer.Next; parser.ParseSource` | `TestParseSourceMixedASCIIAndBinaryPrograms`, `TestParseSourceBOSInsideNestedDictionaryArrayProcedure`, `TestParseSourceBOSSharedArrayReferencesAcrossByteOrders`, `TestParseSourceBOSCyclicReferencesAcrossByteOrders`, `TestInterpreterExecutesBOSAtTopLevelAndDefersInsideProcedure`, `TestTokenFileOperatorBOSByteOrdersAndExtendedHeader`, `TestParseBinaryObjectSequencePreservesTagMetadata` (Ghostscript vectors embedded between ASCII roots) | assertion-audited; mixed ASCII/Binary Token/BOS dispatch, opaque payload boundaries, nested Parser composites, shared/cyclic graph roots, top-level implicit execution, deferred procedure execution and `token` data-return behavior have direct synthetic regression coverage; lack of native external BOS documents is tracked separately by CORPUS-03 and does not leave the scanner/parser implementation row open
| BOS-11 | PLRM Table 3.27 unused-field zero rules and conditional structured-output tag exception: null/mark fields zero, integer/boolean/real/name constraints; only a one-element top-level sequence carries the `printobject`/`writeobject` tag in the first record's second byte | `decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceRejectsNonzeroSubsidiaryTagByte`, `TestLexBinaryObjectSequenceTagOnlyForSingleTopLevelObject`, table-driven invalid-unused-field cases in `lexer/lexer_test.go`; `TestParseBinaryObjectSequencePreservesTagMetadata` | assertion-audited; Table 3.27 unused fields covered; tag exception now restricted to the one-element structured-output form; all other object second bytes must be zero
| BOS-12 | For one-element top-level sequences, tag is an unsigned 8-bit metadata domain: 0–249 general-use, 250–255 reserved; multi-element roots have no tag slot and require first-record second byte zero | `scanBinaryObjectSequence; BinaryObjectSequenceData.Tag` | `TestLexBinaryObjectSequencePreservesTopLevelTag`, `TestLexBinaryObjectSequenceTagOnlyForSingleTopLevelObject`, `TestParseBinaryObjectSequencePreservesTagMetadata` | assertion-audited; all 256 tag bytes preserved for one-element roots across four variants; multi-element first-record byte validated as unused zero; tag is metadata, not an object-type validity gate
| BOS-13 | Object type field uses low 7 bits for type and high bit for executable attribute; assigned types 0–6, 9, 10; all other low-7-bit codes rejected | `decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceObjectTypeByteDomainExhaustive`, `TestLexBinaryObjectSequenceRejectsEveryUndefinedObjectTypeCode`, `TestLexBinaryObjectSequenceExecutableBitAcrossSupportedObjectTypes` | assertion-audited; all 128 low-seven-bit type codes × executable false/true × four encodings checked; nine assigned types accepted, 119 unassigned codes rejected
| BOS-14 | BOS real object length/scale field: 0 selects IEEE binary32 (standard variants) or host-native binary32 (native variants); 1–31 selects signed 32-bit fixed-point scale; 32–65535 are invalid | `decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceFixedPointScaleDomainExhaustive`, `TestLexBinaryObjectSequenceFixedPointSignedBoundaries` | assertion-audited; all 65,536 raw scale-field values × four variants checked; 0 selects IEEE/native binary32, 1–31 fixed-point, 32–65535 rejected
| BOS-15 | BOS string character-data length is an unsigned 16-bit count; zero-length strings disregard the offset, non-empty strings require an in-bounds byte range | `decodeBinaryObjectSequence; binaryPayloadRangeFits` | `TestLexBinaryObjectSequenceStringLengthDomainExhaustive`, `TestLexBinaryObjectSequenceEmptyStringAndArrayIgnoreValueField` | assertion-audited; all 65,536 unsigned string-length values × four variants checked; zero ignores offset, non-empty lengths require in-bounds character data

| BOS-16 | BOS name length field is signed 16-bit: 1–32767 references character data, -1 selects an unsigned 32-bit system-name index, 0 and -32768…-2 are reserved | `decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceNameLengthDomainExhaustive`, `TestLexBinaryObjectSequenceSystemNameIndex` | assertion-audited; all 65,536 signed name-length field bit patterns × four variants checked; positive character-data lengths, -1 system-name sentinel and reserved zero/negative values distinguished

| BOS-17 | Immediately-evaluated name (object type 6) uses the signed 16-bit name length domain; system-name index remains non-literal for both executable attribute states | `decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceImmediatelyEvaluatedNameLengthDomainBoundaries`, `TestLexBOSImmediatelyEvaluatedSystemNameIgnoresAttribute` | assertion-audited; immediately-evaluated name system-name sentinel semantics checked across four variants and both executable-bit states; focused boundary matrix supplements full-domain test

| BOS-18 | Immediately-evaluated name (object type 6) full signed 16-bit name-length domain: positive lengths, -1 system-name sentinel and reserved zero/negative values | `decodeBinaryObjectSequence` | `TestLexBinaryObjectSequenceImmediatelyEvaluatedNameLengthDomainExhaustive` | assertion-audited; all 65,536 immediately-evaluated-name length field values × four variants tested; valid positive lengths and -1 sentinel distinguished from reserved fields

## E. Cross-encoding, API and corpus requirements

| ID | Requirement | Implementation / evidence | State / remaining action |
|---|---|---|---|
| MIX-01 | ASCII, Binary Token and BOS dispatch within a continuous byte stream | `lexer.Next, scanBinary, scanBinaryObjectSequence`; mixed-stream lexer/parser tests | assertion-audited; Lexer dispatch and Parser end-to-end tests cover controlled ASCII/Binary Token/BOS transitions and consecutive roots; Increment 3657 additionally wraps both independently emitted Ghostscript 10.05.1 74-byte BOS vectors in ASCII prefix/suffix objects and asserts exact opaque spans plus suffix resumption; these are cross-implementation reference vectors, not real-world documents, so CORPUS-03 remains open
| MIX-02 | Opaque binary payload must not be rescanned as ASCII or another binary token | `advanceOpaque`; payload-isolation and source-position tests | assertion-audited; opaque payload bytes are consumed without token rescanning; tests cover every payload byte for Binary Token strings, line-ending segmentation, exact spans and following-token continuity
| MIX-03 | System-name resolver replacement, unresolved fallback and callback failure behavior | `SystemNameResolver, ParseSourceWithSystemNameResolver`; resolver tests in existing lexer/parser suites | assertion-audited; default/nil/custom resolver, assigned/missing indices, callback error/panic, repeated occurrence, source-order, preflight side-effect prevention and byte-order parity are covered; resolver is optional by API contract
| MIX-04 | Public ParseSource parity, lexical-error identity and no partial Program on failure | `parser.ParseSource`; public API parity tests and fuzz seeds in `parser/parser_test.go` | assertion-audited; ParseSource/default and nil-resolver parity, exact LexError identity/position, parser SyntaxError, nil Program on failure, EOF and fuzz API-parity seeds are covered
| MIX-05 | File-form `token` scanner preserves the same PostScript name bytes as Lexer/ParseSource; `#xx` is not decoded as a PDF name escape | `vm/operator.go:operatorFileToken, scanFileToken`; `vm/vm_test.go:TestTokenOperatorFileFormConsumesAndPreservesPLRMDelimiters` | implemented and assertion-audited; file-form token preserves literal/executable PostScript name bytes including #xx, matching Lexer semantics; user-reported latest-main full-suite pass accepted without rerun
| CORPUS-01 | Public-domain real ASCII PS/EPS corpus, provenance and parser assertions | `testdata/postscript/doretree.ps`, `testdata/postscript/test-simple.eps`; corpus README and parser tests | verified for two public-domain file-backed documents: doretree.ps (137290 bytes) and test-simple.eps (183 bytes); provenance, rights, Git blob IDs and structural assertions are recorded
| CORPUS-02 | Native external mixed ASCII/Binary Token document corpus | `lcd_binary.ps` (52-byte native mixed ASCII + type-146 binary-token sample; provenance recorded in corpus docs) | verified for one 52-byte mixed ASCII/Binary Token sample reconstructed byte-for-byte from a complete published hexdump; license/attribution and limitation that original download was not independently retrieved are explicit; broader corpus remains desirable
| CORPUS-03 | Native external BOS-containing LanguageLevel 2/3 document | No qualifying external sample identified; synthetic fixtures are not counted | open-evidence; 2026-12-25 third targeted web/GitHub audit searched PostScript `.ps`/`.eps` plus `setobjectformat`, `writeobject`, `printobject`, and BOS terminology. Results identify PLRM definitions and Ghostscript/other implementation or generator code, but no qualifying redistributable document bytes with provenance and rights. Ghostscript reference vectors remain REFVEC evidence, not corpus documents; native_external_bos_documents=0
| CORPUS-04 | Reproducible corpus manifest with source, license, hash and expected parse assertions | `testdata/postscript/manifest.json`; `parser/parser_test.go:TestPostScriptCorpusManifestMatchesFixtureBytesAndGitBlobIDs` | assertion-audited; manifest test verifies fixture bytes, Git blob IDs, category totals, metadata and fixture-path constraints; inline reference vectors are excluded from document counts
| REFVEC-01 | Cross-implementation BOS reference vectors for big-endian and little-endian normal headers, top-level tag, non-executable integer object, integer value and exact byte consumption | `parser/parser_test.go:TestParseBinaryObjectSequencePreservesTagMetadata`; independent PSCatLabs/pscat `tests/binobj.rs:bytes_for_a_known_object` at commit `cea3fdc0f357480aefc929c267d68c99aa380f58` | verified; independent PSCatLabs/pscat 12-byte BOS integer vectors cover big- and little-endian normal headers, tag, object attributes/value and exact framing; vectors are not document corpus
| REFVEC-02 | Cross-implementation BOS vectors for a mixed object graph (integer, literal name, string, subsidiary boolean array and null) in both byte orders | `parser/parser_test.go:TestParseBinaryObjectSequencePreservesTagMetadata`; generated by Ghostscript 10.05.1 `writeobject` (ArtifexSoftware/ghostpdl `Resource/Init/gs_btokn.ps`, commit `08c174469786167ef285beaf72906a4a3b38abf8`) | verified; independently generated Ghostscript 10.05.1 74-byte mixed-object BOS vectors cover both byte orders and nested values; user-reported latest-main full-suite pass accepted; vectors are not document corpus
| ROBUST-01 | Bounded nesting/materialization, deterministic malformed-input failure and fuzz robustness | Parser depth/preflight, BOS expansion budget, existing fuzz targets | baseline assertion-audited; deterministic malformed-input, bounds, rollback, atomicity, depth/expansion-budget and panic-containment tests plus Lexer/Parser fuzz targets and seed corpora exist; Increment 3589 adds four-encoding multi-object BOS reserved-byte seeds and an explicit fuzz invariant; Increment 3590 adds arbitrary-byte bulk/incremental Lexer API parity (matching first LexError or complete token stream); six-target, 30-second-per-target reproducible campaign is specified in `docs/POSTSCRIPT_FUZZING_PLAN.md` but not yet run; ordinary go test runs fuzz seeds only

## F. Explicit exclusions

| ID | Excluded item | Reason | Handling |
|---|---|---|---|
| EX-01 | Binary token types 147/148 | Display PostScript extensions, not standard PLRM Third Edition LanguageLevel 3 tokens | Explicitly rejected; excluded from standard LL3 denominator |
| EX-02 | DSC metadata such as %%BoundingBox / %%LanguageLevel | Document Structuring Conventions metadata is carried in comments, not language token/structural grammar | Preserved as comments; no DSC parser requirement in this denominator |
| EX-03 | Third-party private BOS object extensions (e.g. non-PLRM object types) | Not defined by the normative PLRM object-record grammar | Reject unless separately scoped as an extension |
| EX-04 | Operator execution, VM stack effects, graphics, fonts, filters and rendering | Runtime semantics and device compatibility, not lexical/structural parsing | Tracked in separate implementation/conformance plans |

## G. Audit result and next work

- Stable traceability IDs are now assigned across ASCII, Parser, Binary Token, BOS, mixed-stream/API, corpus and cross-implementation reference-vector requirements.
- Existing source/test evidence was reconciled with the detailed matrix; no confirmed missing ASCII lexical production, structural Parser rule, standard Binary Token form, or BOS record rule was found that justifies speculative production/test changes in Increment 3496.
- The principal parser-language evidence gaps remain **native external BOS corpus** and **broader real-world mixed-encoding corpus**. A machine-readable corpus manifest is now present; its integrity test awaits local full-suite feedback.
- The matrix has **66 in-scope traceability rows** across sections A–E (ASCII 12, Parser 11, Binary Token 13, BOS 18, mixed/API 5, corpus 4, reference vectors 2, robustness 1); this is an audit index count, not a claimed conformance percentage. Rows may be decomposed further if PLRM table-level re-review discovers a distinct untracked constraint.
- No language parsing percentage is claimed. Conformance promotion requires final PLRM cross-check, evidence closure, and P8 acceptance.
- No test files were added. Continue placing Lexer cases in `lexer/lexer_test.go` and Parser cases in `parser/parser_test.go`.

## H. Next increment

**Increment 3498 — Reproducible parser corpus manifest and evidence alignment.**

1. Search for a redistributable, externally authored PS/EPS document containing native BOS tokens (128–131); verify provenance and bytes rather than inferring from a filename.
2. If none can be obtained, use a published PLRM/independent implementation fixture only when its source and license permit redistribution; record it as a specification-derived fixture, not a real-world corpus document.
3. Extend the existing corpus manifest with hashes, source/license and expected parser outcome.
4. Do not fabricate a “real external BOS” success. Keep the count at zero until a qualifying file is actually verified.


## Increment 3507 evidence update
- The existing manifest integrity regression now rejects missing source/rights metadata, missing parser-test or expected-assertion entries, non-parser test references, fixture paths outside `testdata/postscript/`, traversal/backslash paths, and duplicate fixture paths.
- Existing byte-length, Git blob SHA-1, inline reference vector and category-count checks remain in place.
- Code commit: `341341b65845a17b88f069d178322a3c0c8b311a`. Full-suite validation pending user feedback.

## Increment 3508 evidence update
- Added an independent little-endian normal-header BOS vector emitted by PSCatLabs/pscat format 2, complementing the existing big-endian format 1 vector.
- Both vectors assert token type, tag, top-level count, total size, integer object type/attributes/value through Lexer and Parser.
- The manifest now records two inline reference vectors; native external BOS document count remains zero.
- Code commits: 6a9c08e45d8c582c49c55493f2c67ed5205afdfd, 24750d74159d947be4ed06b1314ed01dc245a170, 978685f574af4f098f9303e08b698b237a12b727. Increment 3508 awaits user test feedback.

## Increment 3509 evidence update
- PLRM §3.14.6 explicitly divides the BOS tag byte into general-use 0–249 and reserved 250–255; §3.14.2 locates it in the first top-level object's second byte.
- Lexer now exhaustively tests all 256 tag values for each of BOS token types 128–131; Parser tests the category boundaries across all four encodings.
- This verifies tag preservation as parser metadata only; it does not implement or claim error-report handling for tag 250.
- Increment 3509 full-suite validation is pending user feedback.

## Increment 3516 — BOS object type/attribute byte domain
- Added exhaustive raw record type byte coverage for 0x00–0xff across all four BOS encodings.
- Valid codes are 0, 1, 2, 3, 4, 5, 6, 9 and 10; all other low-seven-bit values must be rejected. The high bit is independently checked as the Executable attribute.
- Covers system-name sentinel handling for types 3 and 6 and empty-value semantics for types 5 and 9.
- Code commit: `e923cd4f8a8211c33ba12fafbccefd0a5f367cb9`.
- Validation pending user local full-suite feedback.


## Increment 3517 — BOS normal-header top-level count domain
- Exhaustively tests every nonzero normal-header top-level count byte (1–255) for token types 128–131.
- Checks count metadata, complete top-level record decoding, and integer values.
- Validation pending user local full-suite feedback.


## Increment 3517 — BOS normal-header top-level count domain
- Normal BOS header count values 1–255 are now exercised for all four token encodings, with the complete top-level record list and values asserted.
- Code commit: `ea042edf5a6d9b5ecd0b1e0c281b664a922b907d`.
- Validation pending user local full-suite feedback.


## Increment 3518 — BOS extended-header top-level count field domain
- Exhaustively exercises all 16-bit count values 0–65535 for token types 128–131.
- Count 1 is checked as a valid one-record sequence; zero is rejected as reserved; 2–65535 are rejected when only one top-level record is present.
- 262,144 combinations; validation pending user local full-suite feedback.


## Increment 3519 — BOS normal-header declared-size field domain
- Exhaustively covers all 65,536 unsigned 16-bit total-size values for token types 128–131.
- Confirms the normal-header total includes the 4-byte header: size 12 is the valid one-record fixture; 0–3 are smaller than the header; 4–11 cannot contain the declared top-level record; 13–65535 exceed the available input.
- Asserts lexical error position and cursor rollback for invalid values. 262,144 encoding/value combinations.
- Test commits: `62852174f9f1b2744034ff35f03c2a04ab7a109d`, `8cea822b7934b0952e3e25f9597bdc5b8018cb2f`.
- Await user local full-suite validation; no local Go tests run. CI ignored.



## Increment 3520 — BOS object-record tag-byte domain
- Exhaustively tests all 256 possible first-record tag bytes for each of the four BOS encodings; all values are preserved as the sequence tag.
- Exhaustively tests all 256 subsidiary-record unused-byte values; only zero is valid.
- Includes positioned lexical-error and cursor rollback assertions. Total 2,048 cases.
- Await user local full-suite validation. No Go tests run in this increment; CI ignored.
- Code commit: `01382c4d247c175675317eef5119b8ef95079303`.


## Increment 3521 — BOS object-record type/executable byte domain
- Exhaustively tests all 256 possible record first bytes across four BOS encodings.
- Verifies supported type codes, executable flag, and rejection of undefined codes.
- Asserts error position and cursor rollback. Total 1,024 encoding/byte combinations.
- Await user local full-suite validation. No Go tests run; CI ignored.
- Code commit: `dd327576a532342ee3d390a802d11cd4c21d2b09`.


## Increment 3522 — BOS reserved object Length fields
- Exhaustively covers the full 16-bit Length domain for Null, Boolean, and Mark records across four encodings (786,432 combinations).
- Zero is accepted; non-zero values are rejected with position and rollback assertions.
- Await user local full-suite validation. No Go tests run; CI ignored.
- Code commit: `287f40b6bd041e50b6bdb1eff4dc54173159f5f2`.


## User validation acceptance — Increment 3521
- User-reported full local Go test suite passed; Increment 3521 accepted.
- No rerun; CI ignored.


## Increment 3523 — BOS reserved Value field byte lanes
- Tests every byte value in each of the four 32-bit Value-field lanes for Null, Boolean, and Mark, across all four BOS encodings, with additional multi-byte patterns.
- Validates accepted values, error positions, and rollback; does not claim exhaustive coverage of all 2^32 combinations.
- Await user local full-suite validation. No Go tests run; CI ignored.
- Code commit: `a921d2a0a59cef0ba2ea4058eb1eca8ca9b1118b`.


## User validation acceptance — Increment 3522
- User-reported full local Go test suite passed; Increment 3522 accepted.
- No rerun; CI ignored.


## Increment 3524 — BOS Integer reserved Length field
- Adds Integer to exhaustive reserved Length-field testing alongside Null, Boolean, and Mark.
- Full 16-bit Length domain × four object types × four BOS encodings (1,048,576 combinations).
- Verifies accepted/rejected values, lexical error position, and cursor rollback.
- Await user local full-suite validation. No Go tests run; CI ignored.
- Code commit: `c89dcb6c31817e138e127cdadc16499a0fd0bf05`.


## User validation acceptance — Increment 3523
- User-reported full local Go test suite passed; Increment 3523 accepted.
- No rerun; CI ignored.


## Increment 3525 — BOS character-data offset byte lanes
- Tests every byte value in each of the four 32-bit offset lanes for String, Name, and immediately evaluated Name across all four BOS encodings, plus boundary/high-bit patterns.
- Verifies valid exact offset, invalid range rejection, error position, and cursor rollback.
- Await user local full-suite validation. No Go tests run; CI ignored.
- Code commit: `3bf38b53ef9a38532e1cc69c7625c4ebffe730ad`.


## User validation acceptance — Increment 3524
- User-reported full local Go test suite passed; Increment 3524 accepted.
- No rerun; CI ignored.


## Increment 3526 — BOS Array offset byte lanes
- Tests every byte value in each 32-bit offset byte lane for non-empty Array references across all four BOS encodings.
- Checks alignment error precedence, aligned out-of-range rejection, valid zero-offset self-reference, error position, and cursor rollback.
- Await user local full-suite validation. No Go tests run; CI ignored.
- Code commit: `caf7b8619324a38deb180354fcb3d197e96673bd`.
- Plan: `docs/plans/2026-12-24-bos-array-offset-byte-lanes-increment-3526.md`.


## User validation acceptance — Increment 3525
- User-reported full local Go test suite passed; Increment 3525 accepted.
- No rerun; CI ignored.


## Increment 3525 fixture correction
- Fixed record-region/character-data layout in the offset byte-lane test fixture; no production parser changes.
- Await user local full-suite validation. No tests run; CI ignored.
- Fix commit: `d04c928930838fee05d081c34c67b8b299da95e4`.


## Increment 3527 — BOS Integer Value byte lanes
- Tests every byte value in each of the four 32-bit Integer Value byte lanes across all four BOS encodings.
- Verifies signed int32 interpretation and int64 sign extension, including boundary patterns.
- Await user local full-suite validation. No Go tests run; CI ignored.
- Code commit: `3e050cf8e18539f15c92119833b9aa9fd2c77e09`.
- Plan: `docs/plans/2026-12-24-bos-integer-value-byte-lanes-increment-3527.md`.

- BOS-05 additional regression evidence: `TestLexBinaryObjectSequenceNativeCharacterDataOffsetAtFirstDataByte` explicitly checks the first legal native-endian string-data offset (8). Implementation committed in Increment 3530; local full-suite validation pending.

- BOS-05: offset-byte-lane test now expects the structural overlap diagnostic for offsets 0–7, matching parser validation order. Increment 3531 implementation committed; local full-suite validation pending.

- BOS-04 additional evidence: fixed-point signed 32-bit Value byte lanes are now tested for all 256 byte values in every lane at scales 1, 16 and 31 across four encodings, plus signed-boundary patterns. Increment 3532 committed; local validation pending.

## BOS-06 additional evidence — Increment 3533
- Added exhaustive BOS Array Length-field regression evidence: all 65,536 unsigned 16-bit values across token encodings 128–131.
- Zero-length arrays disregard the Value/offset field; length 1 is accepted at the exact record-region boundary; lengths 2–65,535 are rejected as out-of-range.
- Error position and cursor rollback are checked for invalid ranges.
- Implementation/test evidence committed in `cb4a6a6eeaf3b843214f503a8c57aed1006dea6c`; local full-suite validation pending. CI ignored.

## BOS-02 additional evidence — Increment 3534
- Added exhaustive 32-bit extended-header total-size byte-lane coverage: all 256 values in each of four lanes, across BOS token encodings 128–131, plus boundary/high-bit patterns.
- Verifies size below the 8-byte header, exact-header size with no room for the declared top-level object, and size exceeding available input; checks lexical error position and cursor.
- Test commit: `a3cf4a995b5dd344e9fe4d0b7aee5d36e1301da6`; local full-suite validation pending. CI ignored.

## User validation acceptance — Increments 3528–3533
- User-reported latest-main `go test ./... -count=1 -v -timeout 300s` passed completely; Increments 3528–3533 accepted.
- No test rerun; CI ignored.

## Binary homogeneous numeric array additional evidence — Increment 3535
- Added exhaustive Value-byte-lane checks for all assigned type-149 representation selectors (0–49 and 128–177).
- All 100 assigned selectors: 68 32-bit selectors × 4 lanes × 256 byte values and 32 16-bit selectors × 2 lanes × 256 byte values: 86,016 combinations.
- Verifies signed fixed-point values/scales, endian interpretation, IEEE float32, native float32, and decoded Go value types.
- Test commit: `a27a9227c72174537e9aff683c39f5693b9d71ed`; local full-suite validation pending. CI ignored.

## User validation acceptance — Increment 3534
- User-reported full `go test ./... -count=1 -v -timeout 300s` passed completely; Increment 3534 accepted.
- No test rerun; CI ignored.

## Standalone binary numeric token additional evidence — Increment 3536
- Added exhaustive payload Value-byte-lane coverage for token 132/133 signed int32 and token 138/139/140 IEEE/native float32.
- Every one of four byte lanes is tested with all 256 byte values for each encoding: 5,120 combinations.
- Verifies decoded signed integer / float32 bit semantics, payload opacity, token cursor/end, following ASCII token and EOF.
- Test commit: `c8c4133de146caa2cc8e8eeca897f54f66de0b94`; local full-suite validation pending. CI ignored.

## User validation acceptance — Increment 3535
- User-reported full `go test ./... -count=1 -v -timeout 300s` passed completely; Increment 3535 accepted.
- No test rerun; CI ignored.
\n\n## Increment 3536 verification\n- User-reported latest-main full Go test suite passed. Standalone Binary Token types 132/133 and 138/139/140 now have 5,120 Value-byte-lane combinations across all byte lanes and byte values, with signed integer/float semantics, opaque payload isolation, cursor/end offsets and following-token continuity.\n- This is additional tested evidence for BT-01 and BT-04; it does not convert either row to final PLRM-conformant status or close the sampled 32-bit integer domain caveat.\n\n## BT-06 additional evidence — Increment 3537\n- Added `TestLexBinaryStringPayloadByteDomainExhaustive` for token types 142, 143 and 144. Every possible payload byte (0–255) is tested for each length encoding, totaling 768 cases.\n- Assertions cover exact opaque-byte preservation, token span/cursor, following ASCII token and EOF. Test is in the existing `lexer/lexer_test.go`; no production change or new test file.\n- Local full-suite validation pending user feedback; do not promote BT-06 to final PLRM-conformant status solely from this increment.\n
## Literal string lexical evidence — Increment 3538
- Added `TestLexLiteralStringByteDomainExhaustive`: all 256 byte values are represented in a parenthesized PostScript literal string, with required escaping for parentheses and backslash and normalization of unescaped CR/LF to LF.
- Checks decoded bytes, original token text, source span and EOF. Test remains in `lexer/lexer_test.go`; no production change. Full-suite validation pending user feedback.

## Literal-string lexical evidence — Increment 3538 verification
- User-reported latest-main full Go test suite passed. `TestLexLiteralStringByteDomainExhaustive` is accepted for its defined scope: all 256 byte values, required escaping, CR/LF normalization, decoded bytes, raw source text, token positions and EOF. No duplicate test execution.

## Hexadecimal-string lexical evidence — Increment 3539
- Added `TestLexHexStringNibbleByteDomainExhaustive`: all 256 possible byte values are exercised in both high- and low-nibble positions (512 cases).
- Checks whitespace skipping, valid hexadecimal digit decoding, invalid-byte errors, early closing-delimiter behavior, raw token text and cursor/EOF boundaries. Full-suite validation pending user feedback; do not treat this increment alone as final HEX-string conformance.

## Hexadecimal-string lexical evidence — Increment 3539 verification
- User-reported latest-main full Go test suite passed. `TestLexHexStringNibbleByteDomainExhaustive` is accepted for its defined 512-case scope: every byte value in high- and low-nibble positions, whitespace, hex decoding, invalid-byte diagnostics, closing delimiter and cursor/EOF boundaries. No duplicate test execution.

## ASCII85 lexical evidence — Increment 3540
- Added `TestLexASCII85PayloadByteDomainExhaustive`: sweeps all 256 payload byte values.
- Checks six PostScript whitespace bytes, all ordinary digits ! through u in a bounded tuple, z shorthand at a tuple boundary, and rejection of every other byte. Also checks decoded bytes, raw token text, token span/cursor, following integer and EOF.
- Test remains in `lexer/lexer_test.go`; no production change. Await user full-suite validation; this does not alone establish complete ASCII85 conformance.

## Increment 3539 fixture correction
- User-reported failures at high-nibble bytes 0x3c and 0x7e were caused by composite-token dispatch precedence (`<<` dictionary opener and `<~` ASCII85 opener), not hexadecimal-string decoder defects.
- The test now asserts those dispatch outcomes explicitly. No production change. Increment 3539 validation remains pending a fresh user full-suite pass.


## ASCII85 requirement evidence update — Increments 3539–3541
- HEX lexical evidence: Increment 3539 is user-validated for every byte value in both high- and low-nibble positions (512 cases), including scanner dispatch precedence for << and <~.
- ASCII85 payload alphabet evidence: Increment 3540 is user-validated for all 256 possible payload bytes, including all six PostScript whitespace bytes, ordinary digits, z tuple-boundary shorthand, invalid bytes, exact decoded bytes, token spans and following-token continuity.
- ASCII85 tuple arithmetic evidence: Increment 3541 adds all 85 digit values in each of five tuple positions (425 cases), exact big-endian uint32 decoding, and the leading-digit overflow boundary. This increment awaits user local full-suite validation.
- These tests strengthen ASCII-08/ASCII-09 lexical evidence only. They do not close external corpus requirements or the final PLRM conformance review.


## ASCII85 partial-tuple arithmetic evidence — Increment 3542
- Added exhaustive position/value coverage for final tuples containing 2, 3, or 4 encoded digits: every present position × all 85 legal digit values, 765 cases.
- Expected tuple arithmetic pads absent trailing digits with 84 (`u`), checks the padded uint32 range, and verifies that exactly `n-1` leading bytes are emitted for an n-digit final tuple.
- Also checks token source text/span/cursor and following-token continuity. This is new test evidence only; local full-suite validation is pending. It does not alone close all ASCII85 or PLRM conformance requirements.


## ASCII85 multi-digit arithmetic evidence — Increment 3543
- Added exhaustive two-digit interactions at every adjacent position in a complete five-digit tuple: 4 × 85 × 85 = 28,900 cases.
- The test computes the full tuple value independently in uint64, checks the uint32 limit, verifies exact big-endian output for valid tuples, and checks lexical cursor/token boundaries and following-token continuity.
- This supplements the single-digit complete/partial tuple sweeps; local full-suite validation is pending. It does not alone close all ASCII85 or PLRM requirements.


 
## ASCII85 pairwise tuple evidence — Increment 3544
- Completes the five-position two-digit interaction matrix by covering all six non-adjacent position pairs, 43,350 combinations.
- Checks independently computed uint64 base-85 values, uint32 overflow, exact decoded bytes, token boundaries and following-token continuity.
- Reuses `lexer/lexer_test.go`; no production changes or new test file.
- User full-suite validation is pending. This evidence does not claim exhaustive 85^5 tuple coverage or final PLRM conformance.


## ASCII85 pairwise tuple evidence — Increment 3544 (consolidated)
- One test function covers all ten pairs of digit positions in a complete five-digit tuple: 72,250 combinations.
- Checks independent uint64 base-85 arithmetic, uint32 overflow, exact decoded bytes, token boundaries/cursor and following-token continuity.
- User-reported parser error was addressed by consolidating the formerly separate adjacent/non-adjacent test functions. User validation remains pending.


## ASCII85 whitespace placement evidence — Increment 3545
- Added 60 cases placing each of the six PostScript whitespace bytes immediately before and after each of the five digits in a complete tuple.
- Uses the known tuple `87cUR` (decoding to `Hello`) and checks decoded value, original token text, source span/cursor and following integer token.
- User local full-suite validation is pending. This evidence supplements the existing whitespace-byte and ASCII85 round-trip fuzz tests; it does not claim arbitrary whitespace-sequence exhaustion or final PLRM conformance.


- Static review correction for Increment 3545: Go rune literals now correctly encode TAB, LF, FF and CR (single escape character); correction commit `b8543bc08de95414acda38878f68d21b5d94a7b4`. Validation remains pending.


### Increment 3544 boundary-oracle correction
- The test source appends `~> 11`; the ASCII85 token ends at `~>` and excludes the separator space. Expected token text/end/cursor therefore use `len(source)-3`.
- Corrected test assertions; no production behavior change. Await user local validation. Commit: `b6981ca034d0324c5c40377ca57b62d6ae0c77a9`.


### Lexer test oracle clarifications
- In a literal string, escaped `\\r` appends a CR data byte; a subsequent independent raw CR advances the physical source line. The fixture now expects decoded bytes CR+LF and source end line 2, column 3.
- The five-digit ASCII85 tuple `87cUR` decodes to four bytes `Hell`. Token end is the byte immediately after the `~>` marker; trailing separator whitespace belongs to the next lexical scan.
- These are test-expectation corrections, not production changes. Await user local validation.


### Literal string escape distinction
- Backslash followed by letter `r` is the named CR escape and contributes a CR byte to the string value.
- Backslash followed by an actual CR line-ending byte is a line continuation: it contributes no byte to the value but advances the source line.
- The lexer tests now exercise both cases separately, plus an independent CR after escaped CR data. This clarifies test oracles without changing production behavior.


### ASCII85 delimiter boundary in tests
- The opening marker `<~` must not be mistaken for a closing `~>` when the first legal payload digit is `>`. Test-oracle terminator discovery therefore starts from the actual closing occurrence (last `~>` in the constructed fixture).
- Source columns count the separator space after a CR line ending; the following integer begins at column 4 in the two affected fixtures.


### Deterministic token-span assertions
For generated ASCII85 fixtures with known trailing suffixes, derive the expected token end from the suffix boundary rather than searching for a delimiter byte sequence that could overlap payload bytes. Current Literal String post-CR trailing integer starts at column 4 after the intervening separator space.

### Literal String escape versus continuation
A backslash followed by `n` or `r` decodes to LF or CR data. A backslash immediately followed by a physical LF, CR, or CRLF is a line continuation and contributes no decoded byte. Tests must preserve this distinction in source bytes and expected positions.


## Increment 3561–3562 BOS reference validation
- User-reported latest-main full-suite pass now validates the two Ghostscript 10.05.1 74-byte mixed-object reference vectors (format 1 big-endian and format 2 little-endian) in `TestParseBinaryObjectSequencePreservesTagMetadata`; no duplicate test run.
- REFVEC-02 is verified for its stated cross-implementation reference-vector scope. It does not close BOS-10 or CORPUS-03: no native external BOS-containing PS/EPS document has yet been admitted to the corpus.
- Increment 3563 continues a provenance- and license-aware search. Do not count syntax-highlighting/operator references, implementation code, or generated vectors as native document corpus evidence.

## Increment 3564 — PLRM §3.14.2 BOS semantic-boundary audit

Static traceability review against PLRM Third Edition §3.14.2 and related §3.14.3 semantics:

- Direct-file BOS immediate execution and procedure-body deferral are covered end-to-end by `vm.TestInterpreterExecutesBOSAtTopLevelAndDefersInsideProcedure`.
- BOS consumed by the `token` file operator is returned as an array object plus the token-success boolean, without executing its contents; stream continuation is covered by `vm.TestTokenFileOperatorBinaryObjectSequenceBoundaries` and `vm.TestTokenFileOperatorBOSByteOrdersAndExtendedHeader`.
- Lexer object type/executable attribute cross-product coverage exists in `TestLexBinaryObjectSequenceExecutableBitAcrossSupportedObjectTypes` and `TestLexBOSObjectExecutableAttributeMatrix`, across token types 128–131.
- Top-level tag byte domain 0–255 is covered across all four BOS encodings by `TestLexBinaryObjectSequencePreservesTopLevelTag`; nonzero subsidiary tag bytes are rejected across all four encodings by `TestLexBinaryObjectSequenceRejectsNonzeroSubsidiaryTagByte`.
- Parser materialization and name semantics are covered by `TestParseBinaryObjectSequencePreservesExecutableAttributes`, `TestParseBOSArrayExecutableAttributesRemainLocal`, `TestParseSourceBOSDefinedTypesPreserveExecutableAttributeSemantics`, `TestParseBOSResolverMissPreservesEncodedNameSemantics`, and `TestParseBOSResolvedEncodedNamePreservesLiteralFlag`.
- Responsibility boundary: Lexer/Parser decode and preserve the BOS object graph and attributes; object conversion preserves array identity; VM chooses execution behavior according to whether the object is directly in the executing stream, deferred in a procedure, or returned as data by `token`. Parsing must not eagerly execute BOS contents.
- No missing assertion was identified in this audit; no redundant tests or production changes were added.

Result: PLRM §3.14.2 semantic-context coverage is VERIFIED by static test-to-requirement traceability. This does not close BOS-10/CORPUS-03, which remain open solely for missing native external BOS-bearing PS/EPS corpus evidence.


## Increment 3565 — matrix integrity and test-reference audit

- Recounted stable requirement IDs in sections A–E: ASCII 12, Parser 11, Binary Token 13, BOS 18, mixed/API 5, corpus 4, reference vectors 2, robustness 1; **66 in-scope rows total**. The former 62-row statement was stale and is corrected.
- Compared every explicitly named test function in the 65 rows against current lexer/lexer_test.go, parser/parser_test.go, and vm/vm_test.go: **115 unique named test references, zero missing declarations**.
- Accepted stale per-row “awaiting local validation” notes for BT-07, BOS-04/05, BOS-12–18 and REFVEC-02 based on the user's latest-main full-suite pass; no rerun.
- This is a symbol-existence and validation-state consistency check, not proof that all 115 tests assert every clause in their associated row. Assertion-level PLRM reconciliation remains in progress.
- CORPUS-03 and BOS-10 remain open; external-evidence requirements are not satisfied by synthetic tests or cross-implementation vectors.


### Increment 3566 — ASCII-10 normative correction

- PLRM Third Edition §3.2.2 defines regular characters as all bytes other than whitespace and delimiters; `#` is not a PostScript name escape introducer. The `#xx` decoding convention belongs to PDF name syntax and must not be imported into PostScript.
- `#` is an ordinary name character. Radix-number notation uses `base#digits` only when the complete token satisfies PostScript numeric grammar; otherwise the spelling remains an ordinary executable/literal name as appropriate.
- Corrected ASCII-10's requirement and regression mapping. The current scanner's verbatim name handling is consistent with the PostScript grammar; no production fix is indicated.


### Increment 3566 — file-token name parity correction (validation pending)

- Removed the VM-only `decodeFileTokenName` transformation. PostScript file-form `token` now preserves `#xx` as ordinary name bytes, matching Lexer and PLRM §3.2.2; no PDF-style decoding is applied.
- Updated the existing `TestTokenOperatorFileFormConsumesAndPreservesPLRMDelimiters` table to assert literal `/A#20B` yields `A#20B` and executable `A#20B` yields `A#20B`.
- Added MIX-05 to track file-form token lexical parity. This is scanner/parser integration evidence; VM stack effects remain outside the parsing denominator.
- Production commit: c96168849c518aa0a82bc7e7d0d24606b790c7f6. Test commit: fcc85bbdeb0d8022cd2207c75712fec902bcc8be.
- User local full-suite validation is pending for these two commits; the earlier reported pass predates this change.


## Increment 3584 — BOS shared Name references

- PLRM Third Edition §3.14.2: multiple Name objects may reference the same string value; this is encouraged because names are unique by definition.
- Added `vm.TestInterpreterPreservesSharedBOSNameStringReference`: two literal BOS Name records share one exact non-empty character-data offset/length; the complete Lexer → Parser → object conversion → VM path followed by `eq` must yield true.
- This evidence concerns Name value uniqueness. It does not assert mutable Type-5 String aliasing or close any remaining BOS external-corpus / fuzz-campaign gate.
- Local validation pending user feedback; CI ignored.


## Increment 3600 — core parsing denominator and BOS-10 evidence classification

- Recounted core parsing families: ASCII 12, Parser 11, Binary Token 13, BOS 18, Mixed/API 5 = 59 stable requirements. Corpus provenance, independent reference vectors, and robustness campaign are separate gates, not syntax denominator rows.
- Audited all 59 requirement mappings. Every core row has implementation and assertion-level regression references. User-reported latest-main full suite passed on 2026-12-24.
- Corrected BOS-10: existing mixed-stream and BOS composition tests establish implementation behavior; external native BOS file scarcity belongs solely to CORPUS-03. This avoids counting one external-corpus limitation twice as both a syntax implementation gap and a corpus gap.
- Standard Binary Token types 132–146 and 149 are implemented; 147/148 remain explicitly out-of-scope Display PostScript extensions.
- Coverage claim: all 59 in-scope core parser requirements have implementation/test mappings. Do not claim exhaustive enumeration of every wide numeric payload value. CORPUS-03 and ROBUST-01 remain independently open.


## Increment 3601 — latest full-suite acceptance and inventory reconciliation

- User reports `go test ./... -json -timeout=300s` passed on latest `main`; accept this as full-suite validation, including registered fuzz seeds and corpus-manifest integrity tests. No duplicate run.
- Recounted stable IDs across sections A–E: 66 total = core parsing 59 (ASCII 12, Parser 11, Binary Token 13, BOS 18, Mixed/API 5) + corpus 4 + reference vectors 2 + robustness 1. The 59 core rows are the implementation/test mapping inventory; 66 is the complete traceability index. Neither count alone is a conformance percentage.
- This pass supersedes historical per-row local-validation-pending notes for the source revision tested by the user. Keep historical notes as chronology; do not treat them as current blockers.
- The 100% language parsing claim remains withheld until the final PLRM production-by-production difference audit and real-world PS/EPS corpus acceptance are complete. Native external BOS-bearing document count remains zero; synthetic fixtures and cross-implementation vectors are not reclassified as native corpus.
- ROBUST-01 remains open until six actual Tier-1 mutation fuzz result records are supplied for one exact revision. A full `go test` pass runs fuzz seeds but does not prove mutation campaign completion.


## Increment 3602 — PLRM §3.2.2 ASCII production-by-production recheck

- Rechecked the ASCII lexical requirements against PLRM Third Edition §3.2.2, pp. 27–31 (scanner model, Table 3.1, delimiters/regular characters, comments, numbers, literal/hex/ASCII85 strings and names).
- Confirmed the six whitespace bytes exactly match Table 3.1; CRLF is one newline; comments stop at CR, LF, CRLF or FF and act as one separator; all ten delimiters terminate preceding entities and are not part of them.
- Rechecked numeric forms: signed decimal integer; real with decimal point and/or E/e exponent; radix base 2–36 with unsigned digits and two's-complement bit interpretation. Existing ASCII-04/05/06 tests cover grammar, digit boundaries and implementation range separately.
- Rechecked literal-string escape table, unknown-escape backslash elision, CR/LF/CRLF continuation, raw newline normalization, 1–3 octal digits with high-order overflow ignored; hex strings ignore the six whitespace bytes and pad an odd final nibble with zero; ASCII85 is the Level 2+ `<~...~>` form. Existing ASCII-07/08/09 assertions cover these boundaries.
- Rechecked name rule: zero or more regular characters after `/` or `//`; `#` is not a PostScript escape; numeric-looking invalid words remain names. Existing ASCII-02/10 evidence maps these rules.
- Result: no confirmed §3.2.2 production mismatch or missing distinct lexical rule found; no speculative production changes or duplicate test cases added. This closes only the ASCII-section desk audit, not the final whole-PLRM audit or external-corpus gate. Next: §3.3/§3.12 parsing-versus-object attribute boundary and §3.14 binary encoding cross-check.


## Increment 3603 — PLRM §§3.3 and 3.12.2 object/name boundary audit

Normative scope: PLRM Third Edition §3.3.2 “Attributes of Objects”, §3.3.8 “Name Objects”, and §3.12.2 “Immediately Evaluated Names” (the latter is cross-referenced by §3.14.2 for BOS Type 6).

### Parser/object representation findings

- Ordinary executable names and slash-prefixed literal names remain distinct token kinds and values. Parser sets the AST executable attribute only for lexer.Name; integer, real, string and other ordinary literal tokens remain non-executable. Existing parser name/attribute matrices and TestParsePreservesEmptyAndImmediatelyEvaluatedNameValues cover the ASCII forms, including empty / and //.
- {...} remains an executable ProcedureNode; [...] and <<...>> remain literal composites. object.Convert preserves the AST executable attribute and maps lexer.Name, lexer.LiteralName and lexer.ImmediatelyEvaluatedName to distinct object kinds.
- Name identity is value-based and case-sensitive: object.dictionaryName canonicalizes String/Name/LiteralName/ImmediateName keys to the same literal-name key, and equalObjects compares exact name bytes without considering literal/executable attributes. Existing dictionary/object equality tests cover literal/immediate aliases. This is semantic name equality; no pointer-interning requirement is imposed on the Go representation.
- BOS ordinary Name (type 3) preserves its encoded literal/executable bit. BOS immediately evaluated Name (type 6) is kept as a distinct ImmediatelyEvaluatedName / ImmediateNameKind and remains non-executable regardless of the record executable bit. Existing Lexer/Parser cross-product tests cover both attribute states and nested BOS contexts.

### Important scope boundary: immediate lookup is not parser grammar

PLRM §3.12.2 defines //name as a scanner-time dictionary-stack lookup and substitution, not as an executable-name operation. The replacement value is substituted without executing it, including inside a deferred procedure. BOS Type 6 has the corresponding lookup behavior. The current Lexer/Parser API has no dictionary-stack context: it preserves the immediate-name marker, and the Parser's optional SystemNameResolver resolves encoded BOS system-name indices only; it is not a dynamic dictionary lookup. The VM file-form token path also currently returns an ImmediateNameKind marker from scanFileToken rather than performing scanner-time lookup.

This is a real interpreter/scanner-context semantic limitation, but it is not a missing lexical production or structural parse rule. Do not add it to the 59-row core parsing denominator or claim the parser can perform environment-dependent binding. Track it separately for a future VM/source-execution integration: resolve //name and ordinary-name BOS Type 6 against the active dictionary stack at scan time, substitute the value without executing it, preserve procedure deferral, and report undefined lookup at the scan boundary. Add end-to-end tests for literal values, operator values, procedure values, redefinition timing, nested procedures, BOS Type 6 and file token before implementing that behavior.

### Result

- No syntax/AST/object-conversion defect was established in the audited §3.3 representation rules; no production code or redundant tests were added.
- The §3.12.2 environment-dependent immediate-binding behavior is explicitly recorded as a separate VM/interpreter gap.
- This closes only the scoped object-attribute/name-representation desk audit. Continue with the PLRM §3.14 production-by-production binary encoding cross-check, while keeping CORPUS-03 and ROBUST-01 open.


## Increment 3604 — PLRM §3.14 binary-token/BOS representation audit

Normative cross-check: PLRM Third Edition §3.14.1 Tables 3.25–3.26 and Figure 3.2 (pp. 158–162), §§3.14.2–3.14.4 (pp. 163–170), and §3.14.6 structured-output tag rules (pp. 173–174).

### Binary Token findings

- Types 132–136: signed 32/16/8-bit integer payloads and big-/little-endian selection match Table 3.25. Existing tests cover all 16-bit and 8-bit payloads, signed endpoints and deterministic broad 32-bit samples; the full 32-bit integer domain is not claimed exhaustive.
- Type 137: selector ranges are exactly 0–31 (32-bit BE fixed point), 32–47 (16-bit BE), 128–159 (32-bit LE), and 160–175 (16-bit LE). Scale is respectively r, r−32, r−128, or r−160; two's-complement payload and scale-zero integer result match §3.14.1. All 256 selector bytes are classified by existing tests.
- Types 138–140: IEEE binary32 BE/LE and host-native binary32 match Table 3.25; existing vectors cover signed zero, infinities, NaN, subnormal/normal transitions and finite extrema.
- Type 141 accepts only 0/1; types 142–144 use unsigned 8-/16-bit lengths and opaque literal payload bytes; types 145/146 use one-byte literal/executable system-name indices. Existing tests cover complete boolean and 8-bit string-byte domains, string length boundaries/truncation, and all system-name index bytes.
- Types 147/148 remain Display PostScript extensions and are explicitly excluded; 150–159 are unassigned and rejected. This matches the PLRM Third Edition LanguageLevel 3 boundary.
- Type 149: representation selector ranges 0–49 and 128–177 match Table 3.26, including BE/LE fixed-point, IEEE real and native real variants; element count is unsigned 16-bit with byte order selected by r<128 vs r>=128; payload width is 2 or 4 bytes per element. Scanner result is a literal array, and scale-zero representations 0, 32, 128 and 160 produce integers. Existing tests classify all 256 selector values and cover count byte order, representative payloads, truncation and Parser materialization.

### Binary Object Sequence findings

- Header parsing matches the 4-byte normal header and 8-byte extended header: normal top-level count is one byte; zero selects extended form, where the count is 16-bit and total sequence size is 32-bit. The declared total includes the header. Token types 128–131 select BE/LE and IEEE/native real combinations as specified.
- Object records are 8 bytes; high bit of byte 0 is the executable attribute and low 7 bits are the type. Byte 1 is unused and zero except for the structured-output tag on a one-element top-level sequence. The tag is metadata; §3.14.6 reserves 250–255 (250 currently defined for error reporting), but parser preservation is intentionally distinct from implementing structured-output error handling.
- Table 3.27 object types and field rules were rechecked: Null (0), Integer (1), Real (2), Name (3), Boolean (4), String (5), Immediately Evaluated Name (6), Array (9), Mark (10); undefined codes and nonzero unused fields are rejected. BOS real length 0 selects IEEE/native binary32; 1–31 selects signed 32-bit fixed point; larger values are invalid.
- Name lengths are signed 16-bit: positive values address character data, -1 selects an unsigned 32-bit system-name index, and zero/other negative values are reserved. String length is unsigned 16-bit; empty string/array values disregard their offset. Array offsets are 8-byte aligned and references must stay within the object-record region ending at the earliest referenced character-data offset.
- The object-record area is parsed as a flat graph, preserving shared/cyclic array references and shared/overlapping name/string character-data ranges. These are permitted by §3.14.2; they are not recursively copied by the Lexer.
- Appendix F name-table implementation has assigned entries 0–225 and 256–480, with 226–255 absent; binary tokens 145/146 are limited to one-byte indices, while BOS system-name references use the full unsigned 32-bit index field and caller-provided resolvers may supply an interpreter-specific table. Existing exhaustive table/index tests cover the published ranges and missing indices.

### Conformance boundary / remaining gaps

- No mismatch was found in the audited Binary Token selector tables, number representation mapping, BOS envelope/record fields, or system-name index representation; no speculative production-code change or duplicate test was added.
- The dynamic dictionary-stack substitution for BOS Type 6 and ASCII //name remains the separate §3.12.2 interpreter integration gap recorded in Increment 3603. Direct BOS execution-vs-deferral and VM allocation-mode behavior are also runtime semantics, not structural decoding rules.
- setobjectformat can disable binary-encoding interpretation in a running interpreter; the current stateless Lexer API always recognizes LL2/LL3 binary introducers. This is a runtime scanner-configuration integration item, not a missing binary grammar production in the LL3 parser scope.
- This closes only the scoped §3.14.1–§3.14.4 representation desk audit and the §3.14.6 tag-field rule review. Native external BOS corpus (CORPUS-03) and six mutation fuzz campaigns (ROBUST-01) remain open.


## Increment 3605 — Form Feed comment boundary in string-token binary prefix detection

### Finding and correction

A focused scanner-mode review found a consistency defect in the VM string-form `token` helper `hasBinaryTokenPrefix`: its leading-comment skipper recognized CR and LF as comment terminators but omitted Form Feed (FF). The core Lexer and file-form `token` already treat FF as a PostScript comment terminator. Consequently, a binary token immediately following an FF-terminated comment could be misclassified as an ASCII token by the string-form `token` remainder logic; if the first byte after the binary payload was a closing delimiter, that delimiter could be consumed even though the binary token's payload is opaque.

- Updated `vm/operator.go` so the prefix probe terminates comments on CR, LF, or FF, matching the scanner rules.
- Added `TestTokenStringBinaryTokenAfterFormFeedCommentPreservesDelimiter` to the existing `vm/vm_test.go`; the fixture uses an actual FF comment terminator, a binary int32 token, and a following `]` delimiter. It asserts the parsed integer and that the remainder still begins with `]tail`.
- No new test file. The user's current full-suite all-pass report predates this change; targeted and full-suite validation of this increment is pending user execution. CI ignored.

This is a VM string-token scanner-boundary consistency fix, not a new lexical production. Continue auditing the remaining PLRM scanner configuration and source/file/string token paths.



## Increment 3606 — scanner boundary difference record

- **Scope:** PLRM Third Edition §3.2.2 regular characters and §3.14.1 Binary Token introducers, as observed through VM string-form `token` integration.
- **Normative distinction:** bytes 0x80–0x9F are Binary Token introducers; bytes outside that assigned introducer range are not to be treated as Binary Tokens merely because their high bit is set. The Lexer already applies the narrow 0x80–0x9F range and scans 0xA0–0xFF as ordinary regular-name bytes.
- **Finding:** VM `hasBinaryTokenPrefix` previously returned true for any first non-whitespace/non-comment byte >= 0x80. Consequently a name beginning with 0xA0–0xFF was incorrectly treated as binary for the string-token delimiter-consumption policy.
- **Correction:** Increment 3607 narrows the check to 0x80–0x9F and adds an existing-file regression test for 0xA0 followed by whitespace.
- **Classification:** scanner/token API integration mismatch; not a new lexical production. Core 59-row syntax denominator unchanged.
- **Validation:** pending user local test result for Increment 3607. CI ignored.


## Increment 3608 — high-byte regular-name domain matrix

- The single 0xA0 regression is expanded into exhaustive coverage of every byte 0xA0–0xFF. Each byte is checked as an ordinary one-byte name followed by whitespace and trailing text; string-form `token` must return that exact name and leave only the trailing text in the remainder.
- The matrix is in the existing VM test file. This is a VM token integration boundary check and does not add lexical productions to the core 59-row syntax denominator.
- Validation pending user test result. CI ignored.


## Increment 3609 — string-form token delimiter boundary cases

- Added regression cases for string-form `token` consuming closing `)` and `>` terminators while preserving opening `<`, `[`, `{`, `/` and `%` delimiters for the next token.
- This expands integration coverage of the existing token API delimiter policy; it does not add lexical productions or change the core syntax denominator.
- Validation pending user report. CI ignored.


## Increment 3610 — Binary Token prefix classification

- Added a full 256-byte-domain regression for VM string-token binary-prefix detection, requiring exactly the 0x80–0x9F introducer interval.
- Added leading whitespace/comment skip cases, including Form Feed comment termination and a subsequent ordinary high-byte name.
- This tests the VM token API integration boundary; it does not add grammar productions or change the 59-row syntax denominator. Validation pending user report. CI ignored.


## 2026-12-25 — Increment 3658 CORPUS-03 evidence re-audit

- Targeted web searches for PostScript/EPS samples containing `setobjectformat`, `writeobject`, and BOS terms returned PLRM references and implementation/generator material, not a redistributable real-world BOS-containing document.
- Targeted GitHub code searches for `writeobject`, `printobject`, and `setobjectformat` likewise did not identify a qualifying original PS/EPS document; generic matches were unrelated or implementation code.
- PLRM Third Edition defines BOS as one token and describes `printobject`/`writeobject` as structured-output producers. Ghostscript's `gs_btokn.ps` is generator implementation, not an external sample document.
- Keep manifest counts unchanged: 2 external documents, 1 reconstructed external sample, 2 independent reference vectors, 0 native external BOS documents. CORPUS-03 remains open; no generated/reference vector is promoted to corpus status.
