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
- [ ] Verify exactly one nil-SyntaxError Error() regression test remains.
- [ ] Recheck Actions; do not claim tests pass without execution output.
- [ ] Continue Parser statement/branch coverage audit in a separate increment.

## Acceptance criteria
- Preserve `TestNilSyntaxErrorErrorMethodIsSafe`.
- Remove redundant `TestSyntaxErrorNilReceiver`.
- No new test file.
- Keep all changes on `main`.
