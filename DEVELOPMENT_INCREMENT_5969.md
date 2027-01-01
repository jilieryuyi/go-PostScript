# Increment 5969 — verify dup copies an array delimiter

## Goal

Exercise a second legal way to copy the array-literal delimiter as an ordinary operand value, independently of the existing `index` regression.

## Changes

- Add `TestInterpreterArrayLiteralDupCanCopyDelimiterAsValue` using `41 [ dup 1 ]`, which duplicates the delimiter in place before appending a second array element.
- Verify that `dup` copies the delimiter, the original delimiter still closes the literal, and the copied mark remains the first runtime-array element.
- Verify the following integer element and preservation of the pre-existing operand prefix.

## Validation

Local Go execution is pending. No pass is claimed.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralDupCanCopyDelimiterAsValue$' -count=1 -timeout=120s
```
