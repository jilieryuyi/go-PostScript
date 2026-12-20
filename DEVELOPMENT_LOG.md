# Development Log

## 2026-12-20 — Increment 1047: Concurrent BOS Resolver panic isolation

- Archived plan: `docs/plans/2026-12-20-parser-concurrent-bos-panic-increment-1047.md`.
- Added `TestParserConcurrentBOSMidResolutionPanicIsCached` to the existing `parser/parser_test.go`; no new test file or production-code change.
- Test covers 32 concurrent callers sharing one Parser, a successful first BOS name resolution, a panic on the second name, nil Program for all callers, shared cached error identity, original panic value, exactly-once ordered Resolver calls, restored depth, and no replay after caching.
- Test commits: `56cb968596f2ecfdd8131f2b84b2dab72de90a81`, `77ca018623dabff7fb21c393483693b683fbe0f6`.
- Validation: gofmt, focused/full tests, race, vet, and coverage have not been executed for this increment; no pass is claimed.
- CI: prior Go CI #3132 (`50518636073`) failed formatting, skipped tests, failed coverage enforcement after the skipped tests, failed race, failed Parser source fuzz, failed arbitrary-token-stream fuzz, and failed go vet; Lexer grammar fuzz passed. Logs could not be retrieved (BlobNotFound); exact diagnostics remain unknown. The latest Increment 1047 test commit triggered Go CI #3134 (`50518879146`, pending with one queued test job) and Runner Diagnostic #2748 (`50518879178`, queued with one validation job); neither has produced steps/logs or validation results yet.
- Next: obtain fresh CI evidence for Increment 1047, fix only confirmed defects, then continue Parser source-position/EOF or Lexer coverage work without adding scattered test files.


## 2026-12-20 — Increment 1048: CI compile and formatting recovery

- Archived plan: `docs/plans/2026-12-20-parser-ci-compile-recovery-increment-1048.md`.
- Retrieved CI #3132 full job log. Formatting diff was applied to the existing consolidated `parser/parser_test.go` in `d0659d6082dc084c24b383851ab25232d3a0ebdf`.
- Removed unused `failingRootIndex` declarations from `FuzzParserNestedCompositeInvalidAtomRollback` and `FuzzParserNestedCompositeAtomPayloadMatrix` in `9acb725b3d413c767c6b114c32d4fb3971648f32`. The fuzz cases still assert parser position 0 after preflight rejection.
- Normalized spacing before `TestParserConcurrentBOSMidResolutionPanicIsCached` in `b513707dbedfd0cbc1ce182d16ff27a531426bdf`.
- CI #3132 showed the same unused locals as the cause of Parser package build failures, which cascaded into Parser coverage, race, Parser fuzz, and vet failures. Lexer grammar fuzz itself passed. Lexer coverage was 99.7%; ASCII85 scanner and validation functions were below 100%.
- Latest commit workflow runs: Runner Diagnostic #2751 (50519355389, queued); Go CI #3137 (50519355306, pending).
- No local tests were run; CI validation is pending. Next: inspect fresh CI, then address independent ASCII85 coverage gaps after compile/test gates are green.


## 2026-12-20 — Increment 1049: ASCII85 partial tuple overflow coverage

- Archived plan: `docs/plans/2026-12-20-lexer-ascii85-partial-overflow-increment-1049.md`.
- Added `<~uu~>` to the existing ASCII85 overflow test table in `lexer/lexer_test.go`. Its two digits are padded to a five-digit tuple and exceed the 32-bit maximum.
- Test commit: `dbd1a4e66b7bcc6145ca49ab612db328ad3df508`.
- Focused test and coverage results are pending CI; no result is claimed.


## 2026-12-20 — Increment 1050: ASCII85 decoder error-path isolation

- Archived plan: docs/plans/2026-12-20-lexer-ascii85-decoder-error-path-increment-1050.md.
- Extracted standard-library decoding into decodeASCII85; scanner prevalidation remains mandatory and decoder errors still become the same positioned LexError. Commit: c68d4d353d4e333244f2c18f960a18d7e2e96a31.
- Added tests for empty input, valid payload decoding, and malformed alphabet error propagation in the existing Lexer test file. Commit: 5e0fc81bee5391ae308a74e2faa7d42fd2d6466f.
- Historical CI coverage identified scanASCII85 at 94.7% and validateASCII85 at 95.7%; the scanner's defensive decode-error branch is not reachable through valid prevalidated PostScript input, so the helper's independent error contract is tested directly.
- The latest observed Go CI #3138 remained queued; subsequent commits had no workflow association at the time of this update. No fresh test or coverage result is claimed.


### Increment 1050 follow-up — positioned ASCII85 decoder errors
- Moved standard decoder error conversion into decodeASCII85Token. The scanner still validates first, then delegates directly; malformed decoder inputs remain errors with the original source position.
- Added direct tests for empty and valid payloads and malformed decoder input. Latest test fixture sets the lexer cursor consistently with its token span.
- Commits: fa3aad785671e89ca01c8c16eadd514393c3a2eb, de8c179ee9f7fe3346868431ada91e0b5745a806, e97c52322308cfc60b880b69103dbef3a5e36b3f.
- CI #3142 remains queued for the earlier helper commit; latest follow-up still requires CI confirmation. No local execution or coverage pass is claimed.


## 2026-12-20 — Increment 1051: ASCII85 validator branch contract

- Archived plan: docs/plans/2026-12-20-lexer-ascii85-validator-contract-increment-1051.md.
- Added TestValidateASCII85Contract in lexer/lexer_test.go. Direct cases cover valid empty/full/partial tuples, zero shorthand placement, alphabet bounds, full tuple overflow, incomplete one-digit suffix, and partial tuple overflow.
- The test asserts stable validator error categories, independently of scanner integration tests. Commit: bb823ec01b4d3338fe3cc380488488724d477045.
- Go CI #3145 still has no allocated jobs; Runner Diagnostic #2759 remains queued with no steps/logs. Latest test commit has no associated workflow run/combined status. No test or coverage pass is claimed.


## 2026-12-20 — Increment 1052: Resolver containment helper contract

- Archived plan: docs/plans/2026-12-20-parser-resolver-containment-contract-increment-1052.md.
- Added TestResolveSystemNameContainmentContract in parser/parser_test.go for successful hit, miss return semantics, callback panic conversion and panic-value preservation, and nil-resolver panic containment.
- Kept Parser tests in the existing consolidated file. No production change. Commits: 36dd52ac6de701adf8ea7e7a7b53ba004fda8e9d, 3445848daa4a1b58bf02f08f26bfe2cdad8f5cac.
- Go CI #3145 has no allocated jobs; Runner Diagnostic #2759 remains queued without steps/logs. No test or coverage pass is claimed.


## 2026-12-20 — Increment 1053: BOS declared-size/source-span contract

- Archived plan: docs/plans/2026-12-20-parser-bos-source-span-contract-increment-1053.md.
- Added TestValidateBinarySequenceMetadataSourceSpan to parser/parser_test.go for exact, short, and long spans; negative start and reversed offsets; and all-zero synthetic source positions. Error cases verify the declared-size/source-span diagnostic.
- No production changes or new test files. Commit: 607c9161b3e3be28cf0bc22bc5f7060549232f59.
- Go CI #3148 has no allocated jobs; Runner Diagnostic #2762 remains queued without steps/logs. No test or coverage pass is claimed.


## 2026-12-20 — Increment 1054: BOS source-span preflight side-effect guard

- Archived plan: docs/plans/2026-12-20-parser-bos-preflight-side-effect-increment-1054.md.
- Added TestParseBOSSourceSpanMismatchPreventsResolverSideEffects in parser/parser_test.go. The public Parse path must reject a valid-record-size BOS whose source span disagrees with TotalSize before Resolver callbacks; the test also checks diagnostic position, rollback, and cached error behavior.
- No production changes or new test files. Commits: f37e0ae8cdfd50a2c0069b68f36c31cf1f7adef6, 1f61e729924eb2c841600f7b60f0f62aeb2c9bf7.
- CI validation pending; no test or coverage pass is claimed.


## 2026-12-20 — Increment 1055: cross-token BOS envelope preflight

- Archived plan: docs/plans/2026-12-20-parser-cross-token-bos-preflight-increment-1055.md.
- Added TestParseLaterBOSMetadataFailurePreventsEarlierResolverSideEffects in parser/parser_test.go. A later BOS TotalSize/source-span mismatch must fail whole-stream preflight before an earlier valid encoded name invokes Resolver. The test asserts error position, no callback, unchanged cursor/depth, and cached error.
- No production changes or new test files. Commit: c6955bf4ebf1da1f81dc912fd7c3c58b3818f995.
- Go CI #3151 remains pending with no allocated jobs; Runner Diagnostic #2765 remains queued without steps/logs. No test or coverage pass is claimed.


## 2026-12-20 — Increment 1056: non-zero composite entry-state rollback

- Plan archived: docs/plans/2026-12-20-parser-nonzero-composite-rollback-increment-1056.md.
- Added TestCompositeParserFailureRestoresNonZeroEntryState in parser/parser_test.go. For Array, Procedure, and Dictionary, a valid prefix is consumed, parser enters the failing composite at cursor 1/depth 2, and an Illegal child triggers failure. Assertions verify the original diagnostic, zero Node, cursor restored to the opener, and caller depth retained.
- No production changes or new test files. Commit: 352d46f024d766a4833a4485f3079d8c9e6c3956.
- Go CI #3152 (50520871890) was cancelled before jobs were allocated; Runner Diagnostic #2766 (50520871879) remains queued without steps/logs. No test or coverage pass is claimed.


## 2026-12-20 — Increment 1057: composite entry-guard state preservation

- Plan archived: docs/plans/2026-12-20-parser-composite-entry-guard-state-increment-1057.md.
- Added TestCompositeEntryGuardsPreserveNonZeroCallerState in parser/parser_test.go. Table-driven cases cover invalid node kind, invalid closing token contract, unexpected opener, and depth-limit rejection after a prefix is consumed. Assertions verify exact error message/position and that cursor 1 plus caller depth remain unchanged.
- No production changes or new test files. Commit: c91cec5979e099bdd2878525faf162870cdb32c3.
- Go CI #3153 (50521375356) has no allocated jobs; Runner Diagnostic #2768 (50521375361) remains queued without steps/logs. No test or coverage pass is claimed.


## 2026-12-20 — Increment 1058: later-token payload preflight before Resolver callbacks

- Archived plan: `docs/plans/2026-12-20-parser-later-token-payload-preflight-increment-1058.md`.
- Added `TestParseLaterMalformedPayloadPreventsEarlierResolverSideEffects` to the existing `parser/parser_test.go`. The table covers a malformed integer payload, malformed structural delimiter payload, and malformed homogeneous-number-array element after an earlier encoded system-name token.
- Each case asserts the exact SyntaxError message and source position, no Resolver callback, unchanged Parser cursor/depth, and stable cached failure identity.
- No new test file and no production code change; the test protects the complete-token-snapshot preflight contract.
- Test commit: `b59662d956e5e7708093cad22aaaacb274934a4a`.
- gofmt, Go tests, race, fuzz, vet, coverage, and CI job logs are not yet verified; no pass is claimed.


## 2026-12-20 — Increment 1059: Interpreter uint64 execution-budget boundary

- Archived plan: `docs/plans/2026-12-20-vm-interpreter-uint64-budget-boundary-increment-1059.md`.
- Added `TestInterpreterExecuteAtUint64BudgetBoundary` to the existing `vm/vm_test.go`, adjacent to the consolidated VM tests; no new test file.
- The integration test seeds the counter at max uint64 minus one, executes the final permitted literal through `Interpreter.Execute`, then checks that the next call is rejected with `ErrExecutionLimit` while preserving the operand stack, saturated counter, zero remaining budget, and restored execution-stack attachment.
- No production code change.
- Test commit: `caaf11f73e02143b177ec3181028ef5279899d6b`.
- gofmt, focused/full tests, race, vet, coverage, and CI execution remain unverified; no pass is claimed.


## 2026-12-20 — Increment 1060: ResolverPanicError nil-receiver coverage

- Inspected the Go CI #3155 coverage artifact: Lexer statement coverage was 716/716 (100%); Parser was 673/674 (99.8516%).
- The only uncovered Parser statement was the nil receiver guard in `(*ResolverPanicError).Error()`.
- Added `TestResolverPanicErrorNilReceiver` to the existing `parser/parser_test.go`, next to the existing ResolverPanicError formatting tests. It checks the exact message `parser: <nil resolver panic>`.
- No production change and no new test file.
- Test commit: `ab79f27ffa1a6ea89b282749f2c369730b264c18`.
- Formatting, tests, race, fuzz, vet, and updated coverage remain pending CI; no pass is claimed.


## 2026-12-20 — CI diagnostic follow-up for increments 1058–1060

- Go CI #3155 for commit `b59662d956e5e7708093cad22aaaacb274934a4a` completed with failure.
- Coverage artifact: Lexer 716/716 statements (100%); Parser 673/674 (99.8516%). The one uncovered statement was the nil-receiver branch in `(*ResolverPanicError).Error()`; increment 1060 adds a test for that branch.
- The format check failed because the newly appended Parser and VM tests had excess blank lines. Both consolidated test files were normalized in commits `d9ab45274307681dcda965c7d88b1ba8b233d87d` and `f222ffc4280c8c9ce6baf4a935b2ee2d369f685f`.
- The race-test diagnostic artifact reports 131 top-level failing test groups/subtests across Lexer, Object, Parser, and VM. This is a real test-suite failure, not a runner-queue symptom; it requires incremental triage and remediation. Fuzz steps and go vet completed successfully in that run, while ordinary tests were skipped after the format check failed.
- No full test/race pass is claimed. Current commits need a non-cancelled CI run before their results can be verified.


## 2026-12-20 — Increment 1061: ResolverPanicError diagnostic assertion

- Archived plan: `docs/plans/2026-12-20-parser-resolver-panic-message-assertion-increment-1061.md`.
- CI #3155 race-test diagnostics showed both sequential and concurrent `TestParserResolverPanicIsCached` subtests failing because the test expected the obsolete text `resolver panicked:`, while the implementation emits `system-name resolver panicked (value type ...)`.
- Updated the single assertion in the existing `parser/parser_test.go` to check the stable phrase `resolver panicked`, avoiding punctuation coupling.
- Test commit: `ccb8866cd3ee48a9d734a40f0167a290c065ce2e`.
- No production changes or new test files. Verification remains pending CI.


## 2026-12-20 — Increment 1062: BOS empty-reference error classification

- Archived plan: `docs/plans/2026-12-20-parser-bos-empty-reference-error-classification-increment-1062.md`.
- CI #3155 Parser race diagnostics exposed a stale test expectation: an offset beyond the sequence was incorrectly expected to use the negative-offset diagnostic.
- Updated the existing `TestBinaryObjectNodeEmptyArrayReferenceOffsetBoundaries` in `parser/parser_test.go` with table-driven exact expectations for negative offset versus non-negative out-of-sequence offset. Caller path-state preservation remains asserted.
- No production change and no new test file. Commits: `041fb01df34a5e5e8587d45ebe584586b989212c`, `4bc5cb824ddeba071e4e31f3e573eff14795bbca`.
- Formatting and tests remain unverified; no pass is claimed.


## 2026-12-20 — Increment 1063: mixed ASCII/binary Lexer EOF contract

- Archived plan: `docs/plans/2026-12-20-lexer-mixed-ascii-binary-eof-contract-increment-1063.md`.
- The archived Go CI #3155 race log showed `TestLexMixedASCIIAndBinaryToken` failing because it expected four tokens, while the `Lexer.All()` contract includes a terminal EOF token.
- Updated the existing `lexer/lexer_test.go` test to assert Name(add), Integer(7), Integer(123), Integer(8), and EOF in order.
- No production code change and no new test file. Test commit: `e35ebb2c812677eac2004dca272a16e0b0071dca`.
- Focused/full test execution and CI verification remain pending; no pass is claimed.


## 2026-12-20 — Increment 1064: encoded system-name resolver index fixture

- Archived plan: `docs/plans/2026-12-20-lexer-system-name-resolver-index-increment-1064.md`.
- CI #3155 diagnostic showed `TestLexEncodedSystemNamesWithResolver` expected `currentfile`, but the fixture supplied encoded system-name index 0, which correctly resolves to `add`. The resolver table maps `currentfile` at index 1.
- Updated the existing test table to carry an explicit index and use index 1 for the executable-name case. No production change and no new test file.
- Test commit: `ca490283ded3ad982bd6dfbe13796467c7bdc0bb`.
- Verification remains pending CI; no pass is claimed.


## 2026-12-20 — Increment 1065: homogeneous native-real array count byte order

- Archived plan: `docs/plans/2026-12-20-lexer-homogeneous-native-real-count-endian-increment-1065.md`.
- CI #3155 showed the native-real homogeneous array fixture truncating for representation 49/177. The test used count bytes `01 00` for both encodings, which means 256 for big-endian representation 49 but 1 for little-endian representation 177.
- Updated the existing `TestLexHomogeneousNativeRealIgnoresIntegerByteOrder` fixture to encode count 1 in the representation's declared integer byte order, while preserving native-endian float payload bytes.
- No production change and no new test file. Test commit: `7a06073620c01e5d78bae12b04e68c5b1d0b4e45`.
- Verification remains pending CI; no pass is claimed.


## 2026-12-20 — Increment 1066: fixed-point and homogeneous-array Lexer fixtures

- Archived plan: `docs/plans/2026-12-20-lexer-fixed-point-and-homogeneous-eof-fixtures-increment-1066.md`.
- CI #3155 diagnostics showed the 32-bit big-endian fixed-point fixtures supplied only three payload bytes although the token format requires four. Added the missing byte in both scale-zero and scale-maximum cases.
- The same diagnostics showed successful `Lexer.All()` tests expecting only the decoded token(s), despite the documented terminal EOF. Updated fixed-point and homogeneous-array boundary assertions and the zero-length-array/trailing-integer assertion to include EOF.
- Changes are confined to the existing `lexer/lexer_test.go`; no production change and no new test file. Test commit: `6a7932bf2580fc9da932344e42f675818e21f381`.
- CI verification remains pending; no test pass is claimed.


## 2026-12-20 — Increment 1067: separate binary introducer and delimiter predicates

- Archived plan: `docs/plans/2026-12-20-lexer-binary-introducer-delimiter-predicate-increment-1067.md`.
- CI #3155 helper-boundary diagnostics showed the test incorrectly expected bytes 128 and 159 to satisfy `isDelimiterOrSpace`. The implementation intentionally classifies binary-token introducers separately from ordinary PostScript delimiters and whitespace.
- Updated the existing helper-boundary test to exercise `isDelimiterOrSpace` and `isBinaryTokenIntroducer` independently, including inclusive range endpoints and out-of-range bytes. No production change and no new test file.
- Test commit: `e5f8bf03e7043d32a74f18f24a35a2dafb8dea43`.
- CI verification remains pending; no pass is claimed.


## 2026-12-20 — Increment 1068: BOS extended-header and record-tag fixtures

- Archived plan: `docs/plans/2026-12-20-lexer-bos-header-and-tag-fixtures-increment-1068.md`.
- Reopened the archived Go CI #3155 Race log and inspected exact failing assertions. Both extended-size error fixtures encoded an extended top-level count of zero, so the decoder correctly returned `top-level object count must be non-zero` before reaching the expected length checks.
- The malformed unused-tag test changed the first record's second byte, which is the valid sequence tag. Updated it to create a second subsidiary record and corrupt that record's unused tag byte.
- Test changes are confined to existing `lexer/lexer_test.go`; no production change and no new test file. Test commit: `4886df3e7a6c2c91cb545970acab340127bcd946`.
- CI verification remains pending; no test pass is claimed.


## 2026-12-20 — Increment 1069: BOS executable system-name fixture

- Archived plan: `docs/plans/2026-12-20-lexer-bos-executable-system-name-fixture-increment-1069.md`.
- CI #3155 showed the mixed-object BOS test expected `EncodedSystemName{Index: 7, Literal: false}` but constructed a non-executable name record. The decoder correctly derives `Literal` from the executable attribute.
- Set the executable bit on the system-name record in the existing `TestLexBinaryObjectSequenceValidMixedObjectTypes` fixture; no production change and no new test file.
- Test commit: `dcfd12b2c256719b960ccefe5c732fa63dcb04dc`.
- CI verification remains pending; no pass is claimed.


## 2026-12-20 — Increment 1070: Parser nested BOS system-name tag fixtures

- Archived plan: `docs/plans/2026-12-20-parser-bos-system-name-tag-fixtures-increment-1070.md`.
- Historical Parser Race diagnostics showed nested/shared BOS fixtures rejected for non-zero unused subsidiary Tag bytes. Five fixtures wrote `type3[1] = 1`, confusing the first record's sequence-tag field with the Type 3 executable flag.
- Corrected all five fixtures in existing `parser/parser_test.go` to set `type3[0] |= 0x80`, preserving zero in the subsidiary Tag byte. No production code change and no new test file.
- Test commit: `f7e350f1ff3e4c11827483690a4c5790307302c9`.
- CI verification remains pending; no test pass is claimed.


## 2026-12-20 — Increment 1071: BOS character-data end-to-end fixture offsets
- Inspected historical Go CI #3155 Race failures and verified the decoder's format contract: header total-size includes the four-byte header; object character-data offsets are relative to the payload.
- Added a shared `bosParserSource` test helper that encodes header length according to big-/little-endian token type.
- Corrected character-data offsets that incorrectly included the header in four end-to-end fixture groups; migrated six related fixture groups to the helper.
- No production code changed; all tests remain grouped in `parser/parser_test.go`.
- Commit: `87f93554017991dd9c496a7144fc730ed0ada7b7`.
- Verification: pending fresh CI; historical diagnostics are not treated as current pass/fail evidence.


## 2026-12-20 — Increment 1072: Parser sibling-cycle failure fixture reachability
- The old fixture rooted a two-record cycle at both root children; the malformed integer was unreachable, so the expected expansion error was not guaranteed.
- Rewired the first sibling to form a two-node cycle (1 -> 3 -> 1) and the second sibling to reach the malformed integer (2 -> 4).
- Test-only change in existing `parser/parser_test.go`; no production changes or new test files.
- Commit: `f05858e70ff0505e97954b96ecf92f76ed4770e2`.
- CI/test verification pending.


## 2026-12-20 — Increment 1073: Parser CI and coverage revalidation
- Checked the current main head and recent Actions state. Go CI run 3172 (ID `50524252988`) remains pending with no allocated jobs; Runner Diagnostic run 2786 (ID `50524253107`) has a queued validation job and no logs.
- Re-reviewed the sibling-cycle regression graph and the deferred path-map restoration logic. Parser tests remain in the existing `parser/parser_test.go`; no new test file was created.
- Archived plan `docs/plans/2026-12-20-parser-ci-coverage-revalidation-increment-1073.md` (commit `833a0c093acb8bd052202a0cf395e8135511dc15`).
- No new test pass is claimed. The next verification checkpoint is the first actual Go CI job/log, followed by Parser coverage review including the ResolverPanicError nil-receiver branch.


## 2026-12-20 — Increment 1074: Parser error nil-receiver coverage
- Added `TestResolverPanicErrorNilReceiver` to the existing Parser test file, asserting the nil receiver's documented stable error string.
- No production code change and no new test file.
- Plan archive: `docs/plans/2026-12-20-parser-error-nil-receiver-coverage-increment-1074.md` (commit `fc944f9fb0d1a3f3d4064fa9e0d04e6989358bb5`).
- Test execution and coverage remain pending because the preceding Go CI run has no allocated jobs; no pass is claimed.

- Post-commit CI check: Go CI run `50524535020` is pending with no allocated jobs; Runner Diagnostic run `50524535005` is queued. No test logs or coverage result are available yet; verification remains pending.


## 2026-12-20 — Increment 1075: Parser SyntaxError nil-receiver coverage
- Added `TestSyntaxErrorNilReceiver` to the consolidated Parser test file; it asserts the exact nil-receiver error string.
- No production changes and no additional test file.
- Plan: `docs/plans/2026-12-20-parser-syntax-error-nil-receiver-coverage-increment-1075.md`.
- Focused/full test execution remains pending runner allocation; no pass is claimed.

- Post-commit CI check for increment 1075: Go CI run `50524676594` is pending with no allocated jobs; Runner Diagnostic run `50524676595` is queued without logs. Prior run `50524535020` was cancelled after the subsequent push; this is not a test outcome.


## 2026-12-20 — Increment 1076: Parser duplicate test cleanup
- Source review found the nil `ResolverPanicError` test already existed before increment 1074; the later append duplicated its function declaration.
- Removed only the redundant second declaration, retaining the original test and the single new `TestSyntaxErrorNilReceiver` assertion.
- Cleanup commit: `afe0cdddc901a09617db10939a1cec20cd9c73d7`.
- This was a compile-risk correction discovered by source inspection; CI still has not supplied an executed test result.

- Post-cleanup Actions check: Go CI run `50524840049` has a queued `test` job; diagnostic run `50524839986` has a queued validation job. No logs are available, so compile/test status remains unverified.


## 2026-12-20 — Increment 1077: Parser SyntaxError duplicate test cleanup
- Review confirmed `TestNilSyntaxErrorErrorMethodIsSafe` already exercised the nil `*SyntaxError` receiver and asserted the same exact error string.
- Removed the redundant `TestSyntaxErrorNilReceiver` declaration; retained the original test in the consolidated Parser test file.
- Corrected increment 1075 documentation to avoid overstating newly added coverage.
- Source commit: `d54d7ac6b5b265a3008b7235c7dccaa69d1760f6`.
- Test execution remains pending; no successful test claim is made.

- Increment 1077 post-cleanup verification: one original nil-SyntaxError Error() regression test remains. Go CI run `50525013431` is pending without jobs; diagnostic run `50525013482` has a queued validation job and no logs. Tests remain unverified.
- Reviewed Parser dispatch, composite/dictionary paths, and token-stream preflight for the next coverage increment; no new production defect was established during this pass.


## 2026-12-20 — Increment 1078: EOF framing resolver-side-effect coverage
- Added table-driven regression cases for duplicate EOF and trailing tokens after EOF, each preceded by an EncodedName token.
- The tests assert that complete EOF framing validation wins before resolver callbacks, that the callback count remains zero across repeated cached Parse calls, and that cursor/depth stay unchanged.
- Test commit: `edfec9f9db39410c771f68814ca7bead8466568d`.
- No production code changed; test execution remains unverified pending a runner.

- CI observation for increment 1078: Go CI run `50525263151` is pending with no jobs; diagnostic run `50525263190` has validation job `155899372942` queued without logs. No test result is available yet.


## 2026-12-20 — Increment 1079: Internal Parser nil-receiver guards
- Added a table-driven regression test for the nil-receiver guards in `parseObject`, `parseComposite`, and `parseDictionary`.
- The test checks zero-value Node output, *SyntaxError type, exact `nil parser` message, and zero source position.
- Test commit: `36124cc7967139f698b0e6b052fefeda4b2f1c32`; follow-up assertion fix: `1fdac7a77e4670a3796b281cb16c10f569f712f3`.
- No production changes; actual test execution is still pending CI runner availability.

- CI observation for increment 1079: Go CI run `50525511094` is pending without reported jobs; diagnostic run `50525511207` has validation job `155900143370` queued without logs. No test result is available.


## 2026-12-20 — Increment 1080: Unknown token kind resolver preflight
- Added `TestParseUnknownTokenKindPreflightPreventsEarlierResolverSideEffects` for a valid EncodedName followed by an unknown token kind.
- Asserted the exact syntax diagnostic and location, zero resolver callbacks, unchanged cursor/depth, and cached error stability.
- Test commit: `398142ec885319d6cc10addf115efa66c94ab7c5`.
- No production code change was needed because `validateTokenKind` already runs during whole-stream preflight. CI/test execution remains unverified.

- CI observation for increment 1080: Go CI run `50525748219` is pending without jobs; diagnostic run `50525748241` has validation job `155900884937` queued without logs. No test result is available.


## 2026-12-20 — Increment 1081: EOF framing diagnostic precedence
- Added `TestParseEOFFramingPrecedesTrailingTokenValidation` for unknown token kind and malformed integer payload after EOF.
- Locked in EOF-framing-first precedence, exact first-EOF location, resolver suppression, unchanged parser state, and cached-error stability.
- Test commit: `e515f7b5c3a1ff8701a3cadd90098b81542b0286`.
- No production code change; actual Go test execution remains unverified pending runner availability.


## 2026-12-20 — Increment 1082: Source metadata versus payload precedence
- Added `TestParseSourceMetadataErrorsPrecedeAtomPayloadErrors` with three conflicting-fault cases: negative source span, partial start coordinates, and partial end coordinates, each paired with a malformed integer payload.
- Verified metadata errors win with exact positions, resolver callbacks remain suppressed, parser state is unchanged, and cached errors are stable.
- Test commit: `70049644cac6329bef6534d409997285ce6a922e`.
- No production change; actual test execution remains unverified pending CI runner availability.

- Increment 1082 CI observation: Go CI run `50526068029` pending without jobs; Runner Diagnostic run `50526067977` has validation job `155901873750` queued without logs. No test execution result is available.

