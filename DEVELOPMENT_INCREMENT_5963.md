# Increment 5963 — isolate cleartomark from bracket-array delimiters

## Goal

Verify that `cleartomark` targets the nearest explicit PostScript mark inside a source-level bracket array without consuming the array literal's own delimiter.

## Changes

- Add a regression using `41 [ 1 mark 2 cleartomark 7 ]`.
- Verify `cleartomark` removes the explicit inner mark and the value above it, while preserving the array delimiter.
- Verify the completed array contains only `[1, 7]` and the caller's pre-existing operand remains unchanged.

## Validation

Local Go execution is pending. The regression is committed as executable coverage; no test pass is claimed.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralCleartomarkTargetsExplicitInnerMark$' -count=1 -timeout=120s
```
