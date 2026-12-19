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
- [ ] Fix main and cycle closing-token positions in both fuzz fixtures.
- [ ] Update plan/status/log and inspect latest CI.

## Acceptance

Both generated token streams have monotonic source positions in append order; no production validation is weakened.
