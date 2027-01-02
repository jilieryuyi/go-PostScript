# Development increment — planar 12-bit procedure EOF before the first complete row

Date: 2026-12-30

## Validation review

The repository-root `debug.log` records a successful fast-forward from `f7525f49` to `6f2b6f51`, followed by:

```text
go test ./vm ./render -run '^(TestColorImageOperatorPlanar12BitProcedureUnequalChunkPartialRowEOFEachComponent|TestRenderEPSPlanarColorImage12BitUnequalProcedureChunkEOFEachComponent)$' -count=1 -timeout=60s
ok github.com/jilieryuyi/go-PostScript/vm 1.511s
ok github.com/jilieryuyi/go-PostScript/render 0.119s
exit 0
```

This closes local validation for both Increment 5447 and 5448 regressions.

## Change

Added `TestColorImageOperatorPlanar12BitProcedureEOFBeforeFirstCompleteRowEachComponent` in `vm/colorimage_planar_12bit_multichunk_eof_test.go`. It covers red, green, and blue independently becoming the shortest procedure-backed plane. Each shortest plane returns only one byte—less than a complete three-byte scanline for a 2-pixel 12-bit plane—then returns EOF. The other planes provide full data.

The regression verifies that no incomplete row is painted, image snapshots and raster pixels remain transparent, and operand/interpreter/context execution stacks are restored.

No production code changed.

## Validation

Pending local execution:

```sh
go test ./vm -run '^TestColorImageOperatorPlanar12BitProcedureEOFBeforeFirstCompleteRowEachComponent$' -count=1 -timeout=60s
```

No pass is claimed for the newly added test.
