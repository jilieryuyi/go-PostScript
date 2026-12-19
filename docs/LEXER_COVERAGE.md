# Lexer Coverage Tracking

Branch: `main`
Goal: 100.0% statement coverage for the `lexer` package, independently measured with `go tool cover`.

## Current evidence

- Coverage gate: root `coverage.sh` runs the full Go suite and then independently measures Lexer and Parser package coverage.
- Increment 174 added a 620-case BOS fixed-point scale matrix in `lexer/lexer_test.go`.
- Increment 182 extends the existing binary-token error recovery matrix with a Type 149 homogeneous-array reserved-representation case and verifies deterministic cursor recovery.
- Tests remain consolidated in `lexer/lexer_test.go`; no additional Lexer test file was created.

## Acceptance state

- [ ] Run `go test ./lexer`.
- [ ] Generate the Lexer coverprofile and inspect `go tool cover -func` output.
- [ ] Reach and record 100.0% Lexer statement coverage.
- [ ] Run `go test ./...`, Race, Fuzz, and Vet.

**Status:** 100.0% coverage is not measured or accepted. Increment 182 is source-written but execution-unverified. CI Runner failures without Go command logs are not treated as test failures or passes.


## Increment 219 — Unexpected closing delimiter recovery

- [x] 新增 `TestLexUnexpectedClosingDelimiterRecovery`，覆盖独立 `>` 与 `)` 报错后恢复扫描、字节位置及稳定 EOF。
- [x] 修复 `Lexer.Next`：单独的 `>` 和 `)` 产生错误前消费当前字节，避免连续调用 `Next` 永久停留在同一错误字符。
- [x] `>>` 字典结束符保持原有优先识别与行为。
- [ ] 本地 gofmt、`go test ./lexer`、全量测试及 Lexer 覆盖率：尚未执行，未验证。


## Increment 220 — Truncated octal string escape EOF

- [x] 新增 `TestLexTruncatedOctalStringEscapesReachStableEOF`，覆盖字符串在一个、两个、三个八进制数字后直接到达 EOF。
- [x] 检查未终止字符串错误定位到开括号、输入完整消费、EOF 字节位置及重复 EOF 稳定性。
- [x] 未修改生产代码；现有 `scanString` 路径满足该 EOF 行为。
- [ ] 本地 gofmt、`go test ./lexer`、全量测试和覆盖率：尚未执行，未验证。


## Increment 221 — All-byte string escapes

- [x] 新增 `TestLexStringEscapesEveryFollowingByte`，遍历反斜杠后所有 256 种字节。
- [x] 覆盖命名控制转义、CR/LF 续行、八进制单数字转义及其他字节原样透传。
- [x] 检查解码字节、原始 token 文本、起始位置和结束位置。
- [ ] 本地 gofmt、定向测试、全量测试和 `go tool cover`：尚未执行，未验证。


## Increment 222 — Token-kind stringification

- [x] Added `TestKindStringCoversDeclaredAndUnknownKinds` to the existing `lexer/lexer_test.go`.
- [x] Covers all 20 declared token kinds and an unknown `Kind(255)` fallback.
- [x] No production-code change and no new test file.
- [ ] gofmt, focused tests, full tests, and `go tool cover`: not executed; coverage remains unmeasured.


### Increment 222 — CI diagnostics

- Go CI Run 50325570393 / Job 155239434203 and Runner Diagnostic Run 50325570239 / Job 155239426320 completed with failure; the Jobs API returned empty step arrays and no actionable step logs.
- The CI result is inconclusive for test correctness. Local execution and the 100.0% coverage target remain unverified.


## Increment 223 — Complete byte-classifier domain

- [x] Added `TestLexerByteClassifiersCoverEveryByte` to the existing `lexer/lexer_test.go`.
- [x] Exhaustively checks `isWhite` and `isDelimiterOrSpace` for all 256 byte values against the PostScript whitespace and delimiter sets.
- [x] Explicitly verifies that non-ASCII bytes are not accidentally classified as whitespace or delimiters.
- [x] No production-code change and no new test file.
- [ ] gofmt, focused/full tests, and `go tool cover`: not executed; coverage remains unmeasured.


### Increment 223 — CI diagnostics

- Go CI Run 50325895825 / Job 155240589462 and Runner Diagnostic Run 50325895601 / Job 155240567967 failed with empty step arrays and no actionable logs.
- Test correctness and coverage remain unverified; this infrastructure-level ambiguity does not block subsequent increments.


## Increment 224 — Opaque advancement and segmented CRLF

