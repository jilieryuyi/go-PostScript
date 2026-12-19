# BOS mixed ASCII depth fuzz source-order repair — Increment 948

## Evidence

CI #2502 (commit `3111483`) no longer reports the VM Vet mismatch or the composite-depth test panic. Its remaining Parser failures include:
- `FuzzParserMixedASCIIBOSDepthAccounting`: closing delimiter source offsets are generated from descending nesting indices while tokens are appended inner-to-outer, producing overlaps/backward spans.
- `FuzzParserBOSSharedReferencesInsideASCIIComposites`: same defect in the main delimiter loop and in the cycle-boundary delimiter loop.

## Scope

- Make delimiter offsets increase in actual token-stream order in both existing fuzz tests.
- Keep the existing parser production source-order validator unchanged.
- Edit only `parser/parser_test.go`.

## Checklist

- [x] Inspect CI #2502 logs and confirm both loops use reverse offsets.
- [x] Archive plan before implementation.
- [x] Fixed both main closing-token loops and the cycle-boundary loop to use increasing offsets in append order.
- [x] Updated development plan/status/log; CI #2890/#2891 is running or queued for the source-order changes.

## Acceptance

Both generated token streams have monotonic source positions in append order; no production validation is weakened.
