# Increment 5977 — integer-count copy operand-stack overflow

## Goal

Cover the integer-count `copy` capacity guard while an executable array literal is active.

## Changes

- Add `TestInterpreterArrayLiteralCopyReportsStackOverflow` to `vm/dictionary_literal_test.go`.
- Fill the bounded operand stack with an existing prefix, active array delimiter, five values, and the copy count.
- Request five copies, which requires four additional stack slots, and assert the PostScript `stackoverflow` classification.

## Validation

The test uses the parser and interpreter with an eight-entry operand stack. Local Go execution is pending.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralCopyReportsStackOverflow$' -count=1 -timeout=120s
```
