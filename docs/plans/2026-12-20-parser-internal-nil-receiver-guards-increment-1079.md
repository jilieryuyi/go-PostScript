# Increment 1079 — Internal Parser nil-receiver guard coverage

Date: 2026-12-20
Branch: `main`

## Goal
Cover defensive nil-receiver branches on internal Parser entry points without duplicating the existing public `Parse` and `parse` nil-receiver tests.

## Findings
- Existing tests `TestParseNilReceiverReturnsSyntaxError` and `TestParseInternalNilParserReturnsSyntaxError` cover `Parse` and `parse`.
- Source review confirms separate nil guards in `parseObject`, `parseComposite`, and `parseDictionary`.
- Search of the existing parser test file found no direct nil-receiver tests for those three entry points.
- These guards are defensive internal contracts; no production behavior change is currently indicated.

## Tasks
- [x] Verify existing nil-receiver test coverage and inspect the three internal guards.
- [x] Archive this plan before editing tests.
- [x] Add one focused test covering all three internal methods with a nil `*Parser`.
- [x] Assert zero-value node, `*SyntaxError`, message `nil parser`, and zero source position.
- [x] Keep the test in existing `parser/parser_test.go`; do not add a new test file.
- [x] Update project plan/status/log and this increment.
- [x] Inspect Actions: Go CI run 50525511094 pending with no jobs; diagnostic validation job 155900143370 queued with no logs.

## Acceptance criteria
Each internal method safely returns a `*SyntaxError` for a nil receiver without panic. Existing public/internal nil parser tests remain unchanged.


## Implementation
- Test commit: `36124cc7967139f698b0e6b052fefeda4b2f1c32`; assertion portability correction: `1fdac7a77e4670a3796b281cb16c10f569f712f3`.
- Added `TestParserInternalEntryPointsRejectNilReceiver`, table-driven over `parseObject`, `parseComposite`, and `parseDictionary`.
- No production changes. Test execution remains unverified until a runner produces logs.


## CI observation
- Go CI run 50525511094: pending; no jobs are currently reported.
- Runner Diagnostic run 50525511207: validation job 155900143370 is queued; no logs are available.
- Go CI: https://github.com/jilieryuyi/go-PostScript/actions/runs/50525511094
- Runner Diagnostic: https://github.com/jilieryuyi/go-PostScript/actions/runs/50525511207