## 2026-12-20 — Increment 1099: Resolver panic(nil) containment
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-parser-resolver-panic-nil-increment-1099.md`.
- Source review confirmed the module targets Go 1.22 and existing tests cover ordinary panic values but not explicit `panic(nil)`.
- Added `TestParserResolverPanicNilIsCached` in the existing `parser/parser_test.go`, covering both ASCII EncodedName and BOS encoded-name Resolver callbacks.
- The test asserts nil Program, non-nil `ResolverPanicError.Value`, cached error identity, one callback, and restored cursor/depth. No production code or new test file.
- Test commit: `96c45aaecdc66deb21335b7f0c043e1944923fea`.
- Validation remains pending: the latest Go CI run had no jobs and Runner Diagnostic had not started.


- Post-commit CI recheck for Increment 1099: Go CI #3206 (run `50529473239`) is pending with no jobs; Runner Diagnostic #2820 (run `50529472918`) has validation job `155912477657` queued without steps or logs. No test, race, fuzz, coverage, or vet pass is claimed.

## 2026-12-20 — Increment 1100: Later top-level EncodedName Resolver panic
- Inspected Parser's resolver-free preflight followed by final AST materialization.
- Confirmed the existing later-BOS-token panic test does not exercise the separate top-level ASCII EncodedName path.
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-parser-later-encoded-name-resolver-panic-increment-1100.md`.
- Added `TestParserResolverPanicOnLaterEncodedNamePreservesFailureBoundary` in existing `parser/parser_test.go`, covering first top-level EncodedName success followed by second-name Resolver panic.
- Assertions cover callback indices/order, nil Program, original panic payload, cursor at failing token, depth reset, cached error identity, and no repeated callback side effects.
- Test commit: `b8d0874dce3269310636223cc35fb40f2cb2847a`.
- No production code change and no new test file; CI execution remains pending.


- Increment 1100 CI recheck: Go CI #3207 (run `50529659735`) pending with no jobs; Runner Diagnostic #2821 (run `50529659745`) has validation job `155913067329` queued without steps/logs. Previous Go CI #3206 was cancelled after the Go test commit superseded it. No test/race/fuzz/coverage/vet pass is claimed.

## 2026-12-20 — Increment 1101: Mixed top-level ASCII/BOS Resolver panic
- Inspected Parser preflight/materialization order and existing Resolver panic regressions.
- Confirmed mixed top-level ASCII success followed by BOS Resolver panic is distinct from the previous all-ASCII and BOS-internal failure cases.
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-parser-mixed-ascii-bos-resolver-panic-increment-1101.md`.
- Added `TestParserMixedTopLevelASCIIBOSResolverPanicRollsBackProgram` to existing `parser/parser_test.go`: top-level ASCII name resolves, then a BOS EncodedName resolver panics.
- Assertions cover callback order/indices, nil Program, original panic payload, cursor at the BOS token, zero depth, cached error identity, and no repeated callbacks.
- Test commit: `2be31f4c7724c732a9c41c07b4102b71292438a4`.
- No production code change and no new test file; CI execution remains pending.


- Increment 1101 CI recheck: Go CI #3208 (run `50529863730`) pending with no jobs; Runner Diagnostic #2822 (run `50529863732`) has validation job `155913722826` queued without steps/logs. Go CI #3207 was cancelled after the newer test commit superseded it. No test/race/fuzz/coverage/vet pass is claimed.

## 2026-12-20 — Increment 1102: Top-level ASCII Resolver miss then BOS hit
- Inspected `parseObject` and existing Resolver miss/mixed-outcome tests.
- Confirmed the cross-top-level combination (ASCII EncodedName miss followed by BOS EncodedName hit) lacks a direct regression.
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-parser-top-level-ascii-miss-bos-hit-increment-1102.md`.
- Added `TestParserTopLevelASCIIMissDoesNotBlockLaterBOSHit` to existing `parser/parser_test.go`: ASCII EncodedName miss with a non-empty candidate, followed by successful BOS EncodedName resolution.
- Assertions cover source-order callback indices, preservation of the original unresolved encoded literal, resolved BOS child semantics, successful Program shape, cached Program identity, and no repeated callbacks.
- Test commit: `fe5fb88977db86e18c8579e014cd89704c26e8a6`.
- No production code change and no new test file; CI execution remains pending.


- Increment 1102 CI recheck: Go CI #3209 (run `50530068778`) pending with no jobs; Runner Diagnostic #2823 (run `50530068754`) has validation job `155914366049` queued without steps/logs. Go CI #3208 was cancelled after the newer test commit superseded it. No test/race/fuzz/coverage/vet pass is claimed.

## 2026-12-20 — Increment 1103: Repeated BOS index miss then hit across roots
- Inspected repeated-index Resolver coverage and shared BOS token-root tests.
- Confirmed the cross-root same-index miss-then-hit outcome is not directly covered.
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-parser-repeated-bos-index-miss-hit-increment-1103.md`.
- Added `TestParseSharedBOSRootsRepeatedIndexMissThenHit` to existing `parser/parser_test.go`: two top-level tokens share one BOS sequence and the same encoded index; the first Resolver occurrence misses with a non-empty candidate and the second resolves successfully.
- Assertions cover per-occurrence Resolver calls, preservation of the first encoded literal, second-root resolved semantics, root spans and independent AST storage, final Parser state, cached Program identity, and no repeated callbacks.
- Test commit: `182df370fe46437de17073df4a462f1f85fe3730`.
- No production code change and no new test file; CI execution remains pending.


- Increment 1103 CI recheck: Go CI #3210 (run `50530300430`) pending with no jobs; Runner Diagnostic #2824 (run `50530300455`) has validation job `155915063571` queued without steps/logs. Go CI #3209 was cancelled after the newer test commit superseded it. No test/race/fuzz/coverage/vet pass is claimed.

## 2026-12-20 — Increment 1104: Shared nested branch miss then hit
- Inspected shared sibling branch depth-first traversal and Resolver all-miss coverage.
- Confirmed same-index miss-then-hit across repeated expansions of one shared nested branch is not directly asserted.
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-parser-shared-nested-branch-miss-hit-increment-1104.md`.
- Added `TestBOSSharedBranchesRepeatedIndexMissThenHit` to existing `parser/parser_test.go`, reusing a nested branch referenced by two siblings. The same index misses with a non-empty candidate on the first depth-first expansion and resolves on the second.
- Assertions cover per-expansion callback order, original encoded literal preservation, resolved literal-name semantics, independent sibling AST storage, Parser cursor/depth, cached Program identity, and no repeated callbacks.
- Test commit: `0e1faa3f208e61886a21e3e73f612f63000f9c39`.
- No production code change and no new test file; CI execution remains pending.


- Increment 1104 CI recheck: Go CI #3211 (run `50530498540`) pending with no jobs; Runner Diagnostic #2825 (run `50530498530`) has validation job `155915687911` queued without steps/logs. Go CI #3210 was cancelled after the newer test commit superseded it. No test/race/fuzz/coverage/vet pass is claimed.

## 2026-12-20 — Increment 1105: Shared target at different depths
- Inspected existing shared deep mixed-outcome and shared-cycle different-depth tests.
- Confirmed the same-index miss-then-hit case across different nesting depths is not directly covered.
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-parser-shared-target-depth-miss-hit-increment-1105.md`.
- Added `TestParseSharedBOSTargetDifferentDepthMissThenHit` to existing `parser/parser_test.go`. Two top-level roots reach the same encoded-name target through shallow and deeper paths; the first Resolver call misses with a non-empty candidate and the second succeeds.
- Assertions cover callback order, first encoded literal preservation, second literal-name resolution, distinct root shapes, Parser cursor/depth, cached Program identity, and no repeated callbacks.
- Test commit: `50a4671413c8b9350583b5c9449e4fb4d838d370`.
- No production code change and no new test file; CI execution remains pending.


- Increment 1105 CI recheck: Go CI #3212 (run `50530711983`) pending with no jobs; Runner Diagnostic #2826 (run `50530711960`) has validation job `155916348071` queued without steps/logs. Go CI #3211 was cancelled after the newer test commit superseded it. No test/race/fuzz/coverage/vet pass is claimed.

## 2026-12-20 — Increment 1106: Shared target deep-path Resolver panic
- Refreshed `main` and Actions; prior Go CI #3212 remains pending without jobs and Runner Diagnostic #2826 queued without steps/logs.
- Inspected shared-target different-depth success coverage and existing BOS Resolver panic/cache tests.
- Confirmed missing direct case: first shallow occurrence resolves successfully, then a deeper occurrence of the same shared encoded-name target panics.
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-parser-shared-target-depth-panic-increment-1106.md`.
- Added `TestParseSharedBOSTargetDifferentDepthResolverPanicRollsBackProgram` to existing `parser/parser_test.go`: the shallow occurrence resolves successfully, then the deeper repeated occurrence of the same index panics.
- Assertions cover original panic payload, nil Program, in-token cursor/depth boundary, cached error identity, and no repeated Resolver callbacks.
- Test commit: `d34b8175da81fabd89e40c5efb8aa80339f9b25a`.
- No production code change and no new test file; CI execution remains pending.


- Increment 1106 CI recheck: Go CI run `50530923755` pending with no jobs; Runner Diagnostic run `50530923787` has validation job `155917025064` queued without steps/logs. The prior Go CI run was cancelled after the new test commit superseded it. No test/race/fuzz/coverage/vet pass is claimed.

## 2026-12-20 — Increment 1107: Shared cyclic roots miss then hit
- Refreshed `main` and recent Actions runs; Go CI run `50530923755` was pending without jobs and Runner Diagnostic `50530923787` queued without steps/logs.
- Inspected existing shared multiple-cycle misses, shared cyclic roots, and same-index miss/hit coverage.
- Confirmed the combined case—same shared cyclic component reached by multiple roots, with first same-index Resolver miss and second hit—was not directly asserted.
- Archived the plan before implementation: `docs/plans/2026-12-20-parser-shared-cyclic-roots-miss-hit-increment-1107.md`.


- Implemented Increment 1107: added `TestParseSharedCyclicBOSRootsRepeatedIndexMissThenHit` to the existing `parser/parser_test.go`. Two top-level roots expand the same cyclic array; the first same-index Resolver call misses and the second hits. The test checks finite cycle closures, unresolved literal preservation, resolved literal conversion, AST storage independence, call order, Parser state, and cached Parse identity.
- Test commit: `d2500490196e83f1dca24d7a20fe3a1f286d58d5`. No production change and no new test file.


- Increment 1107 CI recheck: Go CI run `50531179144` is pending with no jobs; Runner Diagnostic run `50531179108` has validation job `155917812094` queued without steps/logs. The previous Go CI run was cancelled after the newer test commit superseded it. No focused/full test, race, fuzz, coverage, or vet pass is claimed.

## 2026-12-20 — Increment 1108: Repeated cyclic BOS tokens miss-hit-miss
- Refreshed `main` and Actions; latest observed Go CI run `50531179144` remained pending without jobs and Runner Diagnostic `50531179108` queued without steps/logs.
- Inspected repeated-token cycle-reset and shared cyclic Resolver tests.
- Confirmed the three-token same-index miss-hit-miss sequence over one reused cyclic payload was not directly covered.
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-parser-repeated-cyclic-bos-tokens-miss-hit-miss-increment-1108.md`.


- Implemented Increment 1108: added `TestParseRepeatedCyclicBOSTokensResolverMissHitMiss` to existing `parser/parser_test.go`. Three token roots reuse one cyclic BOS sequence and one encoded-name index; Resolver outcomes are miss, hit, miss. Assertions cover finite cycle closure per token, AST independence, per-token spans, unresolved-name preservation around the middle hit, callback order, Parser state and cached Parse identity.
- Test commit: `68451fc7a83a56b95b470c028ea63250906e4a7d`. No production change and no new test file.


- Increment 1108 CI recheck: Go CI run `50531434266` is pending with no jobs; Runner Diagnostic run `50531434252` has validation job `155918612882` queued without steps/logs. The previous Go CI run was cancelled after the newer test commit superseded it. No focused/full test, race, fuzz, coverage, or vet pass is claimed.


## 2026-12-20 — Increment 1109: Repeated BOS Resolver miss-hit-panic rollback
- Refreshed main and reviewed the latest plan, parser tests, and Actions baseline.
- Confirmed existing coverage separately exercised three-token miss-hit-miss and later-token success-then-panic, but not their combined miss-hit-panic failure-atomicity sequence.
- Archived the incremental plan before test changes: `docs/plans/2026-12-20-parser-repeated-bos-miss-hit-panic-increment-1109.md`.
- Added `TestParserRepeatedBOSResolverMissHitPanicRollsBackProgram` to existing `parser/parser_test.go`: three independent BOS roots reuse one encoded-name index; Resolver returns miss, then hit, then panics.
- Assertions cover same-index callback order, nil partial Program, original panic payload, failing-token cursor 2, depth cleanup, cached error identity, and no repeated callbacks.
- Test commit: `7b9f1f6c48fbcdfe9a3d4e2b4939a9bfbccf4f0b`. No production changes and no new test file.
- [ ] Focused/full tests, race, fuzz, coverage, and vet remain unverified until CI provides execution logs; no pass is claimed.
### Increment 1109 CI follow-up
- Go CI run `50531673312` (#3216) is pending with no jobs.
- Runner Diagnostic run `50531673326` (#2830) is queued; validation job `155919352227` exposes no steps or log URL.
- Fetching the queued job log returned `BlobNotFound`. No test output is available, so no source-code failure can be inferred and no pass is claimed.

## 2026-12-20 — Increment 1110: Shared cyclic BOS payload miss-hit-panic rollback
- Reviewed Increment 1108's shared cyclic payload miss-hit-miss test and Increment 1109's independent-payload miss-hit-panic rollback test.
- Identified the uncovered combination: three token roots reuse the exact same cyclic BOS payload pointer and the third Resolver call panics after a miss and a hit.
- Archived the plan before implementation: `docs/plans/2026-12-20-parser-shared-cyclic-bos-miss-hit-panic-increment-1110.md`.
- Added `TestParserSharedCyclicBOSTokensResolverMissHitPanicRollsBackProgram` to existing `parser/parser_test.go`; verifies same-index callback order, original panic payload, nil partial Program, cursor/depth boundary, cached error identity and no repeated callbacks.
- Test commit: `eacc66f95f44665cabcc333c9436d6493f40e8f1`. No production changes and no new test file.
- Corrected Increment 1109 plan-index checklist drift: implementation and assertions are checked; CI execution remains pending.
- [ ] CI execution, focused/full tests, race, fuzz, coverage and vet remain unverified until actual logs are available.
### Increment 1110 CI follow-up
- Go CI run `50531857206` (#3217) is pending with no jobs.
- Runner Diagnostic run `50531857185` (#2831) is queued; validation job `155919938979` exposes no steps or log URL.
- Fetching the queued job log returned `BlobNotFound`. No test execution output is available; no source failure or test pass is inferred.

## 2026-12-20 — Increment 1111: Reused cyclic BOS payload across enclosing depths
- Reviewed existing nested ASCII/BOS depth-boundary, cyclic closure, repeated cyclic token, and shared-graph tests.
- Identified missing combination: same cyclic BOS payload pointer reused at two enclosing ASCII depths, shallow exact-boundary success followed by deeper preflight failure, and Resolver side-effect suppression for the failing occurrence.
- Archived plan before implementation: `docs/plans/2026-12-20-parser-reused-cyclic-bos-different-enclosing-depth-increment-1111.md`.
- Added `TestParseReusedCyclicBOSPayloadAcrossEnclosingDepths` to existing `parser/parser_test.go`. It asserts exact pointer reuse, first-occurrence Resolver callback only, second BOS position for depth error, nil Program, top-level cursor/depth rollback, and cached error identity.
- Test commit: `34e25a219c9747291ddd2f069c26c6d237f69786`. No production changes and no new test file.
- Go CI run `50532096962` (#3218) is pending with no jobs; no executable output is available. No test pass is claimed.


## 2026-12-20 — Increment 1112: Resolver panic at exact materialization-budget boundary
- Reviewed exact node-budget boundary, cycle-closure accounting, and Resolver-panic rollback coverage.
- Identified missing cross-product: Resolver panics after the encoded-name node consumes the final allowed materialization slot.
- Archived plan before implementation: `docs/plans/2026-12-20-parser-resolver-panic-at-exact-materialization-budget-increment-1112.md`.
- Added `TestBinaryObjectMaterializationBudgetRollsBackAtResolverPanicBoundary` to existing `parser/parser_test.go`; it verifies original panic payload, one Resolver call, exact budget rollback, caller-owned path restoration, and independent retry.
- Test commit: `e5779ea0ae53f14bae55efcad004d5666e07ee52`. No production changes and no new test file.
- Initial workflow lookup for the test commit returned no runs; recheck after documentation commits. No executable test output is available, so no pass is claimed.

- CI follow-up: Go CI run `50532309307` (#3219) pending with no jobs. Runner Diagnostic `50532309334` (#2833) queued; job `155921350667` exposes no steps/log URL, and log retrieval returned `BlobNotFound`. No executable test output is available; focused/full tests, race, fuzz, coverage, and vet remain unverified.


## 2026-12-20 — Increment 1113: Later BOS reachable-reference preflight
- Reviewed whole-stream preflight and later-BOS metadata/payload failure coverage.
- Identified the missing case: earlier valid Resolver-backed BOS followed by a later BOS with valid token metadata but an out-of-range reachable array reference.
- Archived plan before implementation: `docs/plans/2026-12-20-parser-later-bos-reference-preflight-increment-1113.md`.
- Added `TestParseLaterBOSReachableReferenceFailurePreventsEarlierResolverSideEffects` to existing `parser/parser_test.go`; asserts later structural error and position, zero Resolver calls, nil Program, cursor/depth rollback, and cached error identity.
- Test commit: `2be6b4857ce651a8d1fe1aa06c9429c2c79edb52`. No production changes and no new test file.
- Initial workflow lookup returned no runs; recheck after docs commits. No executable test output is available; no test pass is claimed.

- CI follow-up: Go CI run `50532530664` (#3220) pending with no jobs. Runner Diagnostic `50532530695` (#2834) queued; job `155922052962` has no steps/log URL. No executable test output is available; focused/full tests, race, fuzz, coverage, and vet remain unverified.


## 2026-12-20 — Increment 1114: Shared cyclic BOS depth across procedure/dictionary contexts
- Reviewed the shared cyclic BOS depth-boundary test and parser composite/dictionary depth handling.
- Identified an uncovered enclosing-context combination: same BOS payload pointer reused first inside a procedure and then inside a deeper dictionary/procedure nesting.
- Archived plan before implementation: `docs/plans/2026-12-20-parser-shared-bos-depth-procedure-dictionary-increment-1114.md`.
- Added `TestParseSharedCyclicBOSPayloadAcrossProcedureDictionaryDepths` to existing `parser/parser_test.go`; verifies exact shared pointer, shallow boundary Resolver call, deeper preflight failure at the second BOS position, nil Program, rollback, and cached error identity.
- Test commit: `36e9d43189cd06551e29f56e0bde32838a8cf0e7`. No production changes and no new test file.
- Initial workflow lookup and subsequent CI inspection pending.

- CI follow-up: Go CI run `50532748466` (#3221) pending with no jobs. Runner Diagnostic `50532748463` (#2835) queued; job `155922741328` has no steps/log URL. No executable test output is available; focused/full tests, race, fuzz, coverage, and vet remain unverified.


## 2026-12-20 — Increment 1115: Multiple shared BOS occurrences within one dictionary
- Reviewed current shared-BOS depth tests and parser dictionary/composite depth accounting.
- Identified the uncovered same-container case: direct dictionary BOS followed by nested-procedure BOS, both sharing one cyclic payload pointer.
- Archived plan before implementation: `docs/plans/2026-12-20-parser-multiple-bos-within-dictionary-increment-1115.md`.
- Added `TestParseMultipleSharedCyclicBOSPayloadsWithinDictionaryDepths` to existing `parser/parser_test.go`; verifies exact payload sharing, one Resolver callback at the direct occurrence, later depth preflight failure, error position, nil Program, rollback, and cached error identity.
- Test commit: `48c34fc39c2b18e9437244595037a29557b29392`. No production changes and no new test file.
- CI inspection pending.

- CI follow-up: Go CI run `50532914207` (#3222) pending with no jobs. Runner Diagnostic `50532914219` (#2836) queued; job `155923279633` has no steps/log URL. No executable test output is available; focused/full tests, race, fuzz, coverage, and vet remain unverified.


## 2026-12-20 — Increment 1116: Later BOS expansion-budget preflight
- Reviewed the whole-stream BOS preflight and existing aggregate expansion-budget tests.
- Identified the missing ordering case: a later BOS exceeds the reachable materialization-node budget while an earlier BOS contains a valid Resolver-backed name.
- Archived plan before implementation: `docs/plans/2026-12-20-parser-later-bos-expansion-budget-preflight-increment-1116.md`.
- Added `TestParseLaterBOSExpansionBudgetFailurePreventsEarlierResolverSideEffects` to existing `parser/parser_test.go`; verifies later budget error/position, zero Resolver callbacks, nil Program, rollback, and cached error identity.
- Test commit: `4f8218f6af956eaa9fb5d32383b135348f68ba22`. No production changes and no new test file.
- CI inspection pending.

- CI follow-up: Go CI run `50533102928` (#3223) pending with no jobs. Runner Diagnostic `50533102934` (#2837) queued; job `155923853827` has no steps/log URL. No executable test output is available; focused/full tests, race, fuzz, coverage, and vet remain unverified.


## 2026-12-20 — Increment 1117: Resolver mutation isolation across overlapping BOS tables
- Reviewed parser snapshot cloning and existing overlapping BOS backing-array / Resolver-mutation tests.
- Identified the missing combined case: the first BOS Resolver mutates caller-owned backing storage that is also visible through a later BOS token's overlapping object-table view.
- Archived plan before implementation: `docs/plans/2026-12-20-parser-resolver-mutation-overlapping-bos-snapshot-increment-1117.md`.
- Added `TestParserResolverMutationOfCallerOverlappingBOSTablesDoesNotChangeLaterSnapshot` to existing `parser/parser_test.go`; verifies internal overlap identity, detachment from caller storage, original later BOS AST value, Resolver call count, and cached Program identity.
- Test commit: `652c64c78a9afcb90627c5de59bdbcc69e1afa84`. No production changes and no new test file.
- CI inspection pending.

- CI follow-up: Go CI run `50533364826` (#3224) pending with no jobs. Runner Diagnostic `50533364842` (#2838) queued; job `155924661102` has no steps/log URL. No executable test output is available; focused/full tests, race, fuzz, coverage, and vet remain unverified.


## 2026-12-20 — Increment 1118: Nested BOS references inside token payload graphs
- Reviewed parser graph snapshot cloning and adjacent overlapping-table / Resolver mutation tests.
- Identified a nested graph edge: a `BinaryObject.Value` `[]any` payload references a BOS sequence also used by a later top-level token.
- Archived plan before implementation: `docs/plans/2026-12-20-parser-nested-bos-payload-graph-increment-1118.md`.
- Added `TestParserResolverMutationOfNestedBOSPayloadDoesNotChangeLaterTokenSnapshot` to existing `parser/parser_test.go`; verifies nested sequence identity, detachment from caller storage, stable later AST value under Resolver mutation, and cached Program identity.
- Test commit: `d46aba4654919de4f28c40341441f656fc20d127`. No production changes and no new test file.
- CI inspection pending.

- CI follow-up: Go CI run `50533605346` (#3225) pending with no jobs. Runner Diagnostic `50533605418` (#2839) queued; job `155925406346` has no steps/log URL. No executable test output is available; focused/full tests, race, fuzz, coverage, and vet remain unverified.


## 2026-12-20 — Increment 1119: Overlapping nested payload slice snapshot isolation
- Refreshed `main`, parser snapshot-clone logic, and Increment 1118's nested BOS payload graph regression.
- Identified a remaining aliasing dimension not directly asserted: overlapping `[]any` views reached through separate token/payload paths, with different offsets and capacities.
- Archived the plan before test changes: `docs/plans/2026-12-20-parser-overlapping-nested-payload-slice-snapshot-increment-1119.md`.
- Added `TestParserSnapshotPreservesOverlappingNestedPayloadSliceViews` to the existing `parser/parser_test.go`; no new test file and no production change.
- The test checks shared cloned slot identity, view lengths/capacities, caller-storage detachment, isolation from later caller mutation, and shared mutation semantics between cloned views.
- Test commit: `34bf5d3b5a4889a8f13bba0c33a0b0e175c4a247`.
- GitHub Actions lookup for the test commit returned Go CI run `50533804238` (#3226, pending) and Runner Diagnostic run `50533804237` (#2840, queued). No job execution output is available; gofmt, focused/full tests, race, fuzz, coverage, and vet remain unverified. No pass is claimed.


## 2026-12-20 — Increment 1120: Cyclic overlapping []any views across token roots
- Refreshed `main`, parser slice-region snapshot cloning, and existing self-reference / overlapping-view tests.
- Identified a missing combined graph: two partially overlapping `[]any` views at different offsets mutually reference one another and are independently supplied as token payloads.
- Archived the plan before implementation: `docs/plans/2026-12-20-parser-cyclic-overlapping-any-slice-views-increment-1120.md`.
- Added `TestNewPreservesOverlappingCyclicAnySliceViewsAcrossTokens` to the existing `parser/parser_test.go`; no new test file and no production change.
- The regression verifies exact view lengths/capacities, both cycle edges closing onto cloned token views, shared overlap identity, caller-storage detachment, caller mutation isolation, and cross-view snapshot mutation visibility.
- Test commit: `3fdcd3fb8d15a880ac7ebaef7e17271bcbe452b3`.
- CI and executable test verification are pending; no gofmt, focused/full test, race, fuzz, coverage, or vet pass is claimed.


### CI follow-up — Increment 1119 / 1120
- Increment 1119 Go CI run `50533804238` (#3226) completed as **cancelled** after the newer test commit superseded it; it produced no test result. Runner Diagnostic `50533804237` (#2840) remains queued; job `155926030406` has no steps/log URL. Attempting to fetch its log returned `BlobNotFound`.
- Increment 1120 Go CI run `50533967604` (#3227) is pending with no jobs yet. Runner Diagnostic `50533967495` (#2841) remains queued; job `155926552744` has no steps/log URL.
- These are runner/queue infrastructure states, not source test failures. No test pass is claimed; focused/full tests, race, fuzz, coverage, and vet remain unverified.


## 2026-12-20 — Increment 1121: Overlapping []byte token payload snapshot isolation
- Refreshed `main` and inspected the dedicated byte-slice region merge and offset-remapping path in `parser/parser.go`.
- Identified missing direct regression coverage for partially overlapping `[]byte` views supplied by separate token payloads.
- Archived the plan before implementation: `docs/plans/2026-12-20-parser-overlapping-byte-slice-views-increment-1121.md`.
- Added `TestNewPreservesOverlappingByteSliceViewsAcrossTokens` to existing `parser/parser_test.go`; no new test file and no production change.
- The test checks exact view lengths/capacities, shared overlapping byte address, detached storage, caller-mutation isolation, and cross-view snapshot mutation visibility.
- Test commit: `9fab21a1e8793362d95c3638e6e3c8bc455428b0`.
- CI and executable test verification are pending; no gofmt, focused/full test, race, fuzz, coverage, or vet pass is claimed.


## 2026-12-20 — Increment 1122: Cross-root overlapping byte views across token and BOS payload paths
- Refreshed parser snapshot cloning and existing mixed `[]any` / BOS / `[]byte` graph regressions.
- Identified missing direct coverage for partially overlapping byte views reached independently from a direct token payload and a BOS object-table value.
- Archived the plan before implementation: `docs/plans/2026-12-20-parser-cross-root-overlapping-byte-views-increment-1122.md`.
- Added `TestNewPreservesOverlappingByteViewsAcrossTokenAndBOSRoots` to existing `parser/parser_test.go`; no new test file and no production changes.
- The test checks view len/cap, shared overlap address across traversal roots, full-capacity data, detached storage, caller-mutation isolation, and mutation visibility across the two snapshots.
- Test commit: `fb569125b3659d829d4f33f70ac83eb2b131c990`.
- CI and executable test verification are pending; no gofmt, focused/full test, race, fuzz, coverage, or vet pass is claimed.


## 2026-12-20 — Increment 1123: Zero-length overlapping BOS object-table views inside cycles
- Refreshed `main` and inspected existing zero-length `[]any` view, BOS object-table overlap, and cyclic graph regression coverage.
- Identified the missing combination: zero-length `Objects` views with positive capacity, overlapping offsets, and cyclic references held only in capacity tails.
- Archived the plan before implementation: `docs/plans/2026-12-20-parser-zero-length-overlapping-bos-tables-increment-1123.md`.
- Added `TestNewPreservesZeroLengthOverlappingBOSTablesInsideCycles` to existing `parser/parser_test.go`; no new test file and no production changes.
- The regression covers both root orders, 0/cap headers, overlapping element identity, cloned cycle references, caller-storage isolation, and independent Parser snapshots.
- Test commit: `cfc724f5f4d5acfc5952a0dcc78f4735c55063be`.
- CI and executable test verification are pending; no gofmt, focused/full test, race, fuzz, coverage, or vet pass is claimed.


## 2026-12-20 — Increment 1124: Zero-length overlapping byte views across Token and BOS roots
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-zero-length-overlapping-byte-views-increment-1124.md`.
- Added `TestNewPreservesZeroLengthOverlappingByteViewsAcrossTokenAndBOSRoots` to the existing `parser/parser_test.go`; no new test file and no production changes.
- The test covers distinct zero-length, positive-capacity byte views reachable from a direct token and a BOS object payload. It checks capacity-tail overlap identity, detached storage, caller-mutation isolation, and shared snapshot mutation.
- Test commit: `2ea4b873f5ef314ad266da80f5547ff98ff24e49`.
- Focused/full Go test execution is not available through the current GitHub connection; no pass is claimed. CI follow-up remains pending.


## 2026-12-20 — Increment 1125: Defensive parser composite/dictionary preconditions
- Archived the incremental plan before implementation at `docs/plans/2026-12-20-parser-defensive-preconditions-increment-1125.md`.
- Extended existing tests in `parser/parser_test.go` for reversed opening-token source spans and invalid non-nil payloads on ArrayStart and DictionaryStart tokens.
- Existing rollback assertions verify cursor and nesting depth remain unchanged after rejection.
- No new test file and no production code changes.
- Test commit: `9ce533f78c00892c949827762eafa9be2295d1d5`.
- gofmt and Go test execution remain unverified; CI follow-up pending.


