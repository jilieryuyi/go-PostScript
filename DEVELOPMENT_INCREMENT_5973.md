# Increment 5973 — include the array delimiter in negative roll

## Changes

- Correct the negative-roll regression input from `6 -1 roll` to `7 -1 roll`, ensuring the selected range contains the original array mark and all six integer operands.
- Assert that the moved delimiter is now the top operand, followed by integers `6, 5, 4, 3, 2, 1`, with the pre-existing `41` preserved at the bottom.
- Update the prior increment notes to explain why the original six-element roll never selected the delimiter.

## Validation

The latest user-provided `debug.log` confirms the corrected negative-roll regression passed (`ok github.com/jilieryuyi/go-PostScript/vm 2.829s`).

**Status: VERIFIED.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralNegativeRollCannotMoveDelimiterSilently$' -count=1 -timeout=120s
```
