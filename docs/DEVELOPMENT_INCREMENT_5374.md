# Development increment — VM parity for mixed planar 12-bit partial-row EOF

Date: 2026-12-30

## Evidence

The supplied root `debug.log` confirms the ImageType 1 procedure-plane EOF test passed (render 2.993s), and both mixed-source planar render regressions passed together (render 0.468s); all commands exited 0.

## Change

Added `TestColorImageOperatorPlanar12BitMixedSourcesPartialRowEOFPreservesCommonRows` in the VM package. It covers all six non-empty procedure-source masks across the three planar RGB components. Each procedure returns one complete 12-bit row plus a partial next row, then EOF; string-backed planes retain complete two-row inputs.

The VM regression checks the retained first-row pixels, transparent incomplete second row, one image operation, and operand/interpreter/context execution-stack restoration. No production code changed: this increment closes a VM-level parity gap after the corresponding render-level matrix passed.

## Validation

Pending local execution:

```sh
go test ./vm -run '^TestColorImageOperatorPlanar12BitMixedSourcesPartialRowEOFPreservesCommonRows$' -count=1 -timeout=60s
```
