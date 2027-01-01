# Increment 5966 — verify pop semantics at bracket-array boundaries

## Goal

Verify that bracket-array delimiters are ordinary operand-stack marks: `pop` can consume the delimiter (causing array completion to fail), while `pop` applied to an evaluated element leaves the delimiter intact.

## Changes

- Add a regression for `41 [ pop ]`. It must report `ErrUnmatchedMark` and preserve the caller's pre-existing operand.
- Add a companion regression for `41 [ 1 pop ]`. It must successfully construct an empty array and preserve the caller's pre-existing operand.
- Keep both cases in `vm/dictionary_literal_test.go` beside nested-array and explicit-mark boundary tests.

## Validation

Local Go execution is pending. These tests are committed as executable regression coverage; no pass is claimed.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^(TestInterpreterArrayLiteralPopCannotConsumeItsDelimiter|TestInterpreterArrayLiteralPopRemovesElementNotDelimiter)$' -count=1 -timeout=120s
```
