# Increment 5842 — correct status regression assertions

## Latest test evidence

- The latest root `debug.log` confirms `TestRenderEPSBrandParsintaInlineASCII85Image` now passes against the real `eps/icons/outline/brand-parsinta.eps` fixture. The dictionary and lazy FlateDecode regressions also pass.
- Two newly added `status` unit assertions failed due to test setup: the first call correctly replaces its file operand with a boolean, but the test attempted to reuse that boolean for a second call; the second assertion expected the generic file-operand validation error to wrap `ErrTypeCheck`, which it does not.

## Changes

- Re-push the same file object before testing the closed-file result, so the second `status` invocation receives a file operand.
- Assert rejection of a non-file operand without assuming an error sentinel not provided by the existing `fileOperand` helper.
- No production operator behavior changed in this increment.

## Validation

The prior local run already passed the real EPS PNG regression. Re-run the focused VM status tests and EPS regression after this test-only correction.
