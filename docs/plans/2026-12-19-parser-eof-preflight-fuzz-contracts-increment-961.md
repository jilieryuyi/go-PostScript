# Parser EOF preflight fuzz contracts — Increment 961

## Evidence

Go CI #2908 / Runner Diagnostic #2522 checked the BOS fixture repairs:
- Formatting, Lexer grammar Fuzz, Parser source grammar Fuzz, arbitrary-token Fuzz, and Vet passed.
- Lexer coverage remains 99.4%; Parser coverage remains 97.6%.
- The two targeted BOS rollback/interleaving fixture groups are no longer among the reported Parser failures after Increment 960.
- Remaining concrete EOF-related Parser failures:
  - `FuzzParserCompositeDelimiterBoundaryMatrix`: its own token helper still gives EOF a non-zero-width span. The earlier helper edit landed in `FuzzParserSequentialCompositeSuccessContinuation`, not this function.
  - The delimiter matrix and `FuzzParserNestedFailureStateConsistency` missing-EOF cases expect zero position, but prevalidation reports the end position of the last token and leaves cursor zero.
  - `FuzzParserEOFBoundaryLayouts` and `FuzzParserTopLevelInvalidTokenIsolation` still expect the cursor to advance for malformed EOF layouts; prevalidation rejects before traversal.
  - `FuzzParserSequentialCompositeFailureIsolation` and `FuzzParserMixedCompositeNestingSuccess` contain non-zero-width EOF fixtures.
- Separate Parser failures remain in BOS cyclic graph parity, deep composite BOS levels, declared-root referenced-tail isolation, and many-root failure atomicity. VM tests and Race also fail independently.

## Scope

- Continue directly on `main`.
- Correct only EOF token spans and EOF prevalidation expectations in the existing `parser/parser_test.go`.
- Ensure EOF is zero-width in each selected fuzz helper.
- For missing/invalid EOF layouts, assert the prevalidation diagnostic position and cursor zero rather than traversal cursor movement.
- Keep all tests grouped in the existing Parser test file; no production code changes.

## Checklist

- [x] Archive this plan before implementation.
- [x] Corrected the EOF span helper in `FuzzParserCompositeDelimiterBoundaryMatrix`; EOF End now equals Start.
- [x] Aligned missing-EOF positions to the final token End in delimiter matrix and nested failure consistency fuzz.
- [x] Changed invalid EOF layout and top-level invalid EOF cursor expectations to prevalidation cursor zero.
- [x] Normalized EOF spans in sequential composite failure isolation, mixed-composite nesting success, and top-level invalid-token fixtures.
- [x] Recorded the first validation run and follow-up cursor correction in commit `2552c87`; Runner Diagnostic #2525 and Go CI #2911 are now running.

## Acceptance

- Every selected EOF token has identical Start and End positions.
- Missing or malformed EOF is rejected by prevalidation with cursor zero.
- The error position matches the final token's End position.
- No production parser behavior is changed.