- [x] Restored the missing `Lexer.advanceOpaque` implementation used by binary payload reads and `advanceN`.
- [x] Added bounded consumption and cross-segment CRLF state handling through `pendingCR`.
- [x] Added `TestAdvanceOpaqueMatchesEverySegmentation`: exhaustive source sequences over {ordinary, CR, LF} through length five and every possible segmentation.
- [x] Added `TestAdvanceOpaqueBoundsAndNoOpCases` for negative, zero, oversized, EOF, and nil-receiver cases.
- [x] Tests remain in the existing `lexer/lexer_test.go`; no extra test file.
- [ ] gofmt, focused/full tests, and `go tool cover`: not executed; coverage remains unmeasured.


### Increment 224 — CI diagnostics

- Go CI Run 50326254908 / Job 155241813318 and Runner Diagnostic Run 50326254770 / Job 155241811508 failed with empty step arrays and no actionable logs.
- Local test execution and coverage remain unverified; the missing production helper was restored, but no coverage percentage or passing test result is claimed.


## Increment 225 — Binary token truncation matrix

- [x] Added `TestLexBinaryTokensRejectEveryProperPrefix`.
- [x] Validates complete fixtures and every non-empty proper prefix for 14 encodings: primitive integers/reals/booleans, fixed-point, short/long strings, encoded system names, homogeneous arrays, and all four normal BOS token variants.
- [x] Requires every truncated prefix to return `*LexError` at the binary token's start position.
- [x] Kept coverage in `lexer/lexer_test.go`; no extra test file and no production code change.
- [ ] gofmt, focused/full tests, and coverage remain unexecuted; no coverage percentage is claimed.


### Increment 225 — CI diagnostics

- Go CI Run 50326643262 / Job 155243187453 and Runner Diagnostic Run 50326643184 / Job 155243185820 failed with empty step arrays and no actionable logs.
- Local execution and coverage remain unverified; no passing test result or coverage percentage is claimed.


## Increment 226 — BOS extended top-level count boundaries

- [x] Added `TestLexBinaryObjectSequenceExtendedHeaderTopLevelCountBoundaries`.
- [x] Exercises the first extended count above the normal-header maximum (256) and the uint16 maximum (65535).
- [x] Verifies decoded top-level count, object count, total byte length, first/last integer values, token end offset, and EOF offset.
- [x] Tests remain in `lexer/lexer_test.go`; no new test file.
- [ ] gofmt, focused/full tests, and coverage have not been executed; coverage remains unmeasured.


### Increment 226 — CI diagnostics

- Go CI Run 50327001342 / Job 155244466172 and Runner Diagnostic Run 50327001385 / Job 155244465242 failed with empty step arrays and no actionable logs.
- Local execution and coverage remain unverified; no passing test result or coverage percentage is claimed.


## Increment 227 — BOS exhaustive array-reference range matrix

- [x] Added `TestLexBOSArrayReferenceExhaustiveSmallRangeMatrix`.
- [x] Enumerates start and length values from 0 through 7 against a five-record region (256 combinations across four BOS encodings).
- [x] Confirms non-empty half-open ranges are accepted exactly when they remain within the record region.
- [x] Confirms empty arrays retain their specified ignored-offset behavior.
- [x] Confirms out-of-range cases return a BOS-positioned `*LexError`.
- [x] Tests remain in `lexer/lexer_test.go`; no new test file.
- [ ] Local gofmt, test execution, and coverage remain unverified.


### Increment 227 — CI diagnostics

- Go CI Run 50327359087 / Job 155245671953 and Runner Diagnostic Run 50327359225 / Job 155245671447 failed with empty step arrays and no actionable logs.
- Local execution and coverage remain unverified; no passing test result or coverage percentage is claimed.


## Increment 228 — BOS string/name payload range layouts

- [x] Added `TestLexBOSStringAndNamePayloadRangeLayouts`.
- [x] Covers partially overlapping ranges, adjacent ranges, reverse offset order, an internal payload gap, and mixed name/string ranges.
- [x] Runs all five layouts across BOS token types 128–131 and checks exact decoded slices, record count, and token end offset.
- [x] Tests remain in `lexer/lexer_test.go`; no new test file.
- [ ] Local gofmt, tests, and coverage remain unverified.


### Increment 228 — CI diagnostics

- Go CI Run 50327744504 / Job 155246996578 and Runner Diagnostic Run 50327744459 / Job 155246995944 failed with empty step arrays and no actionable logs.
- Local execution and coverage remain unverified; no passing test result or coverage percentage is claimed.