## 2026-12-20 — Increment 1125 verification follow-up
- Checked the new Go CI run `50534810269`: pending, no jobs yet. Runner Diagnostic run `50534810200`: queued, with no logs or steps available.
- Tried to clone the public repository for local gofmt and Go test execution; the execution environment could not resolve `github.com`. No tests are claimed as passing.


## 2026-12-20 — Increment 1126: Negative BOS array-reference validation precedence
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-negative-bos-range-precedence-increment-1126.md`.
- Extended the existing negative-range precedence test with negative offset and negative length cases paired with conflicting non-zero BOS length metadata.
- The shared assertions verify the negative-range diagnostic wins, the source position remains stable, and traversal path marks are not mutated.
- No new test file and no production changes; test commit `b6cfa762662f1de9ee6b06f6d9c00c1daadaaed9`.
- gofmt and Go test execution remain unverified; CI follow-up pending.


## 2026-12-20 — Increment 1127: ASCII Resolver mutation isolation
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-ascii-resolver-token-snapshot-increment-1127.md`.
- Added a focused regression for a Resolver callback mutating a later caller-owned Token while parsing an earlier ASCII EncodedName.
- Verified the active Parser uses the original snapshotted integer token and source span, while the caller's slice reflects the mutation; repeated Parse remains cached.
- No production change or new test file. Test commit: `efc6a90cac7fbf93defb2213401eaa23c61dd43b`.
- gofmt and Go test execution remain unverified pending executable test access and CI.


## 2026-12-20 — Increment 1128: Resolver-time shared byte payload snapshot isolation
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-resolver-shared-byte-payload-snapshot-increment-1128.md`.
- Added an integration regression in `parser/parser_test.go` using partially overlapping byte views held by later String tokens.
- The ASCII Resolver callback mutates the caller's shared backing byte during Parse; assertions check original AST bytes, len/cap, preserved overlap identity, detached storage, resolver call count, and cached result.
- No production change or new test file. Test commit: `1a522d4a6debcc530ee6dfec53a328bd779c0079`.
- gofmt and Go test execution remain unverified; CI status follow-up pending.


## 2026-12-20 — Increment 1129: Resolver-time overlapping homogeneous-number array isolation
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-resolver-overlapping-number-arrays-increment-1129.md`.
- Added a regression in `parser/parser_test.go`: overlapping `[]any` views feed two homogeneous-number-array tokens; the earlier ASCII Resolver callback mutates the caller's shared numeric slot.
- Assertions cover original AST child values, retained payload values, overlap identity, len/cap, caller-storage isolation, resolver count, and cached Parse result.
- No production changes and no new test file. Test commit: `015bfc165d348bda45dc55aa070e32d64c967919`.
- gofmt and Go test execution remain unverified; CI follow-up pending.


## 2026-12-20 — Increment 1130: Resolver mutation isolation for nested shared payload containers
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-resolver-nested-container-mutation-increment-1130.md`.
- Extended the existing nested-BOS Resolver snapshot regression: the caller-owned `[]any` wrapper is now mutated by the callback alongside the nested BOS record itself.
- Assertions verify that the caller wrapper changes while the Parser snapshot retains the cloned nested BOS identity shared with the later token; later AST materialization retains the original value.
- No production changes and no new test file. Test commit: `0c59a057260606d2e66adb02aed63d7ca6e3de96`.
- gofmt and Go test execution remain unverified; CI follow-up pending.


## 2026-12-20 — Increment 1131: Resolver isolation for cyclic nested any payloads
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-resolver-cyclic-any-payload-increment-1131.md`.
- Extended the existing nested-BOS Resolver test so its caller-owned `[]any` wrapper contains both the shared nested BOS pointer and a self-reference. The callback clears the caller wrapper and mutates the nested BOS scalar.
- Assertions verify the Parser snapshot remains detached, preserves the self-cycle and shared BOS identity with the later Token, and materializes the original scalar.
- No production change or new test file. Test commit: `b63d0723e60c890d8956aa4f78dd77d79076fea1`.
- gofmt and Go test execution remain unverified; CI follow-up pending.


## 2026-12-20 — Increment 1132: Resolver isolation for mutually recursive shared payload containers
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-resolver-mutual-any-payload-increment-1132.md`.
- Extended the existing nested-BOS Resolver regression with a sibling `[]any` wrapper. The two wrappers form a mutual cycle, share the same nested BOS pointer, and are reachable through separate BOS payload paths.
- The Resolver callback mutates the nested scalar and clears caller-owned slots in both wrappers. Assertions verify the detached Parser snapshot preserves the cycles and shared identities, and the later AST retains the original scalar.
- No production change or new test file. Test commits: `13f681396f13b9b23ca973b3cc503850d2fc0c08`, `ad483ad344a1c2bfcbf9745a1cf9751999c4c416`.
- gofmt and Go test execution remain unverified; CI follow-up pending.


## 2026-12-20 — Increment 1133: Cross-token shared recursive graph under Resolver mutation
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-resolver-cross-token-shared-graph-increment-1133.md`.
- Extended the existing Parser Resolver regression with a separate peer BOS token whose payload references the same sibling wrapper graph. Assertions cover shared detached wrapper/BOS identities across tokens after Resolver mutates caller-owned data, three top-level roots, preserved later scalar, and Parse caching.
- No production change or new test file. Test commit: `d4b527b4f6891420c520b9f416ecbe816e6331e2`.
- gofmt and Go test execution remain unverified; CI follow-up pending.

- Follow-up correction commit: `3fe5bed83f7e097f0d758b0c2aaa9ef900af0c93` scopes the peer BOS fixture to the intended Resolver regression; the test file was re-fetched and checked after correction.


### 2026-12-20 — Increment 1134: Resolver mutation across overlapping nested payload views
- Archived the plan before implementation: `docs/plans/2026-12-20-parser-resolver-overlapping-nested-payload-views-increment-1134.md`.
- Added `TestParserResolverMutationOfCallerOverlappingNestedPayloadViewsDoesNotChangeLaterSnapshot` to the existing `parser/parser_test.go`; no new test file.
- The fixture uses overlapping `[]any` views shared by multiple BOS payload paths and a peer top-level BOS root, including a self-cycle and a shared nested BOS sequence.
- The Resolver mutates the caller-owned nested BOS scalar and clears the shared backing. Assertions cover overlap identity, len/cap, snapshot detachment, preserved graph identity, original AST value, and cached Parse behavior.
- No production code changes.
- Commit: `2787d4700e171192c4eabf476b33a78fc4ca29b6`.
- Execution verification is pending: no gofmt, focused test, or full-suite pass is claimed.
- CI follow-up is pending; distinguish runner queue failures from source test failures.


- Follow-up correction: commit `bd83c77d0853c18a7e3d9f796a56b57587e5e149` uses reflected slice data pointers for recursive `[]any` identity assertions, avoiding interface comparison of non-comparable slice values.
- CI snapshot for the corrected test commit: Go CI run `50536419423` is pending with zero jobs reported; Runner Diagnostic run `50536419464` is queued with its single job not yet started. No test result or pass is available.


## 2026-12-20 — Increment 1135: Transitive overlapping byte-slice snapshot views
- Archived the incremental plan before implementation at `docs/plans/2026-12-20-parser-byte-slice-transitive-overlap-increment-1135.md`.
- Added `TestNewPreservesTransitiveOverlappingByteViewsAcrossTokenAndBOSRoots` to existing `parser/parser_test.go`; no new test file.
- The fixture creates three byte-slice views where A overlaps B, B overlaps C, and A does not directly overlap C. The middle view is reachable through a BOS object while the outer views are token roots.
- Assertions cover len/cap, full-capacity bytes, shared detached backing across both overlap edges, caller mutation isolation, and snapshot write visibility only through overlapping views.
- No production code change. Test commit: `bf17b3f5e298a4e7e56bb3aa1dd0e4fa59d99f99`; assertion correction: `46b8cc90993fa02ac02cd54f11c86600a4228a98`.
- gofmt, focused tests, and full-suite execution are not verified; CI status is tracked separately.

- CI snapshot for regression commit `46b8cc90993fa02ac02cd54f11c86600a4228a98`: Go CI run `50536608140` is pending and reports no jobs yet; Runner Diagnostic run `50536608102` is queued, with job `155934821105` queued and not started. Previous Go CI run `50536578067` for initial test commit `bf17b3f5e298a4e7e56bb3aa1dd0e4fa59d99f99` was cancelled. No successful or failing test result is available yet.


## 2026-12-20 — Increment 1136: Resolver mutation across transitive BOS object-table views
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-resolver-transitive-bos-table-views-increment-1136.md`.
- Added `TestParserResolverMutationOfCallerTransitiveBOSTablesDoesNotChangeLaterSnapshots` to existing `parser/parser_test.go`; no new test file.
- The fixture creates three BOS object-table views with A-B and B-C capacity overlap while A and C do not directly overlap. A Resolver callback mutates records visible through later BOS roots.
- Assertions cover shared offsets/capacities, snapshot detachment, original values, AST values for all roots, Resolver call count, and cached Parse behavior.
- No production code changes. Test commit: `f31a5eaee382a17438b8a4c2171c5c302f0a111e`.
- gofmt, focused tests, and full-suite execution are not verified; CI follow-up remains pending.

- CI snapshot for test commit `f31a5eaee382a17438b8a4c2171c5c302f0a111e`: Go CI run `50536823338` is pending with no jobs reported yet; Runner Diagnostic run `50536823425` is queued with job `155935481771` queued and not started. No test execution result is available; neither pass nor source failure is claimed.


## 2026-12-20 — Increment 1137: Nested BOS identity in transitive object-table capacity tails
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-nested-bos-transitive-capacity-tail-increment-1137.md`.
- Added `TestNewPreservesNestedBOSIdentityAcrossTransitiveCapacityTailViews` to existing `parser/parser_test.go`; no additional test file.
- The regression combines A-B/B-C transitive BOS table overlap, references hidden in capacity tails, reverse root discovery order, a direct token root, and a self-cyclic nested BOS object.
- Assertions cover table overlap offsets, nested sequence identity, cycle preservation, capacity-tail reference isolation, and caller detachment.
- No production changes. Test commit: `6ccde8705604ad2fb10efcfeecc2d45370c3407e`.
- Formatting and test execution remain unverified pending an available runner.

- CI snapshot for test commit `6ccde8705604ad2fb10efcfeecc2d45370c3407e`: Go CI run `50537007758` is pending with no jobs reported; Runner Diagnostic run `50537007807` is queued with job `155936069025` queued and not started. Prior Go CI run `50536823338` for Increment 1136 completed as cancelled. No source test result is available; runner queue/cancellation is not evidence of a test failure or pass.


