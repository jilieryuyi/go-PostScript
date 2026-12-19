# Nested composite fuzz synthetic opener spans and EOF cursor expectations — Increment 956

## Evidence

CI #2513 (commit `87b7acd`) confirms Increment 955 fixed the nested EOF/mismatched-closer token spans, adjacent composite coordinate order, configured-depth close order, failure-rollback EOF coordinates, and negative-reference diagnostic. Remaining Parser failures:
- Five nested-composite fuzz families still construct the initial ArrayStart/ArrayEnd tokens without End positions, so source-span preflight rejects the stream before the intended nested error/payload branch.
- `FuzzParserEOFBoundaryRollback` initializes expected cursor position to 1 even when missing/non-final EOF is rejected during structural preflight before parsing; the expected cursor should be 0.

## Scope

- Add zero-width End positions to the shared synthetic ArrayStart/ArrayEnd opener/closer fixture literals in existing nested-composite fuzz tests.
- Set the EOF boundary rollback default expected cursor to 0; retain the already corrected non-final EOF branch.
- Edit only `parser/parser_test.go`.

## Checklist

- [x] Inspect CI #2513 and confirm the prior Increment 955 failures are absent.
- [x] Archive plan before implementation.
- [x] Added zero-width End spans to all five repeated initial ArrayStart/ArrayEnd fixture pairs across the nested-composite fuzz families.
- [x] Changed the missing/non-final EOF boundary rollback default cursor expectation to 0, matching structural preflight behavior.
- [x] Updated development plan/status/log; CI is triggered by the new Parser test commit.

## Acceptance

Nested-composite fuzz tests reach their intended mismatched-closer, EOF, and invalid-payload branches; preflight rejection leaves cursor/depth at 0/0.