## Increment 229 — BOS maximum String/Name lengths

- [x] Added `TestLexBOSExtremeStringAndNameLengthBoundaries`.
- [x] Tests maximum String length 65535 and maximum positive signed Name length 32767.
- [x] For both types, checks exact-fit payload acceptance and one-byte-short rejection.
- [x] Covers BOS token types 128–131 and verifies decoded byte lengths, content, token boundary, and BOS-positioned errors.
- [x] Tests remain in `lexer/lexer_test.go`; no new test file.
- [ ] Local gofmt, tests, and coverage remain unverified.


### Increment 229 — CI diagnostics

- Go CI Run 50328100394 / Job 155248239426 and Runner Diagnostic Run 50328100452 / Job 155248239894 failed with empty step arrays and no actionable logs.
- Local execution and coverage remain unverified; no passing test result or coverage percentage is claimed.


## Increment 230 — BOS system-name resolver outcome matrix

- [x] Added `TestLexBOSSystemNameResolverEmptySuccessAndFailureMatrix`.
- [x] Distinguishes a valid empty resolved name (`"", true`) from an unresolved result (`"must-not-be-accepted", false`).
- [x] Crosses Type 3 / Type 6, executable attribute on/off, and BOS token types 128–131.
- [x] Verifies the full unsigned 32-bit index, stored object metadata/value, and BOS-start error position.
- [x] Tests remain in `lexer/lexer_test.go`; no new test file.
- [ ] Local gofmt, tests, and coverage remain unverified.


### Increment 230 — CI diagnostics

- Go CI Run 50328430501 / Job 155249382813 and Runner Diagnostic Run 50328430477 / Job 155249381639 failed with empty step arrays and no actionable logs.
- Local execution and coverage remain unverified; no passing test result or coverage percentage is claimed.


## Increment 231 — repeated BOS system-name resolution

- [x] Added `TestLexBOSRepeatedSystemNameResolutionIsPerObject`.
- [x] Two BOS records (Type 3 and Type 6) reference the same unsigned system-name index.
- [x] Confirms the resolver is called once per object occurrence and each returned value is assigned to its corresponding object.
- [x] Runs across token types 128–131 and checks the following PostScript name token's exact byte offsets plus EOF.
- [x] Tests remain in `lexer/lexer_test.go`; no new test file.
- [ ] Local gofmt, tests, and coverage remain unverified.


### Increment 231 — CI diagnostics

- Go CI Run 50328739937 / Job 155250478324 and Runner Diagnostic Run 50328739755 / Job 155250476526 failed with empty step arrays and no actionable logs.
- Local execution and coverage remain unverified; no passing test result or coverage percentage is claimed.

## Increment 232 — PLRM system-name table domain audit
- [x] Confirmed existing `TestPLRMSystemNameTableExhaustiveAssignedRanges` covers all indices 0..480, the unassigned 226..255 range, non-empty resolved names, and out-of-domain 481 / MaxUint32.
- [x] Confirmed `TestPLRMSystemNameTableIndices` checks `cvs` at both indices 48 and 49.
- [x] No duplicate test was added; test files remain consolidated in `lexer/lexer_test.go`.
- [ ] Runtime test execution and coverage measurement remain unverified.

### Increment 232 — CI diagnostics
- Go CI Run 50328739937 / Job 155250478324 and Runner Diagnostic Run 50328739755 / Job 155250476526 failed with `logs_url: null` and `steps: null`.
- This is not evidence of a test assertion failure. Local execution and coverage remain unverified; CI failure does not block further development.


## Increment 233 — exhaustive radix digit boundaries
- [x] Added `TestLexEveryRadixDigitBoundary` for all supported bases 2..36.
- [x] Verifies zero and maximum valid digit values, first invalid digit for each base (including radix-36 non-digit rejection), and uppercase alphabetic digits.
- [x] Confirms invalid radix-like spellings are tokenized as names rather than numeric values.
- [x] Tests remain consolidated in `lexer/lexer_test.go`; no new test file.
- [ ] Runtime tests and coverage measurement remain unverified; no pass or coverage percentage claimed.


## Increment 234 — complete radix digit-value matrix
- [x] Added `TestLexEveryLegalRadixDigitValue` for all legal digit values across bases 2..36 (665 base/digit combinations).
- [x] Checks exact parsed values, uppercase alphabetic digit equivalence, and two-digit positional accumulation in every base.
- [x] Reuses `lexer/lexer_test.go`; no additional test file.
- [ ] Runtime test and coverage execution remain unverified; no coverage percentage claimed.
