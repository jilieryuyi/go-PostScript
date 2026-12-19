# Parser EOF boundary fuzz fixture corrections — Increment 958

## Evidence

Runner Diagnostic #2518 checked the Parser fixture changes through commit `6d75b08`. Formatting passed, but Parser tests failed and Parser statement coverage measured 97.6% (Lexer 99.4%).

Concrete failures:
- `FuzzParserCompositeDelimiterBoundaryMatrix`: successful and mismatched-delimiter seeds report `EOF token must have zero-width span`; its shared token helper gives EOF a non-zero-width End position.
- The same matrix's truncated-composite mode omits EOF but expects parser traversal's unterminated-composite diagnostic. The parser's stream prevalidation rejects missing EOF before traversal.
- `FuzzParserNestedFailureStateConsistency`: failure modes for illegal token and mismatched closer omit the required terminal EOF, so prevalidation reports missing EOF before the intended nested error. Its deliberately truncated mode also expects traversal rather than prevalidation.
- The remaining log contains independent BOS graph, source-coordinate, and binary object metadata issues; defer those to later increments.

## Scope

- Continue directly on `main`.
- Fix only the two fuzz targets above in the existing `parser/parser_test.go`.
- Make EOF tokens zero-width in the delimiter-matrix helper.
- Append a valid EOF after nested illegal-token and mismatched-closer cases.
- Make the deliberately missing-EOF nested case assert the stream-prevalidation error and unchanged cursor.
- Keep Parser tests grouped in `parser/parser_test.go`; add no test files and do not weaken production validation.

## Checklist

- [x] Archive this plan before code changes.
- [x] Corrected delimiter-matrix EOF tokens to use zero-width spans and changed the deliberately truncated mode to expect prevalidation's missing-EOF error.
- [x] Added terminal EOF to nested illegal-token and mismatched-closer streams; changed the deliberately missing-EOF mode to expect prevalidation failure with cursor zero.
- [x] Recorded code commit `2c19cd6`; CI exposed a stale unused local in the adjacent unknown-token fuzz test, fixed separately in Increment 959 (`298f917`).
- [ ] Runner Diagnostic #2521 for the cleanup commit is still running; Go CI #2907 failed but its job log endpoint returned BlobNotFound, so exact failures remain unknown.

## Acceptance

- Both fuzz targets reach their intended parser branches.
- EOF tokens have zero-width spans.
- Missing EOF is reported by prevalidation, with cursor zero.
- All tests remain consolidated in the existing Parser test file.
- No production code behavior is changed.
