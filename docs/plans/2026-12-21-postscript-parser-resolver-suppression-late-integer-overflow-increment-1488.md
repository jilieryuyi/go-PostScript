# Increment 1488 — ParseSource resolver side-effect suppression on late decimal integer overflow

Date: 2026-12-21  
Branch: `main`  
Scope: Ensure a late ASCII decimal integer lexical overflow prevents all earlier BOS system-name resolver callbacks in the public source API.

## Evidence and rationale

- `ParseSourceWithMaxDepthAndSystemNameResolver` first calls `lexer.New(source).All()`; only after complete successful lexing does it construct a Parser and permit resolver callbacks.
- Existing Parser tests cover resolver suppression for parser/BOS preflight failures, and Increment 1487 covers oversized decimal integer overflow in ParseSource without a resolver.
- The cross-boundary guarantee is important: a valid BOS object sequence with an encoded system name can precede an ASCII decimal integer that overflows finite float64. The complete source must fail lexically before any resolver callback occurs, even though an earlier BOS token would otherwise be resolvable.
- No explicit regression currently combines a valid resolver-bearing BOS token with a later decimal integer overflow in the same ParseSource call.

## Goals

1. Construct a valid BOS source containing a resolvable encoded system-name object.
2. Append CRLF/comment trivia and a 401-digit decimal integer beyond finite float64 range.
3. Call `ParseSourceWithSystemNameResolver` with a counting resolver.
4. Assert nil Program, positioned numeric-range `*lexer.LexError`, and zero resolver calls.
5. Compare the error with `lexer.New(source).All()`.
6. Keep tests in existing `parser/parser_test.go`; no new test file and no production change unless a defect is reproduced.

## Checklist

- [x] Add the source-level resolver/late-overflow regression to parser/parser_test.go near existing ParseSource resolver tests.
- [x] Verify byte offset, CRLF-aware line/column, error type/message, nil Program, zero resolver side effects, and Lexer.All() diagnostic parity.
- [x] Complete hosted CI #3732 (run `50659925130`) including full tests, both 100% coverage gates, Race, all Fuzz targets, and Vet.
- [x] Record final CI run and source SHA in all development records.

## Guardrails

- Work directly on `main`.
- Keep Parser tests grouped in parser/parser_test.go.
- No production changes unless the regression reproduces a defect.
- Do not claim completion until the full hosted workflow succeeds.


### Implementation update
- Added `TestParseSourceWithSystemNameResolverSkipsCallbacksOnLateDecimalIntegerOverflow` to `parser/parser_test.go`.
- The source contains a valid BOS array with a resolvable Type 3 system name, followed by CRLF/comment trivia and a 401-digit decimal integer that overflows finite float64.
- Verified ParseSourceWithSystemNameResolver returns nil Program, the exact positioned numeric-range `*lexer.LexError`, parity with Lexer.All(), and zero resolver callbacks.
- CI #3731 (run `50659868642`) reported an extra blank line before the new test; corrected in commit `6ee514fdab21a9058ff5a5ddb782f742fed41fc6`.
- CI #3732 (run `50659925130`) is queued/in progress; full validation pending.


### CI-driven fixture correction
- CI #3731 (run `50659868642`) showed the initial BOS fixture was malformed: its array descriptor referenced a range outside the sequence. The race test log exposed the exact error before reaching the late integer overflow.
- CI #3731 also detected one extra blank line; both issues were addressed in subsequent source commits.
- CI #3732 (run `50659925130`) passed gofmt but failed the full tests and Race on the same malformed fixture; the run is superseded by the corrected fixture commit.
- Rebuilt the BOS prefix using the complete four-name valid fixture pattern from the existing passing `TestParseSourceWithSystemNameResolverHandlesBOSHitAndMiss` regression. Corrected source commit: `2a12f081fcbbdc15078080667a0af9484d692e77`.
- CI #3733 (run `50660095862`) is the validation run for the corrected source; final result pending.


## Completion
- Added `TestParseSourceWithSystemNameResolverSkipsCallbacksOnLateDecimalIntegerOverflow` to `parser/parser_test.go`.
- Constructed a valid BOS array with four name records, including resolver-addressable Type 3 names, followed by CRLF/comment trivia and a 401-digit decimal integer overflow.
- Verified ParseSourceWithSystemNameResolver returns nil Program, exact positioned numeric-range `*lexer.LexError`, parity with Lexer.All(), and zero resolver callbacks.
- CI #3731 identified formatting and an invalid initial BOS fixture; CI #3732 confirmed the malformed fixture failure. Both were diagnosed from hosted logs and corrected.
- Final CI #3733 (run `50660095862`) passed all 20 workflow steps on exact source SHA `2a12f081fcbbdc15078080667a0af9484d692e77`: gofmt, full tests, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- No production code changes and no new test files.
