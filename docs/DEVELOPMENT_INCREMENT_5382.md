# Development increment — planar 12-bit procedure row-alignment assertions

Date: 2026-12-30

The local focused VM regression passed for `TestColorImageOperatorPlanar12BitProcedureSourcesPreserveRowAlignment` (1.156s, exit 0). The fixture supplies each 12-bit planar component through independent one-byte procedure chunks, splitting packed samples and row boundaries.

The existing test now additionally checks that the image-operation snapshot exactly matches the expected raster pixels and that operand, interpreter execution, and context execution stacks are restored after execution.

Validation command:

```bash
go test ./vm -run '^TestColorImageOperatorPlanar12BitProcedureSourcesPreserveRowAlignment$' -count=1 -timeout=60s
```

The strengthened assertions are pending the next local run.
