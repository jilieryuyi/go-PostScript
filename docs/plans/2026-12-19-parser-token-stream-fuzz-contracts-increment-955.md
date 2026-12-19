# Parser token-stream fuzz fixture source spans and preflight cursor contracts — Increment 955

## Evidence

CI #2510/#2512 (pre- and post-CRLF fix) exposes several deterministic Parser test-fixture issues:
- Nested EOF and mismatched-closer fuzz fixtures omit End on their initial integer token.
- Adjacent-composite fixture assigns a lower source column to each next composite despite higher byte offsets.
- Configured-depth fixture appends closing delimiters inner-to-outer with offsets derived from descending nesting indices.
- Failure-rollback fixture gives the final EOF a same-line column delta inconsistent with its byte offset.
- EOF boundary/cardinality tests expect cursor advancement even though token-stream structural preflight rejects non-final EOF before parsing begins.
- Malformed graph negative-offset case expects a dedicated negative-reference diagnostic, but current preflight checks Length metadata first and reports the range error once Length is valid.

## Scope

- Correct synthetic token End spans and monotonic source coordinates in the existing fuzz fixtures.
- Correct cursor expectations for preflight rejection of non-final EOF.
- Align the negative-offset case's expected diagnostic with current metadata/range validation order.
- Keep all tests in existing `parser/parser_test.go`; no new files and no production change.

## Checklist

- [x] Inspect CI #2510/#2512 and locate source-span/cursor expectation defects.
- [x] Archive plan before implementation.
- [x] Added zero-width End positions to the initial integer fixtures; corrected adjacent-composite columns, configured-depth closing-token offsets, and failure-rollback EOF coordinates.
- [x] Updated non-final EOF cursor expectations to reflect preflight rejection before parsing; aligned negative-offset case with the actual range-validation diagnostic.
- [x] Updated development plan/status/log; CI is triggered by the new Parser test commit.

## Acceptance

Fuzz fixtures pass structural preflight and reach the intended parser branches; source positions remain monotonic and strict validation remains unchanged.
