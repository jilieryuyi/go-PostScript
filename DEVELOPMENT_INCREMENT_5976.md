# Increment 5976 — reject invalid integer-count copy inside array literals

## Goal

Exercise the integer-count `copy` range boundaries while an executable array-literal delimiter is active.

## Changes

- Add `TestInterpreterArrayLiteralCopyRejectsInvalidCounts` to `vm/dictionary_literal_test.go`.
- Cover a negative count and a count larger than the available operand values.
- Assert both failures retain the PostScript `rangecheck` classification.

## Validation

The cases execute through the PostScript parser and interpreter with an active array literal; they do not call the operator directly.

Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralCopyRejectsInvalidCounts$' -count=1 -timeout=120s
```
