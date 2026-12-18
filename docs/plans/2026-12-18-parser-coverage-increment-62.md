# Parser Coverage Increment 62 — consolidate default-depth regression coverage

Date: 2026-12-18

## Goal

Keep default-depth coverage behavior-focused and avoid duplicate constructor-only tests.

## Changes

- Extended the existing TestNewWithMaxDepthNonPositiveUsesDefaultLimit matrix to include -256 alongside 0 and -1. The test verifies both the accepted 256-level boundary and rejection beyond the default limit.
- Also extended TestParseDefaultDepthForNonPositiveLimit to exercise -256 in its end-to-end constructor fallback check.
- Removed the two redundant tests added in increment 61; the existing behavioral test already exercises the fallback through actual parsing.
- No production code changes and no new test files.

## Completion

- [x] Audit increment 61 against existing tests and identify overlap.
- [x] Consolidate the negative-depth case into the existing behavioral boundary test.
- [x] Remove duplicate constructor-only assertions.
- [ ] Run Parser tests and collect a real coverprofile.
- [ ] Confirm coverage impact from the actual report.

Go test execution and coverage remain unverified. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.
