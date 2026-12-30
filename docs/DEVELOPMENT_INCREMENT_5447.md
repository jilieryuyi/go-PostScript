# Development increment — planar 12-bit uneven-chunk partial-row EOF

Date: 2026-12-30

## Log review

The repository-root `debug.log` currently records successful runs of:
- `TestColorImageOperatorPlanar12BitMixedSourcesPartialRowEOFPreservesCommonRows` (`vm 0.459s`).
- `TestColorImageOperatorPlanar12BitProcedureSourcesPreserveRowAlignment` (`vm 1.156s`).

It does not contain the focused result for the prior each-component EOF test or the reported Windows `git commit` / `git push` process failures. Those failures therefore cannot be diagnosed from the checked-in log.

## Change

Added `TestColorImageOperatorPlanar12BitProcedureUnequalChunkPartialRowEOFEachComponent`:
- Runs all-procedure planar RGB with red, green, or blue independently becoming the shortest source.
- The shortest component yields four one-byte chunks (one complete 3-byte scanline plus one byte of the next); the other components yield three 3-byte chunks each.
- Checks the expected channel-specific first-row pixels and ensures the incomplete and subsequent rows remain transparent.
- Checks image-operation snapshot pixels, raster surface pixels, and operand/interpreter/context execution-stack restoration.

No production behavior was changed.

## Validation

Pending local execution:

```sh
go test ./vm -run '^TestColorImageOperatorPlanar12BitProcedureUnequalChunkPartialRowEOFEachComponent$' -count=1 -timeout=60s
```

No test pass is claimed for this new regression.
