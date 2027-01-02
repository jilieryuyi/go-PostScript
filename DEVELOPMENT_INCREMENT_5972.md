# Increment 5972 — review negative roll boundary assumptions

## Finding

The local log showed the negative-roll test failed because the remaining operand stack had seven entries, not the eight asserted. Inspection of `operatorRoll` established the cause: the test used `6 -1 roll`, which rotates exactly six integer operands and leaves the array delimiter outside the selected range.

## Correction

The earlier assertion-only correction was based on an incorrect stack-layout assumption. Increment 5973 corrected the test operand count to seven so the rotation includes the delimiter, then checks the resulting delimiter and all six integer positions.

## Validation

The user's latest `debug.log` confirms the corrected negative-roll regression passed. The same log also confirms the focused `index`, `dup`, and `exch` regressions passed.

**Status: VERIFIED.**
