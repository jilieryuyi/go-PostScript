# Increment 5958 — preserve PostScript mark semantics in bracket arrays

## Goal

Make source-level `[ ... ]` construction expose the same operand-stack mark boundary as PostScript's `mark ... ]` semantics.

## Changes

- Push a real `MarkKind` operand when opening a source bracket array.
- Require the matching mark at the recorded operand depth when closing the array.
- Collect only values above that mark and replace the complete marked range with one non-executable runtime array.
- Add a regression proving that `41 [ pop ]` reports `ErrUnmatchedMark` while preserving the caller's pre-existing `41` operand.

## Validation

The root `debug.log` now records the focused VM suite passing after commit `8b8b8577e8661025e86aa5acba76ef17b65b07c1`. It includes the array literal evaluation, nesting/empty-array, stack-prefix/procedure-value, and mark-boundary tests. The same log also records the focused DeviceN test and all 55 EPS/PDF corpus samples passing, including Dragon6.

**Status: VERIFIED.**
