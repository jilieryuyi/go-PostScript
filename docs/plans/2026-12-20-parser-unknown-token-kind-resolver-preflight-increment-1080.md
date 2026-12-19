# Increment 1080 — Unknown token kind resolver preflight contract

Date: 2026-12-20
Branch: `main`

## Goal
Lock down the contract that an unknown externally supplied lexer token kind is rejected during whole-stream preflight before any earlier EncodedName can invoke the caller-provided resolver.

## Findings
- `validateTokenStreamSourceOrder` invokes `validateTokenKind` for every token before `parseTokens`.
- Existing tests cover unknown-kind syntax errors and resolver suppression for malformed atom/structural/homogeneous-array payloads.
- No focused test combines a valid EncodedName before an unknown token kind and asserts zero resolver callbacks.
- No production change is expected unless the regression test exposes a defect.

## Tasks
- [x] Inspect token-kind preflight and existing unknown-kind / resolver-side-effect tests.
- [x] Archive this plan before test edits.
- [x] Add a focused test with EncodedName followed by unknown token kind and EOF.
- [x] Assert exact SyntaxError message and position, zero resolver calls, parser state rollback, and cached-error stability.
- [x] Keep the test in existing `parser/parser_test.go`; no new test file.
- [x] Update development plan/status/log and this increment.
- [x] Inspect Actions: Go CI run 50525748219 is pending without jobs; diagnostic validation job 155900884937 is queued without logs.

## Acceptance criteria
Unknown token kinds are rejected before resolver invocation, with exact error location, no cursor/depth mutation, and stable cached error on repeated Parse.


## Implementation
- Test commit: `398142ec885319d6cc10addf115efa66c94ab7c5`.
- Added `TestParseUnknownTokenKindPreflightPreventsEarlierResolverSideEffects` to the existing parser test file.
- The test verifies exact error text/position, zero resolver calls, cursor/depth rollback, and repeated-Parse error caching.
- No production code changed; the current full-stream preflight already enforces the contract.


## CI observation
- Go CI run 50525748219: pending; no jobs are currently reported.
- Runner Diagnostic run 50525748241: validation job 155900884937 is queued; no logs are available.
- Go CI: https://github.com/jilieryuyi/go-PostScript/actions/runs/50525748219
- Runner Diagnostic: https://github.com/jilieryuyi/go-PostScript/actions/runs/50525748241
