# Increment 5972 — correct negative roll stack assertions

## Finding

Reviewing the user-provided test log showed it only executed the earlier positive-roll regression; it did not execute Increment 5971. Independently reviewing the negative-roll operator's rotation showed that the original Increment 5971 assertion incorrectly omitted one integer operand and placed the displaced mark one slot too early.

## Correction

- Correct the expected remaining operand stack length from seven to eight.
- Assert the complete top-to-bottom rotated values `1, 6, 5, 4, 3, 2`.
- Assert the displaced array delimiter at depth six and the original prefix `41` at depth seven.
- Keep Increment 5971 explicitly pending until its focused test is run locally.

## Validation

Local Go execution is pending. No pass is claimed.

**Status: ASSERTION CORRECTED / LOCAL VALIDATION PENDING.**

Focused command:

```bash
go test ./vm -run '^TestInterpreterArrayLiteralNegativeRollCannotMoveDelimiterSilently$' -count=1 -timeout=120s
```
