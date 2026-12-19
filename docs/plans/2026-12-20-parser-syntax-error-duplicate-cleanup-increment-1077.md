# Increment 1077 — Remove duplicate SyntaxError nil-receiver test

Date: 2026-12-20
Branch: `main`

## Goal
Remove redundant Parser test coverage introduced by increment 1075 while retaining the pre-existing nil-receiver regression test.

## Findings
- Current main head before this increment: `f07c35e07e309350261ccfb942d1264aaffe8816`.
- `parser/parser_test.go` already contains `TestNilSyntaxErrorErrorMethodIsSafe`.
- That test and increment 1075's `TestSyntaxErrorNilReceiver` both assert that a nil `*SyntaxError` returns exactly `parser: <nil>`.
- The additional test adds no distinct coverage and should be removed; the original test remains authoritative.
- Go CI run #3175 (`50524840049`) has a queued test job; Runner Diagnostic #2789 (`50524839986`) also remains queued. No test logs are available.

## Tasks
- [x] Inspect both test bodies and confirm identical branch/expected value coverage.
- [x] Archive this plan before changing source.
- [x] Remove only the redundant `TestSyntaxErrorNilReceiver` declaration.
- [x] Correct increment 1075 plan and project status/log to record the test as pre-existing duplicate coverage.
- [x] Verify exactly one nil-SyntaxError Error() regression test remains.
- [x] Recheck Actions: Go CI run 50525013431 has no jobs; diagnostic job 155898579893 remains queued without logs.
- [x] Continue Parser statement/branch coverage audit: reviewed dispatch, composite/dictionary paths, and token-stream preflight; no additional production defect established in this pass.

## Acceptance criteria
- Preserve `TestNilSyntaxErrorErrorMethodIsSafe`.
- Remove redundant `TestSyntaxErrorNilReceiver`.
- No new test file.
- Keep all changes on `main`.


## Verification after cleanup
- Exactly one `TestNilSyntaxErrorErrorMethodIsSafe` declaration remains.
- No `TestSyntaxErrorNilReceiver` declaration remains.
- Go CI run 50525013431: pending, no jobs reported.
- Runner Diagnostic run 50525013482: validation job queued, no logs.
- Go CI: https://github.com/jilieryuyi/go-PostScript/actions/runs/50525013431
- Runner Diagnostic: https://github.com/jilieryuyi/go-PostScript/actions/runs/50525013482
