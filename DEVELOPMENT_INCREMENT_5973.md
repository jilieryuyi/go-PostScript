# Increment 5973 — include the array delimiter in negative roll

## Changes

- Correct the negative-roll regression input from `6 -1 roll` to `7 -1 roll`, ensuring the selected range contains the original array mark and all six integer operands.
- Assert that the moved delimiter is now the top operand, followed by integers `6, 5, 4, 3, 2, 1`, with the pre-existing `41` preserved at the bottom.
- Update the prior increment notes to explain why the original six-element roll never selected the delimiter.

## Validation

The user-provided log confirmed the earlier test failed because the operand count was seven rather than the incorrectly expected eight. This correction has not yet been run locally.

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralNegativeRollCannotMoveDelimiterSilently$' -count=1 -timeout=120s
```
