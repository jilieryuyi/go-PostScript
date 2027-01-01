# Increment 5972 — review negative roll boundary assumptions

## Finding

The local log showed the negative-roll test failed because the remaining operand stack had seven entries, not the eight asserted. Inspection of `operatorRoll` established the cause: the test used `6 -1 roll`, which rotates exactly six integer operands and leaves the array delimiter outside the selected range.

## Correction

The previous assertion-only correction in this increment was based on an incorrect stack-layout assumption. Increment 5973 changes the test operand count to seven so the rotation actually includes the delimiter, then checks the resulting delimiter and all six integer positions.

## Validation

The three focused `index`, `dup`, and `exch` tests passed in the user-provided log. The negative-roll test failed before this correction and remains pending.

**Status: ROOT CAUSE IDENTIFIED / TEST SEQUENCE CORRECTION PENDING LOCAL VALIDATION.**