## 2026-12-20 — Increment 1138: Multiple nested BOS cycles through transitive capacity tails
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-multiple-nested-bos-cycle-increment-1138.md`.
- Added `TestNewPreservesMultipleNestedBOSCyclesAcrossTransitiveCapacityTails` to existing `parser/parser_test.go`; no new test file.
- The graph contains two distinct nested BOS nodes pointing to one shared `[]any` container; that container points back to both BOS nodes and shares a byte payload. The nested nodes are discovered through distinct capacity-tail slots in a transitive A-B-C table overlap.
- Assertions cover distinct node identity, mutual cycle edges, shared byte aliases, table overlap, root order, and caller isolation.
- A follow-up commit corrected slice identity assertions to use reflect slice pointers instead of comparing non-comparable interface values.
- No production changes. Test commits: `aaf3d80f46367d7854858c193a4cd855a3b80c33`, `881db0b54011fc7486dffcd50a848f596c32424e`.
- Formatting and test execution remain unverified pending runner availability.

- CI snapshot for test-fix commit `881db0b54011fc7486dffcd50a848f596c32424e`: Go CI run `50537247187` is pending with no jobs reported; Runner Diagnostic run `50537246966` is queued with job `155936810363` queued and not started. The earlier Go CI run `50537217426` for the initial test commit was cancelled. No Go test execution result is available; formatting and tests are not marked passed.


## 2026-12-20 — Increment 1139: Resolver isolation across mutually recursive nested BOS capacity tails
- Archived the incremental plan before implementation.
- Added `TestParserResolverMutationOfMutuallyRecursiveNestedBOSCapacityTails` to existing `parser/parser_test.go`; no new test file.
- The graph contains two mutually recursive nested BOS nodes, both sharing a `[]any` bridge with back-edges and a byte payload. They are reachable from a transitive A-B-C overlapping object-table chain through capacity-tail records.
- A resolver callback corrupts caller-owned outer/nested tables, container entries, and bytes. Assertions verify detached snapshot identity/data, parse result, exactly one resolver call, and cached Parse behavior.
- No production code changed. Test commit: `d7e8c09c2c6ef73782ac1454467db190278c40cc`.
- Formatting and test execution remain unverified until CI runner execution is available.

- CI snapshot for test commit `d7e8c09c2c6ef73782ac1454467db190278c40cc`: Go CI run `50537538247` is pending with no jobs reported; Runner Diagnostic run `50537538291` is queued, job `155937717773` remains queued and has not started. Prior Go CI run `50537247187` for the previous increment was cancelled. No test execution result is available; formatting and tests remain unverified.


## 2026-12-20 — Increment 1140: Zero-length overlapping byte views inside nested BOS cycles
- Archived the incremental plan before implementation.
- Added `TestNewPreservesZeroLengthByteViewOverlapInsideNestedBOSCyclesAcrossRootOrders` to existing `parser/parser_test.go`; no new test file and no production changes.
- The fixture combines two mutually recursive nested BOS values, a shared `[]any` bridge, and three zero-length byte views with capacity-backed ranges [0:4], [2:6], and [4:8]. The first and last views are adjacent, while the middle view connects both by overlap.
- Four Token root orders verify detached graph identity, mutual cycle edges, len/cap preservation, transitive byte overlap, snapshot-local overlapping mutation, and caller-storage isolation.
- Corrected the expected B-view bytes after a shared mutation to `cdEf`. Test commits: `945c0573086f174b99144fe04459286e0e7c1846`, `4468654eeba45c1d6ea8af9e407c63f589dbd0d3`.
- gofmt and Go test execution remain unverified pending runner execution.

- CI snapshot for test-fix commit `4468654eeba45c1d6ea8af9e407c63f589dbd0d3`: Go CI run `50537833981` is pending with no jobs reported; Runner Diagnostic run `50537833954` is queued and job `155938647370` has not started. The earlier Go CI run `50537803857` for the initial test commit was cancelled. No test execution result is available; do not mark formatting or tests passed.


## 2026-12-20 — Increment 1141: Resolver isolation for mixed byte aliases across nested BOS roots
- Archived the incremental plan before implementation.
- Added `TestParserResolverMutationPreservesMixedByteAliasesInsideNestedBOSCycles` to the existing Parser test file. No new test file and no production-code changes.
- The graph contains mutually recursive nested BOS values and one shared `[]any` bridge. Its byte views have lengths/capacities 2/4, 2/4, and 0/4 over backing ranges [0:4], [2:6], and [4:8].
- The Resolver mutates caller-owned byte backing, nested BOS table capacity tails, and the bridge. Assertions cover detached snapshot bytes, transitive overlap identity, mutual BOS cycle, shared bridge identity, AST resolver output, exactly-once resolver invocation, and Parse cache identity.
- Corrected assertions to inspect the resolved AST rather than expecting the Parser's source Token snapshot to be rewritten, and to verify all caller-owned table capacity-tail slots were cleared. Test commits: `a231dc961dfa7fdd4a68dee3b3495e2865b872cd`, `00cd3ebe5a9603d6fed229685900cf05dbf6436b`, `d6fe520ed98df3dc9c21f44283a157a9eec88321`.
- gofmt and Go test execution remain unverified pending runner execution.

- CI snapshot for Increment 1141 test-fix commit `d6fe520ed98df3dc9c21f44283a157a9eec88321`: Go CI run `50538250512` remains pending with no jobs reported; Runner Diagnostic run `50538250452` is queued, job `155939946166` has not started. The previous Go CI run `50538215223` for the AST assertion commit was cancelled. No test execution result is available; gofmt and tests are not marked passed.


## 2026-12-20 — Increment 1142: Overlapping []any views across nested BOS roots and Resolver mutation
- Archived the incremental plan before implementation.
- Added `TestParserResolverMutationPreservesOverlappingAnyViewsAcrossNestedBOSRoots` to the existing `parser/parser_test.go`; no new test file and no production changes.
- The fixture creates three overlapping `[]any` views with len/cap 1/2, 1/3, and 1/1. The first and third views do not overlap directly; the middle view bridges the backing ranges. Views are stored in nested BOS capacity tails, point back to BOS roots, and coexist with a three-node BOS cycle.
- Three Token root orders validate cloned view offsets, capacities, alias identity, graph cycles, and caller-storage detachment. Resolver mutation clears caller-owned slice/table backing; assertions cover retained snapshots, AST resolver output, exactly-once callback, and Parse cache identity.
- Test commit: `984983fe72a32015dd70ab899e3834a00769a32c`.
- gofmt and Go test execution remain unverified pending runner execution.

- CI snapshot for Increment 1142 test commit `984983fe72a32015dd70ab899e3834a00769a32c`: Go CI run `50538559282` is pending with no jobs reported; Runner Diagnostic run `50538559350` is queued, job `155940915954` has not started. The previous Increment 1141 Go CI run `50538250512` is now completed/cancelled. No test execution result is available; do not mark gofmt or tests passed.


## 2026-12-20 — Increment 1143: Zero-length overlapping []any views across nested BOS roots
- Archived the plan before implementation at `docs/plans/2026-12-20-parser-zero-length-overlapping-any-views-nested-bos-increment-1143.md`.
- Added `TestNewPreservesZeroLengthOverlappingAnyViewsAcrossNestedBOSRootsAcrossRootOrders` to the existing `parser/parser_test.go`; no new test file and no production code changes.
- The fixture uses three len=0/cap=4 `[]any` views at backing offsets 0, 2, and 4. The first and third do not overlap directly; the middle view connects them transitively.
- Views are stored in nested BOS capacity tails. Their backing contains references to three cyclic BOS roots and bridge/tail values. Three Token root orders exercise traversal-order independence.
- Resolver mutates caller-owned slice and BOS table backing. Assertions cover preserved snapshot graph/content, exact view len/cap, transitive overlap identity, caller detachment, resolved AST output, exactly-once Resolver invocation, and cached Parse identity.
- No production changes; tests remain grouped in `parser/parser_test.go`.
- Test commit: `a5ff8c88b2649db1dfe25b6da900bc4f750ab63e`.
- gofmt and Go test execution remain unverified; CI association/result is pending.

- CI snapshot for test commit `a5ff8c88b2649db1dfe25b6da900bc4f750ab63e`: Go CI run `50539034351` is pending with no jobs allocated; Runner Diagnostic run `50539034314` is queued with job `155942440860` not yet started. Combined commit status currently has no reported checks. No gofmt or Go test result is available; do not mark validation passed.


## 2026-12-20 — Increment 1144: Same-start []any views with different capacities
- Archived the plan before coding at `docs/plans/2026-12-20-parser-same-start-any-views-different-capacities-increment-1144.md`.
- Added `TestNewPreservesSameStartZeroLengthAnyViewsWithDifferentCapacitiesAcrossRootOrders` to the existing Parser test file. No new test file and no production changes.
- Regression combines two zero-length views with the same start pointer but capacities 2 and 6, plus a third zero-length view overlapping the longer view. The first capacity-only element is a self-reference.
- Three Token root orders verify tie-order independence. Assertions cover len/cap, shared backing identity, overlap, capacity-tail values, source detachment, and clone-only mutation propagation.
- Test commit: `90be26423cdcfe4b444b70c502c8ba081adc9f09`.
- gofmt and Go test execution remain unverified; CI result pending.

- CI snapshot for test commit `90be26423cdcfe4b444b70c502c8ba081adc9f09`: Go CI run `50539241841` is pending with no jobs allocated; Runner Diagnostic run `50539241784` is queued with job `155943054908` not started. Combined status has no checks. Previous increment 1143 Go CI run `50539034351` is now `cancelled`; its Runner Diagnostic run `50539034314` remains queued. No gofmt/test execution evidence is available; both increments remain unverified.


## 2026-12-20 — Increment 1145: Adjacent but non-overlapping []any capacity views
- Archived the incremental plan before implementation at `docs/plans/2026-12-20-parser-adjacent-any-capacity-views-increment-1145.md`.
- Added `TestNewKeepsAdjacentZeroLengthAnyCapacityViewsSeparateAcrossRootOrders` to the existing Parser test file; no new test file and no production code changes.
- The regression creates two len-zero/capacity-four views whose backing intervals meet exactly at the boundary. Both Token discovery orders are exercised.
- Assertions verify independent cloned storage, preserved capacity-tail values, caller-storage detachment, and no cross-boundary mutation. A separate overlapping control case confirms true overlaps still share cloned backing.
- Test commit: `635776241bd72980f326e24ffdc80c510480d7c3`.
- gofmt and Go test execution remain unverified pending runner availability.

- CI snapshot for test commit `635776241bd72980f326e24ffdc80c510480d7c3`: Go CI run `50539414933` is pending with no jobs allocated; Runner Diagnostic run `50539415042` is queued with job `155943604525` not started. Combined commit status reports no checks. Previous Increment 1144 Go CI run `50539241841` remains pending with no jobs; its Runner Diagnostic run `50539241784` remains queued (job `155943054908` not started). No formatting or test execution evidence is available; do not mark validation passed.


## 2026-12-20 — Increment 1146: Adjacent but non-overlapping []byte capacity views
- Archived the incremental plan before implementation at `docs/plans/2026-12-20-parser-adjacent-byte-capacity-views-increment-1146.md`.
- Added `TestNewKeepsAdjacentZeroLengthByteCapacityViewsSeparateAcrossRootOrders` to the existing Parser test file; no new test file and no production changes.
- The regression creates two len-zero/capacity-four byte views whose capacity intervals meet exactly at the boundary. Both Token discovery orders are exercised.
- Assertions verify distinct clone backing, preserved capacity-tail bytes, caller detachment, and mutation isolation. A separate genuine-overlap control confirms overlapping views still share cloned backing.
- Test commit: `ee5aeb99fbe5592d53fbdf2d5477c214230e9434`.
- gofmt and Go test execution remain unverified pending runner availability.

- CI snapshot for Increment 1146 test commit `ee5aeb99fbe5592d53fbdf2d5477c214230e9434`: Go CI run `50539529476` is pending with no jobs allocated; Runner Diagnostic run `50539529609` is queued with job `155943968838` not started. Combined commit status reports no checks. Increment 1145 Go CI run `50539414933` has since been cancelled; its Runner Diagnostic `50539415042` remains queued (job `155943604525` not started). Increment 1144 Go CI `50539241841` is also cancelled and its Runner Diagnostic `50539241784` remains queued. No gofmt or test execution evidence is available; validation is not marked passed.


## 2026-12-20 — Increment 1147: Cross-type reachability of overlapping byte views
- Archived the incremental plan before implementation at `docs/plans/2026-12-20-parser-cross-type-byte-view-reachability-increment-1147.md`.
- Added `TestNewPreservesOverlappingByteViewsReachableThroughAnyCapacityTailAcrossRootOrders` to the existing Parser test file; no new test file and no production changes.
- The test places three transitively overlapping byte views in a zero-length `[]any` view's capacity tail while also exposing the byte views as direct Token roots. Four root orders exercise discovery independence.
- Assertions cover direct/nested cloned view identity, overlap topology, preserved capacity bytes, and mutation isolation from caller storage.
- Test commit: `f46b2fa4e49e6d049a27dbe298b5bdae2e0e04a3`.
- gofmt and Go test execution remain unverified pending runner availability.

- CI snapshot for Increment 1147 test commit `f46b2fa4e49e6d049a27dbe298b5bdae2e0e04a3`: Go CI run `50539734636` is pending with no jobs allocated; Runner Diagnostic run `50539734728` is queued with job `155944611309` not started. Combined commit status reports no checks. Increment 1146 Go CI run `50539529476` has since been cancelled; its Runner Diagnostic run `50539529609` remains queued (job `155943968838` not started). No gofmt or Go test execution evidence is available; validation remains pending.


## 2026-12-20 — Increment 1148: Same-start BOS object-table views with different capacities
- Archived the incremental plan before implementation at `docs/plans/2026-12-20-parser-same-start-bos-capacity-views-increment-1148.md`.
- Added `TestNewPreservesSameStartZeroLengthBOSTablesWithDifferentCapacitiesAcrossRootOrders` to the existing Parser test file; no new test file and no production changes.
- The regression creates two BOS roots whose zero-length object-table slices share the same starting address but have different capacities (2 and 5). Capacity-only records contain cyclic references to both roots and ordinary payload values.
- Both Token root orders verify table headers, shared cloned backing, cloned-root identity, capacity-tail preservation, shared-slot mutation visibility, and isolation from caller backing.
- Test commit: `ed63837e3fc8b971c993e0b82125572776e69b81`.
- gofmt and Go test execution remain unverified pending runner availability.

- CI snapshot for Increment 1148 test commit `ed63837e3fc8b971c993e0b82125572776e69b81`: Go CI run `50539957577` is pending with no jobs allocated; Runner Diagnostic run `50539957498` is queued with job `155945318898` not started. Combined commit status reports no checks. Increment 1147 Go CI run `50539734636` remains pending with no jobs; its Runner Diagnostic run `50539734728` remains queued (job `155944611309` not started). No gofmt or Go test execution evidence is available; validation remains pending.


## 2026-12-20 — Increment 1149: Same-start BOS object-table views with different lengths and capacities
- Archived the incremental plan before implementation at `docs/plans/2026-12-20-parser-same-start-bos-length-capacity-views-increment-1149.md`.
- Added `TestNewPreservesSameStartNonEmptyBOSTablesWithDifferentLengthsAndCapacitiesAcrossRootOrders` to the existing Parser test file; no new test file and no production changes.
- The regression creates same-start object-table views with different headers (len/cap 1/2 and 3/5), including cyclic BOS references in visible and capacity-only records.
- Both Token root orders verify shared cloned backing, cloned-root references, capacity-tail values, shared-slot mutation, and caller-storage isolation.
- Test commit: `4d023e4c02f0663c756440716febf0b499c8585e`.
- gofmt and Go test execution remain unverified pending runner availability.

- CI snapshot for Increment 1149 test commit `4d023e4c02f0663c756440716febf0b499c8585e`: Go CI run `50540102541` is pending with no jobs allocated; Runner Diagnostic run `50540102515` is queued with job `155945765688` not started. Combined commit status reports no checks. Increment 1148 Go CI run `50539957577` has since been cancelled; its Runner Diagnostic run `50539957498` remains queued with job `155945318898` not started. No gofmt or Go test execution evidence is available; validation remains pending.


## 2026-12-20 — Increment 1150: Cross-linked zero-length BOS and []any capacity-tail views
- Archived the incremental plan before implementation at `docs/plans/2026-12-20-parser-cross-linked-bos-any-capacity-views-increment-1150.md`.
- Added `TestNewPreservesCrossLinkedZeroLengthBOSAndAnyCapacityViewsAcrossRootOrders` to the existing Parser test file; no new test file and no production changes.
- The regression combines same-start zero-length BOS object-table views (capacities 2 and 3) with overlapping zero-length `[]any` views (capacities 3 and 2) reachable only through BOS capacity-tail records.
- Cross-type cyclic references point back to both BOS roots. Both Token root orders verify cloned identity, slice headers, shared backing offsets, shared mutation visibility, and caller-storage isolation.
- Test commit: `72c8486187bcfb2f553dbe0155056ee43deb9b6f`.
- gofmt and Go test execution remain unverified pending runner availability.

- CI snapshot for Increment 1150 test commit `72c8486187bcfb2f553dbe0155056ee43deb9b6f`: Go CI run `50540372420` is pending with no jobs allocated; Runner Diagnostic run `50540372462` is queued with job `155946620240` not started. Combined commit status reports no checks. Increment 1149 Go CI run `50540102541` has since been cancelled; its Runner Diagnostic run `50540102515` remains queued with job `155945765688` not started. No gofmt or Go test execution evidence is available; validation remains pending.


## 2026-12-20 — Increment 1151: Three BOS roots sharing one identical object-table view
- Archived the incremental plan before implementation at `docs/plans/2026-12-20-parser-shared-identical-bos-table-increment-1151.md`.
- Added `TestNewPreservesOneIdenticalBOSTableSharedByThreeRootsAcrossAllOrders` to the existing Parser test file; no new test file and no production changes.
- Three distinct BOS roots use the exact same object-table slice header (len/cap 2/3). Visible and capacity-only records form a cycle through all three roots.
- All six Token root permutations verify distinct cloned BOS nodes, identical shared table addresses, cloned-root references, shared mutation visibility, and caller-storage isolation.
- Test commit: `6e02fd2362408a0755582517f4a76d9b7617646f`.
- gofmt and Go test execution remain unverified pending runner availability.

- CI snapshot for Increment 1151 test commit `6e02fd2362408a0755582517f4a76d9b7617646f`: Go CI run `50540528598` is pending with no jobs allocated; Runner Diagnostic run `50540528627` is queued with job `155947132818` not started. Combined commit status reports no checks. Increment 1150 Go CI run `50540372420` has since been cancelled; its Runner Diagnostic run `50540372462` remains queued with job `155946620240` not started. No gofmt or Go test execution evidence is available; validation remains pending.


## 2026-12-20 — Increment 1152: Resolver mutation of BOS headers and capacity-tail records
- Archived the incremental plan before implementation at `docs/plans/2026-12-20-parser-resolver-bos-header-capacity-snapshot-increment-1152.md`.
- Added `TestParserResolverMutationOfCallerBOSHeaderAndCapacityTailDoesNotChangeSnapshot` to the existing Parser test file; no new test file and no production changes.
- The Resolver callback mutates the caller-owned nested BOS scalar metadata, clears its `Objects` slice header, and overwrites both a visible object record and a capacity-only record.
- The test verifies the Parser snapshot retains original metadata, len/cap, visible/capacity-tail values, and that Parse materializes the original integer while resolving the outer encoded name exactly once.
- Test commit: `43ca91803ebd9f82f7159c43d68d8b4e2dc99c5b`.
- gofmt and Go test execution remain unverified pending runner availability.

- CI snapshot for Increment 1152 test commit `43ca91803ebd9f82f7159c43d68d8b4e2dc99c5b`: Go CI run `50540813929` is pending with no jobs allocated; Runner Diagnostic run `50540813928` is queued with job `155948022982` not started. Combined commit status reports no checks. Increment 1151 Go CI run `50540528598` has completed as cancelled; its Runner Diagnostic run `50540528627` remains queued with job `155947132818` not started. No gofmt or Go test execution evidence is available; validation remains pending.


## 2026-12-20 — Increment 1153: Repeated BOS token roots under Resolver-time source mutation
- Archived the incremental plan before implementation.
- Added `TestParserRepeatedBOSTokenRootsShareSnapshotDuringResolverMutation` to the existing Parser test file; no new test file and no production changes.
- Exercises all four positions of the Resolver-triggering BOS token while three other Token roots reference the same exact caller-owned nested BOS node.
- Resolver mutates every scalar header field, clears the source slice header, and overwrites visible plus capacity-only records. Assertions cover one shared detached clone, stable original metadata and records, repeated AST integer values, one Resolver invocation, and cached Parse identity.
- Test commit: `214cc6e79df3803c60b84bff4b4725abb3d1753a`.
- gofmt and Go test execution remain unverified pending runner availability.

- CI snapshot for Increment 1153 test commit `214cc6e79df3803c60b84bff4b4725abb3d1753a`: Go CI run `50541097958` is pending; Runner Diagnostic run `50541097934` is queued. Increment 1152 Go CI run `50540813929` has since completed as cancelled; its Runner Diagnostic run `50540813928` remains queued with job `155948022982` not started. No gofmt or test execution evidence is available; validation remains pending.

- Follow-up cleanup: removed an unused local counter from the regression before validation. Corrected test commit: `214cc6e79df3803c60b84bff4b4725abb3d1753a`. CI for the earlier test commit `0bb50c92c00dde31479cfefea2899e5fe4bc9d04` is not evidence for this corrected commit; new commit workflow state is tracked separately.

- Corrected test commit CI snapshot (`214cc6e79df3803c60b84bff4b4725abb3d1753a`): Go CI run `50541225334` is pending with no jobs allocated; Runner Diagnostic run `50541225373` is queued with job `155949304174` not started. No test runner execution evidence yet.


## 2026-12-20 — Increment 1154: nil versus non-nil empty payload snapshots
- Archived the incremental plan before implementation.
- Added one grouped regression test in `parser/parser_test.go`; kept all Parser tests in the existing module test file.
- Covered nil and non-nil zero-length/zero-capacity `[]any`, `[]byte`, and BOS object-table payloads.
- Asserted nilness, len/cap preservation, and detachment of the BOS container pointer.
- Test commit: `118506ac7bed1e4fc8f253bdcae1c89b14ff3108`.
- Validation: gofmt and Go tests have not been executed through the available GitHub runner; focused/full tests, race, vet, and coverage are pending. No pass or coverage percentage is claimed.
- CI: current-commit workflow state to be recorded after checking GitHub Actions.

- CI follow-up: Go CI run `50541693367` remains pending with no jobs allocated. Runner Diagnostic run `50541693403` remains queued with job `155950772917` not started and no steps/logs exposed. Treat this as runner allocation/queue delay, not a test failure or pass.


## 2026-12-20 — Increment 1154 audit correction
- Removed the just-added redundant nil/empty payload test in commit `75e2d383e1135f1262afd9fe1c9e6b79c3fe6ba9` after finding existing broader coverage in `parser/parser_test.go`. The plan now records reuse of existing tests rather than claiming a duplicate test as useful progress.

## 2026-12-20 — Increment 1155: Parser source-position helper boundary matrix
- Archived the plan before implementation.
- Added `TestParserSourcePositionHelperBoundaryMatrix` to the existing Parser test file.
- Covered valid/invalid line-column coordinates, same-line and multiline offset deltas, allowed/disallowed CRLF split boundaries, coordinate completeness, and ordering.
- Test commit: `e7f6f553ea837615cb1318a6ad8f489cc829684a`.
- Validation is pending. GitHub Go CI run `50541959233` is pending and Runner Diagnostic `50541959264` is queued. No runner logs or test output are available.


## 2026-12-20 — Increment 1155 duplicate-test cleanup
- Removed `TestParserSourcePositionHelperBoundaryMatrix` in commit `c8ba1af5d49362f237151fae16055b714448ba9d` after confirming the pre-existing `TestParserValidationHelperContracts` already tests the same source-position helper contracts. This prevents duplicate test growth and corrects the previous increment's claimed coverage.

## 2026-12-20 — Increment 1156: Lexer decimal-radix prefix classifier
- Archived the plan before implementation.
- Added `TestHasDecimalRadixPrefixBoundaries` to existing `lexer/lexer_test.go`, keeping Lexer tests together.
- Covered valid decimal prefixes and malformed candidate spellings, including empty suffix, invalid radix/suffix, signed and non-decimal prefixes, missing marker, and non-ASCII digits.
- Test commit: `8c04d8af5ee559a431cdc8b064c87ffb6f9102c5`.
- Validation pending: Go CI `50542294870` pending without allocated jobs; Runner Diagnostic `50542294853` queued with its job not started. No Go test output or coverage profile is available.


## 2026-12-20 — Increment 1157: CI queue diagnosis and ledger reconciliation
- Archived the increment plan before work.
- Re-queried Go CI run `50542294870`: still `pending`, with zero jobs. Runner Diagnostic `50542294853`: still `queued`; job `155952632905` has not started and has no steps/logs.
- Confirmed `.github/workflows/ci.yml` includes `workflow_dispatch`, but the connected GitHub action set has no workflow-dispatch operation. Available retry operations only rerun failed/cancelled jobs; the pending Go CI run has no jobs to retry.
- Audited Parser depth-overflow, binary array range, nil-budget and Lexer radix-prefix tests. Nearby edge cases are already covered, so no duplicate test was added.
- Reconciled the historical 1155 ledger: its temporary test was removed because existing helper-contract tests cover the same behavior. No new Parser coverage is claimed for 1155.
- No Go tests, race detector, vet, gofmt, or coverage profile could be run from this session; all remain unverified pending hosted-runner allocation.


## 2026-12-20 — Increment 1158: Lexer and Parser pre-coverage audit
- Archived the plan before reviewing current code/test state.
- Rechecked Lexer numeric grammar helpers, name escapes, hexadecimal strings, ASCII85, comments/whitespace, CRLF and binary token boundaries. Existing tests already cover the reviewed contracts in lexer/lexer_test.go.
- Rechecked Parser token traversal and binary materialization call paths against existing parser/parser_test.go integration/helper tests.
- Did not add speculative tests or production changes: the actual coverage profile is unavailable, so static name-reference checks cannot identify reliable uncovered statements.
- Go CI run 50542294870 remains pending without jobs; Runner Diagnostic 50542294853 remains queued without steps/logs. gofmt, full tests, race, vet and coverage remain unverified.

- Follow-up validation attempt: the pending Go CI and queued diagnostic still target code commit `8c04d8af5ee559a431cdc8b064c87ffb6f9102c5`; later docs-only commits do not trigger the workflow path filters. No jobs/steps or coverage artifacts are available. Retried a local shallow clone of `main`, but DNS resolution for `github.com` failed; therefore no local gofmt/tests/race/vet/coverage command was run.


## 2026-12-20 — Increment 1159: Hosted Actions runner backlog investigation
- Archived a dedicated investigation plan before proceeding.
- Rechecked Go CI and Runner Diagnostic workflows. Go CI uses ubuntu-24.04; the diagnostic uses ubuntu-slim. The current Go CI run remains pending with no jobs; the diagnostic remains queued without started steps or logs.
- Inspected recent run history: multiple diagnostic runs remain queued, while paired Go CI runs were cancelled. The scheduling issue spans both runner labels and occurs before workflow steps, so changing only the runner label is not evidence-based.
- Confirmed the available GitHub actions tools expose no workflow-dispatch operation. Retry tools target failed/cancelled jobs and cannot restart a pending run with zero jobs.
- Retried a local shallow clone; this environment still cannot resolve github.com. No local Go commands were run.
- Preserved all CI gates, including 100% Lexer/Parser statement coverage. No empty commit, speculative source change, or validation-gate reduction was introduced.
- Runtime tests, race, fuzz, vet, formatting and coverage remain unverified until a runner or local source checkout is available.


## 2026-12-20 — Increment 1160: Stalled CI run aging and recovery readiness
- Archived the follow-up plan before checking repository state.
- Requeried main and recent Actions runs. The latest Go CI remains pending with zero allocated jobs; the independent ubuntu-slim diagnostic remains queued without started steps. Both still target the Lexer test commit 8c04d8af5ee559a431cdc8b064c87ffb6f9102c5; no newer run exists for the documentation-only main HEAD.
- Rechecked job allocation and artifacts; no logs or coverage profiles are available.
- Re-fetched the grouped Lexer and Parser test sources. Kept the existing module-level test-file organization and did not add speculative tests without coverage evidence.
- No source or workflow changes were made. All runtime checks remain unverified; the 100% coverage gates remain intact.


## 2026-12-20 — Increment 1161: CI manual-dispatch recovery runbook
- Archived a plan before adding the runbook.
- Rechecked all workflow definitions: Go CI, Runner Diagnostic, and Parser and Lexer Coverage each declare workflow_dispatch. The focused coverage workflow produces lexer.cover and parser.cover and enforces both 100.0% statement-coverage gates.
- Checked the public GitHub status page, which currently reports Actions operational; therefore the repository's queued runs are not attributed to a confirmed platform-wide incident.
- Added docs/CI_RECOVERY.md with exact Actions UI steps, artifact retrieval instructions, required queue evidence, and safeguards against false pass claims or weakening coverage gates.
- Manual dispatch is not exposed by the connected GitHub actions tool set, so a repository-authorized operator must perform it. No source/test change was made without runner evidence.

## Increment 1162 — Actions queue evidence and safe continuation
- Inspected current `main` Actions state. Go CI run `50542294870` is pending with zero jobs; Runner Diagnostic run `50542294853` has one queued `ubuntu-slim` job that has not started.
- The latest 100-run window contains many queued Runner Diagnostic executions and no successful run. This indicates runner/job allocation has not supplied usable test evidence; it does not establish a source-code failure.
- Confirmed workflow dispatch is configured, but the connected GitHub integration does not provide a workflow-dispatch action. Manual dispatch remains an operator task.
- Tried a local shallow clone for test execution; DNS resolution for `github.com` failed. No local test or coverage result is claimed.
- Preserved the 100.0% Lexer and Parser statement-coverage gates and the existing grouped test-file layout. Next code/test increment must be driven by a real failure or coverage profile rather than speculative additions.

## Increment 1163 — Runner allocation recheck
- Rechecked current Actions state on `main`: Go CI `50542294870` remains pending with zero jobs; Runner Diagnostic `50542294853` remains queued.
- Inspected five recent cancelled Go CI runs (`50542209075`, `50541959233`, `50541896216`, `50541693367`, `50541225334`); each returned zero jobs. There is no job ID available for a rerun or log inspection.
- Confirmed available GitHub integration supports rerunning existing jobs but does not expose workflow dispatch. Rerun is not applicable to runs with no jobs.
- Preserved all CI validation gates and grouped test-file layout. No source/test change was made without a reproducible defect or coverage profile.
- Next dependency: authorized operator dispatches the workflows on `main`; then capture runner logs and use real test/coverage output to select the next implementation batch.

## Increment 1164 — CI queue persistence
- Inspected the latest `main` runs and diagnostic job `155952632905`: it remains queued, with no steps and no logs URL. Go CI `50542294870` still has zero jobs.
- Queried Go CI artifacts; none exist because the workflow has not executed.
- Rechecked the parser and lexer implementation/test organization. The current consolidated test files already contain broad grammar, structural, binary-object-sequence, cursor, resolver, snapshot, concurrency, and fuzz coverage. Without an executed coverage profile, no uncovered statement can be selected reliably.
- No speculative source/test edit was made. The 100.0% coverage gates and one-test-file-per-module organization remain unchanged.
- Next: authorized workflow dispatch, capture actual runner logs/profiles, then implement against evidence.

## Increment 1165 — CI diagnostic logging
- Updated `.github/workflows/ci.yml` to capture output from Lexer fuzz, Parser source fuzz, Parser arbitrary-token fuzz, and `go vet` into dedicated log files.
- Each command now records `${PIPESTATUS[0]}` after `tee` and exits with that status, so diagnostic capture does not mask failures.
- Added the four log files to the existing `go-ci-diagnostics` artifact upload step (`if: always()`).
- Re-read the committed workflow and confirmed all four log paths are present and the fuzz command wrappers retain their original targets and durations.
- No runtime success is claimed; the workflow must obtain a runner before tests and artifacts can be verified.

- The workflow-file push created Go CI run `50544361661` (pending, zero jobs) and Runner Diagnostic run `50544361663` (queued job `155959082463`, no steps/logs). The new diagnostics are therefore not yet exercised; await runner allocation before assessing artifacts.

## Increment 1166 — Vet artifact ordering correction
- Found a workflow-order defect during review: the diagnostics artifact was uploaded before `go vet`, making the newly configured `vet.log` unavailable at upload time.
- Moved the upload step to immediately after `go vet`. Preserved `if: always()`, the complete artifact path list, and each command's exit-code handling.
- Re-read `.github/workflows/ci.yml`; verified the Vet step appears before the artifact upload and `vet.log` remains included.
- Runtime validation remains pending because the hosted runner queue has not started the jobs.

## Increment 1167 — Runner queue amplification mitigation
- Actions API reported 131 queued runs for `main`, with the backlog overwhelmingly consisting of auxiliary Runner Diagnostic runs; canonical Go CI was pending with zero jobs.
- The auxiliary diagnostic duplicated canonical CI's automatic push/PR triggers. Each relevant development push created another diagnostic job despite the existing runner backlog.
- Changed `.github/workflows/runner-diagnostic.yml` to retain only `workflow_dispatch`. This prevents future automatic queue amplification while preserving on-demand diagnostics.
- Canonical `.github/workflows/ci.yml` remains automatic on push/PR and all quality gates remain intact.
- Existing queued runs are not automatically cancelled by this change. Runtime validation remains pending.

## Increment 1168 — Parser SyntaxError nil-receiver coverage
- Retrieved logs and coverage artifact from completed historical Runner Diagnostic run `50521698444`, tested commit `b59662d956e5e7708093cad22aaaacb274934a4a`.
- That historical run reported Lexer 100.0%, Parser 99.9%; `(*SyntaxError).Error` was 66.7%, exposing the nil-receiver branch as a direct coverage target. The same historical run had many test failures and is not evidence about current main because it tested an older commit.
- Added `TestSyntaxErrorNilReceiverError` to `parser/parser_test.go` (existing grouped file). Current-main test and coverage validation awaits the newly triggered Go CI.

## Increment 1169 — Hosted-runner backlog reassessment
- Rechecked Actions: Go CI `50544920179` targets test commit `5dd84a52390ae8299a20e9578be0ca5397181e81`, remains pending, and has zero jobs; no workflow is in progress.
- Queued count remains 131; sampled queued entries are legacy Runner Diagnostic runs created before the manual-only trigger change. The trigger change prevents new duplicate diagnostic runs but does not clear existing queued runs.
- GitHub integration has no exposed workflow cancellation/dispatch operation. Local `git ls-remote` also fails due to DNS resolution for github.com. No tests or coverage claims are made.
- Avoided pushing no-op changes; next code changes should be based on current-main CI logs/artifacts once a runner starts.

## Increment 1170 — Current-main CI allocation verification
- Re-read Parser source and aggregated tests: the nil-receiver branch and regression test are present; existing SyntaxError tests remain grouped in `parser/parser_test.go`.
- Repository tree confirms Parser and Lexer each retain one aggregated test file.
- Go CI `50544920179` still has no jobs and no artifacts. This is not a test pass; current-main coverage remains unverified.
- Kept implementation unchanged pending runner evidence rather than make speculative parser changes without executable validation.


## Increment 1171 — Current-main runner evidence checkpoint
- Archived the plan at `docs/plans/2026-12-20-current-main-runner-evidence-increment-1171.md`.
- Rechecked current main workflow/status and Go CI `50544920179`: no workflow result, zero jobs, no logs or artifacts.
- Confirmed the Parser nil-receiver regression and consolidated Parser/Lexer test files remain present.
- No speculative source edit was made without an executable failure or coverage profile. Full validation and both 100.0% coverage gates remain outstanding.

## Increment 1172 — Go CI runner backlog follow-up
- Plan archived at `docs/plans/2026-12-20-go-ci-runner-backlog-increment-1172.md`.
- Latest main HEAD and Go CI rechecked: no push workflow/status for HEAD; run `50544920179` still has zero jobs/artifacts.
- No runtime evidence is available; no source change was made without a reproducible failure or coverage profile. Parser/Lexer test grouping remains intact; full validation remains outstanding.

## Increment 1173 — nil LexError receiver safety
- Archived plan at `docs/plans/2026-12-20-nil-lexerror-receiver-increment-1173.md`.
- Implemented nil-safe `LexError.Error` and added a regression assertion to the consolidated Lexer test file.
- CI run `50545815023` was triggered by the Go source/test commits but remains Pending with no jobs/artifacts. No local tests or formatting were claimed.
- All runtime validation and coverage gates remain outstanding.

## Increment 1174 — CI validation contract audit
- Plan archived at `docs/plans/2026-12-20-ci-validation-contract-audit-increment-1174.md`.
- Checked CI workflow fuzz target names against the test declarations and checked Go toolchain selection against `go.mod`; no mismatch found.
- Reconfirmed module-level test grouping and the absence of runner execution evidence. No unsupported tests/coverage pass is reported.

## Increment 1175 — stale Actions run triage
- Plan: `docs/plans/2026-12-20-stale-actions-run-triage-increment-1175.md`.
- Verified the existing nil-receiver tests rather than duplicating coverage; audited current Actions run/job state and workflow concurrency.
- No code change was justified without a failing test or coverage profile. The container lacks a checkout and cannot resolve GitHub for clone; no tests are claimed.
- Manual workflow dispatch is outside the connected GitHub integration's available actions. Preserve the 100.0% package coverage gates pending real runner output.

## Increment 1176 — CI queue isolation
- Archived plan: `docs/plans/2026-12-20-ci-concurrency-isolation-increment-1176.md`.
- Changed only the CI concurrency group and verified a new run/job was created. New job remains queued without runner output.
- Kept Lexer/Parser 100.0% statement coverage gates and all test/race/fuzz/vet steps unchanged. No validation pass is claimed.

## Increment 1177 — PLRM numeric and ASCII85 audit
- Archived plan: `docs/plans/2026-12-20-plrm-numeric-ascii85-audit-increment-1177.md`.
- Performed static numeric and ASCII85 grammar review; kept tests consolidated and avoided speculative code changes.
- Hosted Actions jobs remain queued without output; no test or coverage result is claimed.

## Increment 1178 — Parser composite/BOS boundary audit
- Archived plan: `docs/plans/2026-12-20-parser-composite-bos-boundary-audit-increment-1178.md`.
- Completed static review of composite grammar and BOS graph materialization against existing Parser regression coverage.
- No speculative source change or duplicate test file added. CI remains queued; no runtime pass claimed.

## Increment 1179 — Lexer/Parser source-position contract audit
- Archived plan: `docs/plans/2026-12-20-lexer-parser-position-contract-audit-increment-1179.md`.
- Completed static review of the source-position contract across Lexer and Parser; retained consolidated test-file organization.
- No speculative source changes. Hosted CI remains queued and no runtime pass is claimed.

## Increment 1181 — OperandStack.At negative-index boundary
- Archived the plan before implementation.
- Added a negative bottom-index boundary assertion to the existing VM stack test. `At(-1)` must return `ErrStackUnderflow` and leave the top item unchanged.
- No production code change was needed because the implementation already rejects negative indices.
- Kept tests consolidated in `vm/vm_test.go`.
- Code commit: `d69c5a282dc0ea3bc8e020163ca65e160a7d17f0`.
- No local checkout/runtime execution was available; `gofmt`, focused VM tests, and full suite remain unverified.
- Push-triggered Actions and combined status checks returned no entries for the code commit; CI is not confirmed passing.

### Increment 1181 CI follow-up
- A direct Actions run-list check found Go CI run `50547709793` for the test commit. It remains pending and currently has zero jobs; no runner logs or artifacts can be inspected.
- The earlier per-commit run lookup returned no entries, but the repository run-list endpoint confirms the pending run. CI state is therefore triggered/unexecuted rather than absent or passing.
- Current main combined status is pending with zero status checks.

## Increment 1182 — ExecutionStack.Pop backing-slot cleanup
- Archived the increment plan before changing tests.
- Extended the existing VM execution-stack batch/reference-release test to verify that Pop clears every backing-array slot after the batch has been drained.
- Used `reflect.DeepEqual` for the zero-object assertion because `object.Object` contains slice fields and is not comparable.
- No production code change; kept all VM tests in `vm/vm_test.go`.
- Code commit: `39d94be443d930a6bbfaf8defc0b828ef2bf9936`.
- Local `gofmt`, focused VM tests, and full suite have not been executed.
- Go CI run `50547917639` is pending; the preceding intermediate run was cancelled after correcting the assertion implementation. No runtime result is claimed.

## Increment 1183 — ExecutionStack.Pop composite ownership
- Archived the plan before implementation.
- Extended the existing VM execution-stack reference-release test with a composite procedure containing an Identity token and Children slice.
- Verified Pop preserves that composite payload in its return value while clearing every backing-capacity slot.
- Kept tests grouped in `vm/vm_test.go`; no production code change or additional test file.
- Code commit: `35c260111a1b87662a52808f590e2bdd4801ab25`.
- Local formatting and tests have not been run; no test pass is claimed.
- Go CI run `50548037833` is pending for this commit. Prior run `50547917639` remains pending with zero jobs.

## Increment 1184 — ExecutionStack.Clear idempotence and reuse
- Archived the increment plan before editing tests.
- Extended the existing VM execution-stack lifecycle test with a partially-filled composite object, verified Clear zeros all backing-capacity slots, and covered repeated Clear plus capacity-preserving Push/Pop reuse.
- Kept the change in `vm/vm_test.go`; no production code change and no new test file.
- Code commit: `d377932eb6f9b3cc4b4cfe093d7962dfd756b00d`.
- Local formatting and Go tests have not been executed; no pass is claimed.
- Go CI run `50548179767` is pending. The previous Increment 1183 run `50548037833` was cancelled with no jobs; runner logs are unavailable.

## Increment 1185 — Nested execution-marker reference cleanup
- Added composite procedure payloads to nested outer/inner markers and composite pending work after the inner marker.
- Verified removing the inner stopped marker preserves the outer marker's composite payload while every backing-capacity slot is cleared.
- Kept the regression in the existing `vm/vm_test.go`; no production code change and no new test file.
- Code commit: `8dada8e0185f2f12413757a97f61184ec7825baa`.
- Local formatting and Go tests have not been executed; no pass is claimed.
- Go CI run `50548304319` is pending with no jobs/artifacts. Prior Increment 1184 run `50548179767` was cancelled without starting jobs.

## Increment 1186 — Marker lookup non-mutation and repeated cleanup
- Extended existing VM tests: a failed marker search now proves composite execution objects and the complete backing-capacity slice are unchanged.
- Added successive inner/outer marker removal coverage and verified released backing slots contain no stale references.
- Kept all coverage in `vm/vm_test.go`; no production code change and no new test file.
- Code commit: `74b3095b838570ef57d295c1aeade988060f20d5`.
- Local formatting and Go tests have not been executed; no pass is claimed.
- CI run for this commit was not returned at the time of this update; previous run `50548304319` remains pending with zero jobs.

## Increment 1187 — Nearest same-kind marker selection
- Added a test in existing `vm/vm_test.go` proving same-kind nested marker cleanup removes only the nearest/innermost scope.
- Asserted the outer marker's procedure identity and children remain intact, and discarded backing slots are cleared.
- No production code change and no new test file.
- Code commit: `a0ce2743498193e2e3d2341f1d4a255fa3a7727f`.
- Local formatting and Go tests have not been executed; CI status pending inspection.

## CI snapshot: 50548561880
- CI Run `50548561880` for the code commit is still `pending` with zero jobs; no runner logs or test result are available. Increment 1186 Run `50548442285` is now `completed/cancelled`, also with zero jobs. No CI pass is claimed.

## Increment 1188 — Marker candidate precedence and malformed-marker skipping
- Added a test in existing `vm/vm_test.go` proving stack position, not candidate-kind argument order, determines the nearest matching marker.
- Included nil and unknown-kind marker entries to verify they are ignored while a valid marker is still found.
- Verified outer-scope preservation and backing-array reference cleanup.
- No production change and no new test file.
- Code commit: `12455c8c6a2d12ff1b7813c73bc9b5dfd0f65ae2`.
- Local formatting and Go tests have not been executed; CI status pending.

## CI snapshot: 50548698508
- Run `50548698508` for code commit `12455c8c6a2d12ff1b7813c73bc9b5dfd0f65ae2` is `pending` with zero jobs; no runner logs or test result are available.
- Prior Run `50548561880` for Increment 1187 is `completed/cancelled`, also with zero jobs. No CI pass is claimed.

## Increment 1189 — Execution stack capacity reuse after marker cleanup
- Extended the existing VM stack test to reuse the same backing array after Clear and marker cleanup, then schedule unrelated composite/scalar values.
- Verified capacity stability, composite identity/children integrity, and zeroed backing slots after successive operations.
- No production change and no new test file.
- Code commit: `86e63671e8cec3f2261311c269b8d44a52366bff`.
- Local formatting and Go tests have not been executed; CI status pending.

## CI snapshot: 50548820325
- Run `50548820325` for code commit `86e63671e8cec3f2261311c269b8d44a52366bff` is `pending` with zero jobs; no runner logs or test results are available.
- Prior Run `50548698508` is `completed/cancelled`, also with zero jobs. No CI pass is claimed.

 
## Increment 1190 — Execution marker metadata snapshot ownership
- Archived the plan before implementation: `docs/plans/2026-12-20-execution-marker-metadata-snapshot-increment-1190.md`.
- Corrected the obsolete pointer-identity expectation in the existing VM scope-scheduling test.
- Added checks that caller mutations cannot change scheduled marker metadata, while mutations to the original procedure's child slice remain visible through the scheduled marker as intended.
- Kept all coverage in `vm/vm_test.go`; no new test file.
- Code commit: `759f52976c1a04d9636e8473eb4f77d57ec4ab74`.
- Local formatting and Go tests remain unexecuted; no passing result is claimed.
- Go CI Run `50549065721` (#3294) targets the code commit and remains Pending with zero jobs; no logs or test output are available. No CI pass is claimed.


## Increment 1191 — Execution marker validation and atomic rejection
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-execution-marker-validation-increment-1191.md`.
- Review confirmed marker validation precedes execution-stack reservation and mutation.
- Added invalid-marker cases for nil marker, unknown kind, zero/negative repeat count, and non-procedure payload. Each case seeds a sentinel and verifies the pending stack is unchanged after rejection.
- All coverage remains in `vm/vm_test.go`; no new test file.
- Code commit: `05d02998c3a5a581dc90198ae7344bd972ccaa6c`.
- Local formatting and Go tests remain unexecuted; no pass is claimed.
- Go CI Run `50549287651` (#3295) targets the code commit and is Pending with zero jobs and no logs; CI is unconfirmed.


## Increment 1192 — Execution stack marker discovery semantics
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-execution-stack-marker-discovery-increment-1192.md`.
- Existing tests already cover missing marker removal and nil marker payload; added exact-kind/read-only coverage for `hasMarker`.
- Covered Repeat, Loop, Stopped, unknown marker kind, nil marker, mis-tagged payload, and non-marker invalid-kind values. A malformed-only stack cannot report a supported scope, and discovery leaves the full backing array unchanged.
- All coverage stays in `vm/vm_test.go`; no new test file.
- Code commit: `4a93eed24906d1c3ffda014d4d3c8548088745f2`.
- Local formatting and Go tests remain unexecuted; no pass is claimed.
- Go CI Run `50549503993` (#3297) targets the code commit and remains Pending with zero jobs and no logs; no CI pass is claimed.


## Increment 1193 — Nested Stopped cleanup preserves the live outer scope
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-nested-stopped-cleanup-increment-1193.md`.
- Added `TestNestedStoppedCleanupPreservesOnlyLiveOuterScope` to `vm/vm_test.go`.
- The observer runs after inner stop capture but before outer completion; it asserts exactly the identity-matched outer Stopped marker remains, the discarded inner marker/work is absent, and the outer continuation is still pending.
- Final operands assert inner true, outer normal-completion false, and both subsequent continuation values.
- All coverage remains grouped in `vm/vm_test.go`; no new test file.
- Code commit: `847dfe68933994a3e5cff9975bd1aea7ef6b0461`.
- Local gofmt and Go tests remain unexecuted because the clone attempt failed on unavailable github.com DNS resolution.
- Go CI Run `50549783697` (#3298) is Pending with zero jobs and no logs; no pass is claimed.


## Increment 1194 — Parser Parse result/error memoization
- Archived the incremental plan before implementation: `docs/plans/2026-12-20-parser-parse-cache-increment-1194.md`.
- Added `TestParserParseMemoizesSequentialSuccessAndFailure` in `parser/parser_test.go`.
- Repeated successful Parse returns the same Program pointer without advancing the cursor again; repeated failed Parse returns the same cached SyntaxError instance and preserves its failure cursor.
- All coverage remains in `parser/parser_test.go`; no new test file.
- Code commit: `94c3ac935d65a85be86b5f66ad2229230d21f9f6`.
- Local gofmt and focused Parser tests remain unexecuted; no pass is claimed.
- Go CI Run `50550066755` (#3299) is Pending with zero jobs and no logs; no pass is claimed.


## Increment 1195 — coverage evidence recovery
- Archived `docs/plans/2026-12-20-coverage-evidence-recovery-increment-1195.md` before repository documentation updates.
- Rechecked Go CI #3299 (`50550066755`): Pending, zero jobs, no artifacts. No test or coverage step has executed.
- The connected GitHub integration cannot dispatch workflows; because no job exists, there is no failed job to rerun. An authorized operator must manually dispatch Go CI on `main`.
- No speculative parser/lexer tests or production changes were made. The next code increment must be selected from actual `go tool cover -func` output or a concrete test failure. Both 100.0% coverage gates remain intact.

## Increment 1196 — Parser test inventory
- Archived `docs/plans/2026-12-20-parser-test-inventory-increment-1196.md`.
- Counted 545 named test functions in `parser/parser_test.go` and recorded their existing topic groups in `docs/PARSER_COVERAGE.md` to avoid redundant tests.
- This static inventory is not a coverage measurement. No source/tests changed because no uncovered statement evidence is available.
- Go CI #3299 (`50550066755`) remains Pending with zero jobs/artifacts; runtime tests and coverage are unverified.
## Increment 1197 — CI runner allocation recheck
- Archived `docs/plans/2026-12-20-ci-runner-allocation-recheck-increment-1197.md`.
- Rechecked the latest Actions runs and both workflow definitions. Go CI #3299 remains Pending before job allocation, with no jobs/artifacts; no newer run exists.
- Confirmed concurrency is not cancelling the pending run and workflow runner diagnostics are configured as the first step.
- The connection has admin/push permission but no available workflow-dispatch tool. No source/test changes or runtime validation were made; no coverage percentage is known.

## 2026-12-20 — Increment 1198: Parser/Lexer validation checkpoint

- Archived plan: `docs/plans/2026-12-20-parser-lexer-validation-checkpoint-increment-1198.md`.
- Rechecked Go CI #3299 (`50550066755`): Pending with zero jobs and no artifacts; recent cancelled Go CI runs also ended before job allocation.
- Inspected the CI workflow gates: gofmt, full Go tests, separate Parser/Lexer coverage, strict 100.0% statement gates, race, fuzz, and vet.
- Reconciled test inventory: Parser has 545 Test functions, 94 Fuzz functions, and 1 Benchmark; Lexer has 285 Test functions and 22 Fuzz functions.
- Confirmed module tests remain grouped in `parser/parser_test.go` and `lexer/lexer_test.go`; no new test files.
- Local shallow clone was attempted but failed because github.com DNS resolution is unavailable.
- No source code was changed; executable validation and coverage-driven follow-up remain blocked. No test pass or coverage percentage is claimed.


## 2026-12-20 — Increment 1199: CI execution recovery checkpoint

- Archived plan: `docs/plans/2026-12-20-ci-execution-recovery-increment-1199.md`.
- Rechecked Go CI #3299 (`50550066755`); it remains Pending with zero jobs and zero artifacts. Direct job and artifact queries returned empty collections.
- Inspected canonical Go CI and focused Parser/Lexer coverage workflow definitions. Formatting, full tests, strict 100.0% coverage gates, race, fuzz, and vet remain enabled/configured.
- Confirmed the connected GitHub integration exposes no workflow-dispatch operation; manual dispatch cannot be performed through this connection.
- Confirmed test files remain consolidated by module. No source or test code changed because there is no executed coverage evidence to target.
- No passing test result or coverage percentage is claimed; next step is authorized workflow execution and collection of real coverage profiles.


## 2026-12-20 — Increment 1200: prolonged Actions queue and validation gate

- Archived plan: `docs/plans/2026-12-20-actions-queue-validation-gate-increment-1200.md`.
- Rechecked canonical Go CI #3299 (`50550066755`): Pending with zero jobs and zero artifacts. Combined status for source SHA `94c3ac935d65a85be86b5f66ad2229230d21f9f6` returned no status contexts.
- Run creation timestamp is 2026-12-19T22:50:06Z; no execution evidence has appeared.
- Available GitHub integration does not expose workflow dispatch/cancellation or arbitrary Actions API POST. Failed-job rerun cannot help because no job was allocated.
- No source/test changes were made; tests remain grouped by module. Strict 100.0% Parser/Lexer coverage gates remain unchanged.
- No passing test or coverage percentage is claimed. Next step requires authorized workflow dispatch or local Go execution.


## 2026-12-20 — Increment 1201: Lexer edge-contract audit and execution-environment retry

- Archived plan: `docs/plans/2026-12-20-lexer-contract-audit-execution-retry-increment-1201.md`.
- Rechecked Go CI #3299 (`50550066755`): still Pending with zero jobs and zero artifacts. The latest eight Actions runs show no newer executed Go CI run.
- Reconfirmed canonical gates: gofmt, full tests, exact 100.0% Lexer and Parser statement coverage, race, three fuzz targets, and vet.
- Reviewed latest Parser test diff and current Lexer ASCII85/numeric grammar/CRLF opaque-byte logic against existing consolidated regression and fuzz coverage. No new concrete defect was established.
- Retried shallow clone; it failed before transfer because github.com could not be resolved from this environment.
- No source/test edits were made; test grouping remains intact. No tests were run and no coverage percentage is claimed.


## 2026-12-20 — Increment 1202: Actions queue escalation and Parser/Lexer scope checkpoint

- Archived plan: `docs/plans/2026-12-20-actions-queue-escalation-parser-scope-increment-1202.md`.
- Go CI #3299 (`50550066755`) metadata confirms Pending, run_attempt 1, event push, main branch, run_started_at 2026-12-19T22:50:06Z and updated_at 22:50:07Z. Job listing remains empty, so no step logs or artifacts can be collected.
- Preceding runs #3288–#3298 are cancelled. No fresh executable validation evidence is available.
- Canonical workflow already triggers on main Go-source changes and retains gofmt, full tests, strict 100.0% Parser/Lexer coverage, race, fuzz, and vet gates.
- Reviewed Parser implementation/test inventory and binary token/BOS scanner paths. Parser tests remain grouped in one module file (640 top-level Test/Fuzz/Benchmark declarations in the inspected snapshot); no concrete new defect was established by static inspection.
- Local shallow clone retry failed before transfer because github.com DNS could not be resolved.
- No source/test edits were made. No test pass or coverage percentage is claimed; next implementation must be driven by real execution results.


## 2026-12-20 — Increment 1203: hosted Runner allocation diagnosis

- Archived plan: `docs/plans/2026-12-20-hosted-runner-allocation-diagnosis-increment-1203.md`.
- Rechecked Go CI #3299: Pending, run_attempt=1, no jobs and no artifacts; therefore no workflow step has started.
- Inspected canonical `.github/workflows/ci.yml`: runner is GitHub-hosted `ubuntu-24.04`; the first step emits runner metadata; concurrency has `cancel-in-progress: false`; workflow supports push, pull_request, and workflow_dispatch.
- Inspected focused Parser/Lexer workflow: manual dispatch only, hosted `ubuntu-latest`.
- Available GitHub connection exposes no workflow-dispatch operation. Failed-job reruns cannot apply to a run with no jobs.
- No evidence points to a workflow YAML configuration defect. No speculative source/test changes were made. Coverage and test status remain unverified.
- Next action requires manual workflow dispatch by an authorized repository operator or restored local/hosted execution; then use actual output to drive implementation.


## 2026-12-20 — Increment 1204: current-main Lexer/Parser test compile repairs

- Plan: `docs/plans/2026-12-20-lexer-test-fixture-compile-fix-increment-1204.md`.
- Retrieved actual Runner Diagnostic logs for older queued source snapshots. They exposed a Lexer positional literal with a missing fourth field and a Parser nested composite literal missing its trailing comma. The Parser syntax error was located in the current main snapshot as well; the Lexer positional literal was also present in current main.
- Corrected `lexer/lexer_test.go` by setting the encoded system-name index to 0 for the Type 145 fixture. Corrected `parser/parser_test.go` by adding the trailing comma after the nested `Objects` slice literal in the shared-BOS fixture.
- Kept tests in existing module test files; no new test files. Both fixes are test-only; production behavior was not changed.
- Canonical Go CI #3301 (`50551556109`) was created for fixed SHA `8a9175c6f479dbc7e942141ac57b1963eddcae8e`; it remains Pending with no allocated jobs. The queue endpoint reports 61 queued runs, including old Runner Diagnostic entries.
- Older diagnostic runs also report numerous Object/VM failures, but those runs tested commits hundreds of commits behind current main; these failures are not attributed to current main without fresh execution.
- No current-main test pass or coverage percentage is claimed. 100.0% Lexer/Parser gates remain unchanged.


## 2026-12-20 — Increment 1205: current-main validation queue reconciliation

- Plan: `docs/plans/2026-12-20-current-main-validation-queue-reconciliation-increment-1205.md`.
- Rechecked main and Actions. The source validation target remains `8a9175c6f479dbc7e942141ac57b1963eddcae8e`; Go CI #3301 (`50551556109`) is still Pending with zero jobs and no artifacts.
- Queue snapshot: 60 queued runs, comprising 59 Runner Diagnostic runs and one Go CI run. The oldest sampled Runner Diagnostic run was created at 2026-12-19 19:50 UTC. A separate in-progress endpoint sample showed one Runner Diagnostic run, not a current-main Go CI job.
- Reviewed canonical CI configuration: ubuntu-24.04, runner-start diagnostics before checkout, gofmt, `go test ./...`, Lexer/Parser coverage profile collection and strict 100.0% gates, race detector, three fuzz targets, and `go vet ./...`. Reviewed the diagnostic workflow and confirmed it is manual-dispatch-only.
- Did not alter production code or CI configuration without a reproducible failure or evidence that a workflow edit would resolve runner allocation. No available connected GitHub action exposes cancellation of queued runs or workflow dispatch; neither was claimed.
- Increment 1204's two test-source fixes remain committed in the target SHA. Fresh test execution is still unverified, so no pass or coverage percentage is claimed.


## 2026-12-20 — Increment 1206: validate Increment 1204 test fixes against fresh CI evidence

- Plan: `docs/plans/2026-12-20-validate-increment-1204-fixes-increment-1206.md`.
- Refreshed Go CI #3301 (`50551556109`): it still targets the exact fixed SHA `8a9175c6f479dbc7e942141ac57b1963eddcae8e`, remains Pending, and has zero jobs/artifacts.
- Inspected completed Runner Diagnostic #2832 (`50532096740`). It failed on older SHA `34e25a219c9747291ddd2f069c26c6d237f69786`; the logs reproduce the old Lexer missing positional field and Parser missing trailing comma. These are the exact issues corrected in Increment 1204 and are not fresh failures of the fixed SHA.
- Verified the corrected Lexer fixture and Parser shared-BOS nested composite literal are present in current main. The old diagnostic also reports numerous Object/VM failures, but these are not attributed to current main without a fresh run.
- No new source changes were made because no new current-main defect was established. Tests remain grouped in the existing module test files.
- Current test compilation, full-suite behavior and Lexer/Parser coverage remain unverified. No test-pass or 100.0% coverage claim.


## 2026-12-20 — Increment 1207: current-source CI allocation and module test-layout audit

- Plan: `docs/plans/2026-12-20-current-source-ci-and-test-layout-audit-increment-1207.md`.
- Current main HEAD is `5b57758b165abef9e9abe7ddc35f451ca0e66cac`. The only Go CI run for source SHA `8a9175c6f479dbc7e942141ac57b1963eddcae8e` is #3301 (`50551556109`), still Pending with zero jobs and no artifacts.
- Compared main against the CI target: the 12 intervening commits are documentation/planning records only; no Go source or workflow changed, so the target remains the current Go-source snapshot.
- Verified the Lexer module has only `lexer/lexer_test.go` and Parser only `parser/parser_test.go`; test files remain grouped by module. `go.mod` and CI both specify Go 1.22.
- Queue snapshot showed 56 queued runs and none in progress. The connected GitHub actions do not expose workflow dispatch; no dispatch was claimed.
- No source edits were made because fresh current-source execution remains unavailable and no new reproducible defect was established. Full tests and 100.0% coverage remain unverified.


## 2026-12-20 — Increment 1208: current-main CI allocation recheck
- Confirmed `main` HEAD `5e2255b37e0c9a9d0fdd410c65459cd14a2347eb` and inspected Go CI #3301 (`50551556109`) against source SHA `8a9175c6f479dbc7e942141ac57b1963eddcae8e`.
- The run remains Pending with zero allocated jobs; no steps, logs, or artifacts are available. The target remains the latest Go-source snapshot because subsequent commits are documentation-only.
- Confirmed Lexer and Parser tests remain grouped in `lexer/lexer_test.go` and `parser/parser_test.go`.
- Reconfirmed CI's formatting, full-test, 100.0% coverage, race, fuzz, and vet gates. No speculative source edits or test-success claims were made.
- Next: inspect runner queue and continue bounded Parser recovery audit; resume code changes from concrete evidence.

- Follow-up poll after archiving: #3301 now has one queued `test` job (`155983250807`), but zero executed steps and no logs/artifacts. Runner startup and all validation remain pending.


## 2026-12-20 — Increment 1209: Parser recovery audit and queued-runner follow-up

- Archived plan: `docs/plans/2026-12-20-parser-recovery-runner-queue-increment-1209.md`.
- Refreshed `main` to `1ae9942549f8af5a5453fc5a63e0a5c8482450f7`; latest commit is documentation-only.
- Rechecked Go CI #3301 (`50551556109`): its `test` job (`155983250807`) is Queued, but has not started. No steps, logs, or artifacts exist yet.
- Bounded Parser audit reviewed full-token source-order preflight, resolver callback side-effect isolation, BOS declared-root validation/materialization, and cached Parse success/failure. Existing coverage remains in the consolidated `parser/parser_test.go`; no reproducible defect was found.
- Lexer, Parser, and VM tests remain grouped in one test file per module. No new test files or speculative code edits.
- Current CI gates remain unchanged: gofmt, `go test ./...`, strict 100.0% Lexer/Parser statement coverage, race, three fuzz targets, and vet.
- No tests were executed in this environment and no passing result or coverage percentage is claimed.


## 2026-12-20 — Increment 1210: VM execution-scope and marker lifecycle audit

- Archived plan: `docs/plans/2026-12-20-vm-execution-scope-marker-audit-increment-1210.md`.
- Go CI #3301 (`50551556109`) transitioned from Queued to In Progress. Runner setup and diagnostic steps succeeded; source checkout is in progress. Later validation steps are still pending.
- Audited VM execution-stack slot clearing, batch scheduling capacity preflight/source order, procedure-scope reservation atomicity, marker metadata snapshots, nearest-marker cleanup, and Repeat/Loop/Stopped dispatch budget accounting.
- No concrete defect was established by static review. No source/test edits and no new test files.
- VM tests remain grouped in `vm/vm_test.go`.
- CI results are pending; no test-pass or coverage claim is made.


## 2026-12-20 — Increment 1211: CI #3301 compile and formatting remediation

- Archived plan: `docs/plans/2026-12-20-ci-compile-format-remediation-increment-1211.md`.
- CI #3301 failed. Formatting gate identified three existing module test files. Lexer coverage was 100.0%; Parser coverage artifact contained only the mode header because invalid test expressions prevented Parser package compilation.
- Fixed five invalid slice comparisons in `parser/parser_test.go` using `reflect.DeepEqual`, preserving cyclic graph checks.
- Normalized formatting in the consolidated Parser, VM, and Lexer test files. No new test files.
- CI #3301's race run also exposed independent Lexer/VM failures; these remain open until the fresh full test run confirms current behavior.
- New CI #3304 was triggered by the code commits. Its result is pending; no pass claim.


## 2026-12-20 — Increment 1212: concrete test defects from CI diagnostics

- Archived plan `docs/plans/2026-12-20-ci-test-defect-fixes-increment-1212.md`.
- CI #3302 exposed an invalid test access: the Parser overlap test indexed beyond the visible slice length instead of reslicing to capacity. Corrected using full-capacity views before comparing overlap addresses.
- CI #3302 showed the VM test expected the first pushed value at `At(1)`; corrected to `At(0)` according to the bottom-indexed API contract.
- Both fixes are in existing consolidated test files. No new test files.
- Latest CI validation is pending. Remaining Lexer/Parser/VM failures require separate evidence-based diagnosis.


## 2026-12-20 — Increment 1213: multi-module CI remediation

- Archived plan: `docs/plans/2026-12-20-lexer-object-parser-vm-ci-remediation-increment-1213.md`.
- CI #3302 logs identified deterministic Lexer fixture errors, missing textual Boolean scanning, zero-sized identity pointer collisions, invalid Object access/alias expectations, invalid Parser token fixtures, and incomplete VM context stack integrity checks.
- Added textual Boolean token handling; corrected Lexer token-position, ASCII85, and BOS recovery fixtures.
- Changed `object.Identity` to non-zero size to ensure distinct composite identities; corrected Object access and nested-view tests.
- Reworked Parser byte-clone test to exercise the supported clone helper directly and corrected cycle/precondition fixtures.
- Extended VM callback integrity checks to include context stack/permanent dictionary pointers; corrected bind, alias, and stopped test scenarios.
- No new test files. Latest CI #3319 pending; full tests, coverage, race, fuzz, and vet remain unverified.


## 2026-12-20 — Increment 1214: BOS fixture and recovery audit

- Archived plan `docs/plans/2026-12-20-bos-fixture-recovery-audit-increment-1214.md`.
- Corrected extended BOS top-level-count fields to bytes [2:4] in all affected BE/LE/native-real fixture builders and fuzz source generation.
- Fixed malformed truncation/recovery fixtures, whitespace-adjusted offsets, post-BOS LiteralName expectation, and references crossing the object-record region into string data.
- Updated the extended sequence length preflight error expectation to match the scanner's explicit input-size validation.
- Tests remain in `lexer/lexer_test.go`; no new test files. CI #3322 pending.


## 2026-12-20 — Increment 1215: CI #3308 Parser gofmt follow-up

- Archived plan `docs/plans/2026-12-20-ci-3308-parser-gofmt-followup-increment-1215.md`.
- CI #3308 completed with failure. Its formatting gate found exactly two remaining alignment deviations in `parser/parser_test.go`; both were corrected and committed.
- In #3308, Lexer coverage was 100.0%; Parser profile was not usable due test failures. All three fuzz targets and `go vet ./...` passed; race failed on older cases now corrected in the current branch.
- Fresh CI #3323 is pending. No full test or Parser coverage pass is claimed.


## 2026-12-20 — Increment 1216: final extended BOS header fixture

- Archived plan `docs/plans/2026-12-20-final-bos-header-fixture-increment-1216.md`.
- A full-file scan found one remaining extended BOS count helper using `putU16(header[1:3], 1)`; corrected to `[2:4]`.
- Confirmed no remaining `[1:3]` slices in `lexer/lexer_test.go`.
- CI #3323 was cancelled by the next source push; CI #3324 pending.


## 2026-12-20 — Increment 1217: CI queue follow-up and validation gate

- Archived plan `docs/plans/2026-12-20-ci-queue-followup-validation-gate-increment-1217.md`.
- Refreshed `main` HEAD to `2e494925058409ff0f6ba6d9dfeeb4532e712a64`; latest Go-source target is `01c1036c26115cce0eac75affe35d42da23102e3`.
- Inspected Go CI #3324 (run `50554185673`): its only job (`155990900841`) remains Queued and has no executed steps, logs, or artifacts.
- Reconfirmed test layout: Lexer and Parser each have one consolidated test file; Object tests remain in the two existing object-module test files; VM tests remain in `vm/vm_test.go`. No test files were added.
- Older failed-run diagnostics were separated from the current source snapshot and were not used to claim a current-main failure or pass.
- Current gofmt, full tests, Lexer/Parser 100.0% coverage, race, fuzz, and vet remain unverified pending runner execution. No pass claim is made.
- Next: poll #3324 and remediate reproducible current-SHA failures in the existing module test files; runner queue delay does not block independent planning.


## 2026-12-20 — Increment 1218: current-source CI snapshot reconciliation

- Archived `docs/plans/2026-12-20-current-source-ci-snapshot-reconciliation-increment-1218.md`.
- Rechecked Go CI #3324: run `50554185673` remains pending and its only job `155990900841` is queued with no steps, logs URL, or artifacts.
- Compared Git blob SHAs at the CI source SHA `01c1036c26115cce0eac75affe35d42da23102e3` and current `main` for eight files spanning Lexer, Parser, Object, and VM source/tests. All eight matched exactly.
- Concluded that the queued run covers the current source snapshot despite later documentation-only commits. Older #3322 failures were not treated as current evidence.
- Confirmed module test grouping remains unchanged; no new test files. No speculative source edits were made while the current-source runner has not executed.
- Current gofmt, full tests, Lexer/Parser 100.0% coverage, race, fuzz, and vet remain unverified.


## 2026-12-20 — Increment 1219: CI runner queue and historical failure classification

- Archived `docs/plans/2026-12-20-ci-runner-queue-and-historical-failure-classification-increment-1219.md`.
- Canonical Go CI #3324 remains pending; its only job `155990900841` is queued with no steps and has not updated since `2026-12-19T23:32:10Z`.
- Inspected auxiliary Runner Diagnostic history. An ubuntu-slim run allocated a runner, checked out source, installed Go, and reached the complete test suite. An older run failed Parser/Lexer compilation and numerous Object behavior assertions at source SHA `72c8486187bcfb2f553dbe0155056ee43deb9b6f`.
- Those failures are stale-source evidence and were not copied as fixes to current main. The current canonical job has not run, so current source is not yet validated.
- Test layout remains consolidated by module; no new test files. No speculative source changes made.


## 2026-12-20 — Increment 1220: Parser Parse API contract

- Reviewed Parser public entry points, token preflight, resolver execution, composite rollback, BOS expansion, and existing concurrency/resolver tests.
- Clarified the exported Parse contract: one single-flight parse, cached Program pointer and error, read-only sharing expectation, and resolver callback/panic caching behavior.
- Existing Parser tests already cover these semantics; no new test files or speculative parser algorithm changes were introduced.
- Canonical Go CI #3324 remains queued; current-source gofmt, full tests, coverage, race, fuzz, and vet are still unverified.


## 2026-12-20 — Increment 1221: CI concurrency queue recovery

- Inspected Go CI #3324 (queued job without steps) and the newer run for current main (pending with no jobs allocated).
- Found the per-ref concurrency group used `cancel-in-progress: false`, allowing a stale queued run to block newer validation.
- Changed the existing concurrency policy to `cancel-in-progress: true` so a newer commit on the same ref supersedes the obsolete queued run. All actual validation steps remain unchanged.
- Archived the incremental plan and updated development plan/status. Runner allocation and all test/coverage/race/fuzz/vet outcomes remain pending.


## 2026-12-20 — Increment 1222: CI runner allocation follow-up

- Rechecked Go CI #3351 for main SHA a4516838dff463e1bc3b00c1c4806b2e35cf6c06: the workflow run and its only job remain queued; no steps, logs, or artifacts were produced.
- Confirmed the Increment 1221 concurrency correction cancels superseded same-ref runs, but does not cause GitHub to allocate a hosted runner.
- Classified the remaining condition as runner scheduling/allocation, not a source test failure. Avoided changing runner labels or weakening CI without evidence.
- Kept lexer, parser, object, and VM tests consolidated in their existing module files. Current-source test and coverage results remain unverified.


## 2026-12-20 — Increment 1223: Lexer/Parser validation audit

- Rechecked canonical Go CI #3351 at main SHA 7cb2be3614d68192646e3306847d71c0b6e90ee3; its sole job remains queued without steps, logs, or artifacts.
- Audited existing lexer/parser tests for source APIs, token metadata, malformed payloads, scanner paths, system-name resolver behavior, binary object sequence parsing, and CR/LF/CRLF handling.
- Verified the CI still enforces exactly 100.0% statement coverage for both Lexer and Parser, alongside full tests, race, fuzz, and vet.
- Kept tests grouped in lexer/lexer_test.go and parser/parser_test.go. No speculative source changes were made without a reproducible defect or actual coverage report.


## 2026-12-20 — Increment 1224: Parser transactional/composite audit

- Rechecked canonical CI #3351 for SHA a4516838dff463e1bc3b00c1c4806b2e35cf6c06: run remains queued; job 155992811266 has 0 steps.
- Reviewed Parser.Parse single-flight behavior, resolver side-effect preflight, AST construction, composite rollback, depth accounting, and BOS shared/cyclic traversal.
- Confirmed regression tests for rollback, resolver side-effect ordering, panic handling, and depth boundaries remain in parser/parser_test.go.
- No reproducible parser defect was identified, so no speculative source change was made. Runtime tests and coverage remain unverified.


## 2026-12-20 — Increment 1225: Lexer numeric grammar audit

- Rechecked Go CI #3351: run queued; job 155992811266 remains queued with 0 steps.
- Audited numeric token classification, decimal/radix/real grammar, overflow behavior, and fallback to names.
- Cross-checked radix unsigned and two's-complement semantics with Adobe PLRM 3rd edition; existing implementation behavior is consistent with the reference.
- Confirmed focused numeric boundary tests are grouped in lexer/lexer_test.go.
- No reproducible grammar defect justified a source change. Runtime tests and coverage remain unverified due to the queued runner.


## 2026-12-20 — Increment 1226: Lexer token-boundary audit

- Rechecked Go CI #3351: run queued; job 155992811266 remains queued with 0 steps.
- Audited whitespace, comments, CR/LF/CRLF/Form Feed, delimiter boundaries, slash-prefixed names, and binary-token introducers.
- Confirmed existing grouped tests cover all binary introducer bytes, high-byte names, comments, delimiters, malformed escapes, and token offsets.
- No reproducible defect justified a source change; CI has not executed tests or generated coverage.



## 2026-12-20 — Increment 1256: Decimal integer overflow and numeric conversion boundary audit
- Archived `docs/plans/2026-12-20-numeric-integer-boundary-audit-increment-1256.md` before implementation changes.
- Selected the next numeric boundary after Increment 1255: decimal integer parsing at signed 64-bit limits, radix bit-pattern conversion, and float64 promotion/overflow/underflow behavior.
- Existing implementation uses ParseInt for signed decimal integers, ParseUint for radix bit patterns, and ParseFloat for out-of-range decimal integer promotion. This requires a focused comparison against existing tests and the intended PostScript numeric contract before changing behavior.
- Preserved test organization: Lexer and Parser cases remain in their existing module test files.
- Go CI #3387 (run ID `50562947703`) remains queued with no executed steps; source changes are held to prevent concurrency cancellation. No test pass is claimed.



## 2026-12-20 — Increment 1256: Decimal integer overflow and numeric conversion boundary audit
- Completed source/test inspection of the decimal integer and float conversion boundary.
- Existing `TestLexPromotedDecimalIntegerFloat64RoundingBoundaries` already verifies MinInt64/MaxInt64, the first promoted integers, ties-to-even, and neighboring float64 values for both signs.
- Existing exponent boundary tests cover MaxFloat64, the smallest subnormal, signed underflow-to-zero, overflow diagnostics, malformed numeric-looking names, and source positions.
- Existing radix tests cover the complete supported base/digit matrix. No uncovered behavior defect was established, so no duplicate tests or runtime changes were introduced.
- All tests remain consolidated in `lexer/lexer_test.go`.
- Archived next increment `docs/plans/2026-12-20-bos-fixed-point-scale-boundary-increment-1257.md` to inspect BOS Type 2 fixed-point scaling and homogeneous integer arrays.
- Go CI #3387 remains queued with no executed steps; no test or coverage pass is claimed.


### 2026-12-20 — Increment 1257: BOS fixed-point scale and homogeneous integer boundaries
- [x] Inspected `lexer/binary.go`: standalone fixed-point token 137, homogeneous number array token 149, and BOS Type 2 real records.
- [x] Confirmed existing Lexer tests cover 32/16-bit signed endpoints, every assigned fixed-point scale, BE/LE variants, and BOS Type 2 token types 128–131 at the decoder level.
- [x] Confirmed existing Parser tests cover homogeneous integer/real element kinds and 16/32-bit array scales.
- [x] Identified a specific end-to-end gap: `TestParseFixedPointSourceToASTScaleMatrix` covered BOS Type 2 token types 128/129 but omitted native-real variants 130/131.
- [x] No runtime semantic defect established; production code unchanged.
- [x] Archived follow-up Increment 1258 to extend the existing Parser matrix, rather than adding a new test file.
- [x] CI #3387 began then was cancelled by a subsequent source push; #3388 was in progress and #3389 queued at the last check. No successful CI validation is claimed.
- Status: audit complete; missing integration coverage transferred to Increment 1258.


### 2026-12-20 — Increment 1258: BOS native-real fixed-point Parser integration coverage
- [x] Extended the existing `TestParseFixedPointSourceToASTScaleMatrix` in `parser/parser_test.go` to cover token types 128, 129, 130, and 131 across all non-zero scales 1..31 and signed int32 endpoints.
- [x] Removed unreachable 16-bit branches from the BOS Type 2 Parser test; 16-bit coverage remains in the homogeneous-array matrix below it.
- [x] No production code changes; no new test files.
- [ ] Execute focused Parser test, full suite, race, fuzz, coverage, and vet in CI.
- [x] Reviewed workflow queue: #3387 and #3389 were cancelled by subsequent pushes; #3388 was in progress at the last observation. The latest test commit must receive its own completed CI result before validation can be claimed.
- Status: source/test change committed; execution validation pending.


## CI checkpoint — 2026-12-20
- Go CI #3387, #3388, and #3389 were cancelled after subsequent pushes; none provides validation.
- Latest source-validation run #3390 (run ID `50563416929`) targets parser test commit `4c06520cf5a0ffc7e5248261f0ee4ccb034c9cef`.
- Its `test` job (job ID `156018896168`) remains queued with zero steps executed.
- Current repository HEAD is `355c6761a0f345507a1b6c589bb2ac3d1a35f273` (documentation follow-up). The source test change is included in its ancestry.
- No Go tests, race tests, fuzz tests, coverage, or vet result is reported as passed.


### 2026-12-20 — Increment 1258: BOS native-real fixed-point Parser integration coverage
- [x] Extended `TestParseFixedPointSourceToASTScaleMatrix` in the existing `parser/parser_test.go` to cover BOS Type 2 token types 128, 129, 130, and 131 across all non-zero scales 1..31 and signed int32 endpoints.
- [x] Removed unreachable width-16 branches from the BOS Type 2 test; homogeneous-array 16/32-bit coverage remains in the same consolidated test function.
- [x] No production source changes and no new test files.
- [ ] gofmt, focused Parser tests, full suite, coverage, race, fuzz, and vet remain pending CI.
- [x] Verified workflow path filters mean documentation-only plan/status/log updates do not trigger or supersede the Go CI run.
- CI #3390 (run ID `50563416929`) remains queued; its `test` job has zero steps. It targets source commit `4c06520cf5a0ffc7e5248261f0ee4ccb034c9cef`. No successful validation is claimed.
- Status: source/test implementation complete; execution validation pending.


### 2026-12-20 — Increment 1259: Homogeneous IEEE/native finite-real Parser integration
- [x] Archived `docs/plans/2026-12-20-homogeneous-ieee-finite-parser-integration-increment-1259.md` before implementation.
- [x] Confirmed existing Parser integration rejects NaN and both infinities for representations 48, 49, 176, and 177.
- [x] Confirmed Lexer already has exhaustive representation decoding tests for IEEE/native and BE/LE forms.
- [ ] Add positive finite source-to-AST cases to the existing `parser/parser_test.go`, including signed zero, subnormal and maximum finite values.
- [ ] Verify exact AST values, sign bits, and following-token offsets.
- [ ] Wait for CI #3390 to start/finish before another Go-source push, because the workflow concurrency group cancels in-progress runs.
- Status: plan archived; implementation pending. No tests are claimed as run.


## CI checkpoint — 2026-12-20 (follow-up)
- Go CI #3390 (run ID `50563416929`) remains queued and unchanged; job `test` (ID `156018896168`) has zero steps executed.
- The run targets Parser test commit `4c06520cf5a0ffc7e5248261f0ee4ccb034c9cef`.
- Documentation-only commits are excluded by the workflow's push path filters, so development plans and logs can be updated without cancelling #3390.
- A local clone/test attempt could not reach github.com due DNS/network resolution failure; no local Go test result is available.

## Increment 1259 — implementation design review
- [x] Confirmed Parser homogeneous-array AST conversion emits Real AtomNodes preserving decoded float64 values.
- [x] Specified finite binary32 matrix for four representations: signed zeros, signed subnormals, ±1/−2.5, and signed max-finite values.
- [x] Confirmed test should append a regular integer token after the binary payload and assert two ordered top-level AST nodes.
- [ ] Source implementation and execution remain pending; CI #3390 is still queued with zero steps.
- Avoid Go-source pushes until #3390 starts or finishes because workflow concurrency cancels in-progress runs.


## CI checkpoint — 2026-12-20 (continued review)
- Run #3390 (ID `50563416929`) remains queued, sole job `test` (ID `156018896168`) has no steps.
- CI workflow includes `workflow_dispatch`, but no available repository action in this session can dispatch it; do not claim it was manually started.
- The run's source SHA is `4c06520cf5a0ffc7e5248261f0ee4ccb034c9cef`; current main has documentation-only commits after it.
- No test, coverage, race, fuzz, or vet result is available.

### 2026-12-20 — Increment 1259 implementation
- [x] Added a consolidated finite homogeneous binary32 source-to-AST matrix in `parser/parser_test.go` for representation codes 48, 49, 176, and 177.
- [x] Covered +0, -0, positive/negative minimum subnormal, +1, -2.5, and positive/negative maximum finite binary32 patterns.
- [x] Asserted each AST child is a Real AtomNode, exact float64 bit preservation of the decoded float32 value, signed-zero sign bit, and continuation into a trailing integer token with exact source offsets.
- [x] Kept the existing non-finite rejection test and all tests in the existing module test file; no new test files or production changes.
- [ ] gofmt, focused Parser tests, full suite, coverage, race, fuzz, and vet await CI.
- Source commit: `ce81c9aad642d7d5915a5bf130dce6ae23f7c65d`.
- CI #3391 (run ID `50563888513`) triggered for this source commit; currently queued. Previous CI #3390 remained queued with zero steps and is not a pass.


## CI checkpoint — 2026-12-20 (increment 1259)
- Run #3390 (ID `50563416929`) stayed queued with no job steps executed.
- Parser source test commit `ce81c9aad642d7d5915a5bf130dce6ae23f7c65d` triggered run #3391 (ID `50563888513`), currently queued.
- #3391 is the active validation target. No test, coverage, race, fuzz, or vet pass is claimed until its job reports completion.### CI queue follow-up — 2026-12-20


### CI queue diagnosis — increment 1259
- #3391 (`50563888513`) is still queued; its sole `test` job is queued with no steps/logs. Target SHA: `ce81c9aad642d7d5915a5bf130dce6ae23f7c65d`.
- #3390 was cancelled after the newer same-ref run due to `cancel-in-progress: true`; cancelled is not a pass.
- No workflow-dispatch operation is available through the connected GitHub actions. Avoid further source pushes while the job remains unassigned; they would cancel the current run without validating code.
- No gofmt/test/coverage/race/fuzz/vet result is claimed.

### 2026-12-20 — Increment 1260: BOS Type 2 IEEE binary32 Parser integration
- [x] Archived the focused plan before implementation.
- [x] Added `TestParseBOSIEEE754FiniteRealSourceToAST` to the existing `parser/parser_test.go` for BOS token types 128, 129, 130, and 131.
- [x] Covered +0, -0, positive/negative minimum subnormal, +1, -2.5, and positive/negative maximum finite binary32 values.
- [x] Asserted each materialized child is a Real AtomNode and its float64 value preserves the decoded float32 bits, including signed zero.
- [x] Kept the test in the existing Parser test file; no new test file and no production code change.
- [ ] gofmt, focused/full tests, 100% coverage, race, fuzz, and vet await CI.
- Source commit: `c62bf007643e770ea5a3fb82d272f1174f69c538`.
- CI run for this source commit is being checked; no test result is claimed.


## CI checkpoint — increment 1260
- Previous run #3391 (ID `50563888513`) remained queued for source SHA `ce81c9aad642d7d5915a5bf130dce6ae23f7c65d`; it had no executed steps.
- Increment 1260 source commit: `c62bf007643e770ea5a3fb82d272f1174f69c538`. The new push supersedes the prior same-ref run under the workflow's cancel-in-progress concurrency policy.
- The new run must complete before any test/coverage/race/fuzz/vet success is claimed.

## CI checkpoint — 2026-12-20 (increment 1260)
- New Go CI run #3392 (ID `50564166129`) targets source commit `c62bf007643e770ea5a3fb82d272f1174f69c538`.
- Workflow state: `pending`; sole `test` job (ID `156021266706`) is `queued`, with no steps or logs yet.
- Prior run #3391 was cancelled when the increment 1260 source commit was pushed; it had not started executing. This is not a code test failure and not a pass.
- Do not claim gofmt, tests, 100% coverage, race, fuzz, or vet passed until #3392 completes.

### 2026-12-20 — Increment 1261: BOS Type 2 non-finite real Parser rejection
- [x] Archived the focused plan before implementation.
- [x] Added `TestParseBOSIEEE754NonFiniteRealSourceToAST` to existing `parser/parser_test.go`.
- [x] Covered positive infinity, negative infinity, and quiet NaN for BOS token types 128–131 (12 cases).
- [x] Asserted Lexer produces a BOS token and Parser rejects materialization with `*SyntaxError`, exact diagnostic `binary real object has non-finite payload`, and the BOS token start position.
- [x] No production source changes and no new test files.
- [ ] gofmt, focused/full tests, 100% coverage, race, fuzz, and vet await CI.
- Source commit: `d77d5a8d4f342efacbb79cbd71279fa1f3403b58`.
- CI #3393 (run ID `50564435420`) targets this source commit and is queued; no validation result is claimed.


## CI checkpoint — increment 1261
- CI #3393 (ID `50564435420`) targets source commit `d77d5a8d4f342efacbb79cbd71279fa1f3403b58`; current run status is `queued`.
- Prior run #3392 (ID `50564166129`) remains pending/queued and has no executed steps. The workflow uses same-ref concurrency cancellation; recheck run and job states before claiming any validation.
- No test, coverage, race, fuzz, or vet result is available.

### 2026-12-20 — Increment 1262: BOS envelope metadata boundary coverage
- [x] Archived the focused plan before implementation.
- [x] Added `TestValidateBinarySequenceMetadataExtendedHeaderBoundaries` to existing `parser/parser_test.go`.
- [x] Covered token type 132 rejection, TopLevelCount 255/256 header threshold, 8-byte header exact lower bound, undersized header, one-record capacity boundary, and exact valid one-record size.
- [x] Kept all tests grouped in the existing Parser test file; no production code changes and no new test files.
- [ ] gofmt, focused/full tests, 100% coverage, race, fuzz, and vet await CI.
- Source commit: `f302b9712d9eef11cc63e65024674db38563b045`.
- CI validation is pending; no test result is claimed.


## CI checkpoint — increment 1262
- Source commit `f302b9712d9eef11cc63e65024674db38563b045` triggers a new main-branch Go CI run.
- Previous run #3393 was still queued with no steps when this source push superseded it under the same-ref cancel-in-progress policy.
- Do not claim gofmt, tests, coverage, race, fuzz, or vet until the new run completes.

### 2026-12-20 — Increment 1263: GitHub Actions runner queue investigation
- [x] Archived the investigation plan before recording findings.
- [x] Confirmed workflow `.github/workflows/ci.yml` is active.
- [x] Rechecked CI #3394 (run `50564722983`) and job `156023010160`: both remain queued with no steps or logs.
- [x] Reviewed runner label (`ubuntu-24.04`), 20-minute timeout, and same-ref cancel-in-progress concurrency policy.
- [x] Avoided another source push that would cancel the pending validation run.
- [ ] Hosted-runner allocation requires repository/organization owner or GitHub Support intervention; then observe the run and repair any reported test failures.
- [ ] No local clone or test execution was possible because this environment could not resolve `github.com`; no test/coverage/race/fuzz/vet success is claimed.
- Investigation plan: `docs/plans/2026-12-20-github-actions-runner-queue-investigation-increment-1263.md`.
- No production source change in this increment.



### 2026-12-20 — Increment 1266: immediately evaluated name scan-time substitution
- [x] Archived a focused implementation plan before changing source: `docs/plans/2026-12-20-immediately-evaluated-name-scan-time-substitution-increment-1266.md`.
- [x] Audited the PLRM semantics and current Lexer → Parser → Object → VM path.
- [x] Identified a concrete semantic gap: `//name` is retained as `ImmediateNameKind` and pushed by VM rather than substituted from the current dictionary stack at scanner encounter time.
- [x] Identified the equivalent gap for BOS type-6 immediately evaluated names.
- [ ] Design an object-valued, cycle-free scan-time lookup contract and source-order integration; implement and test in a subsequent source increment.
- [ ] CI #3396 remains pending/queued; no execution validation is claimed.


### 2026-12-20 — Increment 1267: incremental source execution design
- [x] Re-examined the complete VM Execute lifecycle, dictionary stack lookup, Parser preflight, Lexer tokenization, and object conversion boundaries.
- [x] Confirmed that a per-token resolver callback inside existing `Parser.Parse()` would violate its whole-stream side-effect-free preflight guarantee.
- [x] Chose a separate streaming interpreter API: scan/parse/execute one top-level object before scanning the next, with a single guarded VM execution transaction.
- [x] Archived implementation scope and regression matrix in `docs/plans/2026-12-20-incremental-source-execution-immediate-names-increment-1267.md`.
- [ ] Implement the new path in a subsequent source increment; no source files changed in this design-only increment.
- [ ] CI #3396 remains pending/queued at last observation; no execution validation is claimed.


### CI checkpoint — Go CI #3396 began executing
- Run `50565121521` started on source commit `d2407bf18403d9420dc99f8a9bbe39e2a75dc5f2`.
- Hosted runner allocation, checkout, and Go setup succeeded.
- Go formatting check failed, so the main test step was skipped.
- Lexer and Parser coverage collection and the 100% statement-coverage enforcement step succeeded.
- Lexer grammar fuzz succeeded; race detector failed; Parser source fuzz was still running at the last observation.
- The workflow job-log download returned 404, so neither the unformatted file nor race failure cause is known. No guess or green-CI claim is recorded.


### 2026-12-20 — CI #3396 diagnosis and gofmt repair
- Retrieved the full workflow job logs after the run completed.
- The formatting check failed only because of redundant blank lines: one in `parser/parser_test.go`, four in `vm/vm_test.go`, and one trailing blank line in `lexer/lexer_test.go`.
- Removed the reported blank lines without changing test logic. Commits: `27728173176daa19b190c5811e22a5dff7d87b51`, `642aff0cdb11f635a8f6570e242935df46ec0693`, `f28b6721d5f4cdd0986a559992c57ae2050fe940`.
- CI #3396 coverage enforcement passed; Lexer, Parser source, and arbitrary-token fuzz runs passed; go vet passed.
- Main `go test ./...` was skipped because gofmt failed. Race run failed with multiple test assertion failures across packages, but the log contains zero explicit `WARNING: DATA RACE` reports. Root cause is open.
- New CI #3399 run `50565821426` is validating the formatting fix; no green result is claimed yet.


### CI #3399 interim checkpoint
- Formatting check passed after removing the reported redundant blank lines.
- Main `go test ./...` completed with failure; awaiting uploaded diagnostics to identify exact failing tests.
- Lexer and Parser coverage enforcement completed successfully.
- Race detector was still running; fuzz and vet were pending.


### 2026-12-20 — Increment 1268: CI baseline triage
- Downloaded and inspected CI #3399 diagnostics and coverage artifacts.
- Grouped 110 top-level test failures: Lexer 15, Object 24, Parser 31, VM 40.
- Formatting repair is confirmed effective; 100% Lexer/Parser coverage enforcement, three fuzz stages, and vet passed.
- Race job failed on the same ordinary assertion failures; the race log contains no explicit data-race warning.
- Created the package-by-package baseline repair plan. Increment 1267 streaming interpreter implementation is gated until the baseline is green.


### 2026-12-20 — Increment 1268 first Lexer repair
- Unified the diagnostic for a BOS declared sequence payload that is truncated, independent of normal versus extended header width.
- Commit: `fb1ddba1de4ac98fcfe567bbf838f03ab236d82b`.
- CI #3400 run `50566370207` is queued; no validation result claimed.


### 2026-12-20 — Increment 1268 Object test setup correction
- The nested-alias regression test intended to force a backing-array reallocation but appended only two values to a length-2/capacity-4 slice. Added a third appended value so the test now exercises the intended reallocation boundary.
- Commit: `7a7de64d5687cdee397c4d092dd3331b6b25583d`.
- CI #3400 was cancelled by the next source push; CI #3401 is pending.


### Increment 1268 — audit of test assertions and fixtures
- Found multiple test-only inconsistencies during Object/Parser triage: mismatched expected dictionary key literal, mutated detached snapshot expected to revert, insufficient dictionary capacity in fixtures, and negative IEEE-754 values expected with signbit false.
- Recorded these as test defects pending careful correction; do not alter production semantics to satisfy invalid expectations.
- ReadOnly/ExecuteOnly cases remain under PLRM review.
- CI #3401 remains pending.


### 2026-12-20 — CI #3401 interim and test-fixture audit
- CI #3401 formatting passed, main tests failed, and 100% Lexer/Parser statement coverage enforcement passed. Remaining race/fuzz/vet and diagnostic jobs were still pending.
- Confirmed five narrowly scoped test-only defects and recorded exact corrections in Increment 1268 plan. No production behavior changed based on these test inconsistencies.


### 2026-12-20 — Increment 1268 CI #3401 diagnosis and test repair batch
- Inspected complete test/race/fuzz/vet diagnostics. CI #3401: format, 100% Lexer/Parser statement coverage, all fuzz stages, and vet passed; test and Race failed with 104 top-level failing tests. No explicit data-race warning was found.
- Corrected confirmed Object/Parser/VM test fixtures and expectations: ReadOnly retains execute permission; fixed dictionary capacity fixtures; detached snapshot value; IEEE-754 sign bit; shared backing-view values; nested slice reallocation setup; and executable nested-array overflow setup.
- Commits: `7b5c61e`, `670887a`, `a388533`, `7339839`.
- CI #3405 run `50567126773` queued for the latest source commit; results pending.


### 2026-12-20 — CI #3405 diagnosis and BOS header source-position repair
- CI #3405 completed with formatting, Lexer/Parser 100% statement coverage, all fuzz steps, and vet passing. Standard tests and Race failed with 84 top-level failures; no explicit `WARNING: DATA RACE` marker was found.
- Downloaded and inspected diagnostic artifact `17341494035`.
- Root cause of BOS CRLF position failures: the normal-header total-size byte `0x0d` passed through line-aware binary payload accounting and was treated as a physical carriage return. Payload CRLF accounting then advanced one additional line.
- Changed BOS header cursor handling to advance byte offset and column without interpreting binary metadata bytes as line endings. Kept payload accounting unchanged.
- Commits: `79f188c` then `6539998`; the first CI run was cancelled by the immediate helper-inlining refactor. CI #3407 run `50567619535` is queued.


### 2026-12-20 — Object semantic test audit after CI #3405
- Audited remaining Object failures against the implemented access lattice and PostScript dictionary key semantics.
- Confirmed the listed failures are test expectation/fixture defects: ReadOnly→ExecuteOnly restriction, ReadOnly executable snapshots, integer/real numeric key equality, numeric alias deletion, shallow CopyFrom graph identity, and an undersized cycle fixture.
- Deferred the grouped test update until CI #3407 finishes to avoid cancelling its validation run.


### 2026-12-20 — CI #3407 and staged BOS header CRLF follow-up
- CI #3407 passed formatting, 100% Lexer/Parser statement coverage, all fuzz stages, and vet; standard tests and Race failed with 85 top-level failures, no explicit data-race warning.
- The first BOS header change fixed normal-header payload-boundary CRLF accounting but revealed that a genuine CRLF pair can straddle the staged 3-byte and 4-byte extended-header reads.
- Updated header scanning to count only actual CRLF pairs, carry the pending pair across staged reads, and treat isolated CR/LF-valued header fields as binary data.
- Commit: `eeea23f`. CI #3408 run `50567842601` queued.


### 2026-12-20 — Full CI #3407 failure-log audit
- Inspected complete standard and Race test logs from artifact 17341802790. Both report the same failing test set and no explicit race-detector warnings.
- Prepared a single Object test batch for confirmed test-fixture/expectation errors (access lattice, numeric aliases, CopyFrom cycle semantics, dictionary capacity, absent-key fixture, ReadOnly executable snapshots).
- Separated BOS diagnostic-precedence questions from test corrections pending a spec-aligned decoder validation review.
- Prioritized Parser shared-cycle expansion and VM control-scope, rounding, budget, and dictionary-key normalization investigations.
- CI #3408 remains queued; no source commit was made to avoid cancelling its validation.


### 2026-12-20 — CI #3408 interim coverage inspection
- Downloaded the coverage artifact while CI #3408 was running. Parser remains at 100%; Lexer has one uncovered branch in pending-CR continuation handling.
- The branch is unreachable with the current immutable-input lexer contract because pendingCR is set only when the next byte is LF. Plan to remove the redundant condition while retaining split-boundary CRLF handling after the current workflow completes.


### 2026-12-20 — CI #3408 and grouped Object/Lexer corrections
- CI #3408 completed. Formatting, Parser coverage, fuzz, and vet passed; Lexer coverage failed on one unreachable pending-CR branch. Standard tests and Race failed with 84 top-level failures; no explicit data-race warning.
- The extended-header CRLF split-boundary failure disappeared from the Lexer failure list.
- Committed a grouped Object test correction and simplified pending-CR continuation logic: `1507144`.
- CI #3409 run `50568382389` queued.


### 2026-12-20 — Parser failure triage from CI #3408
- Reviewed Parser failures: repeated BOS array references close cycles into finite array nodes; BOS top-level sequences retain an explicit wrapper array; mixed-newline expectations need to exclude binary metadata bytes; byte 0x01 is tokenized as a Name rather than Illegal.
- Flagged resolver parity comparisons of separately cloned graph payloads, plus remaining depth, preflight, aliasing, metadata-precedence, and cycle-retry cases for spec/contract review.


### 2026-12-20 — CI #3409 corrective follow-up
- CI #3409 failed before tests: `lexer/binary.go:310` had a syntax error from an extra closing brace; the diagnostic artifact confirms test/fuzz/vet steps could not compile.
- Fixed the block structure and adjusted the equal integer/real key test to expect dictionary length 1 after replacement.
- Commit: `942024f`; awaiting CI #3410.


### 2026-12-20 — VM source audit while CI #3410 is queued
- Confirmed the negative-half `round` boundary defect (`fraction < -0.5` should include exact half).
- Confirmed `executeOperator` currently returns configuration/integrity failure before its wrapped operator error, masking the callback's original error in combined-failure cases.
- Confirmed `operatorWhere` forwards `*object.String` keys to dictionary lookup without converting to the key representation accepted by object.Dictionary.
- Deferred all VM source changes until CI #3410 completes to avoid cancelling the run; control marker/budget failures still need evidence-based triage.


## 2026-12-20 — Increment 1292: deep isolation for shared cyclic BOS roots
- [x] Inspect the latest BOS graph regression and retain the existing consolidated Parser test file.
- [x] Strengthen `TestParseSharedCyclicBOSRootsPreserveResolverTraversalOrder` to mutate every corresponding resolved-name leaf in the first root and assert that the second root's AST storage and values remain isolated.
- [x] Keep the change in `parser/parser_test.go`; no new test file and no production-code change.
- Validation: local gofmt/tests/race/vet/fuzz/coverage have not been executed; no pass is claimed.
- CI: final commit confirmation pending; latest observed Go CI Run #3447 was cancelled before steps were exposed.
- Plan archive: `docs/plans/2026-12-20-parser-bos-deep-root-isolation-increment-1292.md`.


## 2026-12-20 — Increment 1293: recursive AST storage isolation for shared cyclic BOS roots
- [x] Re-check Go CI #3449; run #50576267844 remains queued and its test job has not started.
- [x] Extend the existing shared-cyclic-BOS Parser regression to recursively compare corresponding AST nodes and child-slice storage across token roots.
- [x] Mutate every atom leaf in the first expansion and assert the corresponding second-root value is unchanged.
- [x] Keep the regression in `parser/parser_test.go`; no new test file and no production-code change.
- Validation: local gofmt/tests/race/vet/fuzz/coverage not executed; no pass is claimed.
- CI: run #3449 remains queued; completion pending.
- Plan archive: `docs/plans/2026-12-20-parser-recursive-ast-isolation-increment-1293.md`.


### 2026-12-20 — Increment 1294: detect offset-overlapping AST child slices
- [x] Re-check CI #3450: run 50576460608 remains pending and its single test job remains queued; no result is available.
- [x] Review increment 1293's recursive AST isolation helper and identify a gap: comparing only equal child indices can miss slices sharing backing storage with different starting offsets.
- [x] Strengthen the existing recursive check to compare every left child slot against every right child slot, detecting any overlapping node storage regardless of offset.
- [x] Keep the regression in `parser/parser_test.go`; no new test file and no production-code change.
- Validation: gofmt, focused/full tests, race, vet, fuzz, and coverage not run locally; no pass is claimed.
- CI: resulting run confirmation pending; repair any demonstrated failures.
- Plan archive: `docs/plans/2026-12-20-parser-offset-overlap-isolation-increment-1294.md`.


### 2026-12-20 — Increment 1295: cross-level AST node storage isolation
- [x] Re-check Go CI #3451 (run 50576573675): the test job is still queued; no execution result is available.
- [x] Review the recursive AST isolation regression and identify a cross-depth blind spot: same-parent slice comparisons do not detect a node slot shared by different tree levels.
- [x] Collect every Node slot in both expanded roots and compare all cross-root pointers, detecting aliases regardless of depth or slice offset.
- [x] Keep the regression in `parser/parser_test.go`; no new test file and no production-code change.
- Validation: gofmt, focused/full tests, race, vet, fuzz, and coverage not run locally; no pass is claimed.
- CI: final commit run confirmation pending; fix any demonstrated failures.
- Plan archive: `docs/plans/2026-12-20-parser-cross-level-ast-isolation-increment-1295.md`.


### 2026-12-20 — Increment 1296: caller token-record mutation isolation
- [x] Re-check Go CI #3452 (run 50576665953): the test job remains queued; no execution result is available.
- [x] Review existing payload snapshot tests and distinguish mutable payload-graph coverage from the token-record slice copy guarantee.
- [x] Add a focused regression proving caller mutation/replacement of token kind, text, value, positions, executable flag, and later token records cannot change the Parser's captured token records.
- [x] Keep the test in `parser/parser_test.go`; no new test file and no production-code change.
- Validation: gofmt, focused/full tests, race, vet, fuzz, and coverage not run locally; no pass is claimed.
- CI: final commit run confirmation pending; repair any demonstrated failures.
- Plan archive: `docs/plans/2026-12-20-parser-token-record-snapshot-increment-1296.md`.


### 2026-12-20 — Increment 1297: nil-safe Parser token traversal
- [x] Re-check Go CI #3453 (run 50576805236): the test job remains queued; no execution result is available.
- [x] Inspect Parser internal entry-point nil-receiver contracts and find that parseTokens dereferences its receiver without a guard, unlike Parse, parse, parseObject, parseComposite, and parseDictionary.
- [x] Add a nil-receiver guard to parseTokens returning a consistent SyntaxError instead of panicking.
- [x] Add a focused regression in parser/parser_test.go; keep tests consolidated and add no test file.
- Validation: gofmt, focused/full tests, race, vet, fuzz, and coverage not run locally; no pass is claimed.
- CI: final commit run confirmation pending; repair any demonstrated failures.
- Plan archive: docs/plans/2026-12-20-parser-token-traversal-nil-guard-increment-1297.md.


### 2026-12-20 — Increment 1298: consolidate Parser nil-receiver regressions
- [x] Re-check Go CI #3455 (run 50576976168): Test Job remains queued; no execution result is available.
- [x] Audit all Parser pointer-receiver helpers; current() and endPosition() already handle nil and have boundary coverage.
- [x] Consolidate parseTokens nil-receiver coverage into TestParserInternalEntryPointsRejectNilReceiver, alongside parseObject, parseComposite, and parseDictionary.
- [x] Remove the now-redundant standalone nil parseTokens test; retain a single table-driven regression suite in parser/parser_test.go.
- Validation: gofmt, focused/full tests, race, vet, fuzz, and coverage not run locally; no pass is claimed.
- CI: final commit run confirmation pending; repair any demonstrated failures.
- Plan archive: docs/plans/2026-12-20-parser-nil-receiver-test-consolidation-increment-1298.md.

- [x] Review and correct the table-driven test adapter/closure after consolidation; final test source is committed as `1a6755d`.
- [ ] Final CI #3458 (run 50577177725) is queued; execution and result pending.


### Increment 1299 — Typed-nil Resolver panic containment
- [x] Confirm CI #3458 was still queued; no execution result available.
- [x] Add typed-nil `SystemNameResolverFunc` regression coverage for ASCII and BOS encoded-name paths.
- [x] Assert panic conversion, no partial Program, cached error identity, and stable failure cursor/depth.
- Validation: gofmt, focused/full tests, race, vet, fuzz, and coverage not run locally; no pass is claimed.
- [ ] Confirm CI for final commit and repair demonstrated failures.
- Plan archive: docs/plans/2026-12-20-typed-nil-resolver-panic-increment-1299.md.

- CI follow-up: run #3459 (`50577381702`), Test Job `156062694755`, remains `queued`; no test execution result is available. Earlier #3458 (`50577177725`) was cancelled by subsequent pushes, not passed.


### Increment 1300 — Correct typed-nil Resolver semantics
- [x] Inspect lexer.SystemNameResolverFunc.ResolveSystemName and establish that nil function values return a normal miss.
- [x] Replace the invalid panic expectation with ASCII/BOS unresolved-name preservation assertions.
- [x] Assert successful Parse result caching and normal parser completion state.
- [x] Correct the increment 1299 archive to document the invalid prior assumption.
- Validation: gofmt, focused/full tests, race, vet, fuzz, and coverage not run locally; no pass is claimed.
- [ ] Confirm CI for final commit and repair demonstrated failures.
- Plan archive: docs/plans/2026-12-20-correct-typed-nil-resolver-semantics-increment-1300.md.

- CI follow-up: run #3460 (`50577616774`), Test Job `156063438506`, is `queued`; no test execution result is available. Run #3459 (`50577381702`) was cancelled after the correction commit, not passed.


### Increment 1301 — Typed-nil Resolver attribute matrix
- [x] Re-audit ASCII EncodedName and BOS Type 3/6 Resolver dispatch semantics.
- [x] Expand typed-nil resolver coverage to executable/literal Type 3 and immediately-evaluated Type 6 cases across applicable ASCII/BOS paths.
- [x] Fix stale panic-oriented test comment from increment 1299.
- [x] Keep all cases in parser/parser_test.go.
- Validation: Go formatting and tests not run locally; CI result pending.
- [ ] Confirm CI and repair demonstrated failures.
- Plan archive: docs/plans/2026-12-20-typed-nil-resolver-attribute-matrix-increment-1301.md.


### Increment 1302 — Typed-nil Resolver source API integration
- Added an end-to-end source parsing regression for a typed-nil SystemNameResolver interface.
- The BOS fixture covers ordinary executable Type 3 and immediately-evaluated Type 6 names and checks encoded index and executable state preservation.
- Kept the test in parser/parser_test.go to avoid fragmenting module tests.
- Validation: not executed locally; CI must confirm formatting, focused/full tests, race, vet, fuzz, and coverage.
- Plan archive: docs/plans/2026-12-20-parser-typed-nil-resolver-source-api-increment-1302.md.


### Increment 1303 — Typed-nil pointer Resolver containment
- Added a typed-nil pointer implementation of lexer.SystemNameResolver whose method dereferences the receiver.
- Added it to the existing resolveSystemName containment table to assert that interface-wrapped nil pointers cannot leak a panic through Parser's resolver boundary.
- Kept the test with the existing Resolver contract tests in parser/parser_test.go.
- Validation: not executed locally; pending CI.
- Plan archive: docs/plans/2026-12-20-typed-nil-pointer-resolver-containment-increment-1303.md.


### Increment 1304 — Typed-nil pointer public API containment
- Moved the typed-nil pointer Resolver helper before the Resolver test's doc comment so Go documentation remains correctly attached.
- Added an end-to-end ParseSourceWithSystemNameResolver test using a valid BOS Type 3 record and an interface-wrapped nil pointer receiver.
- Asserted that the public API returns no partial Program and converts the panic to *ResolverPanicError.
- Kept the regression in parser/parser_test.go.
- Validation: not executed locally; pending GitHub Actions.
- Plan archive: docs/plans/2026-12-20-typed-nil-pointer-public-api-increment-1304.md.


### Increment 1305 — Resolved literal BOS Type 3 source semantics
- Extended the existing mixed-outcome source parsing test with a resolver hit for a literal Type 3 BOS name.
- The assertion checks canonical resolved value, LiteralName token kind, and non-executable state; callback ordering now covers four records.
- Kept coverage in parser/parser_test.go beside the other source Resolver cases.
- Validation: not executed locally; pending GitHub Actions.
- Plan archive: docs/plans/2026-12-20-resolved-literal-bos-type3-increment-1305.md.


#### Increment 1305 follow-up correction
- Corrected the source BOS header's declared record count and total byte size for four records.
- Corrected the Type 6 assertion to inspect the fourth AST child and updated the expected call-order diagnostic.
- Validation remains pending; no test execution claimed.


### Increment 1306 — ASCII/BOS Type 3 semantic parity
- Added a source-level regression that parses equivalent literal and executable names through ASCII encoded-name and BOS Type 3 paths.
- Compared AST node kind, token kind, resolved value, and executable state, with explicit expected semantics.
- Kept coverage in parser/parser_test.go.
- Validation: not executed locally; pending GitHub Actions.
- Plan archive: docs/plans/2026-12-20-ascii-bos-type3-semantic-parity-increment-1306.md.


### Increment 1307 — BOS Type 6 attribute invariance
- Extended TestParseBOSResolvedEncodedNamePreservesLiteralFlag with Type 6 Resolver-hit cases.
- Added combinations where EncodedSystemName.Literal and BinaryObject.Executable are independently clear/set.
- Asserted Type 6 retains ImmediatelyEvaluatedName and non-executable AST semantics regardless of those Type 3-style attributes.
- Kept all coverage in parser/parser_test.go.
- Validation: not executed locally; pending GitHub Actions.
- Plan archive: docs/plans/2026-12-20-bos-type6-attribute-invariance-increment-1307.md.


### Increment 1308 — Type 6 Resolver outcome and token payload semantics
- Extended TestParseBOSResolvedEncodedNamePreservesLiteralFlag with a successful empty-string resolution and a miss returning a rejected candidate.
- Added combined assertions for Token.Kind, Token.Value, Token.Text, and AST Executable state.
- The empty-string case explicitly has found=true; the miss preserves the original EncodedSystemName rather than accepting the candidate.
- Kept all coverage in parser/parser_test.go.
- Validation: not executed locally; pending GitHub Actions.
- Plan archive: docs/plans/2026-12-20-type6-resolver-outcomes-increment-1308.md.


### Increment 1309 — Source-level Type 6 Resolver outcome parity
- Extended TestParseSourceWithSystemNameResolverMixedOutcomes with Type 6 records for an empty-string successful resolution and a rejected non-empty candidate.
- Expanded source-order callback assertions across the mixed Type 3/Type 6 sequence.
- Asserted Type 6 Token Kind, Value, Text, and non-executable AST state for both successful and unsuccessful resolution.
- Kept the integration coverage in parser/parser_test.go.
- Validation: not executed locally; pending GitHub Actions.
- Plan archive: docs/plans/2026-12-20-source-type6-resolver-outcomes-increment-1309.md.


### Increment 1310 — Parser coverage execution and CI runner recovery
- Reconciled current `main` at `7d951a9` and reviewed the latest Type 6 Resolver tests; the relevant edge cases are already consolidated in `parser/parser_test.go`.
- Checked Go CI run #3470 (`50579269657`): the `test` job is queued and exposes no steps or logs, so there is no test result to interpret or repair.
- Attempted a local clone; outbound DNS resolution for `github.com` failed. No local test execution is claimed.
- No source/test files changed in this checkpoint: without a coverage profile, adding speculative duplicate cases would not advance the 100% coverage objective reliably.
- Next: recover a runnable runner, collect Parser/Lexer coverage, then add targeted uncovered-branch tests in the existing module test files.
- Plan archive: `docs/plans/2026-12-20-parser-coverage-ci-recovery-increment-1310.md`.


### Increment 1311 — BOS valid token-type range boundary coverage
- Extended the existing `TestValidateBinarySequenceMetadataExtendedHeaderBoundaries` table with valid token types 129, 130, and 131, each using the exact 8-byte extended header boundary.
- Retained the existing valid type 128 and invalid type 127/132 cases to document both ends of the supported range.
- Kept the additions in `parser/parser_test.go`; no test file was added.
- Test commit: `0ae1962a5c9bdaf7b4fc2f329377a8094d49f6a7`.
- Validation: not run locally. Initial push-run lookup returned no workflow runs; follow-up CI check required.
- Plan archive: `docs/plans/2026-12-20-bos-valid-token-type-range-increment-1311.md`.

- Follow-up CI check found Go CI #3471 for the test commit; its only `test` job is queued and has no steps/logs. The prior #3470 run has transitioned from queued to cancelled. No test pass/failure evidence yet.


### Increment 1312 — Optional BOS token type with declared-size validation
- Added a valid Parser integration case where TokenType is omitted (zero) but TotalSize/TopLevelCount describe a valid normal envelope.
- Added the corresponding malformed case with one record but insufficient TotalSize, ensuring size validation remains active even when the optional token type is unspecified.
- The malformed source-level test also checks that the Resolver is not called before metadata validation fails.
- Kept both cases in the existing parser/parser_test.go tables.
- Test commit: 54f43f57715e1a2030adc24bdec4357ca1212c2f.
- Validation: not run locally; no test pass claimed. CI #3471 remains queued; no workflow run yet associated with this commit.
- Plan archive: docs/plans/2026-12-20-bos-unspecified-token-size-validation-increment-1312.md.


### Increment 1313 — Lexer.All partial-result error contract
- Reviewed Lexer.All and existing Lexer API tests. Added a regression for a stream containing a valid integer followed by an unexpected closing delimiter.
- Asserted All returns a nil token slice rather than partial success, retains the typed *LexError and expected diagnostic, and leaves the scanner cursor at the offending byte boundary.
- Kept the test in lexer/lexer_test.go.
- Test commit: a2fc6c2e8d9c80e0337df3d032feadaa07d8f69e.
- Validation: not run locally; no test pass claimed. No CI run was returned for this commit; prior Go CI #3471 is cancelled.
- Plan archive: docs/plans/2026-12-20-lexer-all-partial-error-contract-increment-1313.md.


### Increment 1314 — Consolidate Lexer.All error-contract coverage
- Re-reviewed the repository's existing Lexer API tests and found that Increment 1313 had introduced a duplicate test function instead of extending the existing consolidated test. This was corrected rather than retaining duplicate coverage.
- Removed the duplicate function and strengthened the original TestLexerAllDiscardsPartialTokensOnLexicalError in lexer/lexer_test.go with exact diagnostic and final cursor assertions.
- Appended a correction note to the Increment 1313 archive to preserve an accurate audit trail.
- Test commit: 1f1cca9d864a94facd28dd76a79b7511eb1235d7.
- CI: prior Increment 1313 test commit triggered Go CI #3473 (50579811729), but its test job was cancelled without logs. The correction commit has no associated run at archive time.
- Validation: not run locally; no test pass claimed.
- Plan archive: docs/plans/2026-12-20-lexer-all-error-test-consolidation-increment-1314.md.


### Increment 1315 — Standalone binary-token error recovery
- Rechecked Go CI #3474 (`50579896311`); its test job (`156070489274`) remains queued and has no logs.
- Extended the existing TestLexBinaryRejectsReservedRepresentations table in lexer/lexer_test.go. The malformed fixed-point selector, invalid binary boolean, and invalid homogeneous-array selector cases now append a valid integer and assert deterministic recovery at the exact byte offset, followed by EOF.
- No new test file was created.
- Test commit: b8fc9cf6a418c4b7a2b125743d14c983773819a5.
- CI: no workflow run associated with this commit at archive time. Go CI #3474 for the prior commit remains queued.
- Validation: not run locally; no test pass claimed.
- Plan archive: docs/plans/2026-12-20-standalone-binary-token-error-recovery-increment-1315.md.


### Increment 1316 — Recovery after unsupported binary markers
- Rechecked Go CI #3475 (`50580060609`); its test job (`156071008178`) remains queued without logs.
- Extended the existing unsupported/unassigned binary introducer matrix in lexer/lexer_test.go for token type bytes 147 through 159. Each case now appends integer 42, confirms All() and Next() report the same initial LexError, then confirms a subsequent Next() returns the intact integer at offsets 1..3 and the next call returns EOF.
- Type 149 remains correctly classified as a supported homogeneous-array marker with a truncated header in this short-input case; the test verifies that its incomplete header does not consume the trailing integer bytes.
- No new test file was created.
- Test commit: dcc1846517d1409de84e602c382461cc0c7c53a1.
- CI: no workflow run associated with this commit at archive time. Go CI #3475 for the previous commit remains queued.
- Validation: not run locally; no test pass claimed.
- Plan archive: docs/plans/2026-12-20-unsupported-binary-marker-recovery-increment-1316.md.


### Increment 1317 — Parser source API and unassigned binary marker
- Go CI #3476 (`50580236033`) was rechecked and its test job (`156071545703`) completed as cancelled without logs; this is not a test pass or test failure.
- Reviewed the public ParseSource end-to-end test group and binary-token diagnostics. Added a focused subtest to the existing TestParseSourceEndToEnd in parser/parser_test.go: after a valid integer root, unassigned binary token type 147 must cause a nil Program and preserve the original *lexer.LexError with offset 2, line 1, column 3, and message `unassigned binary token type 147`.
- No new test file was created.
- Test commit: 3b2dcde976ede43beb0d38ba2d8f7f58dc4a7ce3.
- CI: no workflow run associated with this commit at archive time.
- Validation: not run locally; no test pass claimed.
- Plan archive: docs/plans/2026-12-20-parser-source-unassigned-binary-marker-increment-1317.md.


### Increment 1318 — Truncated binary integer through ParseSource
- Go CI #3477 (50580435974) was rechecked; test job 156072173632 completed as cancelled without logs. This is neither a pass nor a test failure.
- Reviewed ParseSource integration coverage and binary integer token framing. Added a case to the existing TestParseSourceEndToEnd in parser/parser_test.go: after a CRLF comment and valid ASCII integer, a type-132 binary integer with only two of four payload bytes must return nil Program and preserve *lexer.LexError at offset 12, line 2, column 3 with diagnostic \`truncated binary token 132: need 4 payload bytes\`.
- No new test file was created.
- Test commit: ed51f9b9551768838b0d43dedd83c60c624f23fc.
- CI: no workflow run associated with this commit at archive time.
- Validation: not run locally; no test pass claimed.
- Plan archive: docs/plans/2026-12-20-truncated-binary-integer-source-api-increment-1318.md.

- Post-archive CI check: Go CI #3478 (50580556731) was created for the test commit; its test job is queued. No result is available yet.


### Increment 1319 — Truncated BOS header through ParseSource
- Go CI #3478 (50580556731) was rechecked; test job 156072545280 completed as cancelled without logs. This is neither a pass nor a test failure.
- Reviewed the existing Lexer BOS truncated-header matrix and Parser integration tests. Added a case to the existing TestParseSourceEndToEnd in parser/parser_test.go: after a CRLF comment and valid ASCII integer, a BOS marker with an incomplete normal header must return nil Program and preserve *lexer.LexError at offset 13, line 3, column 1. The diagnostic must identify the binary object sequence and truncated header.
- No new test file was created.
- Test commit: ac98697882aab970b282c04b036fe9529c7b2412.
- CI: no workflow run associated with this commit at archive time.
- Validation: not run locally; no test pass claimed.
- Plan archive: docs/plans/2026-12-20-truncated-bos-header-source-api-increment-1319.md.

- Post-archive CI check: Go CI #3479 (50580739645) was associated with the test commit; its test job 156073111758 is queued, no logs/results yet.


### Increment 1320 — CI run retention
- Audited recent Go CI runs. #3472 failed on an earlier source snapshot: gofmt rejected parser/parser_test.go, and Parser test compilation reported invalid Node comparisons and an obsolete Token struct field. This failure is historical for that commit; later commits changed the affected test source, so current main must be judged by its own CI run.
- Runs #3473–#3478 were cancelled as later pushes arrived. The workflow's `cancel-in-progress: true` concurrency policy was contributing to the absence of completed validation.
- Changed the concurrency policy to `cancel-in-progress: false`; subsequent runs will be retained rather than automatically cancelled. Development batches should be consolidated to keep the queue manageable.
- Go CI #3479 (run 50580739645, test commit ac98697882aab970b282c04b036fe9529c7b2412) remains queued with no runner steps or logs. It is not a pass.
- No Go tests, race detector, fuzzers, vet, or coverage profile were executed in this increment; no pass or coverage percentage is claimed.
- Plan archive: `docs/plans/2026-12-20-ci-noncancel-queue-increment-1320.md`.


### Increment 1321 — Parser test build repair
- Re-fetched Go CI #3472 logs and found that the previous assumption was incorrect: the same Parser test compile failures remained in current main.
- Three `node != (Node{})` checks failed because Node contains []Node and is not comparable. Replaced them with `!reflect.DeepEqual(node, Node{})`; reflect was already imported.
- TestNewCopiesTokenRecordsBeforeCallerMutation referenced nonexistent `lexer.Token.Executable` in a token literal, caller mutation, and snapshot assertion. Removed those references; executable state belongs to parser AST/binary metadata rather than lexer.Token.
- Removed redundant blank lines in parser/parser_test.go. Kept all tests in the existing Parser test file.
- Historical CI #3472 showed Lexer 100.0%. Parser test compilation failed, so parser.cover was unusable and the gate reported 0.0%; this is not a current-main coverage result.
- Source corrections committed; no local Go execution is claimed. Await CI on this commit.
- Plan archive: docs/plans/2026-12-20-parser-test-build-repair-increment-1321.md.


### Increment 1322 — CI queue diagnosis and validation hold
- Checked branch main: HEAD remains 86a963b2a33c9dfae14ba384348bf51dacf695fe.
- CI #3481 (run 50581136614) targets this exact SHA but is pending with zero jobs and zero check runs; there are no runner logs or coverage artifacts. Earlier #3479 remains queued and #3480 is cancelled.
- Confirmed workflow concurrency remains cancel-in-progress=false.
- Checked GitHub Status: Actions is Operational and Dec 20 has no incident listed. This does not establish why this repository's job is waiting; runner concurrency/quota or allocation has not been verified.
- Attempted a local shallow clone to run Go checks, but the environment could not resolve github.com. No local test results are claimed.
- No source files changed in this increment. Next action is to obtain a runner for the exact source SHA, then use the actual test/coverage diagnostics to drive Parser coverage work. If the queue remains blocked with global status green, inspect repo/org runner concurrency and usage limits.
- Plan archive: docs/plans/2026-12-20-ci-queue-diagnosis-increment-1322.md.


### Increment 1323 — CI path-filter and queue-order audit
- Rechecked main HEAD: fe8181c1ed251cc972a05b5c1ecb79eeaedb9049. This commit only appends development records; the Go source snapshot remains 86a963b.
- Read .github/workflows/ci.yml. Push/PR filters include Go source, go.mod/go.sum, and workflow files; docs-only commits do not start redundant CI runs. Therefore Increment 1322's documentation commit correctly did not create a redundant CI run.
- Rechecked run #3481 for 86a963b: still pending, zero jobs. Older #3479 remains queued with job 156073111758 queued. #3480 cancelled. The observed order is consistent with retained concurrency serialization, but the precise runner allocation cause is not visible through available APIs.
- Latest public GitHub status snapshot reports Actions Operational; this does not exclude repository-specific runner capacity, usage, or concurrency limits.
- Available GitHub integration supports inspecting jobs/logs and rerunning failed jobs, but has no workflow_dispatch or runner administration action. A queued job is not eligible for the failed-job rerun operation.
- No source changes, test execution, or coverage result in this increment. Next: wait for runner allocation; if still queued, inspect GitHub Settings > Actions > Runners / organization runner groups and Actions usage/concurrency limits. Then use real logs and profiles to drive repairs and 100% coverage work.
- Plan archive: docs/plans/2026-12-20-ci-path-filter-queue-audit-increment-1323.md.


### Increment 1324 — Bypass stalled CI concurrency group
- Main HEAD before change: 4d082613ba7b9a9240346207a5e3bd1f939abc17.
- Rechecked #3481: created 2026-12-20T04:31:03Z, pending, zero jobs, updated_at 04:31:04Z. Rechecked #3479: created 2026-12-20T04:26:18Z, queued; job 156073111758 queued. Both runs use the v2 concurrency group.
- Recent public GitHub community reports describe similar queued/zero-job run records; these reports are supporting context only, not proof of the cause for this repository.
- Changed .github/workflows/ci.yml concurrency group suffix from v2 to v3. This is a bounded recovery attempt to isolate the next push from stale group state; prior runs are not cancelled.
- Awaiting a fresh CI run and runner execution. No Go tests or coverage result is claimed in this increment.
- Plan archive: docs/plans/2026-12-20-ci-concurrency-group-v3-recovery-increment-1324.md.


### Increment 1325 — Apply CI-reported gofmt corrections
- Read completed runner output from #3479. It identified parser/parser_test.go and lexer/lexer_test.go as unformatted.
- Applied the precise reported formatting changes to current main: one Parser byte literal, three Parser BinaryObject field alignments, and one Lexer test table field alignment.
- Kept all tests in existing parser/parser_test.go and lexer/lexer_test.go; no test files added.
- The same #3479 run also reported VM race-test failures; these are tracked for separate diagnosis. That run checked older source ac986978, so current-source reproduction must be established before changing runtime code.
- No local Go execution or current-main pass is claimed.
- Plan archive: docs/plans/2026-12-20-ci-reported-gofmt-repair-increment-1325.md.


### Increment 1326 — VM callback integrity and test expectation repairs
- CI #3479's race detector exposed four VM assertions. Review showed three assertions conflicted with existing documented runtime contracts: permanent dictionary corruption reports a specific permanent-dictionary error; exhausted execution budget is capped and cannot advance during reuse; and callback errors/panics remain primary even when cleanup also restores mutated state.
- Updated those test expectations while retaining rollback and reuse assertions.
- The remaining extension-corruption case revealed a runtime gap: a callback could mutate dictionary-stack entries in place while preserving the stack pointer. Added a per-callback snapshot and comparison; only built-in begin/end may change stack membership. This preserves normal PostScript scope operators while rejecting direct extension stack mutation.
- No local Go execution is available; current-source CI #3483 is pending with zero jobs at the time of this increment. No test pass claimed.
- Plan archive: docs/plans/2026-12-20-vm-callback-integrity-repair-increment-1326.md.


### Increment 1327 — Prioritize latest-source CI runs
- Rechecked current main at 9bff37ea79651f8af37ac3f72a48763da5684bb4. Latest run #3484 (run 50581814601) was pending with zero jobs; older run #3482 (run 50581484114) still had test job 156075412999 queued. The latest run was therefore waiting behind stale same-ref work under workflow-level concurrency.
- Consulted GitHub Actions concurrency documentation. Default group behavior permits one running and one pending run; `cancel-in-progress: true` cancels the older in-progress/queued run when a new run for the same group arrives.
- Changed `.github/workflows/ci.yml` to `cancel-in-progress: true` and retained the v3 group name. This makes current-source validation take precedence over obsolete runs.
- Next: confirm a new run replaces stale work and receives a runner. If still queued, investigate runner labels/access and account/org concurrency rather than rotating group names.
- No Go tests or coverage pass claimed in this increment.
- Plan archive: docs/plans/2026-12-20-latest-source-ci-priority-increment-1327.md.


### Increment 1328 — Exact begin/end scope transition guard
- Code review of increment 1326 found that the integrity guard exempted callbacks solely by operator name. A custom `OperatorRegistry` can register a callback named `begin` or `end`, so the previous check allowed arbitrary in-place dictionary-stack mutation through that name-based exception.
- Replaced the broad exemption with exact transition validation: `begin` can append one entry while preserving the entire prior prefix; `end` can remove one final entry while preserving the remaining prefix; all other operators must preserve the full stack membership.
- Added three regression subtests in `vm/vm_test.go`: fake begin replaces an existing entry, fake begin pushes multiple entries, and fake end pops multiple entries. Each verifies the integrity error and transactional rollback.
- CI #3485 (run 50581976915) has a queued test job but no steps/logs. No local Go execution or CI pass is claimed.
- GitHub's current troubleshooting guidance documents out-of-sync queued runs with no jobs as an Actions scheduler issue that may require Support intervention. Avoid further concurrency-group rotation unless a new independent blocker is evidenced.
- Plan archive: docs/plans/2026-12-20-begin-end-scope-transition-guard-increment-1328.md.


### Increment 1329 — Trusted scope-operator registration
- A second review found that shape-only validation still allowed a custom registry callback named `begin` or `end` to perform exactly one append/pop. The stack shape was valid, but the callback was not the core PostScript scope operator.
- Added explicit `scopeOperators` metadata to `OperatorRegistry`. The standard registry marks its actual `operatorBegin` and `operatorEnd` registrations as trusted; a user-created registry registering the same names does not receive the privilege.
- Updated VM execution to consult this registry metadata. Expanded `TestExecuteRejectsMalformedBeginEndScopeMutations` in the existing `vm/vm_test.go` with custom one-entry begin/end cases, alongside replacement and multi-entry mutation cases.
- CI #3486 (run 50582249912) was queued for the previous commit; the new commit is expected to supersede it. No Go tests or coverage pass claimed.
- Plan archive: docs/plans/2026-12-20-trusted-scope-operator-registration-increment-1329.md.


## 2026-12-20 — Increment 1330: current-source CI validation and VM scope-guard audit
- Audited increment 1329's trusted scope-operator registration and verified that public duplicate registration cannot replace core `begin`/`end` callbacks.
- Confirmed the reserved-name mutation regressions and normal nested-scope behavior remain in the existing `vm/vm_test.go`; no new test file was created.
- Archived plan: `docs/plans/2026-12-20-current-ci-and-vm-scope-guard-increment-1330.md`.
- Current-source run #3490 / 50582411346 has started on HEAD `ffb39d07`; gofmt passed and `go test ./...` was in progress at last check. Full suite, coverage, race, fuzz, and vet remain pending.
- Older #3488 / 50581136614 failed gofmt and race on `86a963b2`; Lexer/Parser coverage passed there. This is not evidence of a current-source failure.


## 2026-12-20 — Increment 1330 CI validation
- Current-source Go CI #3487 / 50582411346: gofmt passed; Lexer and Parser coverage enforcement passed at 100.0%; lexer fuzz, parser source fuzz, parser token-stream fuzz, and vet passed.
- Full tests failed in Parser and VM. The race step also failed due to the same test failures; no data-race warning appeared in the race log. Lexer and Object package tests passed.
- Downloaded and inspected the diagnostic artifact; no local execution was possible because the container could not resolve github.com.

## 2026-12-20 — Increment 1331 plan
- Archived a VM-focused remediation plan after grouping the current-source CI failures: `docs/plans/2026-12-20-vm-ci-regression-reconciliation-increment-1331.md`.
- First target is to correct demonstrably invalid fixture ordering, stack-pop assertion order, and test expectations that contradict the already documented scope/base/callback contracts. Remaining failures require separate source-level review.


## 2026-12-20 — Increment 1331 implementation
- Added trusted `cleardictstack` scope transition validation: only a prefix-preserving shrink to a valid permanent depth is permitted.
- Added a private initialized-userdict identity and validation to protect `UserDictionary` metadata after userdict is removed from the active stack.
- Corrected several VM test fixture and expectation errors in `vm/vm_test.go`, including repeat operand order, lookup stack order, budget boundary expectations, marker-removal checks, and custom-registry lookup keys.
- Updated clear-dictionary tests to preserve only systemdict, consistent with increment 1276.
- CI for successive code commits has been superseded while queued; newest observed run #3491 is pending and has not yet executed. No current-source pass is claimed.
- Plan progress: `docs/plans/2026-12-20-vm-ci-regression-reconciliation-increment-1331.md`.


## 2026-12-20 — Increment 1331 CI follow-up
- CI #3491 / 50583410712: formatting failed; VM build failed on nonexistent `ExecutionStack.At`; vet caught the same issue. Race job failed from the build/parser test failures; no data-race warning was reported.
- Corrected the stack test access and struct-field tab alignment in commit `246786907f47e0211e637b235e9d9e3cb8f19576`.
- Parser failures persist; next current-source CI #3492 / 50583651161 is queued.


## 2026-12-20 — Increment 1331 additional VM fixes
- Updated repeated begin/end and mixed-scope tests for systemdict-only protection; corrected alias lookup stack indices and unknown encoded system-name behavior.
- Corrected nested dictionary copy's retained destination result expectation and noaccess-array error preservation; cleared preserved operands between independent test scenarios.
- Changes committed as `f21c375d55b8cfd362b845d85e93844c5b9fd5f1`. Current CI #3493 is queued; validation remains pending.


## 2026-12-20 — Increment 1331 composite fixture capacity
- Increased the operand-stack capacity in the nested-composite access test to 16 because the test deliberately retains failed-operation operands and is not intended to test stack overflow.
- Current-source CI #3494 / 50584118822 is queued; #3493 was cancelled by this update.


### 2026-12-20 — Increment 1332: Parser CI regression reconciliation
- Inspected #3487 diagnostics. Formatting, Lexer/Parser 100.0% coverage, fuzz, and vet passed on its older source; full tests failed in Parser and VM. Newer #3493 was pending with no runner output, so no current-source pass is claimed.
- Corrected two stale Parser test assumptions in the existing parser/parser_test.go: byte-147 lexical diagnostic and resolver parity pipeline (parser-stage resolution).
- Kept all Parser tests in parser/parser_test.go; no new test file was added.
- Archived plan: docs/plans/2026-12-20-parser-ci-regression-reconciliation-increment-1332.md.
- Next: validate on current main, then fix only failures reproduced by the latest CI run; preserve completed/pending markers in plan and status.


### 2026-12-20 — Increment 1333: Parser preflight contract tests
- Reviewed #3491 diagnostic artifact and current parser implementation. It confirmed stale assertions around EOF consumption, preflight cursor rollback, resolver side-effect suppression, and BOS reference error wording.
- Updated those assertions in the existing parser/parser_test.go only; no test file added.
- Remaining nested BOS clone/alias and binary source-position failures are explicitly left pending for source-level investigation.
- CI #3495 remains queued without a runner; no tests are claimed passing for this increment.
- Plan archive: docs/plans/2026-12-20-parser-preflight-contract-tests-increment-1333.md.


### 2026-12-20 — Increment 1334: EOF cursor assertion follow-up
- Rechecked Increment 1333's exact test function and found one remaining expected cursor value was not updated. Corrected it to 4 for three top-level roots plus EOF consumption.
- Existing parser/parser_test.go retained; no new test file. No Go test pass claimed pending CI.
- Plan archive: docs/plans/2026-12-20-parser-eof-cursor-assertion-followup-increment-1334.md.


### 2026-12-20 — Increment 1335: Resolver parity pipeline
- CI #3491 diagnostics showed the explicit fuzz parity pipeline omitted parser-stage Resolver configuration. Fixed it to use NewWithSystemNameResolver(tokens, pipelineResolver), consistent with ParseSourceWithSystemNameResolver.
- Existing parser/parser_test.go retained; no additional test file.
- Focused/full validation remains pending; no pass claimed.
- Plan archive: docs/plans/2026-12-20-parser-resolver-parity-pipeline-increment-1335.md.


### 2026-12-20 — Increment 1336: BOS fixture validity
- Corrected malformed Parser test fixtures reported by CI: Type 1 binary Integer records now carry integer payloads, while cyclic BOS references and wrapper graphs remain in capacity-tail records. Top-level BOS fixtures now declare at least one valid root.
- Changes remain in parser/parser_test.go. No tests are claimed passing pending current-source CI.
- Remaining zero-length byte-view overlap propagation failure is tracked separately as a possible implementation defect.
- Plan archive: docs/plans/2026-12-20-parser-bos-fixture-validity-increment-1336.md.


### 2026-12-20 — Increment 1337: BOS position oracle and zero-length byte alias assertions
- Updated BOS position fuzz oracles to mirror the binary-header metadata rule: isolated CR/LF-valued header fields are data, while actual CRLF pairs count once even across a staged boundary.
- Corrected the zero-length transitive byte alias test: A/B and B/bridge overlap edges have distinct shared offsets and are asserted separately.
- All changes remain in parser/parser_test.go. CI validation pending; no pass claimed.
- Plan archive: docs/plans/2026-12-20-parser-position-oracle-and-byte-alias-increment-1337.md.


### 2026-12-20 — Increment 1338: BOS root assertions and resolver parity
- Fixed the exact fuzz parity call site (the prior update had changed another New(tokens).Parse occurrence rather than the intended function). Explicit pipeline now uses NewWithSystemNameResolver(tokens, pipelineResolver).
- Updated nested BOS snapshot test AST assertions to reflect valid integer roots introduced in increment 1336, and corrected the peer wrapper diagnostic slot.
- No new test file; validation awaits current-source CI.
- Plan archive: docs/plans/2026-12-20-parser-bos-valid-root-and-resolver-parity-increment-1338.md.


### 2026-12-20 — Increment 1339: binary cycle fuzz graph and mixed-byte aliases
- Corrected a malformed binary object graph in FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity: the contiguous X reference range now contains Y, Z, and scalar; W moved to a separate final object with corresponding references/indexes.
- Corrected mixed byte alias assertions to test the two distinct overlap offsets independently.
- Verified resolver parity fuzz uses parser-stage Resolver. Changes remain in parser/parser_test.go; no new file.
- CI validation pending; no tests claimed passing.
- Plan archive: docs/plans/2026-12-20-parser-binary-cycle-fuzz-and-alias-increment-1339.md.


### 2026-12-20 — Increment 1340: resolver parity lexer-error contract
- Corrected the fuzz test's lexical-error branch. ParseSourceWithSystemNameResolver returns immediately when Lexer fails, before Parser construction; the test now asserts no Resolver callback rather than expecting callbacks for encoded names.
- Changes remain in parser/parser_test.go; validation pending current-source CI.
- Plan archive: docs/plans/2026-12-20-parser-resolver-lexer-error-contract-increment-1340.md.


### 2026-12-20 — Increment 1341: configurable depth with Resolver
- Added a public constructor combining explicit composite depth and system-name Resolver; the existing Resolver constructor delegates with its unchanged default of 256.
- Added tests for preflight side-effect suppression at a rejected depth and successful Resolver materialization at the configured boundary. Tests remain grouped in parser/parser_test.go.
- CI #3503 remains queued; no local test execution is claimed.
- Plan archive: docs/plans/2026-12-20-parser-configurable-depth-resolver-api-increment-1341.md.


### 2026-12-20 — Increment 1342: combined constructor default contract
- Added regression coverage proving zero and negative depth values passed to NewWithMaxDepthAndSystemNameResolver select the existing 256-level safe default. The 257-level source fixture verifies the effective limit.
- Kept tests grouped in parser/parser_test.go. CI #3505 remained queued at the start of this increment; validation is pending.
- Plan archive: docs/plans/2026-12-20-parser-combined-depth-default-contract-increment-1342.md.


### 2026-12-20 — Increment 1343: source API for custom depth and Resolver
- Added ParseSourceWithMaxDepthAndSystemNameResolver so callers can combine source tokenization, a custom nesting limit, and encoded system-name resolution. Existing ParseSourceWithSystemNameResolver delegates with depth 256.
- Added end-to-end tests for nested arrays containing a BOS name, preflight callback suppression, successful resolution at the configured depth, and lexical failure before callbacks.
- CI #3506 was queued; validation remains pending and no test pass is claimed.
- Plan archive: docs/plans/2026-12-20-parser-source-custom-depth-resolver-increment-1343.md.


### 2026-12-20 — Increment 1344: source parser custom-depth convenience API
- Added ParseSourceWithMaxDepth(source, maxDepth), allowing callers to configure nesting depth without supplying a Resolver. ParseSource retains the default depth 256.
- Added source-level tests for rejection beyond the configured limit, acceptance at the boundary, and zero/negative fallback. Tests remain in parser/parser_test.go.
- CI #3509 was queued at the start of this increment; validation of the final commit remains pending.
- Plan archive: docs/plans/2026-12-20-parser-source-custom-depth-api-increment-1344.md.


### 2026-12-20 — Increment 1345: Parser CI stabilization and regression gate
- Confirmed the newest Parser custom-depth source test is associated with CI run #3511 (head 99b76c0c28984ad7785d55076cdc74884296b3eb). The run is pending and its job is queued; no tests are claimed passing.
- Runs #3504–#3510 were cancelled by the workflow's cancel-in-progress policy as newer commits arrived. They are superseded runs, not failures and not passes.
- The current main HEAD is a documentation-only follow-up after the tested source commit. Parser tests remain consolidated in parser/parser_test.go; no test file was added.
- Further API expansion is gated on actionable CI output. Next validate full tests, 100% Lexer/Parser coverage, race, fuzz, and vet; fix any confirmed regressions.
- Plan archive: docs/plans/2026-12-20-parser-ci-stabilization-increment-1345.md.


### 2026-12-20 — Increment 1346: historical CI regression triage
- Inspected the failed historical run #3491. It reported vm/vm.go formatting drift, multiple Parser test failures (BOS cycles/aliases, resolver behavior, token cursor/preflight, binary line-ending positions), race-test failures, and a go vet error referencing ExecutionStack.At in that older revision.
- Confirmed #3511 still targets the newer Parser custom-depth source revision and remains queued without logs. Historical failures are not assumed to reproduce on current main.
- Preserved the queued run by avoiding a competing source commit under cancel-in-progress concurrency. Parser and VM tests remain grouped in their module test files.
- Next: inspect #3511 after runner allocation, then make a single gofmt cleanup/validation commit and address only failures reproduced on current source.
- Plan archive: docs/plans/2026-12-20-historical-ci-regression-triage-increment-1346.md.


## Increment 1347 — VM formatting cleanup and CI queue recovery
- Rechecked #3511 and confirmed it remained queued without runner allocation or logs; no result was inferred.
- Confirmed inconsistent ExecutionContext field alignment in current vm/vm.go and corrected formatting only on main (8519222d0bb212f272cf5dc6ee22c40db737402e).
- No tests were added or split; module test aggregation remains intact.
- Archived the incremental plan and recorded that the new source revision must be observed before validation can be marked complete.
- Plan archive: docs/plans/2026-12-20-vm-formatting-ci-recovery-increment-1347.md.


## Increment 1348 — CI historical diagnostics and current-run isolation
- Rechecked #3512: test job remains queued without runner logs; no pass/fail claim is made.
- Read complete logs from historical #3491 and separated old-revision Parser/VM/race/vet failures from current-source evidence.
- Historical run showed Lexer 100% and Parser coverage gate passing, but this does not override failed Parser tests.
- No test files were added or split; module-level test grouping is preserved.
- Archived plan: docs/plans/2026-12-20-ci-historical-diagnostics-increment-1348.md.


## Increment 1349 — Fix current VM test compile regression
- Current main inspection found invalid two-result assignment from stack.values[0] and stack.values[1] in vm/vm_test.go.
- Fixed assertions to use the single object value, preserving marker and operand checks (79cb029).
- No test files added or split.
- Archived Increment 1349; CI validation for the new source revision remains pending.
- Plan archive: docs/plans/2026-12-20-vm-test-compile-fix-increment-1349.md.


## Increment 1350 — CI queue and VM regression follow-up
- Rechecked canonical run #3513 (source 79cb029): still queued, test job queued, no runner logs.
- #3512 is cancelled due to the newer source commit; this is not a test failure.
- Re-audited vm/vm_test.go and confirmed Increment 1349 compile fix is present; test grouping unchanged.
- No additional source edits made without current-run evidence. Archived follow-up plan.
- Plan: docs/plans/2026-12-20-ci-queue-vm-followup-increment-1350.md


## Increment 1351 — Parser historical-regression contract audit
- Reviewed current Parser source and regression tests against old CI #3491 failure signatures.
- Current test source now explicitly encodes updated lexical error, cursor semantics, preflight rollback, resolver side-effect and snapshot-isolation contracts.
- No source patch justified by source-only evidence; CI #3513 remains queued and no test pass is claimed.
- Archived Increment 1351: docs/plans/2026-12-20-parser-regression-contract-audit-increment-1351.md


## Increment 1352 — VM execution-stack test/API audit
- Rechecked current VM execution-stack implementation and the consolidated VM test file against CI #3513's source revision.
- Confirmed the prior compile fix remains present and the inspected test API references match current method signatures.
- No new source patch justified by static evidence; current-source CI remains queued without execution logs.
- Archived Increment 1352: docs/plans/2026-12-20-vm-execution-stack-audit-increment-1352.md


## Increment 1353 — Correct OperandStack Peek test coverage
- Static audit found the top-of-stack test label did not actually call OperandStack.Peek; replaced the direct backing-slice read with Peek(0), asserting returned value and error.
- Kept test grouping unchanged in vm/vm_test.go; no additional test file.
- Source commit: e095a4846faa18d2265f2965dac846d322b87d4a. Awaiting CI execution for runtime validation.
- Archived Increment 1353: docs/plans/2026-12-20-operand-peek-test-fix-increment-1353.md


## Increment 1354 — Current-source CI queue isolation
- Verified the repository remains on `main`; latest source-change commit is `e095a484` (OperandStack.Peek test correction).
- Push-triggered Go CI run `50587502137` and its `test` job `156093923829` are queued; there are no steps/logs to diagnose yet.
- No source changes were pushed in this increment, to avoid superseding the only queued current-source validation run. No test pass or failure is claimed.
- Existing test grouping is preserved: VM in `vm/vm_test.go`, Parser in `parser/parser_test.go`.
- Plan archive: `docs/plans/2026-12-20-ci-queue-and-peek-boundaries-increment-1354.md`.


## Increment 1355 — Peek boundary coverage audit
- Rechecked Go CI #50587502137 and its only test job #156093923829; both remain queued without steps or logs.
- Audited the consolidated VM test file: top Peek and nil receiver are covered; negative depth, depth equal to Len, and empty-stack boundary assertions remain to be added.
- Preserved the queued validation run by making no source push. No pass/fail claim is made.
- Plan archive: `docs/plans/2026-12-20-peek-boundary-audit-increment-1355.md`.


## Increment 1356 — VM OperandStack Peek boundary tests
- Recorded the previous source CI run #50587502137 as still queued without steps/logs.
- Created the incremental plan `docs/plans/2026-12-20-vm-peek-boundaries-increment-1356.md`.
- Next source change is limited to adding missing Peek boundary regressions to the existing `vm/vm_test.go`; no separate test file will be created.
- Test execution and CI validation remain pending; no pass/fail claim is made.


### Increment 1356 progress update
- Extended the existing VM test file only; no new test file was created.
- Added invalid-depth and empty-stack Peek regressions, including checks that failed reads do not mutate stack state.
- Committed as `00c062cdbc36bdb03dcb38f9fd7055f4d3b94908`.
- Checked push-triggered CI for the new source SHA: no workflow run was returned. The earlier run #50587502137 remains queued, with its test job also queued and no logs.
- Test execution remains pending; no successful validation is claimed.


## Increment 1357 — VM Peek regression CI tracking
- Previous Go CI run #50587502137 is now cancelled; its test job was cancelled.
- New Go CI run #50587802311 is associated with source commit `00c062cdbc36bdb03dcb38f9fd7055f4d3b94908`; its test job #156094845817 is queued.
- No execution steps/logs are available yet. No test pass/failure is claimed.
- Plan archive: `docs/plans/2026-12-20-vm-peek-ci-increment-1357.md`.


## Increment 1358 — OperandStack Clear storage-release regression
- Reviewed the current Clear implementation and confirmed it already zeroes each live object slot before reducing the slice length.
- Added an incremental plan to guard this memory-retention behavior with a regression test in the existing VM test file.
- CI #50587802311 and test job #156094845817 are still queued; no logs or test results are available.


### Increment 1358 progress update
- Added a test that verifies `OperandStack.Clear` zeroes all previously live backing-array entries, protecting against stale object references being retained after clear.
- Kept the test in `vm/vm_test.go`; no extra test file and no production-code change were needed.
- Committed as `cd7cb716b7b1adf6c74d8853e48d1ad595690c8c`.
- CI check for this SHA returned no new workflow run. Existing run #50587802311 / job #156094845817 remains queued; tests have not been executed and are not marked passed.


## Increment 1359 — DictionaryStack Pop reference-release regression
- CI #50588024305 remains queued; job #156095524800 has no steps and its logs endpoint reports BlobNotFound.
- Reviewed `DictionaryStack.Pop`: current code clears the removed backing-array entry to nil before truncating.
- Archived a regression-test plan; next change will assert this behavior in the existing VM test file.
- Test execution remains pending; unavailable CI logs are not interpreted as test failures.


### Increment 1359 progress update
- Added a regression check proving the popped dictionary reference is cleared from the underlying stack array.
- Kept all changes in the existing VM test file.
- Commit: `cf3cc24b244e5142c4741fe7e564d804e9344e31`.
- New CI #50588178710 / job #156096003242 is queued. Test execution is pending; the prior run #50588024305 was cancelled after the new push.


## Increment 1360 — DictionaryStack.Find nil receiver
- Reviewed current queued CI #50588178710 / job #156096003242; no runner steps are available.
- Audited dictionary-stack tests and found nil-receiver `Find` was not directly covered, although the implementation safely validates the receiver.
- Archived the incremental test plan; next step adds this missing assertion to the existing VM test file.


### Increment 1360 progress update
- Added nil receiver coverage for `DictionaryStack.Find` to the existing nil-receiver test in `vm/vm_test.go`.
- Committed as `94430767a355c8c2f931667dbe056345907e0fc9`.
- Push-triggered CI lookup returned no new run; previous run #50588178710 / job #156096003242 remains queued. Tests have not been executed.


## Increment 1361 — CI failure repair
- Inspected the downloaded GitHub Actions diagnostics artifact for run #50588369794.
- Parser test package fails to compile because `pipelineResolver` is undefined at parser/parser_test.go:15680; Parser coverage report is empty as a consequence.
- VM tests fail in execstack/exit/stopped behavior, execution guard expectations, dictionary-stack rollback, and dictionary capacity.
- Lexer Fuzz passed; formatting passed. Parser Fuzz, race, and vet are blocked/failing due the above issues and require rerun.
- Archived repair plan at `docs/plans/2026-12-20-ci-repair-increment-1361.md`.


### Increment 1361 repair progress
- Fixed Parser test compile failure by passing the default nil resolver to the explicit pipeline, matching the public ParseSource API.
- Fixed production VM integrity rollback: snapshot and restore `userDictionaryIdentity`, and include it in dictionary metadata integrity checks.
- Updated VM regression tests to match established PostScript semantics and test setup: execstack bottom-to-top ordering, exit nested within repeat inside loop, stop preserving prior operands, typed nil marker, reentrant execution guard, cleardictstack preserving systemdict only, systemdict capacity sizing, and registered operator key spelling.
- Latest source/test commit `d5f7869e6db0f573f010777ca588c62f21b8fcf6`; new CI #50588836728 / job #156098016433 is queued.
- Validation remains pending.


## Increment 1362 — Permanent dictionary identity rollback regression
- The Increment 1361 production fix restores `userDictionaryIdentity`, but its existing deferred rollback test did not exercise that field directly.
- Added an incremental plan to extend the same VM test and assert pointer identity restoration without adding a test file.
- CI #50588836728 / job #156098016433 is still queued at the start of this increment.


### Increment 1362 progress update
- Added a direct identity rollback regression to the existing VM test: the registered operator deliberately clears `userDictionaryIdentity` while replacing the core stacks, and the deferred rollback must restore the exact pointer.
- Committed as `f223b15c32dd64466e9a4d96dd66c883be2d7a1e`.
- CI run #50589152149 was created; previous run #50588836728 was cancelled due to the newer push. Test execution result remains pending.


## Increment 1363 — Parser CI regression corrections
- Inspected complete diagnostics from CI #50589152149. Lexer and Parser statement coverage both enforce and reach 100.0% (750/750 and 704/704).
- Formatting, Lexer Fuzz, Parser source Fuzz, arbitrary-token-stream Fuzz, VM tests, VM Race, and `go vet ./...` passed.
- Parser ordinary and Race tests fail in five groups: BOS max-depth test off-by-one and wrapper-skipping AST assertions; repeated BOS cursor expectation; Type-6 deliberately unresolved resolver seed expectation; and cycle graph helper expanding an already-active Y node.
- Archived repair plan at `docs/plans/2026-12-20-parser-ci-regressions-increment-1363.md`.


### Increment 1363 implementation progress
- Corrected Parser regression assertions in the existing `parser/parser_test.go`: BOS wrapper composite depth is counted correctly; AST traversal includes the BOS wrapper; two BOS tokens plus EOF leave cursor at 3; unresolved Type-3/Type-6 names retain encoded payloads; Y-rooted cycles close at the already-active Y node.
- Commits: `335dc98d9389003f7474dfd3349c6dc992bd181c`, `c89ea32f911b8b0d1bea4cd68ec4fc011c95c959`, `3b8ccb63c029b6a024ffbaa610083cd88aa24acd`.
- Latest CI #50589732929 pending; no test success claimed for this latest revision yet.


### Increment 1362 validation closure
- Closed the direct regression test for restoring `userDictionaryIdentity` after deferred execution-context corruption.
- CI #50589152149 explicitly reports the VM package passing under both standard and Race test runs; overall workflow failure is isolated to Parser tests.


## Increment 1364 — Unresolved BOS system-name fuzz corpus
- Audit found the resolver parity fuzz test had an unresolved Type-3 executable seed, but no explicit unresolved Type-3 literal seed or unresolved Type-6 seed.
- Plan is to add deterministic corpus entries for both missing branches without creating another test file.
- CI #50589732929 / job #156100812311 remained queued at the start of this increment.


### Increment 1364 progress
- Added deterministic unresolved BOS system-name resolver seeds for Type-3 executable names, Type-3 literal names, and Type-6 immediately-evaluated names, all using index 10 (the deterministic resolver's miss case).
- Committed in `143f80d134b5306148bf3a352c54db5d49025458`.
- CI #50590497335 was detected for the latest source commit and is queued; validation is pending.


## Increment 1365 — Z-rooted BOS cycle depth boundary
- CI #50590497335 diagnostics show the remaining normal and Race test failure at `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity`: Z-rooted traversal at maxDepth=4 reaches the active-X cycle-closing node at depth 5.
- The correct minimum successful depth is 5; depth 3 remains the failure boundary. This is a stale test expectation, not a production parser defect.
- Archived the fix plan and will update the existing fuzz test only.


### Increment 1365 progress
- Fixed stale Z-rooted BOS cycle retry boundary in `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity`: `Z -> W -> X -> Y -> X` reaches the cycle-closing X at depth 5. Updated the retry and alternate traversal limits from 4 to 5 while retaining the depth-3 failure boundary.
- Commit: `a6bb3f6c498d34287de4de3e7950937434519c29`.
- CI #50590992192 queued; validation pending.


## Increment 1366 — W-rooted BOS cycle shape
- CI #50590992192 normal/Race logs show the Z-rooted depth issue is gone; remaining failure is the W-rooted graph shape.
- Starting at W makes W active, so X.Z -> W must close immediately. Existing `assertFromW` incorrectly calls `assertFullX`, which expands W again.
- Plan is to make the W-rooted assertion path-aware without changing production behavior.


### Increment 1366 progress
- Corrected the W-rooted dual-cycle regression: because W is active, X.Z materializes an empty cycle closure at W rather than expanding another W->X path. The X.Y->X closure and scalar sibling are also asserted explicitly.
- Commit: `3f835d465b4d2554d025c510df02049d4f6c154b`.
- New CI #50591252299 queued.



## 2026-12-20 — Increment 1367: nested W-rooted cycle closure
- 检查 Go CI #50591252299 的普通测试和 Race 日志，确认失败仍集中于 `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity` 的 W-rooted AST 断言。
- 按对象图追踪：`W -> X -> Z -> W -> X`。从 W 开始遍历时，W 与 X 均已处于活动路径；X 的 Z 子节点和其 W 子节点仍需物化，最终由 W.X 生成指向活动 X 的空闭合节点。
- 修正既有 `assertFromW`：检查 Z 节点、W 子节点以及 W.X 空闭合节点；同步澄清注释和失败标签。
- 只修改 `parser/parser_test.go` 既有测试，不新增测试文件，不修改生产解析器语义。
- 代码提交：`e628208509e5b5deda602821a198500cdf96734e`；注释修订：`ec7b99458a5b6405c89f40ebe62d21277e1d33a5`。
- 增量计划：`docs/plans/2026-12-20-bos-cycle-nested-closure-increment-1367.md`。
- 前一轮 CI #50591252299：格式检查、Lexer/Parser 100% 语句覆盖率、三组 Fuzz 和 Vet 通过；普通测试与 Race 因该断言失败。修订后的完整 CI 尚待执行，不提前宣称通过。


## 2026-12-20 — Increment 1368: correct W-rooted active-cycle closure
- 重新按 DFS 活动路径审查对象表。以 W 为入口时，活动路径为 W -> X -> Z；Z 的子对象引用 W，而 W 已在活动路径中，因此必须在 Z.Children[0] 直接生成空闭合节点，不能再次展开 W。
- 修正 Increment 1367 中仍然错误的深层展开预期，更新既有 `assertFromW`。只改 `parser/parser_test.go`，不新增测试文件，不修改生产代码。
- 提交：`8d1333dc9f5450f3dd0a7e11377b4008fdcfa06c`。
- 计划归档：`docs/plans/2026-12-20-bos-cycle-active-w-closure-increment-1368.md`。
- CI #50593050968 上次检查仍为 Queued；当前修订尚无执行结果，不能宣称测试通过。


## 2026-12-20 — Increment 1369: Parser token dispatch and AST mapping audit
- 对照 `lexer.Kind` 枚举与 Parser 分发逻辑，确认当前枚举范围为 `Illegal` 至 `Mark` 共 20 种。
- 复核既有 `TestParseObjectCoversEveryLexerKind`：按完整枚举范围迭代，每个 kind 必须有显式测试项；同时校验接受/拒绝、AST 类型、Executable、子节点数量、Token 保留以及 pos/depth 状态，并覆盖未知未来 kind。
- 进一步核对 malformed payload、BOS 对象类型、HomogeneousNumberArray 和 source position 测试，未发现可确认的缺失分支或生产缺陷；避免重复添加相同测试。
- 本增量只归档审计与计划，未修改生产代码，也未新增测试文件；下一项转向寻找不重复的语法一致性边界用例。
- CI #50593198339 仍为 pending/queued，Job 无步骤和日志；本轮没有测试执行结果，不宣称通过。
- 计划归档：`docs/plans/2026-12-20-parser-token-dispatch-audit-increment-1369.md`。


## 2026-12-20 — Increment 1370: nested dictionary rollback state regression
- 审查嵌套 Dictionary 发生错配闭合符时的失败回滚路径。既有测试已检查游标回到最外层 Dictionary 起始位置，但没有在该嵌套失败用例中直接断言深度也已完全释放。
- 在既有 `TestParseNestedDictionaryFailureRollsBackAndCachesError` 中补充首次失败后及缓存错误再次调用后的 `p.depth == 0` 断言，并保留原有 cursor 断言。
- 只修改 `parser/parser_test.go`，不修改生产代码、不新增测试文件。
- 计划归档：`docs/plans/2026-12-20-parser-nested-dictionary-rollback-increment-1370.md`。
- CI 配置 `.github/workflows/ci.yml` 的 push paths 过滤器不包含文档，因此本轮包含 Go 测试文件改动以触发新 CI。尚未获得运行结果，不宣称测试通过。


## 2026-12-20 — CI reconciliation for Increments 1368–1370
- 重新检查旧 CI #50593198339：状态已从 queued 更新为 completed/success。日志确认 gofmt、`go test ./...`、Lexer/Parser 100.0% statement coverage、`go test -race ./...`、Lexer Fuzz、Parser source Fuzz、Parser arbitrary-token Fuzz 和 `go vet ./...` 全部成功。
- 因此将 Increment 1368 的运行验收及 Increment 1369 对应源代码基线的 CI 验证更新为完成。
- Increment 1370 提交 `021241cbf7f61328dcdea313bf4dfde2d8ceca7a` 已触发 CI #50593791693，Job #156113240332 目前仍 queued；新增加的嵌套 Dictionary depth 断言尚未获得测试结果。
- 计划和状态文档据此更新，不将旧 CI 成功误记为新提交已通过。


## 2026-12-20 — Historical plan reconciliation for Increments 1367–1369
- 根据 CI #50593198339 的完整成功日志，回填 Increment 1367/1368 的最终验收：之前 W-rooted cycle 断言的失败已由 Increment 1368 修正，最终源代码提交 `8d1333d` 的普通测试、Race、Lexer/Parser 100.0% statement coverage、三组 Fuzz、gofmt 和 Vet 全部通过。
- 将 Increment 1369 的语法一致性审计标为完成：已完成全 Token Kind 分发和现有测试矩阵核对，没有发现可确认且不重复的缺口。
- 此次只修正历史计划/状态记录，未改动源码；Increment 1370 的独立 CI #50593791693 仍在运行，不受旧 CI 成功结果替代。


## 2026-12-20 — Increment 1370 CI acceptance
- CI #50593791693 / Job #156113240332 for source commit `021241c` completed with success.
- Logs and job steps confirm formatting, normal tests, Lexer/Parser statement coverage at 100.0%, Race, Lexer Fuzz, Parser source Fuzz, Parser arbitrary-token Fuzz and `go vet ./...` all passed.
- Increment 1370 is now fully validated; the nested Dictionary depth is zero after both the initial failure and cached repeated Parse.


## 2026-12-20 — Increment 1371: Resolver preflight atomicity audit
- 审查 `Parser.parse` 在配置 SystemNameResolver 时的无副作用预检：完整 Token 流校验后，先用不带 Resolver 的独立 Parser 完成语法与 BOS 展开检查，再进入真实 AST 物化。
- 核对已有测试对后续 BOS 根节点错误、嵌套 Array/Procedure/Dictionary、可达对象记录损坏、引用越界、展开预算超限、EOF framing 和未知 Token Kind 的覆盖。
- 现有回归已检查预检失败时 Resolver 调用次数为零、cursor/depth 回滚，以及缓存错误再次调用不产生副作用。
- 未发现可确认的新缺口，不重复添加测试，不修改生产代码；Parser 测试继续集中在 `parser/parser_test.go`。
- 复用 CI #50593791693 的成功结果：普通测试、gofmt、Lexer/Parser 100.0% statement coverage、Race、三组 Fuzz 和 Vet 均通过。
- 计划归档：`docs/plans/2026-12-20-parser-resolver-preflight-audit-increment-1371.md`。


## 2026-12-20 — Increment 1372 plan
- 对照 Adobe PLRM 第三版 §3.2，确认 Radix 数字的规范语义：无符号数值转换为具有相同二进制补码表示的整数对象。
- 现有用例覆盖全 1 → -1，但未明确覆盖有符号边界切换。计划在既有 lexer 数值测试表中补充 MaxInt64、MinInt64、-2 边界，以及直接 parseNumber 转换检查。
- 本增量不新增测试文件；先归档计划，再修改测试并跟踪完整 CI。
- 计划文件：`docs/plans/2026-12-20-postscript-radix-twos-complement-increment-1372.md`。


## 2026-12-20 — Increment 1372 implementation
- 在既有 `lexer/lexer_test.go` 的 Lexer 数值边界表与直接 `parseNumber` 表中补充 `16#7FFFFFFFFFFFFFFF` → MaxInt64、`16#8000000000000000` → MinInt64、`16#FFFFFFFFFFFFFFFE` → -2。
- 保留原有全 1 → -1 和超过 uint64 范围时报错用例；未修改生产代码、未增加测试文件。
- 源码测试提交：`db3c28d11b2bf5cb822300392d953aabdb96cbfa`。
- CI #50594430513 已创建但仍 queued；当前不宣称测试或完整 CI 已通过。


## 2026-12-20 — Increment 1373: ASCII85 zero-shorthand capacity fix
- 核对发现 ASCII85 的 `z` 缩写每个输入字符展开为 4 个零字节，而旧缓冲区容量只按普通五字符元组的 4/5 比率估算；既有双 `z` 用例因额外预留空间未暴露问题，连续更长的 `z` 序列可能触发目标缓冲区不足。
- 修复 `decodeASCII85Token`：统计 `z` 数量，每个额外预留 4 字节。
- 在既有 `lexer/lexer_test.go` 中增加三连 `z` 和十连 `z` 回归，不新增测试文件。
- 源码提交：`4c765f1db5360958e6ffaef8ceffd45d3c68f146`。
- Increment 1372 原 CI #50594430513 因后续源码提交触发 concurrency cancel-in-progress 而取消，测试步骤未执行；新的 CI #50594714560 将同时验证 radix 边界和本次修复，目前仍 queued。
- 计划归档：`docs/plans/2026-12-20-ascii85-zero-shorthand-capacity-increment-1373.md`。


## 2026-12-20 — Increment 1372/1373 combined CI result
- CI #50594714560 completed successfully for source commit `4c765f1db5360958e6ffaef8ceffd45d3c68f146`.
- All gates passed: `go test ./...`, gofmt, Lexer statement coverage 100.0%, Parser statement coverage 100.0%, `go test -race ./...`, FuzzLexerNeverPanics, FuzzParserNeverPanics, FuzzParserArbitraryTokenStreams and `go vet ./...`.
- Increment 1372 Radix signed-boundary tests and Increment 1373 ASCII85 zero-shorthand capacity fix are now fully validated.
- The docs-only status correction is committed separately; it does not alter the validated source commit.
- CI: https://github.com/jilieryuyi/go-PostScript/actions/runs/50594714560
