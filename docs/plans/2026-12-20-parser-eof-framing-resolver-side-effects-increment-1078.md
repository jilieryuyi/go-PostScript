# Increment 1078 — EOF framing preflight suppresses resolver side effects

Date: 2026-12-20
Branch: `main`

## Goal
Strengthen Parser regression coverage so malformed EOF framing never invokes caller-provided system-name resolver callbacks.

## Findings
- Current main head before this increment: `d108c356d66e8bbc273766bdeb8cb9b955d1b6b4`.
- Existing coverage verifies that a missing EOF prevents resolver callbacks.
- Existing duplicate-EOF and trailing-token tests verify syntax errors and cursor stability, but do not explicitly assert that an earlier EncodedName resolver callback is suppressed.
- `validateTokenStreamSourceOrder` scans for EOF framing before token validation and before parsing; this behavior is externally observable through resolver call counts.

## Tasks
- [x] Inspect existing EOF framing and resolver-preflight tests to avoid duplicating their assertions.
- [x] Archive this plan before editing tests.
- [x] Add table-driven cases for duplicate EOF and tokens after EOF, with an EncodedName before the malformed framing.
- [x] Assert SyntaxError precedence, zero resolver calls, and unchanged parser cursor/depth.
- [x] Keep tests in existing `parser/parser_test.go`; add no test file.
- [x] Update project plan/status/log and this increment with completion state.
- [x] Inspect Actions: Go CI run 50525263151 is pending without jobs; diagnostic validation job 155899372942 is queued without logs.

## Acceptance criteria
- Both malformed framing cases return the expected EOF framing SyntaxError.
- Resolver callback count remains zero in both cases.
- Parser cursor and nesting depth remain unchanged.
- No production change unless the regression test demonstrates a real implementation defect.


## Implementation
- Test commit: `edfec9f9db39410c771f68814ca7bead8466568d`.
- Added `TestParseMalformedEOFFramingSuppressesResolverSideEffects` with duplicate-EOF and trailing-token cases.
- Each case asserts the first EOF framing error, zero resolver calls (including after cached Parse), and unchanged parser cursor/depth.
- No production code changed. CI execution is not yet confirmed.


## CI observation
- Go CI run 50525263151: pending; no jobs are currently reported.
- Runner Diagnostic run 50525263190: validation job 155899372942 is queued; no logs are available.
- Go CI: https://github.com/jilieryuyi/go-PostScript/actions/runs/50525263151
- Runner Diagnostic: https://github.com/jilieryuyi/go-PostScript/actions/runs/50525263190
