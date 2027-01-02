# Increment 5959 — exercise mark operators inside bracket arrays

## Goal

Verify that source-level array construction exposes a genuine operand-stack mark to ordinary PostScript mark operators, not merely an internal continuation depth.

## Changes

- Add a `counttomark` regression proving it counts values above the bracket-array boundary and that the resulting integer becomes an array element.
- Add a `cleartomark` regression proving that removing the active array boundary causes closing `]` to fail with `ErrUnmatchedMark`.
- Verify both successful and failing paths preserve the caller's pre-existing operand.

## Validation

The root `debug.log` records the six-test focused VM suite passing:

```text
ok github.com/jilieryuyi/go-PostScript/vm 2.508s
```

This includes both newly added mark-operator regressions. The focused DeviceN and 55-sample EPS/PDF corpus results also remain passing.

**Status: VERIFIED.**
